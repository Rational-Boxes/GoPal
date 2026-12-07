// Command gopal is the Gopal host binary (doc 02 §3).
//
//	gopal version
//	gopal install [flags]   create the database tables and the administrator account
//	gopal serve [flags]     serve the site over HTTP
//
// Both take the database flags (-db-host, -db-port, -db-name, -db-user, -db-password, or the
// GOPAL_DB_* environment variables) and -drupal-root, the Drupal 11 checkout whose
// templates, CSS, JavaScript and YAML files Gopal uses.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/buildinfo"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "version":
		fmt.Printf("gopal %s (sdk %s, Drupal %s equivalent, %s %s/%s, abi %s)\n",
			buildinfo.Version, sdk.APIVersion, buildinfo.DrupalEquivalent,
			runtime.Version(), runtime.GOOS, runtime.GOARCH, buildinfo.ABI)
		return
	case "install":
		err = install(os.Args[2:])
	case "serve":
		err = serve(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gopal:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: gopal version | install [flags] | serve [flags]   (gopal <command> -h for flags)")
	os.Exit(2)
}

type options struct {
	dbHost, dbName, dbUser, dbPassword string
	dbPort                             int
	drupalRoot, siteName               string
}

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

func commonFlags(fs *flag.FlagSet) *options {
	o := &options{}
	port, _ := strconv.Atoi(env("GOPAL_DB_PORT", "5432"))
	fs.StringVar(&o.dbHost, "db-host", env("GOPAL_DB_HOST", "127.0.0.1"), "PostgreSQL host")
	fs.IntVar(&o.dbPort, "db-port", port, "PostgreSQL port")
	fs.StringVar(&o.dbName, "db-name", env("GOPAL_DB_NAME", "gopal"), "PostgreSQL database")
	fs.StringVar(&o.dbUser, "db-user", env("GOPAL_DB_USER", "gopal"), "PostgreSQL user")
	fs.StringVar(&o.dbPassword, "db-password", env("GOPAL_DB_PASSWORD", ""), "PostgreSQL password")
	fs.StringVar(&o.drupalRoot, "drupal-root", env("GOPAL_DRUPAL_ROOT", "../drupal-latest"), "Drupal 11 checkout (for templates and assets)")
	fs.StringVar(&o.siteName, "site-name", env("GOPAL_SITE_NAME", "Gopal"), "site name")
	return o
}

func (o *options) connect(ctx context.Context) (*db.Connection, error) {
	return pgsql.Open(ctx, phparray.Of(
		"host", o.dbHost, "port", int64(o.dbPort), "database", o.dbName,
		"username", o.dbUser, "password", o.dbPassword,
	))
}

// keyValue is the key_value table (DatabaseStorage's schema), where the site keeps its
// state: the private key, the hash salt and the site name.
func keyValueSchema() *phparray.Array {
	return phparray.Of(
		"fields", phparray.Of(
			"collection", phparray.Of("type", "varchar_ascii", "length", int64(128), "not null", true, "default", ""),
			"name", phparray.Of("type", "varchar_ascii", "length", int64(128), "not null", true, "default", ""),
			"value", phparray.Of("type", "blob", "not null", true, "size", "big"),
		),
		"primary key", phparray.List("collection", "name"),
	)
}

func getState(ctx context.Context, conn *db.Connection, name string) (string, error) {
	st, err := conn.Query(ctx, "SELECT value FROM {key_value} WHERE collection = 'state' AND name = :name", phparray.Of(":name", name), nil)
	if err != nil {
		return "", err
	}
	v, ok, err := st.FetchField(0)
	if err != nil || !ok {
		return "", err
	}
	var s string
	if err := json.Unmarshal([]byte(phparray.ScalarString(v)), &s); err != nil {
		return "", err
	}
	return s, nil
}

func setState(ctx context.Context, conn *db.Connection, name, value string) error {
	encoded, _ := json.Marshal(value)
	if _, err := conn.Query(ctx, "DELETE FROM {key_value} WHERE collection = 'state' AND name = :name", phparray.Of(":name", name), nil); err != nil {
		return err
	}
	_, err := conn.Query(ctx, "INSERT INTO {key_value} (collection, name, value) VALUES ('state', :name, :value)",
		phparray.Of(":name", name, ":value", string(encoded)), nil)
	return err
}

func install(args []string) error {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	o := commonFlags(fs)
	adminName := fs.String("admin-name", "admin", "administrator account name")
	adminMail := fs.String("admin-mail", "admin@example.com", "administrator e-mail address")
	adminPass := fs.String("admin-pass", os.Getenv("GOPAL_ADMIN_PASS"), "administrator password (generated when empty)")
	_ = fs.Parse(args)
	ctx := context.Background()
	conn, err := o.connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	exists, err := conn.Schema().TableExists(ctx, "key_value", true)
	if err != nil {
		return err
	}
	if !exists {
		if err := conn.Schema().CreateTable(ctx, "key_value", keyValueSchema()); err != nil {
			return err
		}
	}
	for _, name := range []string{"system.private_key", "gopal.hash_salt"} {
		if v, err := getState(ctx, conn, name); err != nil {
			return err
		} else if v == "" {
			if err := setState(ctx, conn, name, utility.RandomBytesBase64(55)); err != nil {
				return err
			}
		}
	}
	if err := setState(ctx, conn, "gopal.site_name", o.siteName); err != nil {
		return err
	}
	// The modules' tables: users, sessions, ban_ip (existing tables are kept).
	if err := site.Install(ctx, conn); err != nil {
		return err
	}
	users := &user.DBStorage{DB: conn}
	if existing, err := users.LoadByName(ctx, *adminName); err != nil {
		return err
	} else if existing != nil {
		fmt.Printf("Gopal is installed; the account %q exists already.\n", *adminName)
		return nil
	}
	pass := *adminPass
	generated := pass == ""
	if generated {
		pass = password.DefaultGenerator{}.Generate(12)
	}
	hash, ok := password.PHPPassword{}.Hash(pass)
	if !ok {
		return errors.New("hashing the password failed")
	}
	uid, err := users.Create(ctx, &user.Account{Name: *adminName, Mail: *adminMail, Pass: hash, Status: true, RoleIDs: []string{user.AdminRole}}, time.Now().Unix())
	if err != nil {
		return err
	}
	fmt.Printf("Gopal is installed. Administrator: %q (user %d).\n", *adminName, uid)
	if generated {
		fmt.Printf("Generated password: %s\n", pass)
	}
	return nil
}

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	o := commonFlags(fs)
	addr := fs.String("addr", env("GOPAL_ADDR", "127.0.0.1:8080"), "address to listen on")
	// system.performance css.preprocess / js.preprocess (Drupal's default: on).
	cssPreprocess := fs.Bool("css-preprocess", env("GOPAL_CSS_PREPROCESS", "true") == "true", "aggregate and minify CSS (system.performance css.preprocess)")
	jsPreprocess := fs.Bool("js-preprocess", env("GOPAL_JS_PREPROCESS", "true") == "true", "aggregate and minify JavaScript (system.performance js.preprocess)")
	publicFiles := fs.String("public-files", env("GOPAL_PUBLIC_FILES", site.DefaultPublicFiles), "public files directory, where CSS/JS aggregates are written")
	_ = fs.Parse(args)
	ctx := context.Background()
	conn, err := o.connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	privateKey, err := getState(ctx, conn, "system.private_key")
	if err != nil {
		return fmt.Errorf("reading state (has `gopal install` run?): %w", err)
	}
	hashSalt, err := getState(ctx, conn, "gopal.hash_salt")
	if err != nil {
		return err
	}
	name, err := getState(ctx, conn, "gopal.site_name")
	if err != nil {
		return err
	}
	if name == "" {
		name = o.siteName
	}
	if exists, err := conn.Schema().TableExists(ctx, "ban_ip", true); err != nil {
		return err
	} else if !exists {
		return errors.New("the ban module's table is missing: run `gopal install` again (it keeps existing data)")
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	s, err := site.New(site.Config{
		DrupalRoot: o.drupalRoot, SiteName: name, HashSalt: hashSalt, PrivateKey: privateKey,
		DB: conn, Logger: logger,
		Performance: &site.Performance{CSSPreprocess: *cssPreprocess, JSPreprocess: *jsPreprocess, CSSCompress: true, JSCompress: true},
		PublicFiles: *publicFiles,
	})
	if err != nil {
		return err
	}
	logger.Info("serving", "addr", "http://"+*addr, "drupal_root", o.drupalRoot)
	server := &http.Server{Addr: *addr, Handler: s, ReadHeaderTimeout: 10 * time.Second}
	return server.ListenAndServe()
}

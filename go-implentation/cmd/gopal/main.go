// Command gopal is the Gopal host binary (doc 02 §3).
//
//	gopal version
//	gopal install [flags]   create the database tables and the administrator account
//	gopal serve [flags]     serve the site over HTTP, behind the server tier configured by
//	                        -config gopal.server.yaml (doc 13; a missing file means the defaults)
//	gopal mw:list [-config FILE]
//	                        print the effective server-tier middleware chain
//	gopal module list|install|uninstall [flags] [NAME]
//	                        list the installed modules, install or uninstall a module
//	gopal theme list|install|uninstall [flags] [NAME]
//	                        list the installed themes, install or uninstall a theme
//	gopal config:export|config:import -dir DIR, config:get NAME [KEY],
//	gopal config:set NAME KEY VALUE
//	                        configuration synchronisation (config.go)
//
// They take the database flags (-db-host, -db-port, -db-name, -db-user, -db-password, or the
// GOPAL_DB_* environment variables) and -drupal-root, the Drupal 11 checkout whose
// templates, CSS, JavaScript and YAML files Gopal uses. serve and module take -plugin-dir
// (GOPAL_PLUGIN_DIR, default dist/modules): where sdk modules that are not compiled in are
// loaded from as Go plugins built by gopal-build. A running server picks up installed or
// uninstalled modules when it restarts.
package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/buildinfo"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/server"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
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
	case "cron":
		err = cronCommand(os.Args[2:], os.Stdout)
	case "module":
		err = module(os.Args[2:])
	case "theme":
		err = theme(os.Args[2:])
	case "config:export", "config:import", "config:get", "config:set":
		err = configCommand(os.Args[1], os.Args[2:], os.Stdout)
	case "mw:list":
		err = mwList(os.Args[2:], os.Stdout)
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gopal:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: gopal version | install [flags] | serve [flags] | cron [flags] | module list|install|uninstall [flags] [NAME] | theme list|install|uninstall [flags] [NAME] | config:export|config:import -dir DIR | config:get NAME [KEY] | config:set NAME KEY VALUE | mw:list [-config FILE]   (gopal <command> -h for flags)")
	os.Exit(2)
}

type options struct {
	dbHost, dbName, dbUser, dbPassword string
	dbPort                             int
	drupalRoot, siteName               string
	pluginDir                          string
}

// flagSet reports whether flag name was given on the command line.
func flagSet(fs *flag.FlagSet, name string) bool {
	set := false
	fs.Visit(func(f *flag.Flag) { set = set || f.Name == name })
	return set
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
	fs.StringVar(&o.pluginDir, "plugin-dir", env("GOPAL_PLUGIN_DIR", "dist/modules"), "directory of modules built as Go plugins (<name>/<name>.so)")
	return o
}

// moduleSource is where modules that are not compiled in come from.
func (o *options) moduleSource() site.ModuleSource {
	return site.ModuleSource{PluginDir: o.pluginDir, HostABI: buildinfo.ABI, DrupalRoot: o.drupalRoot}
}

func (o *options) connect(ctx context.Context) (*db.Connection, error) {
	return pgsql.Open(ctx, phparray.Of(
		"host", o.dbHost, "port", int64(o.dbPort), "database", o.dbName,
		"username", o.dbUser, "password", o.dbPassword,
	))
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
	if err := site.InstallKeyValue(ctx, conn); err != nil {
		return err
	}
	// system.cron_key is system_install()'s.
	for _, name := range []string{"system.private_key", "gopal.hash_salt", "system.cron_key"} {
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
	// system.site mail: Drupal's installer offers the administrator's address.
	if v, err := getState(ctx, conn, "gopal.site_mail"); err != nil {
		return err
	} else if v == "" {
		if err := setState(ctx, conn, "gopal.site_mail", *adminMail); err != nil {
			return err
		}
	}
	// The host's tables, the config table, core's default configuration, and the modules
	// (a new site gets the compiled-in modules of site.DefaultModules) and Claro through
	// module_installer and theme_installer; core.extension lists them. A site installed
	// already keeps its extensions.
	if err := site.InstallWith(ctx, conn, o.moduleSource()); err != nil {
		return err
	}
	// The site's UUID, name and mail in system.site.
	siteMail, err := getState(ctx, conn, "gopal.site_mail")
	if err != nil {
		return err
	}
	if err := site.InstallConfig(ctx, conn, o.moduleSource(), o.siteName, siteMail); err != nil {
		return err
	}
	if accounts, err := site.Accounts(conn, o.moduleSource()); err != nil {
		return err
	} else if existing, err := accounts.LoadByName(ctx, *adminName); err != nil {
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
	// The installer's site form: uid 1, the placeholder of user_install(), becomes the
	// administrator.
	uid, _, err := site.SetUpAdministrator(ctx, conn, o.moduleSource(), *adminName, *adminMail, hash)
	if err != nil {
		return err
	}
	fmt.Printf("Gopal is installed. Administrator: %q (user %d).\n", *adminName, uid)
	if generated {
		fmt.Printf("Generated password: %s\n", pass)
	}
	return nil
}

// cronCommand is `gopal cron` (drush cron): one run of the cron service, as the anonymous
// user, from the command line.
func cronCommand(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("cron", flag.ExitOnError)
	o := commonFlags(fs)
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
	s, err := site.New(site.Config{
		DrupalRoot: o.drupalRoot, SiteName: o.siteName, HashSalt: hashSalt, PrivateKey: privateKey,
		DB: conn, Logger: slog.New(slog.NewTextHandler(os.Stderr, nil)),
		PluginDir: o.pluginDir, HostABI: buildinfo.ABI,
	})
	if err != nil {
		return err
	}
	ran, err := s.RunCron(ctx)
	if err != nil {
		return err
	}
	if !ran {
		return errors.New("cron did not run: it is running already")
	}
	fmt.Fprintln(out, "Cron run completed.")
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
	configPath := fs.String("config", env("GOPAL_SERVER_CONFIG", "gopal.server.yaml"), "server-tier configuration (gopal.server.yaml, doc 13); a missing file means the defaults")
	_ = fs.Parse(args)
	ctx := context.Background()
	serverCfg, err := server.LoadConfig(*configPath)
	if err != nil {
		return err
	}
	// plugin_paths holds module plugins too (doc 13 §4): the first one is the module plugin
	// directory unless -plugin-dir or GOPAL_PLUGIN_DIR says otherwise.
	if len(serverCfg.PluginPaths) > 0 && os.Getenv("GOPAL_PLUGIN_DIR") == "" && !flagSet(fs, "plugin-dir") {
		o.pluginDir = serverCfg.PluginPaths[0]
	}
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
	siteMail, err := getState(ctx, conn, "gopal.site_mail")
	if err != nil {
		return err
	}
	// system.site, when the site has configuration (`gopal config:set system.site name …`).
	if n, m, err := siteInformation(ctx, conn, o); err != nil {
		return err
	} else {
		name, siteMail = cmp.Or(n, name), cmp.Or(m, siteMail)
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	s, err := site.New(site.Config{
		DrupalRoot: o.drupalRoot, SiteName: name, SiteMail: siteMail, HashSalt: hashSalt, PrivateKey: privateKey,
		DB: conn, Logger: logger,
		Performance: &site.Performance{CSSPreprocess: *cssPreprocess, JSPreprocess: *jsPreprocess, CSSCompress: true, JSCompress: true},
		PublicFiles: *publicFiles,
		PluginDir:   o.pluginDir, HostABI: buildinfo.ABI,
	})
	if err != nil {
		return err
	}
	for _, m := range s.Modules {
		if m.Origin == "plugin" {
			logger.Info("module loaded as a plugin", "module", m.Name, "file", m.File)
		}
	}
	// The server tier (doc 13): gopal.server.yaml's middleware, then singlesite, which binds
	// every request to this site, whose site tier and kernel run next.
	srv, err := server.New(ctx, server.Options{
		Config: serverCfg, ConfigPath: *configPath, Logger: logger,
		Sites: &server.SingleSite{SiteID: "default", Handler: s},
		Info:  mw.ServerInfo{Version: buildinfo.Version, ABI: buildinfo.ABI, NodeID: nodeID()},
	})
	if err != nil {
		return err
	}
	for _, e := range srv.Entries() {
		if e.Source != "built-in" {
			logger.Info("server middleware loaded", "middleware", e.Def.ID, "source", e.Source)
		}
	}
	listen := serverCfg.Listen
	if len(listen) == 0 {
		listen = []string{*addr}
	}
	return runServer(ctx, srv, listen, logger)
}

// runServer serves srv on every listen address until SIGINT or SIGTERM, then shuts down
// gracefully: /_gopal/ready turns 503, the listeners close, in-flight requests finish and
// the middleware stops. SIGHUP reloads gopal.server.yaml (doc 13 §3 step 5); listen
// addresses and plugin code need a restart.
func runServer(ctx context.Context, srv *server.Server, listen []string, logger *slog.Logger) error {
	errc := make(chan error, len(listen))
	var servers []*http.Server
	for _, a := range listen {
		hs := &http.Server{Addr: a, Handler: srv, ReadHeaderTimeout: 10 * time.Second}
		servers = append(servers, hs)
		logger.Info("serving", "addr", "http://"+a, "server_config", srv.Config().Source)
		go func() {
			if err := hs.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
				errc <- err
			}
		}()
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(sig)
	var err error
loop:
	for {
		select {
		case err = <-errc:
			break loop
		case v := <-sig:
			if v == syscall.SIGHUP {
				rctx, cancel := context.WithTimeout(ctx, time.Minute)
				if rerr := srv.Reload(rctx); rerr != nil {
					logger.Error("server reload failed; the previous chain stays", "error", rerr)
				} else {
					logger.Info("server reloaded", "server_config", srv.Config().Source)
				}
				cancel()
				continue
			}
			logger.Info("shutting down", "signal", v.String())
			break loop
		}
	}
	srv.BeginShutdown()
	sctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	for _, hs := range servers {
		_ = hs.Shutdown(sctx)
	}
	srv.Stop(sctx)
	return err
}

// nodeID names this process for the middleware: the host name and the process ID.
func nodeID() string {
	h, _ := os.Hostname()
	return fmt.Sprintf("%s:%d", h, os.Getpid())
}

// mwList is `gopal mw:list [-config FILE]`: the effective server-tier chain, outermost
// first, with the phase, priority or constraint that placed each entry, its source, its
// config source and its matcher (doc 13 §2). The site tier is listed by the site itself.
func mwList(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("mw:list", flag.ExitOnError)
	configPath := fs.String("config", env("GOPAL_SERVER_CONFIG", "gopal.server.yaml"), "server-tier configuration (gopal.server.yaml); a missing file means the defaults")
	_ = fs.Parse(args)
	cfg, err := server.LoadConfig(*configPath)
	if err != nil {
		return err
	}
	entries, err := server.Plan(server.Options{Config: cfg, Info: mw.ServerInfo{Version: buildinfo.Version, ABI: buildinfo.ABI}})
	if err != nil {
		return err
	}
	tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintf(tw, "server tier (%s)\n", cfg.Source)
	fmt.Fprintln(tw, "ID\tPLACED BY\tSOURCE\tCONFIG\tMATCH")
	for _, e := range entries {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", e.Def.ID, e.Placed, e.Source, e.ConfigSource, cmp.Or(e.Matcher, "*"))
	}
	fmt.Fprintln(tw, "(dispatch)\tend of the server tier\tbuilt-in\t-\t*")
	return tw.Flush()
}

// module is `gopal module list|install|uninstall [flags] [NAME]` (doc 09 step 7): the
// module lifecycle on the site's database. NAME may come before or after the flags.
func module(args []string) error {
	if len(args) < 1 {
		usage()
	}
	op, args := args[0], args[1:]
	var name string
	if len(args) > 0 && len(args[0]) > 0 && args[0][0] != '-' {
		name, args = args[0], args[1:]
	}
	fs := flag.NewFlagSet("module "+op, flag.ExitOnError)
	o := commonFlags(fs)
	_ = fs.Parse(args)
	if name == "" && fs.NArg() > 0 {
		name = fs.Arg(0)
	}
	if (op == "install" || op == "uninstall") && name == "" {
		usage()
	}
	ctx := context.Background()
	conn, err := o.connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	switch op {
	case "list":
		names, ok, err := site.EnabledModules(ctx, conn)
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("the site has no module list: run `gopal install`")
		}
		for _, n := range names {
			origin := "plugin"
			if ext.Static(n) != nil {
				origin = "compiled in"
			} else if site.IsHostModule(n) {
				origin = "host"
			}
			fmt.Printf("%s\t%s\n", n, origin)
		}
		return nil
	case "install":
		if err := site.InstallModule(ctx, conn, name, o.moduleSource()); err != nil {
			return err
		}
		fmt.Printf("Module %s is installed. Restart `gopal serve` to use it.\n", name)
	case "uninstall":
		if err := site.UninstallModule(ctx, conn, name, o.moduleSource()); err != nil {
			return err
		}
		fmt.Printf("Module %s is uninstalled, its configuration and tables removed. Restart `gopal serve` to unload it.\n", name)
	default:
		usage()
	}
	return nil
}

// theme is `gopal theme list|install|uninstall [flags] [NAME]`: theme_installer on the
// site's database. Gopal renders Claro whatever themes are installed.
func theme(args []string) error {
	if len(args) < 1 {
		usage()
	}
	op, args := args[0], args[1:]
	var name string
	if len(args) > 0 && len(args[0]) > 0 && args[0][0] != '-' {
		name, args = args[0], args[1:]
	}
	fs := flag.NewFlagSet("theme "+op, flag.ExitOnError)
	o := commonFlags(fs)
	_ = fs.Parse(args)
	if name == "" && fs.NArg() > 0 {
		name = fs.Arg(0)
	}
	if (op == "install" || op == "uninstall") && name == "" {
		usage()
	}
	ctx := context.Background()
	conn, err := o.connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	switch op {
	case "list":
		names, err := site.InstalledThemes(ctx, conn)
		if err != nil {
			return err
		}
		for _, n := range names {
			fmt.Println(n)
		}
	case "install":
		if err := site.InstallTheme(ctx, conn, name, o.moduleSource()); err != nil {
			return err
		}
		fmt.Printf("Theme %s is installed.\n", name)
	case "uninstall":
		if err := site.UninstallTheme(ctx, conn, name, o.moduleSource()); err != nil {
			return err
		}
		fmt.Printf("Theme %s is uninstalled and its configuration removed.\n", name)
	default:
		usage()
	}
	return nil
}

// siteInformation is system.site's name and mail from the config table ("" without one).
func siteInformation(ctx context.Context, conn *db.Connection, o *options) (name, mail string, err error) {
	exists, err := conn.Schema().TableExists(ctx, site.ConfigTable, true)
	if err != nil || !exists {
		return "", "", err
	}
	data, err := site.NewConfigServices(conn, o.moduleSource()).Active.Read(ctx, "system.site")
	if err != nil || data == nil {
		return "", "", err
	}
	return phparray.ScalarString(data.Value("name")), phparray.ScalarString(data.Value("mail")), nil
}

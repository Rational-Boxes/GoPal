// Package pgtest runs tests against a throwaway PostgreSQL cluster: initdb into a
// temporary directory, a server listening only on a Unix socket there, one fresh database
// per test, in UTC (as the reference server). It never touches another server. The cluster starts on first use and is
// stopped by Main, which the package's TestMain must call:
//
//	func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }
//
// The PostgreSQL binaries are found through $GOPAL_PG_BINDIR, `pg_config --bindir`, or a
// Homebrew or Debian install; without them the tests that need a database are skipped.
package pgtest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
)

// user is the cluster's superuser (trust authentication, socket only).
const user = "gopal"

type cluster struct {
	bindir, dir string
}

var (
	mainCalled bool
	once       sync.Once
	running    *cluster
	startErr   error
	dbCounter  atomic.Int64
)

// Main runs m and stops the cluster if a test started it.
func Main(m *testing.M) int {
	mainCalled = true
	code := m.Run()
	if running != nil {
		running.stop()
	}
	return code
}

// bindir finds the PostgreSQL server binaries.
func bindir() (string, error) {
	if d := os.Getenv("GOPAL_PG_BINDIR"); d != "" {
		return d, nil
	}
	if out, err := exec.Command("pg_config", "--bindir").Output(); err == nil {
		d := strings.TrimSpace(string(out))
		if _, err := os.Stat(filepath.Join(d, "initdb")); err == nil {
			return d, nil
		}
	}
	var candidates []string
	for _, pattern := range []string{
		"/opt/homebrew/opt/postgresql@*/bin", "/usr/local/opt/postgresql@*/bin",
		"/opt/homebrew/opt/postgresql/bin", "/usr/lib/postgresql/*/bin",
	} {
		m, _ := filepath.Glob(pattern)
		candidates = append(candidates, m...)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(candidates)))
	for _, d := range candidates {
		if _, err := os.Stat(filepath.Join(d, "initdb")); err == nil {
			return d, nil
		}
	}
	return "", errors.New("PostgreSQL server binaries not found (set GOPAL_PG_BINDIR)")
}

func start() (*cluster, error) {
	bin, err := bindir()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "gopal-pg-")
	if err != nil {
		return nil, err
	}
	c := &cluster{bindir: bin, dir: dir}
	data := filepath.Join(dir, "data")
	run := func(name string, args ...string) error {
		out, err := exec.Command(filepath.Join(bin, name), args...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s: %v\n%s", name, err, out)
		}
		return nil
	}
	if err := run("initdb", "-D", data, "-U", user, "-A", "trust", "-E", "UTF8", "--no-locale", "--no-sync"); err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	opts := fmt.Sprintf("-k %s -c listen_addresses= -c fsync=off -c full_page_writes=off -c synchronous_commit=off -c TimeZone=UTC -c log_timezone=UTC", dir)
	if err := run("pg_ctl", "-D", data, "-l", filepath.Join(dir, "server.log"), "-w", "-o", opts, "start"); err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	return c, nil
}

func (c *cluster) stop() {
	_ = exec.Command(filepath.Join(c.bindir, "pg_ctl"), "-D", filepath.Join(c.dir, "data"), "-m", "immediate", "-w", "stop").Run()
	_ = os.RemoveAll(c.dir)
}

// admin runs one statement as the superuser in the postgres database.
func (c *cluster) admin(ctx context.Context, sql string) error {
	conn, err := pgconn.Connect(ctx, fmt.Sprintf("host=%s user=%s dbname=postgres", c.dir, user))
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, sql).ReadAll()
	return err
}

func get(t testing.TB) *cluster {
	t.Helper()
	if !mainCalled {
		t.Fatal("pgtest: the package's TestMain must call pgtest.Main")
	}
	once.Do(func() { running, startErr = start() })
	if startErr != nil {
		t.Skip("pgtest: ", startErr)
	}
	return running
}

// Options creates an empty database for the test, dropped when it ends, and returns
// the connection options for it.
func Options(t testing.TB) *phparray.Array {
	t.Helper()
	c := get(t)
	name := fmt.Sprintf("test_%d_%d", os.Getpid(), dbCounter.Add(1))
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := c.admin(ctx, "CREATE DATABASE "+name+" TEMPLATE template0 ENCODING 'UTF8'"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		_ = c.admin(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
	})
	return phparray.Of("driver", "pgsql", "host", c.dir, "database", name, "username", user, "prefix", "")
}

// Open is Options and a pgsql connection to the database, closed when the test ends.
func Open(t testing.TB) *db.Connection {
	t.Helper()
	opts := Options(t)
	conn, err := pgsql.Open(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(conn.Close)
	return conn
}

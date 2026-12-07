// Package plugintest runs a site whose sdk modules are loaded from Go plugins (doc 03 plugin
// mode, doc 09 step 7). Its test binary is the host: it must not link any sdk module, so
// nothing here imports internal/staticmodules or a module package.
package plugintest

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/gopalbuild"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site/sitetest"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

const adminPass = "correct horse battery staple"

// TestBanAsPlugin builds ban as a plugin (gopal-build's pipeline, into a temporary
// directory), installs it on a fresh site, serves the site with ban loaded from the .so, and
// runs the checks of the static-mode ban tests (internal/site/ban_test.go) against it:
// the admin pages byte-identical to Drupal's, banning and unbanning through the forms, and
// the banned client's 403. Between checks the module is uninstalled and installed again
// without a restart.
//
// The test binary is the host, built by go test without -trimpath, so the plugin is built
// without it too, and the fingerprint covers internal/site's sources rather than
// cmd/gopal's.
func TestBanAsPlugin(t *testing.T) {
	switch {
	case !ext.PluginsSupported:
		t.Skip("Go plugins need cgo on Linux, macOS or FreeBSD")
	case raceEnabled:
		t.Skip("-race: a plugin would need the race runtime too (doc 03 §1: plugin mode is not tested under the race detector)")
	case testing.CoverMode() != "":
		t.Skip("-cover: instrumented packages differ from the plugin's, so plugin.Open would refuse it")
	case testing.Short():
		t.Skip("-short: building the plugin takes a while")
	}
	if ext.Static("ban") != nil {
		t.Fatal("ban is compiled into this test binary; it must come from the plugin")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command to build the plugin")
	}
	root := testkit.DrupalRoot(t)
	conn := pgtest.Open(t)
	ctx := context.Background()

	opts := gopalbuild.Options{HostPackages: []string{"./internal/site"}}
	abi, err := gopalbuild.Fingerprint(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	pluginDir := t.TempDir()
	start := time.Now()
	manifest, err := gopalbuild.BuildModule(ctx, opts, "modules/ban", pluginDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("built %s in %s (abi %s)", ext.PluginPath(pluginDir, "ban"), time.Since(start).Round(time.Millisecond), abi)
	if manifest.ABI != abi || manifest.Name != "ban" {
		t.Fatalf("manifest %+v", manifest)
	}
	src := site.ModuleSource{PluginDir: pluginDir, HostABI: abi, DrupalRoot: root}

	if err := site.InstallWith(ctx, conn, site.ModuleSource{DrupalRoot: root}); err != nil {
		t.Fatal(err)
	}
	if names, _, _ := site.EnabledModules(ctx, conn); slices.Contains(names, "ban") {
		t.Fatalf("ban enabled without its plugin: %v", names)
	}
	// A host with another fingerprint refuses the plugin before plugin.Open.
	if err := site.InstallModule(ctx, conn, "ban", site.ModuleSource{PluginDir: pluginDir, HostABI: "sha256:other", DrupalRoot: root}); !errors.Is(err, ext.ErrRefused) {
		t.Fatalf("install with another ABI: %v", err)
	}
	if err := site.InstallModule(ctx, conn, "ban", src); err != nil {
		t.Fatal(err)
	}
	if exists, err := conn.Schema().TableExists(ctx, "ban_ip", true); err != nil || !exists {
		t.Fatalf("ban_ip after install: %v %v", exists, err)
	}
	hash, _ := password.PHPPassword{}.Hash(adminPass)
	if _, err := (&user.DBStorage{DB: conn}).Create(ctx, &user.Account{Name: "admin", Mail: "admin@example.com", Pass: hash, Status: true, RoleIDs: []string{user.AdminRole}}, time.Now().Unix()); err != nil {
		t.Fatal(err)
	}

	s, err := site.New(site.Config{
		DrupalRoot: root, SiteName: "GoPal reference", HashSalt: "salt", PrivateKey: "key", DB: conn,
		PublicFiles: t.TempDir(), Performance: &site.Performance{}, PluginDir: pluginDir, HostABI: abi,
	})
	if err != nil {
		t.Fatal(err)
	}
	sitetest.CheckBanRegistered(t, s, "plugin")
	srv := httptest.NewServer(s)
	defer srv.Close()
	testdata := "../testdata"

	sitetest.CheckBanAdminNeedsPermission(t, &sitetest.Harness{URL: srv.URL, Client: sitetest.NewClient(), Testdata: testdata})
	h := &sitetest.Harness{URL: srv.URL, Client: sitetest.NewClient(), DB: conn, Testdata: testdata}
	h.Login(t, "admin", adminPass)

	// Uninstall and install again (no restart): the table starts empty with its IDs from 1,
	// as the checks expect.
	reinstall := func() {
		t.Helper()
		if err := site.UninstallModule(ctx, conn, "ban", src); err != nil {
			t.Fatal(err)
		}
		if exists, err := conn.Schema().TableExists(ctx, "ban_ip", true); err != nil || exists {
			t.Fatalf("ban_ip after uninstall: %v %v", exists, err)
		}
		if err := site.InstallModule(ctx, conn, "ban", src); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("AdminPagesMatchDrupal", func(t *testing.T) { sitetest.CheckBanAdminPages(t, h) })
	reinstall()
	t.Run("AdminFormSubmission", func(t *testing.T) { sitetest.CheckBanAdminFormSubmission(t, h) })
	reinstall()
	t.Run("BannedClient", func(t *testing.T) { sitetest.CheckBannedClient(t, h) })
}

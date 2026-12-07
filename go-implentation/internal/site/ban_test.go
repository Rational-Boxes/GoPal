package site_test

import (
	"context"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site/sitetest"
	// The sdk modules compiled in (static mode, doc 03 §8): ban. The same checks run with
	// ban loaded as a plugin in internal/site/plugintest.
	_ "github.com/Rational-Boxes/GoPal/go-implentation/internal/staticmodules"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// newBanSite is newSite with the administrator logged in, as a sitetest.Harness.
func newBanSite(t *testing.T) *sitetest.Harness {
	t.Helper()
	var conn *db.Connection
	srv, c := newSiteWith(t, func(cfg *site.Config) {
		cfg.Performance = &site.Performance{}
		conn = cfg.DB
	})
	h := &sitetest.Harness{URL: srv.URL, Client: c, DB: conn, Testdata: "testdata"}
	h.Login(t, "admin", adminPass)
	return h
}

// TestBanAdminPagesMatchDrupal: sitetest.CheckBanAdminPages with ban compiled in.
func TestBanAdminPagesMatchDrupal(t *testing.T) {
	sitetest.CheckBanAdminPages(t, newBanSite(t))
}

// TestBanAdminFormSubmission: sitetest.CheckBanAdminFormSubmission with ban compiled in.
func TestBanAdminFormSubmission(t *testing.T) {
	sitetest.CheckBanAdminFormSubmission(t, newBanSite(t))
}

// TestBanAdminNeedsPermission: the pages need the 'ban IP addresses' permission.
func TestBanAdminNeedsPermission(t *testing.T) {
	srv, c := newSite(t)
	sitetest.CheckBanAdminNeedsPermission(t, &sitetest.Harness{URL: srv.URL, Client: c, Testdata: "testdata"})
}

// TestBannedClient: sitetest.CheckBannedClient with ban compiled in.
func TestBannedClient(t *testing.T) {
	sitetest.CheckBannedClient(t, newBanSite(t))
}

// TestBanModuleLifecycle: in static mode, ban is installed with a new site, registers its
// pieces through sdk.Registrar, and can be uninstalled (ban_ip dropped, its routes gone)
// and installed again without restarting the process.
func TestBanModuleLifecycle(t *testing.T) {
	ctx := context.Background()
	conn := pgtest.Open(t)
	root := testkit.DrupalRoot(t)
	src := site.ModuleSource{DrupalRoot: root}
	if err := site.InstallWith(ctx, conn, src); err != nil {
		t.Fatal(err)
	}
	names, ok, err := site.EnabledModules(ctx, conn)
	if err != nil || !ok || !slices.Equal(names, site.DefaultModules) {
		t.Fatalf("module list %v %v %v, want %v", names, ok, err, site.DefaultModules)
	}
	cfg := site.Config{DrupalRoot: root, SiteName: "GoPal reference", HashSalt: "salt", PrivateKey: "key", DB: conn, PublicFiles: t.TempDir(), Performance: &site.Performance{}}
	s, err := site.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	sitetest.CheckBanRegistered(t, s, "static")

	tableExists := func() bool {
		exists, err := conn.Schema().TableExists(ctx, "ban_ip", true)
		if err != nil {
			t.Fatal(err)
		}
		return exists
	}
	if err := site.UninstallModule(ctx, conn, "ban", src); err != nil {
		t.Fatal(err)
	}
	if tableExists() {
		t.Error("ban_ip is still there after uninstalling")
	}
	if err := site.UninstallModule(ctx, conn, "ban", src); err == nil {
		t.Error("uninstalling twice: no error")
	}
	if err := site.UninstallModule(ctx, conn, "user", src); err == nil {
		t.Error("uninstalling a host module: no error")
	}
	s, err = site.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(s.Modules, func(m site.ModuleInfo) bool { return m.Name == "ban" }) {
		t.Error("ban is still enabled")
	}
	srv := httptest.NewServer(s)
	defer srv.Close()
	h := &sitetest.Harness{URL: srv.URL, Client: sitetest.NewClient()}
	if status, _ := h.Get(t, "/admin/config/people/ban"); status != 404 {
		t.Errorf("/admin/config/people/ban without ban: status %d", status)
	}

	if err := site.InstallModule(ctx, conn, "ban", src); err != nil {
		t.Fatal(err)
	}
	if !tableExists() {
		t.Error("ban_ip is missing after reinstalling")
	}
	s, err = site.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	sitetest.CheckBanRegistered(t, s, "static")
}

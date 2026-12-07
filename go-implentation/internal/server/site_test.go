package server_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/metrics"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/server"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site/sitetest"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/internal/staticmodules"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// TestSiteBehindServerTier serves a real site through the server tier, as `gopal serve`
// does (doc 13 §1: server tier → singlesite → the site's tier → kernel), with the default
// built-ins plus real_ip trusting the loopback proxy:
//   - the ban module's admin pages are still byte-identical to Drupal's (gzip on the wire);
//   - real_ip's client address reaches the site tier: ban (priority 250) refuses the
//     forwarded client with Drupal's 403;
//   - the site reports its routes to the server tier's metrics.
func TestSiteBehindServerTier(t *testing.T) {
	root := testkit.DrupalRoot(t)
	conn := pgtest.Open(t)
	ctx := context.Background()
	if err := site.InstallWith(ctx, conn, site.ModuleSource{DrupalRoot: root}); err != nil {
		t.Fatal(err)
	}
	hash, _ := password.PHPPassword{}.Hash("correct horse battery staple")
	if _, err := (&user.DBStorage{DB: conn}).Create(ctx, &user.Account{Name: "admin", Mail: "admin@example.com", Pass: hash, Status: true, RoleIDs: []string{user.AdminRole}}, time.Now().Unix()); err != nil {
		t.Fatal(err)
	}
	s, err := site.New(site.Config{DrupalRoot: root, SiteName: "GoPal reference", SiteMail: "admin@example.com", HashSalt: "salt", PrivateKey: "key",
		DB: conn, PublicFiles: t.TempDir(), Performance: &site.Performance{}})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := server.ParseConfig([]byte("middleware:\n  real_ip: { trusted_proxies: [127.0.0.1, '::1'] }\n"))
	if err != nil {
		t.Fatal(err)
	}
	reg := metrics.New()
	srv, err := server.New(ctx, server.Options{Config: cfg, Sites: &server.SingleSite{SiteID: "default", Handler: s},
		Metrics: reg, AccessLog: io.Discard, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Stop(ctx)
	hs := httptest.NewServer(srv)
	defer hs.Close()

	h := &sitetest.Harness{URL: hs.URL, Client: sitetest.NewClient(), DB: conn, Testdata: "../site/testdata"}
	h.Login(t, "admin", "correct horse battery staple")
	t.Run("AdminPagesMatchDrupal", func(t *testing.T) { sitetest.CheckBanAdminPages(t, h) })

	resp, err := http.Get(hs.URL + "/user/login")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if !resp.Uncompressed || resp.Header.Get("X-Request-Id") == "" {
		t.Errorf("not compressed, or no request ID: %v", resp.Header)
	}
	if v := value(reg, "gopal_http_requests_total", "default", "user.login", "GET", "200"); v < 1 {
		t.Errorf("user.login requests: %v", v)
	}

	// The forwarded client is banned; the proxy (127.0.0.1) is not.
	h.BanIPs(t, "198.51.100.66")
	want, err := os.ReadFile("../site/testdata/ban_banned_response_php.txt")
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("GET", hs.URL+"/user/login", nil)
	req.Header.Set("X-Forwarded-For", "198.51.100.66")
	resp, body := fetch(t, req)
	if resp.StatusCode != http.StatusForbidden || body != "198.51.100.66"+string(want[len("172.21.0.1"):]) {
		t.Errorf("forwarded banned client: %d %q", resp.StatusCode, body)
	}
	if status, _ := h.Get(t, "/admin/config/people/ban"); status != http.StatusOK {
		t.Errorf("the proxy itself: %d", status)
	}
}

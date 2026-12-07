package site_test

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

const adminPass = "correct horse battery staple"

// newSite installs a site in a fresh database, with an administrator, and serves it, with
// CSS/JS aggregation off (the reference pages were captured that way).
func newSite(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()
	return newSiteWith(t, func(c *site.Config) { c.Performance = &site.Performance{} })
}

// newSiteWith is newSite with the configuration changed by configure.
func newSiteWith(t *testing.T, configure func(*site.Config)) (*httptest.Server, *http.Client) {
	t.Helper()
	_, srv, c := newSiteServer(t, configure)
	return srv, c
}

// newSiteServer is newSiteWith that also returns the site.
func newSiteServer(t *testing.T, configure func(*site.Config)) (*site.Site, *httptest.Server, *http.Client) {
	t.Helper()
	root := testkit.DrupalRoot(t)
	conn := pgtest.Open(t)
	ctx := context.Background()
	if err := site.InstallWith(ctx, conn, site.ModuleSource{DrupalRoot: root}); err != nil {
		t.Fatal(err)
	}
	users := &user.DBStorage{DB: conn}
	hash, _ := password.PHPPassword{}.Hash(adminPass)
	if _, err := users.Create(ctx, &user.Account{Name: "admin", Mail: "admin@example.com", Pass: hash, Status: true, RoleIDs: []string{user.AdminRole}}, time.Now().Unix()); err != nil {
		t.Fatal(err)
	}
	cfg := site.Config{DrupalRoot: root, SiteName: "GoPal reference", SiteMail: "admin@example.com", HashSalt: "salt", PrivateKey: "key", DB: conn, PublicFiles: t.TempDir()}
	configure(&cfg)
	s, err := site.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return s, srv, client
}

func get(t *testing.T, c *http.Client, u string) (int, string) {
	t.Helper()
	resp, err := c.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func post(t *testing.T, c *http.Client, u string, form url.Values) (int, string, string) {
	t.Helper()
	resp, err := c.PostForm(u, form)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Location"), string(b)
}

// normalize replaces what differs between two sites by design: the asset query string,
// form build IDs and the permissions hash.
func normalize(s string) string {
	s = regexp.MustCompile(`\?[a-z0-9]{6}"`).ReplaceAllString(s, `?QS"`)
	// The build ID's data-drupal-selector is Html::getId() of it, which can be shorter.
	s = regexp.MustCompile(`"form-[A-Za-z0-9_-]+"`).ReplaceAllString(s, `"form-BUILD_ID"`)
	return regexp.MustCompile(`"permissionsHash":"[0-9a-f]{64}"`).ReplaceAllString(s, `"permissionsHash":"HASH"`)
}

// TestLoginPageMatchesDrupal compares the whole /user/login page with the reference site's,
// captured with Claro as the default theme and CSS/JS aggregation off
// (testdata/login_page_php.html).
func TestLoginPageMatchesDrupal(t *testing.T) {
	srv, c := newSite(t)
	status, body := get(t, c, srv.URL+"/user/login")
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	want, err := os.ReadFile("testdata/login_page_php.html")
	if err != nil {
		t.Fatal(err)
	}
	if got, exp := normalize(body), normalize(string(want)); got != exp {
		gl, el := strings.Split(got, "\n"), strings.Split(exp, "\n")
		for i := 0; i < len(gl) && i < len(el); i++ {
			if gl[i] != el[i] {
				t.Fatalf("pages differ at line %d\n got: %s\nwant: %s", i+1, gl[i], el[i])
			}
		}
		t.Fatalf("pages differ in length: %d vs %d lines", len(gl), len(el))
	}
}

// TestAdministratorLogin logs the administrator in and out through the forms.
func TestAdministratorLogin(t *testing.T) {
	srv, c := newSite(t)
	login := func(pass string) (int, string, string) {
		return post(t, c, srv.URL+"/user/login", url.Values{"name": {"admin"}, "pass": {pass}, "form_id": {"user_login_form"}, "op": {"Log in"}})
	}
	status, _, body := login("wrong")
	if status != http.StatusOK || !strings.Contains(body, `Unrecognized username or password. <a href="/user/password">Forgot your password?</a>`) {
		t.Fatalf("wrong password: status %d, no error message", status)
	}
	if status, _ := get(t, c, srv.URL+"/admin"); status != http.StatusForbidden {
		t.Fatalf("anonymous /admin: status %d", status)
	}
	status, location, _ := login(adminPass)
	// Cookie::addCheckToUrl(): the redirect after user_login_finalize() has check_logged_in=1.
	if status != http.StatusSeeOther || location != srv.URL+"/user/1?check_logged_in=1" {
		t.Fatalf("login: status %d, location %q", status, location)
	}
	status, body = get(t, c, srv.URL+"/user/1")
	if status != http.StatusOK || !strings.Contains(body, `<h1 class="page-title">admin</h1>`) || !strings.Contains(body, "Member for</h4>") {
		t.Fatalf("/user/1: status %d", status)
	}
	if status, body := get(t, c, srv.URL+"/admin"); status != http.StatusOK || !strings.Contains(body, "<title>Administration | GoPal reference</title>") {
		t.Fatalf("/admin: status %d", status)
	}
	// AccessDeniedSubscriber: a logged-in user is redirected from the login form to the
	// account page, as on the reference site.
	resp, err := c.Get(srv.URL + "/user/login")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != srv.URL+"/user/1" {
		t.Fatalf("/user/login when logged in: status %d, location %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	// /user/logout without its token goes to the confirmation form.
	resp, err = c.Get(srv.URL + "/user/logout")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "/user/logout/confirm" {
		t.Fatalf("/user/logout: status %d, location %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	_, body = get(t, c, srv.URL+"/user/logout/confirm")
	m := regexp.MustCompile(`name="form_token" value="([^"]+)"`).FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no form token on the confirmation form")
	}
	status, location, _ = post(t, c, srv.URL+"/user/logout/confirm", url.Values{"confirm": {"1"}, "form_id": {"user_logout_confirm"}, "form_token": {m[1]}, "op": {"Log out"}})
	if status != http.StatusSeeOther || location != srv.URL+"/" {
		t.Fatalf("logout: status %d, location %q", status, location)
	}
	if status, _ := get(t, c, srv.URL+"/user/1"); status != http.StatusForbidden {
		t.Fatalf("/user/1 after logout: status %d", status)
	}
}

package site_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/ban"
)

// newBanSite is newSite, also giving the database connection, with the administrator
// logged in.
func newBanSite(t *testing.T) (*httptest.Server, *http.Client, *db.Connection) {
	t.Helper()
	var conn *db.Connection
	srv, c := newSiteWith(t, func(cfg *site.Config) {
		cfg.Performance = &site.Performance{}
		conn = cfg.DB
	})
	status, location, _ := post(t, c, srv.URL+"/user/login", url.Values{"name": {"admin"}, "pass": {adminPass}, "form_id": {"user_login_form"}, "op": {"Log in"}})
	if status != http.StatusSeeOther || location != srv.URL+"/user/1" {
		t.Fatalf("login: status %d, location %q", status, location)
	}
	return srv, c, conn
}

var (
	formTokenValue = regexp.MustCompile(`name="form_token" value="[^"]+"`)
	formMarkup     = regexp.MustCompile(`(?s)<form .*?</form>`)
)

// normalizeForm is normalize with the per-session form token replaced too.
func normalizeForm(s string) string {
	return formTokenValue.ReplaceAllString(normalize(s), `name="form_token" value="TOKEN"`)
}

// formOf is the first <form> of a page.
func formOf(t *testing.T, page string) string {
	t.Helper()
	f := formMarkup.FindString(page)
	if f == "" {
		t.Fatal("no form on the page")
	}
	return f
}

// sameAsDrupal compares markup with a capture from the reference site.
func sameAsDrupal(t *testing.T, got, file string) {
	t.Helper()
	want, err := os.ReadFile("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	g, w := normalizeForm(got), normalizeForm(string(want))
	if g == w {
		return
	}
	gl, wl := strings.Split(g, "\n"), strings.Split(w, "\n")
	for i := 0; i < len(gl) && i < len(wl); i++ {
		if gl[i] != wl[i] {
			t.Fatalf("%s differs at line %d\n got: %q\nwant: %q", file, i+1, gl[i], wl[i])
		}
	}
	t.Fatalf("%s differs in length: %d vs %d lines\n got: %q", file, len(gl), len(wl), g)
}

func banIPs(t *testing.T, conn *db.Connection, ips ...string) {
	t.Helper()
	for _, ip := range ips {
		if err := ban.NewIPManager(conn).BanIP(context.Background(), ip); err != nil {
			t.Fatal(err)
		}
	}
}

// TestBanAdminPagesMatchDrupal compares the ban module's pages with the reference site's,
// captured as the administrator with Claro as the admin theme after banning 192.0.2.10 and
// 2001:db8::1 (testdata/ban_*_php.html): the admin form with and without bans and with a
// default IP from the path, the help text, and the delete confirmation form.
func TestBanAdminPagesMatchDrupal(t *testing.T) {
	srv, c, conn := newBanSite(t)
	banIPs(t, conn, "192.0.2.10", "2001:db8::1")

	status, page := get(t, c, srv.URL+"/admin/config/people/ban")
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	if !strings.Contains(page, "<title>IP address bans | GoPal reference</title>") || !strings.Contains(page, `<h1 class="page-title">IP address bans</h1>`) {
		t.Error("no page title")
	}
	sameAsDrupal(t, formOf(t, page), "ban_admin_form_php.html")
	help := page[strings.Index(page, `<div class="help">`):strings.Index(page, `<div class="region region-content">`)]
	sameAsDrupal(t, help, "ban_admin_help_php.html")

	_, page = get(t, c, srv.URL+"/admin/config/people/ban/203.0.113.7")
	sameAsDrupal(t, formOf(t, page), "ban_admin_default_ip_form_php.html")

	status, page = get(t, c, srv.URL+"/admin/config/people/ban/delete/1")
	if status != http.StatusOK || !strings.Contains(page, "<title>Are you sure you want to unblock 192.0.2.10? | GoPal reference</title>") {
		t.Errorf("delete page: status %d, or wrong title", status)
	}
	sameAsDrupal(t, formOf(t, page), "ban_delete_form_php.html")

	status, page = get(t, c, srv.URL+"/admin/config/people/ban/delete/99")
	if status != http.StatusNotFound || !strings.Contains(page, "The requested page could not be found.") {
		t.Errorf("delete of a missing ban: status %d", status)
	}
	if strings.Contains(page, `block-help-block`) {
		t.Error("help block on a 404 page")
	}
	// Drupal on PostgreSQL: a ban ID that is not an integer is a database error (22P02,
	// "invalid input syntax for type integer") and a 500, as on the reference site; ban.delete
	// has no \d+ requirement. Reproduced, not fixed.
	if status, _ := get(t, c, srv.URL+"/admin/config/people/ban/delete/abc"); status != http.StatusInternalServerError {
		t.Errorf("delete/abc: status %d, want Drupal's 500", status)
	}

	for _, ip := range []string{"192.0.2.10", "2001:db8::1"} {
		if err := ban.NewIPManager(conn).UnbanIP(context.Background(), ip); err != nil {
			t.Fatal(err)
		}
	}
	_, page = get(t, c, srv.URL+"/admin/config/people/ban")
	sameAsDrupal(t, formOf(t, page), "ban_admin_empty_form_php.html")
}

// hiddenValue is the value of a hidden form field on a page.
func hiddenValue(t *testing.T, page, name string) string {
	t.Helper()
	m := regexp.MustCompile(`name="` + name + `" value="([^"]+)"`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("no %s on the page", name)
	}
	return m[1]
}

// submitBan posts the ban form with ip, as the browser does.
func submitBan(t *testing.T, c *http.Client, base, ip string) (int, string, string) {
	t.Helper()
	_, page := get(t, c, base+"/admin/config/people/ban")
	return post(t, c, base+"/admin/config/people/ban", url.Values{
		"ip": {ip}, "form_build_id": {hiddenValue(t, page, "form_build_id")},
		"form_token": {hiddenValue(t, page, "form_token")}, "form_id": {"ban_ip_form"}, "op": {"Add"},
	})
}

// TestBanAdminFormSubmission adds and deletes bans through the forms, with the messages and
// redirects the reference site gives.
func TestBanAdminFormSubmission(t *testing.T) {
	srv, c, conn := newBanSite(t)
	banIPs(t, conn, "192.0.2.10")
	for ip, message := range map[string]string{
		"not an ip":  "Enter a valid IP address.",
		"127.0.0.1":  "You may not ban your own IP address.",
		"192.0.2.10": "This IP address is already banned.",
		"::1":        "Enter a valid IP address.",
	} {
		status, _, page := submitBan(t, c, srv.URL, ip)
		if status != http.StatusOK {
			t.Errorf("%q: status %d", ip, status)
			continue
		}
		if !strings.Contains(page, "<div class=\"messages__content\">\n                          "+message+"\n") {
			t.Errorf("%q: no error message %q", ip, message)
		}
		if !strings.Contains(page, `<label class="has-error form-item__label" for="edit-ip">IP address</label>`) ||
			!strings.Contains(page, `value="`+ip+`" size="48" maxlength="40" class="form-text error form-element form-element--type-text form-element--api-textfield" aria-invalid="true"/>`) {
			t.Errorf("%q: the field is not marked as an error", ip)
		}
	}

	status, location, _ := submitBan(t, c, srv.URL, " 198.51.100.5 ")
	if status != http.StatusSeeOther || location != srv.URL+"/admin/config/people/ban" {
		t.Fatalf("ban: status %d, location %q", status, location)
	}
	_, page := get(t, c, srv.URL+"/admin/config/people/ban")
	if !strings.Contains(page, `The IP address <em class="placeholder">198.51.100.5</em> has been banned.`) {
		t.Error("no status message after banning")
	}
	if !strings.Contains(page, `<td>198.51.100.5</td>`) || !strings.Contains(page, `<a href="/admin/config/people/ban/delete/2">Delete</a>`) {
		t.Error("the new ban is not listed")
	}

	_, page = get(t, c, srv.URL+"/admin/config/people/ban/delete/2")
	status, location, _ = post(t, c, srv.URL+"/admin/config/people/ban/delete/2", url.Values{
		"confirm": {"1"}, "form_build_id": {hiddenValue(t, page, "form_build_id")},
		"form_token": {hiddenValue(t, page, "form_token")}, "form_id": {"ban_ip_delete_form"}, "op": {"Delete"},
	})
	if status != http.StatusSeeOther || location != srv.URL+"/admin/config/people/ban" {
		t.Fatalf("delete: status %d, location %q", status, location)
	}
	_, page = get(t, c, srv.URL+"/admin/config/people/ban")
	if !strings.Contains(page, `The IP address <em class="placeholder">198.51.100.5</em> was deleted.`) || strings.Contains(page, `<td>198.51.100.5</td>`) {
		t.Error("the ban was not deleted")
	}
	if banned, err := ban.NewIPManager(conn).IsBanned(context.Background(), "198.51.100.5"); err != nil || banned {
		t.Errorf("still banned: %v %v", banned, err)
	}
}

// TestBanAdminNeedsPermission: the pages need the 'ban IP addresses' permission.
func TestBanAdminNeedsPermission(t *testing.T) {
	srv, c := newSite(t)
	for _, p := range []string{"/admin/config/people/ban", "/admin/config/people/ban/delete/1"} {
		if status, page := get(t, c, srv.URL+p); status != http.StatusForbidden || !strings.Contains(page, "You are not authorized to access this page.") {
			t.Errorf("%s as anonymous: status %d", p, status)
		}
	}
}

// TestBannedClient: a banned address gets BanMiddleware's bare 403 on every page, before
// routing and sessions (testdata/ban_banned_response_php.txt is the reference site's body
// for its client address); files the web server serves are not affected.
func TestBannedClient(t *testing.T) {
	srv, c, conn := newBanSite(t)
	banIPs(t, conn, "127.0.0.1")
	want, err := os.ReadFile("testdata/ban_banned_response_php.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/user/login", "/admin/config/people/ban", "/no/such/page"} {
		resp, err := c.Get(srv.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		body := readAll(t, resp)
		if resp.StatusCode != http.StatusForbidden || body != strings.ReplaceAll(string(want), "172.21.0.1", "127.0.0.1") {
			t.Errorf("%s: status %d, body %q", p, resp.StatusCode, body)
		}
		if ct, cc := resp.Header.Get("Content-Type"), resp.Header.Get("Cache-Control"); ct != "text/html; charset=utf-8" || cc != "no-cache, private" {
			t.Errorf("%s: Content-Type %q, Cache-Control %q", p, ct, cc)
		}
		if resp.Header.Get("Set-Cookie") != "" {
			t.Errorf("%s: a session cookie was set", p)
		}
	}
	if status, _ := get(t, c, srv.URL+"/core/misc/favicon.ico"); status != http.StatusOK {
		t.Errorf("static file: status %d", status)
	}
}

func readAll(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	var b strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		b.Write(buf[:n])
		if err != nil {
			break
		}
	}
	return b.String()
}

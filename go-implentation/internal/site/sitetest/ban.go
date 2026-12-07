package sitetest

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
)

// The ban module's checks. The site must have ban enabled, an administrator logged in on
// h.Client (except for CheckBanAdminNeedsPermission), and a fresh ban_ip table.

// CheckBanAdminPages compares the ban module's pages with the reference site's, captured as
// the administrator with Claro as the admin theme after banning 192.0.2.10 and 2001:db8::1
// (testdata/ban_*_php.html): the admin form with and without bans and with a default IP
// from the path, the help text, and the delete confirmation form.
func CheckBanAdminPages(t *testing.T, h *Harness) {
	t.Helper()
	h.BanIPs(t, "192.0.2.10", "2001:db8::1")

	status, page := h.Get(t, "/admin/config/people/ban")
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	if !strings.Contains(page, "<title>IP address bans | GoPal reference</title>") || !strings.Contains(page, `<h1 class="page-title">IP address bans</h1>`) {
		t.Error("no page title")
	}
	h.SameAsDrupal(t, FormOf(t, page), "ban_admin_form_php.html")
	help := page[strings.Index(page, `<div class="help">`):strings.Index(page, `<div class="region region-content">`)]
	h.SameAsDrupal(t, help, "ban_admin_help_php.html")

	_, page = h.Get(t, "/admin/config/people/ban/203.0.113.7")
	h.SameAsDrupal(t, FormOf(t, page), "ban_admin_default_ip_form_php.html")

	status, page = h.Get(t, "/admin/config/people/ban/delete/1")
	if status != http.StatusOK || !strings.Contains(page, "<title>Are you sure you want to unblock 192.0.2.10? | GoPal reference</title>") {
		t.Errorf("delete page: status %d, or wrong title", status)
	}
	h.SameAsDrupal(t, FormOf(t, page), "ban_delete_form_php.html")

	status, page = h.Get(t, "/admin/config/people/ban/delete/99")
	if status != http.StatusNotFound || !strings.Contains(page, "The requested page could not be found.") {
		t.Errorf("delete of a missing ban: status %d", status)
	}
	if strings.Contains(page, `block-help-block`) {
		t.Error("help block on a 404 page")
	}
	// Drupal on PostgreSQL: a ban ID that is not an integer is a database error (22P02,
	// "invalid input syntax for type integer") and a 500, as on the reference site; ban.delete
	// has no \d+ requirement. Reproduced, not fixed.
	if status, _ := h.Get(t, "/admin/config/people/ban/delete/abc"); status != http.StatusInternalServerError {
		t.Errorf("delete/abc: status %d, want Drupal's 500", status)
	}

	h.UnbanIPs(t, "192.0.2.10", "2001:db8::1")
	_, page = h.Get(t, "/admin/config/people/ban")
	h.SameAsDrupal(t, FormOf(t, page), "ban_admin_empty_form_php.html")
}

// submitBan posts the ban form with ip, as the browser does.
func submitBan(t *testing.T, h *Harness, ip string) (int, string, string) {
	t.Helper()
	_, page := h.Get(t, "/admin/config/people/ban")
	return h.Post(t, "/admin/config/people/ban", url.Values{
		"ip": {ip}, "form_build_id": {HiddenValue(t, page, "form_build_id")},
		"form_token": {HiddenValue(t, page, "form_token")}, "form_id": {"ban_ip_form"}, "op": {"Add"},
	})
}

// CheckBanAdminFormSubmission adds and deletes bans through the forms, with the messages and
// redirects the reference site gives.
func CheckBanAdminFormSubmission(t *testing.T, h *Harness) {
	t.Helper()
	h.BanIPs(t, "192.0.2.10")
	for ip, message := range map[string]string{
		"not an ip":  "Enter a valid IP address.",
		"127.0.0.1":  "You may not ban your own IP address.",
		"192.0.2.10": "This IP address is already banned.",
		"::1":        "Enter a valid IP address.",
	} {
		status, _, page := submitBan(t, h, ip)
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

	status, location, _ := submitBan(t, h, " 198.51.100.5 ")
	if status != http.StatusSeeOther || location != h.URL+"/admin/config/people/ban" {
		t.Fatalf("ban: status %d, location %q", status, location)
	}
	_, page := h.Get(t, "/admin/config/people/ban")
	if !strings.Contains(page, `The IP address <em class="placeholder">198.51.100.5</em> has been banned.`) {
		t.Error("no status message after banning")
	}
	if !strings.Contains(page, `<td>198.51.100.5</td>`) || !strings.Contains(page, `<a href="/admin/config/people/ban/delete/2">Delete</a>`) {
		t.Error("the new ban is not listed")
	}

	_, page = h.Get(t, "/admin/config/people/ban/delete/2")
	status, location, _ = h.Post(t, "/admin/config/people/ban/delete/2", url.Values{
		"confirm": {"1"}, "form_build_id": {HiddenValue(t, page, "form_build_id")},
		"form_token": {HiddenValue(t, page, "form_token")}, "form_id": {"ban_ip_delete_form"}, "op": {"Delete"},
	})
	if status != http.StatusSeeOther || location != h.URL+"/admin/config/people/ban" {
		t.Fatalf("delete: status %d, location %q", status, location)
	}
	_, page = h.Get(t, "/admin/config/people/ban")
	if !strings.Contains(page, `The IP address <em class="placeholder">198.51.100.5</em> was deleted.`) || strings.Contains(page, `<td>198.51.100.5</td>`) {
		t.Error("the ban was not deleted")
	}
	if h.IsBanned(t, "198.51.100.5") {
		t.Error("still banned")
	}
}

// CheckBanAdminNeedsPermission: the pages need the 'ban IP addresses' permission. h.Client
// is anonymous.
func CheckBanAdminNeedsPermission(t *testing.T, h *Harness) {
	t.Helper()
	for _, p := range []string{"/admin/config/people/ban", "/admin/config/people/ban/delete/1"} {
		if status, page := h.Get(t, p); status != http.StatusForbidden || !strings.Contains(page, "You are not authorized to access this page.") {
			t.Errorf("%s as anonymous: status %d", p, status)
		}
	}
}

// CheckBannedClient: a banned address gets BanMiddleware's bare 403 on every page, before
// routing and sessions (testdata/ban_banned_response_php.txt is the reference site's body
// for its client address); files the web server serves are not affected.
func CheckBannedClient(t *testing.T, h *Harness) {
	t.Helper()
	h.BanIPs(t, "127.0.0.1")
	want, err := os.ReadFile(filepath.Join(h.Testdata, "ban_banned_response_php.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/user/login", "/admin/config/people/ban", "/no/such/page"} {
		resp, err := h.Client.Get(h.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		body := readAll(resp)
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
	if status, _ := h.Get(t, "/core/misc/favicon.ico"); status != http.StatusOK {
		t.Errorf("static file: status %d", status)
	}
}

func readAll(resp *http.Response) string {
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

// CheckBanRegistered checks what ban registered through the sdk: its module entry, schema,
// service, middleware, forms, help hook and permission.
func CheckBanRegistered(t *testing.T, s *site.Site, origin string) {
	t.Helper()
	i := slices.IndexFunc(s.Modules, func(m site.ModuleInfo) bool { return m.Name == "ban" })
	if i < 0 {
		t.Fatal("ban is not enabled")
	}
	if m := s.Modules[i]; m.Origin != origin || m.Path != "core/modules/ban" {
		t.Errorf("ban: origin %q, path %q", m.Origin, m.Path)
	}
	r := s.Registrations
	if len(r.Schemas) != 1 || r.Schemas[0].Table != "ban_ip" || len(r.Services) != 1 || r.Services[0].ID != "ban.ip_manager" ||
		len(r.Middlewares) != 1 || r.Middlewares[0].ID != "ban.middleware" || r.Middlewares[0].Priority != 250 ||
		len(r.Forms) != 2 || r.Forms[0].Name != `Drupal\ban\Form\BanAdmin` || len(r.Hooks) != 1 || r.Hooks[0].Hook != "help" {
		t.Errorf("registrations: %+v", r)
	}
	if !slices.ContainsFunc(s.Permissions, func(p site.Permission) bool {
		return p.Name == "ban IP addresses" && p.Title == "Ban IP addresses" && p.Provider == "ban"
	}) {
		t.Errorf("no ban permission in %v", s.Permissions)
	}
}

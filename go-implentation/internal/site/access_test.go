package site_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// TestRouteAccess: the access manager's verdicts on the user module's routes for an
// anonymous and a logged-in user, with the CSRF fallback of /user/logout.
func TestRouteAccess(t *testing.T) {
	srv, c := newSite(t)
	expect := func(path string, status int, location string) {
		t.Helper()
		resp, err := c.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != status || resp.Header.Get("Location") != location {
			t.Fatalf("%s: status %d, location %q; want %d, %q", path, resp.StatusCode, resp.Header.Get("Location"), status, location)
		}
	}
	// Anonymous: _user_is_logged_in denies /user/logout (no CSRF fallback), /user goes to
	// the login form, unported access checks and admin-only registration deny.
	expect("/user/logout", http.StatusForbidden, "")
	expect("/user/logout?token=x", http.StatusForbidden, "")
	expect("/user", http.StatusSeeOther, "/user/login")
	expect("/user/register", http.StatusForbidden, "")
	expect("/admin/structure/block/demo/claro", http.StatusForbidden, "")
	expect("/user/1", http.StatusForbidden, "")

	status, _, _ := post(t, c, srv.URL+"/user/login", url.Values{"name": {"admin"}, "pass": {adminPass}, "form_id": {"user_login_form"}, "op": {"Log in"}})
	if status != http.StatusSeeOther {
		t.Fatalf("login: status %d", status)
	}
	// Logged in: a missing or wrong token falls back to the confirmation form.
	expect("/user/logout", http.StatusSeeOther, "/user/logout/confirm")
	expect("/user/logout?token=x", http.StatusSeeOther, "/user/logout/confirm")
	expect("/user", http.StatusSeeOther, srv.URL+"/user/1")
	expect("/user/register", http.StatusForbidden, "")
	// The administrator has every permission, but an unported check still closes a route.
	expect("/admin/structure/block/demo/claro", http.StatusForbidden, "")
	if status, body := get(t, c, srv.URL+"/admin/config/people/ban"); status != http.StatusOK || !strings.Contains(body, "IP address bans") {
		t.Fatalf("/admin/config/people/ban: status %d", status)
	}
	expect("/user/2", http.StatusForbidden, "")
}

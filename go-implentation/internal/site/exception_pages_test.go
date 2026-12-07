package site_test

import (
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

// TestExceptionPagesMatchDrupal compares the 403, 404 and 405 pages with the reference
// site's: DefaultExceptionHtmlSubscriber's system.4xx subrequest pages, captured anonymously
// with Claro as the default theme and CSS/JS aggregation off (testdata/http4*_php.html),
// each after a cache rebuild (Drupal's dynamic page cache otherwise serves the body class of
// the first 4xx page rendered to every later one).
func TestExceptionPagesMatchDrupal(t *testing.T) {
	srv, c := newSite(t)
	for _, tc := range []struct {
		method, path string
		status       int
		allow        string
		file         string
	}{
		// EntityConverter: ParamNotConvertedException, a 404 before the request is routed.
		{"GET", "/user/999", http.StatusNotFound, "", "http404_user_999_php.html"},
		// No route.
		{"GET", "/nonexistent", http.StatusNotFound, "", "http404_no_route_php.html"},
		// Access denied: the main request's route stays in drupalSettings.path.
		{"GET", "/admin", http.StatusForbidden, "", "http403_admin_php.html"},
		{"GET", "/user/0", http.StatusForbidden, "", "http403_user_0_php.html"},
		{"GET", "/user/register", http.StatusForbidden, "", "http403_user_register_php.html"},
		// RouteMethodSubscriber's GET and POST: another method is a 405 (system.4xx).
		{"PUT", "/user/logout/confirm", http.StatusMethodNotAllowed, "GET, POST, HEAD", "http405_user_logout_confirm_php.html"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req, err := http.NewRequest(tc.method, srv.URL+tc.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := c.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tc.status {
				t.Fatalf("status %d, want %d", resp.StatusCode, tc.status)
			}
			if got := resp.Header.Get("Cache-Control"); got != "must-revalidate, no-cache, private" {
				t.Errorf("Cache-Control %q", got)
			}
			if got := resp.Header.Get("Allow"); got != tc.allow {
				t.Errorf("Allow %q, want %q", got, tc.allow)
			}
			want, err := os.ReadFile("testdata/" + tc.file)
			if err != nil {
				t.Fatal(err)
			}
			sameLines(t, normalize(string(b)), normalize(string(want)))
		})
	}
}

// TestExceptionRedirectsMatchDrupal pins the reference site's redirects of the
// kernel.exception subscribers (status, Location) for anonymous and logged-in users.
func TestExceptionRedirectsMatchDrupal(t *testing.T) {
	srv, c := newSite(t)
	expect := func(path string, status int, location string) {
		t.Helper()
		resp, err := c.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != status || resp.Header.Get("Location") != location {
			t.Errorf("%s: status %d, location %q; want %d, %q", path, resp.StatusCode, resp.Header.Get("Location"), status, location)
		}
		if got := resp.Header.Get("Cache-Control"); got != "must-revalidate, no-cache, private" {
			t.Errorf("%s: Cache-Control %q", path, got)
		}
	}
	// Anonymous: user AccessDeniedSubscriber (priority 75) runs before
	// CsrfExceptionSubscriber (0), so /user/logout goes to the front page.
	expect("/user/logout", http.StatusFound, srv.URL+"/")
	expect("/user/logout/confirm", http.StatusFound, srv.URL+"/")
	expect("/user", http.StatusFound, srv.URL+"/user/login")

	status, _, _ := post(t, c, srv.URL+"/user/login", url.Values{"name": {"admin"}, "pass": {adminPass}, "form_id": {"user_login_form"}, "op": {"Log in"}})
	if status != http.StatusSeeOther {
		t.Fatalf("login: status %d", status)
	}
	expect("/user/login", http.StatusFound, srv.URL+"/user/1")
	expect("/user/register", http.StatusFound, srv.URL+"/user/1/edit")
	// The CSRF fallback's URL is not absolute (Url::toString()).
	expect("/user/logout", http.StatusFound, "/user/logout/confirm")
	expect("/user", http.StatusFound, srv.URL+"/user/1")
	expect("/user/999", http.StatusNotFound, "")
	expect("/user/abc", http.StatusNotFound, "")
	expect("/user/0", http.StatusForbidden, "")
}

// sameLines fails at the first line where got and want differ.
func sameLines(t *testing.T, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	gl, el := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := 0; i < len(gl) && i < len(el); i++ {
		if gl[i] != el[i] {
			t.Fatalf("pages differ at line %d\n got: %s\nwant: %s", i+1, gl[i], el[i])
		}
	}
	t.Fatalf("pages differ in length: %d vs %d lines", len(gl), len(el))
}

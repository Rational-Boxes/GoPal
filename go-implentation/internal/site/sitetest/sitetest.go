// Package sitetest holds checks of a running site that more than one test binary runs: the
// ban module's checks run against a site with ban compiled in (internal/site) and against
// one that loads ban from a Go plugin (internal/site/plugintest). It imports no sdk module,
// so a test binary using it can load them as plugins.
package sitetest

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// Harness is a site being served: its base URL, a client with a cookie jar that does not
// follow redirects, its database, and the directory of the reference site's captures.
type Harness struct {
	URL      string
	Client   *http.Client
	DB       *db.Connection
	Testdata string
}

// NewClient is a client with a cookie jar that does not follow redirects.
func NewClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// Get gets path; it returns the status and the body.
func (h *Harness) Get(t *testing.T, path string) (int, string) {
	t.Helper()
	resp, err := h.Client.Get(h.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// Post posts form to path; it returns the status, the Location header and the body.
func (h *Harness) Post(t *testing.T, path string, form url.Values) (int, string, string) {
	t.Helper()
	resp, err := h.Client.PostForm(h.URL+path, form)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Location"), string(b)
}

// Login logs name in through the login form.
func (h *Harness) Login(t *testing.T, name, pass string) {
	t.Helper()
	status, location, _ := h.Post(t, "/user/login", url.Values{"name": {name}, "pass": {pass}, "form_id": {"user_login_form"}, "op": {"Log in"}})
	// The user module's Cookie::addCheckToUrl() adds check_logged_in=1, as on the reference
	// site.
	if status != http.StatusSeeOther || location != h.URL+"/user/1?check_logged_in=1" {
		t.Fatalf("login: status %d, location %q", status, location)
	}
}

var (
	queryString    = regexp.MustCompile(`\?[a-z0-9]{6}"`)
	buildID        = regexp.MustCompile(`"form-[A-Za-z0-9_-]+"`)
	permsHash      = regexp.MustCompile(`"permissionsHash":"[0-9a-f]{64}"`)
	formTokenValue = regexp.MustCompile(`name="form_token" value="[^"]+"`)
	formMarkup     = regexp.MustCompile(`(?s)<form .*?</form>`)
)

// NormalizeForm replaces what differs between two sites by design: the asset query string,
// form build IDs, the permissions hash and the per-session form token.
func NormalizeForm(s string) string {
	s = queryString.ReplaceAllString(s, `?QS"`)
	// The build ID's data-drupal-selector is Html::getId() of it, which can be shorter.
	s = buildID.ReplaceAllString(s, `"form-BUILD_ID"`)
	s = permsHash.ReplaceAllString(s, `"permissionsHash":"HASH"`)
	return formTokenValue.ReplaceAllString(s, `name="form_token" value="TOKEN"`)
}

// FormOf is the first <form> of a page.
func FormOf(t *testing.T, page string) string {
	t.Helper()
	f := formMarkup.FindString(page)
	if f == "" {
		t.Fatal("no form on the page")
	}
	return f
}

// SameAsDrupal compares markup with a capture from the reference site.
func (h *Harness) SameAsDrupal(t *testing.T, got, file string) {
	t.Helper()
	want, err := os.ReadFile(filepath.Join(h.Testdata, file))
	if err != nil {
		t.Fatal(err)
	}
	g, w := NormalizeForm(got), NormalizeForm(string(want))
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

// HiddenValue is the value of a hidden form field on a page.
func HiddenValue(t *testing.T, page, name string) string {
	t.Helper()
	m := regexp.MustCompile(`name="` + name + `" value="([^"]+)"`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("no %s on the page", name)
	}
	return m[1]
}

// BanIPs bans addresses as BanIpManager::banIp() does, in the ban_ip table.
func (h *Harness) BanIPs(t *testing.T, ips ...string) {
	t.Helper()
	for _, ip := range ips {
		if h.IsBanned(t, ip) {
			continue
		}
		if _, err := h.DB.Query(context.Background(), "INSERT INTO {ban_ip} ([ip]) VALUES (:ip)", phparray.Of(":ip", ip), nil); err != nil {
			t.Fatal(err)
		}
	}
}

// UnbanIPs is BanIpManager::unbanIp() for each address.
func (h *Harness) UnbanIPs(t *testing.T, ips ...string) {
	t.Helper()
	for _, ip := range ips {
		if _, err := h.DB.Query(context.Background(), "DELETE FROM {ban_ip} WHERE [ip] = :ip", phparray.Of(":ip", ip), nil); err != nil {
			t.Fatal(err)
		}
	}
}

// IsBanned is whether ban_ip has the address.
func (h *Harness) IsBanned(t *testing.T, ip string) bool {
	t.Helper()
	st, err := h.DB.Query(context.Background(), "SELECT [iid] FROM {ban_ip} WHERE [ip] = :ip", phparray.Of(":ip", ip), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, ok, err := st.FetchField(0)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

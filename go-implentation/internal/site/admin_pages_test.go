package site_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site/sitetest"
)

// mainBlock is the page's main content block, up to </main>, as the captures hold it.
func mainBlock(t *testing.T, page string) string {
	t.Helper()
	i, j := strings.Index(page, `<div id="block-claro-content"`), strings.Index(page, "</main>")
	if i < 0 || j < i {
		t.Fatalf("no main content block on the page:\n%s", page)
	}
	return page[i:j]
}

// adminItems are the link texts of a page's admin items.
func adminItems(s string) []string {
	var out []string
	for _, m := range regexp.MustCompile(`class="admin-item__link">([^<]*)</a>`).FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	return out
}

// TestAdminMenuBlockPagesMatchDrupal: SystemController::systemAdminMenuBlockPage() lists the
// menu links below the route's link in the admin menu, as on the reference site (captured
// logged in as the administrator; ban enabled there for /admin/config/people).
func TestAdminMenuBlockPagesMatchDrupal(t *testing.T) {
	h := newBanSite(t)
	for _, c := range []struct{ path, file string }{
		{"/admin/config/people", "admin_config_people_main_php.html"},
		{"/admin/config/system", "admin_config_system_main_php.html"},
	} {
		code, page := h.Get(t, c.path)
		if code != http.StatusOK {
			t.Fatalf("%s: status %d", c.path, code)
		}
		h.SameAsDrupal(t, mainBlock(t, page), c.file)
	}
	// /admin: the reference site has more modules (its Announcements link is missing
	// here); the links of the modules Gopal has are the same, in the same order.
	_, page := h.Get(t, "/admin")
	want := []string{"Content", "Structure", "Appearance", "Extend", "Configuration", "People", "Reports", "Help"}
	if got := adminItems(mainBlock(t, page)); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("/admin items %q, want %q", got, want)
	}
}

// TestAdminConfigOverviewMatchesDrupal: SystemController::overview() on /admin/config shows
// the compact link and one panel per section, striped over two columns; the People panel
// (with ban's "IP address bans") is the reference site's.
func TestAdminConfigOverviewMatchesDrupal(t *testing.T) {
	h := newBanSite(t)
	code, page := h.Get(t, "/admin/config")
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	main := mainBlock(t, page)
	link := regexp.MustCompile(`<div class="compact-link">.*?</div>\n`).FindString(main)
	h.SameAsDrupal(t, link, "admin_compact_link_php.html")
	people := regexp.MustCompile(`(?s)<div class="panel">\s*<h3 class="panel__title">People</h3>.*?</dl>\n</div>\n  </div>\n`).FindString(main)
	h.SameAsDrupal(t, people, "admin_config_people_panel_php.html")
	// The panels in the reference site's order and columns, without the sections of the
	// modules Gopal does not have (Content authoring, Search and metadata, User interface).
	columns := strings.Split(main, `<div class="layout-column layout-column--half">`)
	if len(columns) != 3 {
		t.Fatalf("%d columns, want 2:\n%s", len(columns)-1, main)
	}
	titles := func(s string) string {
		var out []string
		for _, m := range regexp.MustCompile(`<h3 class="panel__title">([^<]*)</h3>`).FindAllStringSubmatch(s, -1) {
			out = append(out, m[1])
		}
		return strings.Join(out, "|")
	}
	if got, want := titles(columns[1]), "People|Development|Region and language"; got != want {
		t.Errorf("left column %q, want %q", got, want)
	}
	if got, want := titles(columns[2]), "System|Media|Web services"; got != want {
		t.Errorf("right column %q, want %q", got, want)
	}
}

// TestAdminCompactMode: with the Drupal.visitor.admin_compact_mode cookie the admin pages
// hide the descriptions and the compact link offers to show them.
func TestAdminCompactMode(t *testing.T) {
	h := newBanSite(t)
	req, err := http.NewRequest(http.MethodGet, h.URL+"/admin/compact/on?destination=/admin/config", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := h.Client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	var cookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == "Drupal.visitor.admin_compact_mode" {
			cookie = c
		}
	}
	if cookie == nil || cookie.Value != "1" {
		t.Fatalf("compact cookie %v, response %d %v", cookie, resp.StatusCode, resp.Header)
	}
	if loc := resp.Header.Get("Location"); !strings.HasSuffix(loc, "/admin/config") {
		t.Errorf("redirect to %q, want the destination", loc)
	}
	get := func(path string) string {
		req, err := http.NewRequest(http.MethodGet, h.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(&http.Cookie{Name: "Drupal.visitor.admin_compact_mode", Value: "1"})
		resp, err := h.Client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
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
		return mainBlock(t, b.String())
	}
	main := get("/admin/config")
	if !strings.Contains(main, `<div class="compact-link"><a href="/admin/compact?destination=/admin/config" title="Expand layout to include descriptions.">Show descriptions</a></div>`) {
		t.Errorf("no Show descriptions link:\n%s", main)
	}
	if strings.Contains(main, "admin-item__description") {
		t.Errorf("descriptions in compact mode:\n%s", main)
	}
	if items := adminItems(get("/admin/config/people")); strings.Join(items, "|") != "Account settings|IP address bans" {
		t.Errorf("/admin/config/people items %q", items)
	}
}

// TestAdminPagesNeedPermission: anonymous users get the 403 page, as the routes need
// 'access administration pages'.
func TestAdminPagesNeedPermission(t *testing.T) {
	srv, c := newSite(t)
	h := &sitetest.Harness{URL: srv.URL, Client: c, Testdata: "testdata"}
	for _, p := range []string{"/admin", "/admin/config", "/admin/config/people"} {
		if code, _ := h.Get(t, p); code != http.StatusForbidden {
			t.Errorf("%s: status %d, want 403", p, code)
		}
	}
}

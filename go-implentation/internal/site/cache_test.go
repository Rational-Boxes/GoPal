package site_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
)

// TestMenuCacheInDatabase checks that the cache.menu bin is the cache_menu table: the menu
// tree data written by /admin (the system.admin subtree) is stored serialized, read back for the next request with the
// same page, and its tags are counted in cachetags.
func TestMenuCacheInDatabase(t *testing.T) {
	var cfg site.Config
	_, srv, c := newSiteServer(t, func(c *site.Config) {
		c.Performance = &site.Performance{}
		cfg = *c
	})
	conn := cfg.DB
	if status, _, _ := post(t, c, srv.URL+"/user/login", url.Values{"name": {"admin"}, "pass": {adminPass}, "form_id": {"user_login_form"}, "op": {"Log in"}}); status != http.StatusSeeOther {
		t.Fatalf("login: status %d", status)
	}
	status, first := get(t, c, srv.URL+"/admin")
	if status != http.StatusOK {
		t.Fatalf("/admin: status %d", status)
	}
	ctx := context.Background()
	st, err := conn.Query(ctx, "SELECT [cid], [serialized], [tags] FROM {cache_menu} WHERE [cid] LIKE :cid", phparray.Of(":cid", "tree-data::%"), nil)
	if err != nil {
		t.Fatal(err)
	}
	row, ok, err := st.FetchAssoc()
	if err != nil || !ok {
		t.Fatalf("no tree-data item in cache_menu (%v)", err)
	}
	// SystemManager::getBlockContents() loads the tree with a NULL menu name, so Drupal's
	// cid is "tree-data::…" and its tag "config:system.menu.".
	if phparray.ToInt(row.Value("serialized")) != 1 || phparray.ScalarString(row.Value("tags")) != "config:system.menu." {
		t.Fatalf("cache_menu row: %v", row)
	}
	status, second := get(t, c, srv.URL+"/admin")
	if status != http.StatusOK || normalize(second) != normalize(first) {
		t.Fatalf("/admin from the cached tree differs (status %d)", status)
	}
	// A restart rebuilds the menu links, which invalidates the menus' tags in cachetags (the
	// first start created the table: Drupal drops the increments of an invalidation that
	// finds no table).
	restarted, err := site.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	srv2 := httptest.NewServer(restarted)
	defer srv2.Close()
	st, err = conn.Query(ctx, "SELECT [invalidations] FROM {cachetags} WHERE [tag] = :tag", phparray.Of(":tag", "config:system.menu.admin"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok, _ := st.FetchField(0); !ok || phparray.ToInt(v) < 1 {
		t.Fatalf("cachetags config:system.menu.admin: %v", v)
	}
	// The cookie jar sends the session cookie to the other port of the same host.
	status, third := get(t, c, srv2.URL+"/admin")
	if status != http.StatusOK || normalize(third) != normalize(first) {
		t.Fatalf("/admin after the restart differs (status %d)", status)
	}
}

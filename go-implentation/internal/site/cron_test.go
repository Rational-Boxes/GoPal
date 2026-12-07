package site_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site/sitetest"
)

// syncBuffer is a log buffer the terminate stage may write to while the test reads it.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// newCronSite is a site with automated_cron installed (as on the reference site), the
// administrator logged in, and the log written to the returned buffer.
func newCronSite(t *testing.T) (*sitetest.Harness, *site.Site, *syncBuffer) {
	t.Helper()
	var conn *db.Connection
	logs := &syncBuffer{}
	s, srv, c := newSiteServer(t, func(cfg *site.Config) {
		cfg.Performance = &site.Performance{}
		conn = cfg.DB
		cfg.Logger = slog.New(slog.NewTextHandler(logs, nil))
		if err := site.InstallModule(context.Background(), cfg.DB, "automated_cron", site.ModuleSource{DrupalRoot: cfg.DrupalRoot}); err != nil {
			t.Fatal(err)
		}
	})
	h := &sitetest.Harness{URL: srv.URL, Client: c, DB: conn, Testdata: "testdata"}
	h.Login(t, "admin", adminPass)
	return h, s, logs
}

// messages are the status messages of a page.
func messages(page string) string {
	return strings.Join(regexp.MustCompile(`(?s)<div class="messages__content">.*?</div>`).FindAllString(page, -1), "\n")
}

// waitForCron waits until the automated cron run the last request started has set
// system.cron_last after since.
func waitForCron(t *testing.T, conn *db.Connection, since int64) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if n, ok := stateValue(t, conn, "system.cron_last").(int64); ok && n > since {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("automated cron did not run: system.cron_last %v", stateValue(t, conn, "system.cron_last"))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func stateValue(t *testing.T, conn *db.Connection, key string) any {
	t.Helper()
	v, err := kv.NewDatabaseStore(conn, "state").Get(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

var (
	cronLastRun = regexp.MustCompile(`<p>Last run: <em class="placeholder">[^<]*</em> ago\.</p>`)
	cronURL     = regexp.MustCompile(`http://[^/"]+/cron/[A-Za-z0-9_-]+`)
)

// normalizeCron replaces what differs on the cron page by design: the time since the last
// run, and the site's address and cron key in the cron URL.
func normalizeCron(s string) string {
	s = cronLastRun.ReplaceAllString(s, `<p>Last run: <em class="placeholder">TIME</em> ago.</p>`)
	return cronURL.ReplaceAllString(s, `http://HOST/cron/KEY`)
}

// TestCronSettingsPageMatchesDrupal: /admin/config/system/cron (CronForm with automated_cron's
// "Run cron every" select) after "Run cron" is the reference site's page, and the button
// runs cron and redirects back with "Cron ran successfully.".
func TestCronSettingsPageMatchesDrupal(t *testing.T) {
	h, _, _ := newCronSite(t)
	code, page := h.Get(t, "/admin/config/system/cron")
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	status, location, body := h.Post(t, "/admin/config/system/cron", url.Values{
		"form_build_id": {sitetest.HiddenValue(t, page, "form_build_id")},
		"form_token":    {sitetest.HiddenValue(t, page, "form_token")},
		"form_id":       {"system_cron_settings"}, "op": {"Run cron"},
		"logging": {"1"}, "interval": {"10800"},
	})
	// cron_settings_run_php.txt: 303 See Other to the form.
	if status != http.StatusSeeOther || location != h.URL+"/admin/config/system/cron" {
		t.Fatalf("run cron: status %d, location %q\n%s", status, location, messages(body))
	}
	if v := stateValue(t, h.DB, "system.cron_last"); v == nil {
		t.Error("system.cron_last is not set")
	}
	_, page = h.Get(t, "/admin/config/system/cron")
	if !strings.Contains(page, "Cron ran successfully.") {
		t.Error("no status message after running cron")
	}
	want, err := os.ReadFile(filepath.Join("testdata", "cron_settings_php.html"))
	if err != nil {
		t.Fatal(err)
	}
	g := sitetest.NormalizeForm(normalizeCron(mainBlock(t, page)))
	w := sitetest.NormalizeForm(normalizeCron(mainBlock(t, string(want))))
	if g != w {
		gl, wl := strings.Split(g, "\n"), strings.Split(w, "\n")
		for i := 0; i < len(gl) && i < len(wl); i++ {
			if gl[i] != wl[i] {
				t.Fatalf("cron_settings_php.html differs at line %d\n got: %q\nwant: %q", i+1, gl[i], wl[i])
			}
		}
		t.Fatalf("cron_settings_php.html differs in length: %d vs %d lines\n got: %q", len(gl), len(wl), g)
	}
}

// TestCronSettingsSave: "Save configuration" saves system.cron logging and
// automated_cron.settings interval through their #config_target.
func TestCronSettingsSave(t *testing.T) {
	h, _, _ := newCronSite(t)
	_, page := h.Get(t, "/admin/config/system/cron")
	status, location, body := h.Post(t, "/admin/config/system/cron", url.Values{
		"form_build_id": {sitetest.HiddenValue(t, page, "form_build_id")},
		"form_token":    {sitetest.HiddenValue(t, page, "form_token")},
		"form_id":       {"system_cron_settings"}, "op": {"Save configuration"},
		"interval": {"3600"},
	})
	if status != http.StatusSeeOther || location != h.URL+"/admin/config/system/cron" {
		t.Fatalf("save: status %d, location %q\n%s", status, location, messages(body))
	}
	_, page = h.Get(t, "/admin/config/system/cron")
	if !strings.Contains(page, "The configuration options have been saved.") {
		t.Error("no status message after saving")
	}
	if !strings.Contains(page, `<option value="3600" selected="selected">1 hour</option>`) {
		t.Error("the interval was not saved")
	}
	if strings.Contains(page, `name="logging" value="1" checked="checked"`) {
		t.Error("logging was not turned off")
	}
}

// TestCronKey: /cron/{key} runs cron with the system.cron_key state value (204 No Content,
// the reference site's headers), and is forbidden with another key (logged as on the
// reference site). With logging on, each hook_cron() run is logged, as in
// cron_watchdog_php.txt.
func TestCronKey(t *testing.T) {
	h, _, logs := newCronSite(t)
	key, _ := stateValue(t, h.DB, "system.cron_key").(string)
	if len(key) < 70 {
		t.Fatalf("system.cron_key %q", key)
	}
	anon := &sitetest.Harness{URL: h.URL, Client: sitetest.NewClient()}
	resp, err := anon.Client.Get(h.URL + "/cron/" + key)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status %d", resp.StatusCode)
	}
	// cron_key_valid_php.txt, without the web server's and the page caches' headers.
	for k, v := range map[string]string{
		"Cache-Control":          "must-revalidate, no-cache, private",
		"Content-Language":       "en",
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "SAMEORIGIN",
		"Expires":                "Sun, 19 Nov 1978 05:00:00 GMT",
		"X-Generator":            "Drupal 11 (https://www.drupal.org)",
	} {
		if got := resp.Header.Get(k); got != v {
			t.Errorf("%s: %q, want %q", k, got, v)
		}
	}
	if stateValue(t, h.DB, "system.cron_last") == nil {
		t.Error("system.cron_last is not set")
	}
	out := logs.String()
	for _, m := range []string{
		`msg="Starting execution of system_cron()."`,
		`msg="Execution of system_cron() took `,
		`msg="Cron run completed."`,
	} {
		if !strings.Contains(out, m) {
			t.Errorf("not logged: %s\n%s", m, out)
		}
	}

	code, _ := anon.Get(t, "/cron/not-the-key")
	if code != http.StatusForbidden {
		t.Errorf("wrong key: status %d", code)
	}
	if !strings.Contains(logs.String(), "Cron could not run because an invalid key was used.") {
		t.Error("the invalid key is not logged")
	}
}

// TestAutomatedCron: automated_cron runs cron after a response once the interval has passed
// since system.cron_last, and not before.
func TestAutomatedCron(t *testing.T) {
	h, _, _ := newCronSite(t)
	store := kv.NewDatabaseStore(h.DB, "state")
	ctx := context.Background()
	// The login request ran cron (a new site's has never run).
	waitForCron(t, h.DB, 0)
	recent := time.Now().Unix() - 60
	if err := store.Set(ctx, "system.cron_last", recent); err != nil {
		t.Fatal(err)
	}
	h.Get(t, "/user/1")
	if v := stateValue(t, h.DB, "system.cron_last"); v != any(recent) {
		t.Errorf("cron ran within the interval: system.cron_last %v (%T)", v, v)
	}
	if err := store.Set(ctx, "system.cron_last", int64(1)); err != nil {
		t.Fatal(err)
	}
	h.Get(t, "/user/1")
	waitForCron(t, h.DB, 1)
}

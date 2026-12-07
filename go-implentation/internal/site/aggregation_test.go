package site_test

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/js"

	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// referenceHashSalt is $settings['hash_salt'] of the reference site (reference-env), whose
// pages and aggregates are in testdata. Aggregate file names are HMACs keyed with it. It is a
// fixed, public value set by reference-env/install.sh, not a secret.
const referenceHashSalt = "gopal-reference-env-public-test-salt"

// newAggregatingSite is newSite with Drupal's default system.performance (aggregation on)
// and the reference site's hash salt; dir is its public files directory.
func newAggregatingSite(t *testing.T) (srv string, c *http.Client, dir string) {
	t.Helper()
	dir = t.TempDir()
	s, client := newSiteWith(t, func(cfg *site.Config) {
		cfg.HashSalt = referenceHashSalt
		cfg.PublicFiles = dir
		cfg.Performance = nil
	})
	return s.URL, client, dir
}

func fetch(t *testing.T, c *http.Client, u string, header ...string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

var aggregateURL = regexp.MustCompile(`/sites/default/files/(css|js)/[^"]+`)

// TestLoginPageAggregatedMatchesDrupal compares the /user/login page with aggregation on
// with the reference site's (testdata/login_page_php_aggregated.html, Claro as the
// default theme, Drupal's default system.performance): the aggregate URLs (hashes,
// deltas, include parameters) must be Drupal's. Then it fetches each aggregate: the CSS
// must be Drupal's bytes (testdata/aggregates); the JavaScript, minified by a Go minifier
// instead of Peast (project decision 24), must parse and be no larger than its sources.
func TestLoginPageAggregatedMatchesDrupal(t *testing.T) {
	srv, c, dir := newAggregatingSite(t)
	status, body := get(t, c, srv+"/user/login")
	if status != http.StatusOK {
		t.Fatalf("status %d", status)
	}
	want, err := os.ReadFile("testdata/login_page_php_aggregated.html")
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

	urls := aggregateURL.FindAllString(body, -1)
	if len(urls) != 4 {
		t.Fatalf("%d aggregate URLs, want 4", len(urls))
	}
	// The sources of the JavaScript aggregates: the scripts of the page without
	// aggregation that the aggregated page does not load directly.
	plain, plainClient := newSite(t)
	_, plainBody := get(t, plainClient, plain.URL+"/user/login")
	sources := 0
	for _, m := range regexp.MustCompile(`<script src="/(core/[^"?]+)`).FindAllStringSubmatch(plainBody, -1) {
		if !strings.Contains(body, `src="/`+m[1]) {
			info, err := os.Stat(filepath.Join(testkit.DrupalRoot(t), m[1]))
			if err != nil {
				t.Fatal(err)
			}
			sources += int(info.Size())
		}
	}
	golden := []string{"css_delta0_php.css", "css_delta1_php.css", "js_header_delta0_php.js", "js_footer_delta1_php.js"}
	minified := 0
	for i, u := range urls {
		u = strings.ReplaceAll(u, "&amp;", "&")
		resp, data := fetch(t, c, srv+u)
		if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store, private" {
			t.Fatalf("%s: status %d, Cache-Control %q", u, resp.StatusCode, resp.Header.Get("Cache-Control"))
		}
		php, err := os.ReadFile("testdata/aggregates/" + golden[i])
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(golden[i], ".css") {
			if resp.Header.Get("Content-Type") != "text/css; charset=utf-8" {
				t.Errorf("%s: Content-Type %q", u, resp.Header.Get("Content-Type"))
			}
			if data != string(php) {
				t.Errorf("%s: the aggregate differs from Drupal's (%d bytes, Drupal %d)", u, len(data), len(php))
			}
			// The gzip copy is gzencode($data, 9)'s bytes too.
			if phpGz, err := os.ReadFile("testdata/aggregates/" + golden[i] + ".gz"); err == nil {
				name := filepath.Join(dir, "css", strings.Split(strings.TrimPrefix(u, "/sites/default/files/css/"), "?")[0])
				if gz, err := os.ReadFile(name + ".gz"); err != nil || string(gz) != string(phpGz) {
					t.Errorf("%s: the gzip copy differs from Drupal's (%v)", u, err)
				}
			}
			continue
		}
		if resp.Header.Get("Content-Type") != "text/javascript; charset=utf-8" {
			t.Errorf("%s: Content-Type %q", u, resp.Header.Get("Content-Type"))
		}
		if _, err := js.Parse(parse.NewInputString(data), js.Options{}); err != nil {
			t.Errorf("%s: the aggregate does not parse: %v", u, err)
		}
		minified += len(data)
		t.Logf("%s: %d bytes (Drupal's Peast output: %d bytes)", golden[i], len(data), len(php))

		// The file is written: the next request is served from it, with its gzip copy.
		name := filepath.Join(dir, "js", strings.Split(strings.TrimPrefix(u, "/sites/default/files/js/"), "?")[0])
		if b, err := os.ReadFile(name); err != nil || string(b) != data {
			t.Errorf("%s: not written to %s (%v)", u, name, err)
		}
		if _, err := os.Stat(name + ".gz"); err != nil {
			t.Errorf("%s: no gzip copy: %v", u, err)
		}
		resp, again := fetch(t, c, srv+u)
		if again != data || resp.Header.Get("Cache-Control") != "max-age=31536000" {
			t.Errorf("%s: second request: Cache-Control %q, same body %v", u, resp.Header.Get("Cache-Control"), again == data)
		}
	}
	t.Logf("JavaScript aggregates %d bytes, sources %d bytes", minified, sources)
	if sources == 0 || minified > sources {
		t.Errorf("the JavaScript aggregates (%d bytes) are larger than their sources (%d bytes)", minified, sources)
	}
}

// TestAggregateControllerErrors checks AssetControllerBase::deliver()'s answers to bad
// URLs against the reference site's.
func TestAggregateControllerErrors(t *testing.T) {
	srv, c, _ := newAggregatingSite(t)
	const include = "eJwlyUEOgCAMBMAPibxpxQ0hqW2z4EFf78G5TjMoarc4YGWux4b3rYVYT90J28XJVZBJCN74p4cu2Hj5ASOKGNg"
	const jsInclude = "eJxLzkksytdPKSotSMzRy0ss0y1JTCrWSc4vSoUJ5qYWFyemp6KIleSXJmeklqXmlRTrlqQWlwAAtSMbEQ"
	for _, tc := range []struct{ path, body string }{
		{"/sites/default/files/css/css_abc.css?delta=0&language=en&include=x", "The theme must be passed as a query argument"},
		{"/sites/default/files/css/css_abc.css?theme=claro&language=en&include=x", "The numeric delta must be passed as a query argument"},
		{"/sites/default/files/css/css_abc.css?delta=0&theme=claro&include=x", "The language must be passed as a query argument"},
		{"/sites/default/files/css/css_abc.css?delta=0&theme=claro&language=en", "The libraries to include must be passed as a query argument"},
		{"/sites/default/files/css/foo_abc.css?delta=0&language=en&theme=claro&include=x", "The filename prefix must match the file extension"},
		{"/sites/default/files/css/css.css?delta=0&language=en&theme=claro&include=x", "Invalid filename"},
		{"/sites/default/files/css/css_abc.css?delta=9&language=en&theme=claro&include=" + include, "Invalid filename."},
		{"/sites/default/files/css/css_abc.css?delta=0&language=en&theme=claro&include=nolibslash", `The "nolibslash" library name must include at least one slash.`},
		{"/sites/default/files/js/js_abc.js?delta=0&language=en&theme=claro&include=" + jsInclude, "The URL must have a scope query argument."},
	} {
		resp, body := fetch(t, c, srv+tc.path)
		if resp.StatusCode != http.StatusBadRequest || body != tc.body || resp.Header.Get("Content-Type") != "text/plain; charset=utf-8" {
			t.Errorf("%s: status %d, body %q", tc.path, resp.StatusCode, body)
		}
	}
	// A hash that does not match redirects to the right file name.
	query := "?delta=0&language=en&theme=claro&include=" + include
	resp, _ := fetch(t, c, srv+"/sites/default/files/css/css_abc.css"+query)
	if want := "/sites/default/files/css/css_Sf3ACp9p_iX9AM_7a9hqYkl8Qh3PEPi2JrszpVWfcH0.css" + query; resp.StatusCode != http.StatusMovedPermanently || resp.Header.Get("Location") != want ||
		resp.Header.Get("Cache-Control") != "max-age=3600, must-revalidate, public" {
		t.Errorf("wrong hash: status %d, Location %q, Cache-Control %q", resp.StatusCode, resp.Header.Get("Location"), resp.Header.Get("Cache-Control"))
	}
	// A theme that is not installed is the "core" theme, as in Drupal (whose answer this is).
	resp, _ = fetch(t, c, srv+"/sites/default/files/css/css_abc.css?delta=0&language=en&theme=nosuchtheme&include=claro/global-styling")
	if want := "/sites/default/files/css/css_Tvm3VBbPNLMLCJgTjxlfJ36ybciWUj0wB9YhmmuUGds.css?delta=0&language=en&theme=nosuchtheme&include=claro/global-styling"; resp.StatusCode != http.StatusMovedPermanently || resp.Header.Get("Location") != want {
		t.Errorf("unknown theme: status %d, Location %q", resp.StatusCode, resp.Header.Get("Location"))
	}
}

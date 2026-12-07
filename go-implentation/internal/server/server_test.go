package server_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/metrics"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/server"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/server/servertest/testmw"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

func TestMain(m *testing.M) {
	// testmw compiled in: the static-link path of server-tier plugins (doc 13 §4).
	ext.RegisterStaticMiddleware("testmw", testmw.Definitions)
	os.Exit(pgtest.Main(m))
}

// seen is what the fake site saw of a request.
type seen struct {
	remoteAddr, host, clientIP, scheme, requestID, site string
	tls                                                 bool
}

// fakeSite is a site kernel that records the request, sets a route, and answers by path.
func fakeSite(got *seen) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		*got = seen{remoteAddr: r.RemoteAddr, host: r.Host, clientIP: mw.ClientIP(ctx), scheme: mw.Scheme(ctx),
			requestID: mw.RequestID(ctx), tls: r.TLS != nil}
		if h := mw.Site(ctx); h != nil {
			got.site = h.ID()
		}
		mw.SetRoute(ctx, "test.route")
		switch r.URL.Path {
		case "/panic":
			panic("boom")
		case "/big":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, strings.Repeat("<p>hello</p>", 500))
		case "/stream":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, "<p>first</p>")
			w.(http.Flusher).Flush()
			_, _ = io.WriteString(w, "<p>second</p>")
		case "/upload":
			b, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
				return
			}
			_, _ = w.Write(b)
		default:
			w.Header().Set("Content-Type", "text/plain")
			_, _ = io.WriteString(w, "site")
		}
	})
}

func newServer(t *testing.T, yaml string, got *seen, opts ...func(*server.Options)) (*server.Server, *httptest.Server) {
	t.Helper()
	cfg, err := server.ParseConfig([]byte(yaml))
	if err != nil {
		t.Fatal(err)
	}
	o := server.Options{Config: cfg, Sites: &server.SingleSite{SiteID: "default", Handler: fakeSite(got)}, AccessLog: io.Discard,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	for _, f := range opts {
		f(&o)
	}
	s, err := server.New(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Stop(context.Background()) })
	hs := httptest.NewServer(s)
	t.Cleanup(hs.Close)
	return s, hs
}

func fetch(t *testing.T, req *http.Request) (*http.Response, string) {
	t.Helper()
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var r io.Reader = resp.Body
	if resp.Header.Get("Content-Encoding") == "gzip" {
		if r, err = gzip.NewReader(resp.Body); err != nil {
			t.Fatal(err)
		}
	}
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return resp, string(b)
}

func get(t *testing.T, url string, header ...string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest("GET", url, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	return fetch(t, req)
}

// TestDefaultChain: without gopal.server.yaml every built-in is in the chain, in doc 13's
// order, and singlesite is the resolver.
func TestDefaultChain(t *testing.T) {
	cfg, err := server.LoadConfig(t.TempDir() + "/missing.yaml")
	if err != nil || cfg.Source != "defaults" {
		t.Fatalf("%v %v", cfg, err)
	}
	entries, err := server.Plan(server.Options{Config: cfg})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Def.ID)
	}
	want := []string{"recover", "request_id", "real_ip", "health", "access_log", "metrics", "max_body", "timeout", "compression", "singlesite"}
	if !slices.Equal(got, want) {
		t.Errorf("chain %v\nwant  %v", got, want)
	}
}

func TestServing(t *testing.T) {
	var got seen
	_, hs := newServer(t, "", &got)

	resp, body := get(t, hs.URL+"/")
	if resp.StatusCode != 200 || body != "site" || got.site != "default" {
		t.Fatalf("%d %q %+v", resp.StatusCode, body, got)
	}
	if id := resp.Header.Get("X-Request-Id"); len(id) != 24 || id != got.requestID {
		t.Errorf("request id %q, site saw %q", id, got.requestID)
	}
	if got.clientIP != "127.0.0.1" || got.scheme != "http" {
		t.Errorf("client %q scheme %q", got.clientIP, got.scheme)
	}

	// health and ready never reach the site.
	got = seen{}
	resp, body = get(t, hs.URL+"/_gopal/health")
	if resp.StatusCode != 200 || !strings.Contains(body, `"ok"`) || got.site != "" {
		t.Errorf("health %d %q", resp.StatusCode, body)
	}
	resp, body = get(t, hs.URL+"/_gopal/ready")
	if resp.StatusCode != 200 || !strings.Contains(body, `"ready"`) {
		t.Errorf("ready %d %q", resp.StatusCode, body)
	}

	// recover: a panic is a 500, and the server keeps serving.
	resp, body = get(t, hs.URL+"/panic")
	if resp.StatusCode != 500 || !strings.Contains(body, "unexpected error") {
		t.Errorf("panic: %d %q", resp.StatusCode, body)
	}

	// compression: gzip for a large HTML page, not for a small or unaccepted one.
	resp, body = get(t, hs.URL+"/big", "Accept-Encoding", "gzip")
	if resp.Header.Get("Content-Encoding") != "gzip" || body != strings.Repeat("<p>hello</p>", 500) || resp.Header.Get("Vary") != "Accept-Encoding" {
		t.Errorf("big: %v %d", resp.Header, len(body))
	}
	resp, _ = get(t, hs.URL+"/big")
	if resp.Header.Get("Content-Encoding") != "" || resp.Header.Get("Vary") != "Accept-Encoding" {
		t.Errorf("no gzip accepted: %v", resp.Header)
	}
	resp, _ = get(t, hs.URL+"/", "Accept-Encoding", "gzip")
	if resp.Header.Get("Content-Encoding") != "" {
		t.Errorf("text/plain is not compressed: %v", resp.Header)
	}
	// A flushed (streamed) response is compressed and complete.
	resp, body = get(t, hs.URL+"/stream", "Accept-Encoding", "gzip")
	if resp.Header.Get("Content-Encoding") != "gzip" || body != "<p>first</p><p>second</p>" {
		t.Errorf("stream: %v %q", resp.Header, body)
	}
}

func TestLimits(t *testing.T) {
	var got seen
	_, hs := newServer(t, "middleware:\n  max_body: { limit: 10 }\n  compression: false\n", &got)
	req, _ := http.NewRequest("POST", hs.URL+"/upload", strings.NewReader("0123456789abc"))
	resp, body := fetch(t, req)
	if resp.StatusCode != 413 || got.site != "" {
		t.Errorf("declared too large: %d %q", resp.StatusCode, body)
	}
	req, _ = http.NewRequest("POST", hs.URL+"/upload", io.MultiReader(strings.NewReader("0123456789abc")))
	req.ContentLength = -1
	resp, _ = fetch(t, req)
	if resp.StatusCode != 413 {
		t.Errorf("streamed too large: %d", resp.StatusCode)
	}
	req, _ = http.NewRequest("POST", hs.URL+"/upload", strings.NewReader("small"))
	if resp, body = fetch(t, req); resp.StatusCode != 200 || body != "small" {
		t.Errorf("small: %d %q", resp.StatusCode, body)
	}
}

// TestRealIP: Drupal's reverse_proxy settings, on the server tier.
func TestRealIP(t *testing.T) {
	var got seen
	_, hs := newServer(t, "middleware:\n  real_ip: { trusted_proxies: [127.0.0.1/32] }\n", &got)
	get(t, hs.URL+"/", "X-Forwarded-For", "203.0.113.9, 198.51.100.2", "X-Forwarded-Proto", "https", "X-Forwarded-Host", "www.example.com")
	if got.clientIP != "198.51.100.2" || !strings.HasPrefix(got.remoteAddr, "198.51.100.2:") || got.scheme != "https" || !got.tls || got.host != "www.example.com" {
		t.Errorf("%+v", got)
	}
	get(t, hs.URL+"/", "Forwarded", `for="[2001:db8::7]:1234";proto=https`)
	if got.clientIP != "2001:db8::7" || got.scheme != "https" {
		t.Errorf("Forwarded: %+v", got)
	}

	// Not a trusted proxy: the headers are ignored.
	_, hs = newServer(t, "middleware:\n  real_ip: { trusted_proxies: [10.0.0.0/8] }\n", &got)
	get(t, hs.URL+"/", "X-Forwarded-For", "203.0.113.9", "X-Forwarded-Proto", "https")
	if got.clientIP != "127.0.0.1" || got.scheme != "http" || got.tls {
		t.Errorf("untrusted: %+v", got)
	}
}

// TestTrustedHostPatterns: singlesite checks only trusted_host_patterns, with Drupal's 400.
func TestTrustedHostPatterns(t *testing.T) {
	var got seen
	_, hs := newServer(t, "middleware:\n  singlesite: { trusted_host_patterns: ['^127\\.0\\.0\\.1$'] }\n", &got)
	if resp, body := get(t, hs.URL+"/"); resp.StatusCode != 200 || body != "site" {
		t.Errorf("trusted: %d %q", resp.StatusCode, body)
	}
	req, _ := http.NewRequest("GET", hs.URL+"/", nil)
	req.Host = "evil.example.com"
	resp, body := fetch(t, req)
	if resp.StatusCode != 400 || body != "The provided host name is not valid for this server." || resp.Header.Get("Content-Type") != "text/plain; charset=UTF-8" {
		t.Errorf("untrusted: %d %q %v", resp.StatusCode, body, resp.Header)
	}
}

func TestAccessLog(t *testing.T) {
	var got seen
	var log bytes.Buffer
	_, hs := newServer(t, "middleware:\n  access_log: { format: json }\n", &got, func(o *server.Options) { o.AccessLog = &log })
	resp, _ := get(t, hs.URL+"/x?y=1", "User-Agent", "probe")
	var line map[string]any
	if err := json.Unmarshal(log.Bytes(), &line); err != nil {
		t.Fatalf("%q: %v", log.String(), err)
	}
	for k, v := range map[string]any{"path": "/x?y=1", "status": 200.0, "site": "default", "route": "test.route", "user_agent": "probe",
		"request_id": resp.Header.Get("X-Request-Id"), "client_ip": "127.0.0.1", "bytes": 4.0} {
		if line[k] != v {
			t.Errorf("%s = %v, want %v", k, line[k], v)
		}
	}
}

func TestConfigErrors(t *testing.T) {
	for yaml, want := range map[string]string{
		"middleware:\n  rate_limit: { per_ip: 1 }\n":                    "names no plugin",
		"middleware:\n  access_log: { format: xml }\n":                  "format",
		"middleware:\n  access_log: { colour: red }\n":                  "colour",
		"middleware:\n  request_id: false\n":                            "access_log requires request.id",
		"middleware:\n  singlesite: false\n":                            "no middleware provides site.resolver",
		"middleware:\n  nope: { plugin: nope }\n":                       "plugin nope is not compiled in",
		"middleware:\n  testmw: { plugin: testmw }\n":                   "header is required",
		"middleware:\n  other: { plugin: testmw }\n":                    "does not define it",
		"middleware:\n  testmw: { plugin: testmw, header: X }\n":        "unknown key",
		"middleware:\n  recover: { plugin: testmw }\n":                  "built-in",
		"listen: [':1']\nbogus: 1\n":                                    "bogus",
		"middleware:\n  real_ip: { trusted_proxies: [not-an-ip] }\n":    "neither an IP",
		"middleware:\n  health: { match: { path_prefix: [/a] }, x: 1 }": "takes no configuration",
	} {
		cfg, err := server.ParseConfig([]byte(yaml))
		if err == nil {
			_, err = server.Plan(server.Options{Config: cfg, Sites: &server.SingleSite{SiteID: "default"}})
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", yaml, err, want)
		}
	}
}

// TestStaticPlugin loads testmw compiled in (TestMain registered it): its config block,
// its place in the security phase, its matcher, lifecycle, health, metrics and reload.
func TestStaticPlugin(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/gopal.server.yaml"
	write := func(s string) {
		if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("middleware:\n  testmw:\n    plugin: testmw\n    match: { path_prefix: [/x, /_testmw] }\n    config: { header: X-Testmw }\n")
	cfg, err := server.LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	reg := metrics.New()
	started, stopped := testmw.Started.Load(), testmw.Stopped.Load()
	var got seen
	s, hs := newServer(t, "", &got, func(o *server.Options) { o.Config, o.ConfigPath, o.Metrics = cfg, path, reg })
	if testmw.Started.Load() != started+1 {
		t.Error("not started")
	}
	entries := s.Entries()
	i := slices.IndexFunc(entries, func(e server.Entry) bool { return e.Def.ID == "testmw" })
	if i < 0 || entries[i+1].Def.ID != "singlesite" || entries[i].Source != "plugin testmw (compiled in)" || entries[i].Matcher != "path_prefix=/x,/_testmw" {
		t.Fatalf("entries: %+v", entries)
	}

	resp, body := get(t, hs.URL+"/x/y")
	if resp.Header.Get("X-Testmw") != "on" || body != "site" {
		t.Errorf("matched: %v %q", resp.Header, body)
	}
	if resp, _ = get(t, hs.URL+"/other"); resp.Header.Get("X-Testmw") != "" {
		t.Error("the matcher did not bypass /other")
	}
	resp, body = get(t, hs.URL+"/_testmw")
	if body != "testmw "+resp.Header.Get("X-Request-Id") {
		t.Errorf("short circuit: %q", body)
	}
	if v := value(reg, "gopal_mw_testmw_hits_total"); v != 1 {
		t.Errorf("plugin metric %v", v)
	}
	if v := value(reg, "gopal_middleware_short_circuits_total", "testmw"); v != 1 {
		t.Errorf("short circuits %v", v)
	}
	if v := value(reg, "gopal_http_requests_total", "default", "test.route", "GET", "200"); v != 2 {
		t.Errorf("requests by route %v", v)
	}

	// Reload with a changed config: testmw is a Reconfigurer, so it is kept.
	write("middleware:\n  testmw:\n    plugin: testmw\n    config: { header: X-Testmw, value: two, unhealthy: true }\n")
	if err := s.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	if testmw.Started.Load() != started+1 || testmw.Stopped.Load() != stopped {
		t.Error("a Reconfigurer was rebuilt")
	}
	if resp, _ = get(t, hs.URL+"/other"); resp.Header.Get("X-Testmw") != "two" {
		t.Errorf("after reload: %v", resp.Header)
	}
	if resp, body = get(t, hs.URL+"/_gopal/health"); resp.StatusCode != 503 || !strings.Contains(body, "configured unhealthy") {
		t.Errorf("health: %d %q", resp.StatusCode, body)
	}
	// Removed from the configuration: stopped after the drain.
	write("listen: []\n")
	if err := s.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	if testmw.Stopped.Load() != stopped+1 {
		t.Error("not stopped")
	}
	if resp, _ = get(t, hs.URL+"/other"); resp.Header.Get("X-Testmw") != "" {
		t.Error("still in the chain")
	}
	// A broken configuration keeps the current chain.
	write("middleware:\n  access_log: { format: xml }\n")
	if err := s.Reload(context.Background()); err == nil {
		t.Error("bad reload accepted")
	}
	if resp, _ = get(t, hs.URL+"/"); resp.StatusCode != 200 {
		t.Error("serving stopped")
	}
}

// TestMetricsOff: without a middleware that requires the collector, it is the no-op one.
func TestMetricsOff(t *testing.T) {
	var got seen
	s, _ := newServer(t, "", &got)
	if !mw.IsNoop(s.Metrics()) {
		t.Error("the collector is on without an exporter")
	}
}

func value(g mw.Gatherer, name string, labels ...string) float64 {
	for _, f := range g.Gather() {
		if f.Name != name {
			continue
		}
		for _, s := range f.Series {
			if slices.Equal(s.LabelValues, labels) {
				return s.Value
			}
		}
	}
	return -1
}

// Package plugintest loads the test-only server-tier middleware plugin testmw from a .so
// (doc 13 §4 plugin mode), end to end through gopal-build's pipeline. Its test binary is
// the host: it must not link testmw, so nothing here imports it.
package plugintest

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/gopalbuild"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/server"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

func infoABI(abi string) mw.ServerInfo { return mw.ServerInfo{ABI: abi} }

// TestMiddlewareAsPlugin builds testmw with gopal-build's middleware pipeline into a
// temporary plugin directory, names it in gopal.server.yaml's plugin_paths and middleware,
// and serves through it: the plugin's middleware is ordered, configured, started and run
// like a compiled-in one. A host with another fingerprint, and the module loader, refuse
// the .so before plugin.Open.
func TestMiddlewareAsPlugin(t *testing.T) {
	switch {
	case !ext.PluginsSupported:
		t.Skip("Go plugins need cgo on Linux, macOS or FreeBSD")
	case raceEnabled:
		t.Skip("-race: a plugin would need the race runtime too (doc 03 §1)")
	case testing.CoverMode() != "":
		t.Skip("-cover: instrumented packages differ from the plugin's, so plugin.Open would refuse it")
	case testing.Short():
		t.Skip("-short: building the plugin takes a while")
	}
	if ext.StaticMiddleware("testmw") != nil {
		t.Fatal("testmw is compiled into this test binary; it must come from the plugin")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command to build the plugin")
	}
	ctx := context.Background()
	opts := gopalbuild.Options{HostPackages: []string{"./internal/server"}}
	abi, err := gopalbuild.Fingerprint(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	start := time.Now()
	m, err := gopalbuild.BuildMiddleware(ctx, opts, "internal/server/servertest/testmw", dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("built %s in %s", ext.PluginPath(dir, "testmw"), time.Since(start).Round(time.Millisecond))
	if m.Kind != ext.KindMiddleware || m.Name != "testmw" || m.ABI != abi {
		t.Fatalf("manifest %+v", m)
	}

	yaml := "plugin_paths: [" + dir + "]\nmiddleware:\n  testmw:\n    plugin: testmw\n    config: { header: X-Testmw, value: from-so }\n"
	cfg, err := server.ParseConfig([]byte(yaml))
	if err != nil {
		t.Fatal(err)
	}
	site := &server.SingleSite{SiteID: "default", Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "site")
	})}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	// Refused before plugin.Open: another host fingerprint; the module loader (kind).
	if _, err := server.New(ctx, server.Options{Config: cfg, Sites: site, Logger: logger, Info: infoABI("sha256:other")}); !errors.Is(err, ext.ErrRefused) {
		t.Fatalf("other ABI: %v", err)
	}
	if _, _, err := ext.Load(dir, "testmw", abi); !errors.Is(err, ext.ErrRefused) || !strings.Contains(err.Error(), "middleware plugin, not a module") {
		t.Fatalf("loaded as a module: %v", err)
	}

	srv, err := server.New(ctx, server.Options{Config: cfg, Sites: site, Logger: logger, AccessLog: io.Discard, Info: infoABI(abi)})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Stop(ctx)
	found := false
	for _, e := range srv.Entries() {
		if e.Def.ID == "testmw" {
			found = strings.HasPrefix(e.Source, "plugin testmw (testmw.so from ")
		}
	}
	if !found {
		t.Fatalf("entries %+v", srv.Entries())
	}
	hs := httptest.NewServer(srv)
	defer hs.Close()
	resp, err := http.Get(hs.URL + "/page")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.Header.Get("X-Testmw") != "from-so" || string(body) != "site" {
		t.Errorf("through the plugin: %v %q", resp.Header, body)
	}
	resp, err = http.Get(hs.URL + "/_testmw")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "testmw "+resp.Header.Get("X-Request-Id") {
		t.Errorf("plugin short circuit: %q", body)
	}
	// A second server opens the same .so again (the handle is reused).
	srv2, err := server.New(ctx, server.Options{Config: cfg, Sites: site, Logger: logger, Info: infoABI(abi)})
	if err != nil {
		t.Fatal(err)
	}
	srv2.Stop(ctx)
}

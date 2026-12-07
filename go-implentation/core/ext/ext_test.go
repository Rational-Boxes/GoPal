package ext_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

type mod struct{ sdk.BaseModule }

func (m *mod) Register(*sdk.Registrar) error { return nil }

func TestStaticRegistry(t *testing.T) {
	ext.RegisterStatic("ext_test_a", func() sdk.Module { return &mod{sdk.BaseModule{ModName: "ext_test_a"}} })
	if f := ext.Static("ext_test_a"); f == nil || f().Name() != "ext_test_a" {
		t.Fatal("not registered")
	}
	if ext.Static("ext_test_missing") != nil {
		t.Error("unknown module found")
	}
	defer func() {
		if recover() == nil {
			t.Error("a second registration did not panic")
		}
	}()
	ext.RegisterStatic("ext_test_a", nil)
}

// TestLoadRefusesBeforeOpen: every manifest problem is refused before plugin.Open, so the
// .so (here not even a plugin) is never mapped (doc 03 §5 step 2, Spike A E2).
func TestLoadRefusesBeforeOpen(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(ext.ModuleDir(dir, "m"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ext.PluginPath(dir, "m"), []byte("not a plugin"), 0o644); err != nil {
		t.Fatal(err)
	}
	good := ext.Manifest{Name: "m", ABI: "sha256:host", Go: runtime.Version(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH}
	for _, c := range []struct {
		name    string
		change  func(*ext.Manifest)
		hostABI string
		want    string
	}{
		{"no manifest", nil, "sha256:host", "no manifest"},
		{"other module", func(m *ext.Manifest) { m.Name = "x" }, "sha256:host", `for module "x"`},
		{"other toolchain", func(m *ext.Manifest) { m.Go = "go1.0" }, "sha256:host", "host's toolchain"},
		{"other ABI", func(m *ext.Manifest) { m.ABI = "sha256:other" }, "sha256:host", "does not match"},
		{"unstamped host", nil, "unset", "no ABI fingerprint"},
	} {
		t.Run(c.name, func(t *testing.T) {
			os.Remove(ext.ManifestPath(dir, "m"))
			if c.name != "no manifest" {
				m := good
				if c.change != nil {
					c.change(&m)
				}
				if err := m.Write(ext.ManifestPath(dir, "m")); err != nil {
					t.Fatal(err)
				}
			}
			_, _, err := ext.Load(dir, "m", c.hostABI)
			if !errors.Is(err, ext.ErrRefused) {
				t.Fatalf("error %v is not a refusal", err)
			}
			if ext.PluginsSupported && !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %q, want %q", err, c.want)
			}
		})
	}
	if !ext.PluginsSupported {
		return
	}
	// A world-writable module directory is refused too (doc 03 §9).
	if err := good.Write(ext.ManifestPath(dir, "m")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Dir(ext.PluginPath(dir, "m")), 0o777); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ext.Load(dir, "m", "sha256:host"); err == nil || !strings.Contains(err.Error(), "writable") {
		t.Errorf("writable directory: %v", err)
	}
}

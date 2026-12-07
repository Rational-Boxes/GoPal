package ext

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Manifest is the sidecar <name>.module.json gopal-build writes next to <name>.so (doc 03
// §5 step 4). Signatures are not implemented yet.
type Manifest struct {
	Name string `json:"name"`
	// Kind is "middleware" for a server-tier middleware plugin (doc 13 §4); empty (or
	// "module") is an sdk module.
	Kind             string   `json:"kind,omitempty"`
	Version          string   `json:"version"`
	DrupalEquivalent string   `json:"drupal_equivalent"`
	ABI              string   `json:"abi"`
	SDKAPI           string   `json:"sdk_api"`
	Go               string   `json:"go"`
	GOOS             string   `json:"goos"`
	GOARCH           string   `json:"goarch"`
	Dependencies     []string `json:"dependencies"`
	Required         bool     `json:"required"`
}

// The plugin kinds of a manifest.
const (
	KindModule     = "module"
	KindMiddleware = "middleware"
)

// ErrRefused wraps every refusal made before plugin.Open.
var ErrRefused = errors.New("module refused before plugin.Open")

// ModuleDir is the directory of module name under a plugin directory: dist/modules/ban.
func ModuleDir(pluginDir, name string) string { return filepath.Join(pluginDir, name) }

// PluginPath is the module's .so file: dist/modules/ban/ban.so.
func PluginPath(pluginDir, name string) string {
	return filepath.Join(ModuleDir(pluginDir, name), name+".so")
}

// ManifestPath is the module's manifest: dist/modules/ban/ban.module.json.
func ManifestPath(pluginDir, name string) string {
	return filepath.Join(ModuleDir(pluginDir, name), name+".module.json")
}

// ReadManifest reads module name's manifest from pluginDir.
func ReadManifest(pluginDir, name string) (*Manifest, error) {
	raw, err := os.ReadFile(ManifestPath(pluginDir, name))
	if err != nil {
		return nil, fmt.Errorf("%s: %w: no manifest: %v", name, ErrRefused, err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("%s: %w: bad manifest: %v", name, ErrRefused, err)
	}
	return &m, nil
}

// Write writes the manifest to path (ManifestPath of the module).
func (m *Manifest) Write(path string) error {
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// Check is the manifest gate (doc 03 §5 steps 1–2): the module's name, toolchain, platform
// and ABI fingerprint must be the host's. hostABI "" or "unset" is a host that gopal-build
// did not build, which loads no plugins.
func (m *Manifest) Check(name, hostABI string) error {
	return m.CheckKind(name, KindModule, hostABI)
}

// CheckKind is Check for a plugin of kind (KindModule or KindMiddleware).
func (m *Manifest) CheckKind(name, kind, hostABI string) error {
	if got := cmp.Or(m.Kind, KindModule); got != kind {
		return fmt.Errorf("%s: %w: the manifest is for a %s plugin, not a %s", name, ErrRefused, got, kind)
	}
	if m.Name != name {
		return fmt.Errorf("%s: %w: the manifest is for module %q", name, ErrRefused, m.Name)
	}
	if m.GOOS != runtime.GOOS || m.GOARCH != runtime.GOARCH || m.Go != runtime.Version() {
		return fmt.Errorf("%s: %w: built for %s/%s with %s, the host is %s/%s with %s; rebuild the module with the host's toolchain",
			name, ErrRefused, m.GOOS, m.GOARCH, m.Go, runtime.GOOS, runtime.GOARCH, runtime.Version())
	}
	if hostABI == "" || hostABI == "unset" {
		return fmt.Errorf("%s: %w: this host has no ABI fingerprint (build it with `gopal-build host`), so it loads no plugins", name, ErrRefused)
	}
	if m.ABI != hostABI {
		return fmt.Errorf("%s: %w: ABI %s does not match the host's %s; rebuild the module against this host release",
			name, ErrRefused, short(m.ABI), short(hostABI))
	}
	return nil
}

func short(s string) string {
	if len(s) > 19 {
		return s[:19] + "…"
	}
	return s
}

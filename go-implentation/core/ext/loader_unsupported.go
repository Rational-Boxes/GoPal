//go:build !(cgo && (linux || darwin || freebsd))

package ext

import (
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// PluginsSupported is whether this binary can load Go plugins: cgo on Linux, macOS or
// FreeBSD (doc 03 §1). Elsewhere modules must be compiled in (static mode, doc 03 §8).
const PluginsSupported = false

// Load always fails: this binary cannot load Go plugins.
func Load(pluginDir, name, hostABI string) (func() sdk.Module, string, error) {
	return nil, "", fmt.Errorf("%s: %w: this binary cannot load Go plugins (needs cgo on Linux, macOS or FreeBSD); compile the module in", name, ErrRefused)
}

// LoadMiddleware always fails: this binary cannot load Go plugins.
func LoadMiddleware(pluginDir, name, hostABI string) (func() []mw.Definition, string, error) {
	return nil, "", fmt.Errorf("%s: %w: this binary cannot load Go plugins (needs cgo on Linux, macOS or FreeBSD); compile the middleware in", name, ErrRefused)
}

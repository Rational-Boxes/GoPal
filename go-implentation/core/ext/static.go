// Package ext is the host side of the module system (doc 03 §5, §8): the registry of
// modules compiled into the binary (static mode), and the loader of modules built as Go
// plugins (plugin mode) with their manifests and ABI checks.
//
// It has no Drupal counterpart: Drupal includes a module's PHP files; Gopal links the module
// in (RegisterStatic) or opens its .so (Load). Both give a func() sdk.Module, and the host
// does the rest the same way.
package ext

import (
	"fmt"
	"slices"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

var (
	staticMu sync.Mutex
	static   = map[string]func() sdk.Module{}
)

// RegisterStatic records a module compiled into the binary (doc 03 §8). It is called from
// the init function of the host's static module list (internal/staticmodules); registering
// a name twice panics.
func RegisterStatic(name string, factory func() sdk.Module) {
	staticMu.Lock()
	defer staticMu.Unlock()
	if _, dup := static[name]; dup {
		panic(fmt.Sprintf("ext: module %s registered twice", name))
	}
	static[name] = factory
}

// Static is the compiled-in module name, or nil when it is not compiled in.
func Static(name string) func() sdk.Module {
	staticMu.Lock()
	defer staticMu.Unlock()
	return static[name]
}

// StaticNames are the compiled-in modules, sorted.
func StaticNames() []string {
	staticMu.Lock()
	defer staticMu.Unlock()
	names := make([]string, 0, len(static))
	for n := range static {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

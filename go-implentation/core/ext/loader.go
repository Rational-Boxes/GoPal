//go:build cgo && (linux || darwin || freebsd)

package ext

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"plugin"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// PluginsSupported is whether this binary can load Go plugins: cgo on Linux, macOS or
// FreeBSD (doc 03 §1).
const PluginsSupported = true

// handle is an opened plugin (doc 03 §5 step 7). A plugin can never be closed, so handles
// live as long as the process.
type handle struct {
	path    string
	info    os.FileInfo
	sum     string
	factory func() sdk.Module
}

var (
	handlesMu sync.Mutex
	handles   = map[string]*handle{}
)

// Load opens module name from pluginDir (pluginDir/name/name.so) after checking its
// manifest against hostABI, and returns its GopalModule function and the .so's canonical
// path. The doc 03 §5 sequence:
//
//  0. a module opened before is reused only from the same path and only if the file is
//     unchanged on disk (plugin.Open would silently return the old code, Spike A E5d);
//  1. read the manifest; 2. compare toolchain, platform and ABI before plugin.Open;
//  4. plugin.Open; 5. compare the GopalABI stamp; 6. look up GopalModule;
//  7. keep the handle, with the file's identity.
//
// Group- or world-writable files and directories are refused (doc 03 §9). Signatures (step 3)
// are not implemented yet.
func Load(pluginDir, name, hostABI string) (func() sdk.Module, string, error) {
	so, err := filepath.Abs(PluginPath(pluginDir, name))
	if err == nil {
		so, err = filepath.EvalSymlinks(so)
	}
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w: %v", name, ErrRefused, err)
	}
	handlesMu.Lock()
	defer handlesMu.Unlock()
	if h := handles[name]; h != nil {
		if h.path != so {
			return nil, "", fmt.Errorf("%s: %w: already loaded from %s; a process opens a module from one path only (restart to change it)", name, ErrRefused, h.path)
		}
		info, sum, err := identity(so)
		if err != nil {
			return nil, "", fmt.Errorf("%s: %w: %v", name, ErrRefused, err)
		}
		if !os.SameFile(info, h.info) || info.Size() != h.info.Size() || !info.ModTime().Equal(h.info.ModTime()) || sum != h.sum {
			return nil, "", fmt.Errorf("%s: %w: module upgraded on disk: restart required", name, ErrRefused)
		}
		return h.factory, so, nil
	}

	m, err := ReadManifest(pluginDir, name)
	if err != nil {
		return nil, "", err
	}
	if err := m.Check(name, hostABI); err != nil {
		return nil, "", err
	}
	for _, p := range []string{so, filepath.Dir(so)} {
		fi, err := os.Stat(p)
		if err != nil {
			return nil, "", fmt.Errorf("%s: %w: %v", name, ErrRefused, err)
		}
		if fi.Mode().Perm()&0o022 != 0 {
			return nil, "", fmt.Errorf("%s: %w: %s is group- or world-writable", name, ErrRefused, p)
		}
	}
	info, sum, err := identity(so)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w: %v", name, ErrRefused, err)
	}

	p, err := plugin.Open(so)
	if err != nil {
		return nil, "", fmt.Errorf("%s: plugin.Open: %w", name, err)
	}
	sym, err := p.Lookup("GopalABI")
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", name, err)
	}
	stamp, ok := sym.(*string)
	if !ok || *stamp != hostABI {
		got := ""
		if ok {
			got = *stamp
		}
		return nil, "", fmt.Errorf("%s: opened, but its stamped ABI %q does not match the host's %s (stale manifest); the code stays mapped until the process restarts",
			name, short(got), short(hostABI))
	}
	sym, err = p.Lookup("GopalModule")
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", name, err)
	}
	factory, ok := sym.(func() sdk.Module)
	if !ok {
		return nil, "", fmt.Errorf("%s: GopalModule has type %T, want func() sdk.Module", name, sym)
	}
	handles[name] = &handle{path: so, info: info, sum: sum, factory: factory}
	return factory, so, nil
}

// identity is the file's stat and sha256.
func identity(path string) (os.FileInfo, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, "", err
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil, "", err
	}
	return info, hex.EncodeToString(h.Sum(nil)), nil
}

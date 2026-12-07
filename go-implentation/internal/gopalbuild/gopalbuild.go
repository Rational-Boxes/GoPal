// Package gopalbuild is the build pipeline of doc 03 §5 behind cmd/gopal-build: the ABI
// fingerprint, the host build stamped with it, and module builds as Go plugins with their
// manifests. It drives the go command, so it needs the Go toolchain of go.mod's toolchain
// line and cgo.
package gopalbuild

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

const modulePath = "github.com/Rational-Boxes/GoPal/go-implentation"

// DefaultHost is the host package whose sources the fingerprint covers.
const DefaultHost = "./cmd/gopal"

// Options are the build settings shared by the host and its modules. Everything here is
// part of the fingerprint: a module and its host must be built with the same options.
type Options struct {
	// Root is the Go module's directory (go-implentation); empty finds it from the current
	// directory with `go env GOMOD`.
	Root string
	// Tags are the build tags (comma-separated), such as gopal_dynamic.
	Tags string
	// Trimpath is -trimpath. Release builds use it; a test binary, which go test builds
	// without it, can only load plugins built without it too.
	Trimpath bool
	// HostPackages are the host's main packages (DefaultHost when empty): the Go files of
	// every package of this module they link are hashed into the fingerprint.
	HostPackages []string
	// Version is the release version stamped into the host and written to manifests.
	Version string
}

func (o *Options) root(ctx context.Context) (string, error) {
	if o.Root != "" {
		return o.Root, nil
	}
	out, err := exec.CommandContext(ctx, "go", "env", "GOMOD").Output()
	if err != nil {
		return "", fmt.Errorf("gopal-build: go env GOMOD: %w", err)
	}
	gomod := strings.TrimSpace(string(out))
	if gomod == "" || gomod == os.DevNull {
		return "", fmt.Errorf("gopal-build: not inside the Gopal Go module")
	}
	o.Root = filepath.Dir(gomod)
	return o.Root, nil
}

func (o *Options) flags() []string {
	var f []string
	if o.Trimpath {
		f = append(f, "-trimpath")
	}
	if o.Tags != "" {
		f = append(f, "-tags", o.Tags)
	}
	return f
}

// goCmd runs the go command in the module root with cgo on.
func (o *Options) goCmd(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = o.Root
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go %s: %w\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return out, nil
}

// Fingerprint is the ABI fingerprint (doc 03 §5 step 3): sha256 over the Go version,
// GOOS/GOARCH, the build options, `go list -m all`, and the content of every Go file of this
// module that the host packages link. A plugin built with another value is refused.
func Fingerprint(ctx context.Context, o Options) (string, error) {
	if _, err := o.root(ctx); err != nil {
		return "", err
	}
	h := sha256.New()
	env, err := o.goCmd(ctx, "env", "GOVERSION", "GOOS", "GOARCH")
	if err != nil {
		return "", err
	}
	h.Write(env)
	fmt.Fprintf(h, "tags=%s trimpath=%v cgo=1\n", o.Tags, o.Trimpath)
	mods, err := o.goCmd(ctx, "list", "-m", "all")
	if err != nil {
		return "", err
	}
	h.Write(mods)
	hosts := o.HostPackages
	if len(hosts) == 0 {
		hosts = []string{DefaultHost}
	}
	args := append([]string{"list", "-deps"}, o.flags()...)
	args = append(args, "-f", `{{if .Module}}{{if eq .Module.Path "`+modulePath+`"}}{{.Dir}}{{range .GoFiles}}|{{.}}{{end}}{{range .CgoFiles}}|{{.}}{{end}}{{end}}{{end}}`)
	args = append(args, hosts...)
	pkgs, err := o.goCmd(ctx, args...)
	if err != nil {
		return "", err
	}
	var files []string
	for _, line := range strings.Split(strings.TrimSpace(string(pkgs)), "\n") {
		parts := strings.Split(line, "|")
		if len(parts) < 2 {
			continue
		}
		for _, f := range parts[1:] {
			files = append(files, filepath.Join(parts[0], f))
		}
	}
	sort.Strings(files)
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return "", err
		}
		rel, _ := filepath.Rel(o.Root, f)
		sum := sha256.Sum256(data)
		fmt.Fprintf(h, "%s %x\n", filepath.ToSlash(rel), sum)
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

// BuildHost builds the host binary (cmd/gopal) to out, stamped with the fingerprint
// (internal/buildinfo.ABI) and o.Version. It returns the fingerprint.
func BuildHost(ctx context.Context, o Options, out string) (string, error) {
	if _, err := o.root(ctx); err != nil {
		return "", err
	}
	abi, err := Fingerprint(ctx, o)
	if err != nil {
		return "", err
	}
	out, err = filepath.Abs(out)
	if err != nil {
		return "", err
	}
	ldflags := "-X " + modulePath + "/internal/buildinfo.ABI=" + abi
	if o.Version != "" {
		ldflags += " -X " + modulePath + "/internal/buildinfo.Version=" + o.Version
	}
	args := append([]string{"build"}, o.flags()...)
	args = append(args, "-ldflags", ldflags, "-o", out, DefaultHost)
	if _, err := o.goCmd(ctx, args...); err != nil {
		return "", err
	}
	return abi, nil
}

// BuildModule builds the module in moduleDir (modules/ban, relative to the module root) as a
// plugin from its plugin/ shim: pluginDir/<name>/<name>.so stamped with the fingerprint, and
// the manifest beside it. The name is the directory's base name.
func BuildModule(ctx context.Context, o Options, moduleDir, pluginDir string) (*ext.Manifest, error) {
	return build(ctx, o, moduleDir, pluginDir, "")
}

// BuildMiddleware builds a server-tier middleware plugin (doc 13 §4) the way BuildModule
// builds a module: dir's plugin/ shim (which exports GopalABI and GopalMiddleware) into
// pluginDir/<name>/<name>.so, with a manifest of kind "middleware".
func BuildMiddleware(ctx context.Context, o Options, dir, pluginDir string) (*ext.Manifest, error) {
	return build(ctx, o, dir, pluginDir, ext.KindMiddleware)
}

func build(ctx context.Context, o Options, moduleDir, pluginDir, kind string) (*ext.Manifest, error) {
	if _, err := o.root(ctx); err != nil {
		return nil, err
	}
	abi, err := Fingerprint(ctx, o)
	if err != nil {
		return nil, err
	}
	name := filepath.Base(filepath.Clean(moduleDir))
	pluginDir, err = filepath.Abs(pluginDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(ext.ModuleDir(pluginDir, name), 0o755); err != nil {
		return nil, err
	}
	pkg := "./" + filepath.ToSlash(filepath.Join(filepath.Clean(moduleDir), "plugin"))
	args := append([]string{"build", "-buildmode=plugin"}, o.flags()...)
	args = append(args, "-ldflags", "-X main.GopalABI="+abi, "-o", ext.PluginPath(pluginDir, name), pkg)
	if _, err := o.goCmd(ctx, args...); err != nil {
		return nil, err
	}
	env, err := o.goCmd(ctx, "env", "GOVERSION", "GOOS", "GOARCH")
	if err != nil {
		return nil, err
	}
	e := strings.Fields(string(env))
	version := o.Version
	if version == "" {
		version = "dev"
	}
	m := &ext.Manifest{
		Name: name, Kind: kind, Version: version, DrupalEquivalent: name + "@" + sdk.DrupalVersion,
		ABI: abi, SDKAPI: sdk.APIVersion, Go: e[0], GOOS: e[1], GOARCH: e[2], Dependencies: []string{},
	}
	if kind == ext.KindMiddleware {
		m.DrupalEquivalent = "" // server-tier middleware has no Drupal counterpart
	}
	if err := m.Write(ext.ManifestPath(pluginDir, name)); err != nil {
		return nil, err
	}
	return m, nil
}

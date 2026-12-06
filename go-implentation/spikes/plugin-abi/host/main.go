// Command host is the Spike A host: a loader with the doc 03 §5 manifest checks,
// kernel snapshots swapped through atomic.Pointer, a scenario runner and a server
// that restarts gracefully by handing its listening socket to a new process.
//
//	host scenario <v1-dir> <v2-dir>      in-process checks E1, E3, E4, E5
//	host load <dir> <module>...          checked load, then call alpha.greet_all
//	host open-raw <so>...                plugin.Open with no checks (shows Go's own errors)
//	host call <dir> <controller> <arg>   checked load of alpha+beta, then call a controller
//	host same-path <v1-dir> <v2-dir>     replace an opened .so at the same path, then open it again
//	host serve <modules-link> <addr>     HTTP server; SIGHUP = graceful restart
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"plugin"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/spikes/pluginabi/sdk"
)

// hostABI is stamped by build.sh: -ldflags "-X main.hostABI=sha256:…".
var hostABI = "unset"

type manifest struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	ABI     string `json:"abi"`
	Go      string `json:"go"`
	GOOS    string `json:"goos"`
	GOARCH  string `json:"goarch"`
}

type loaded struct {
	path    string
	plugin  *plugin.Plugin
	factory func() sdk.Module
}

// loader keeps the process-wide table of opened plugins (doc 03 §5 step 7).
type loader struct {
	mu      sync.Mutex
	handles map[string]*loaded
}

var errRefused = errors.New("refused before plugin.Open")

func (l *loader) load(dir, name string) (*loaded, error) {
	so := filepath.Join(dir, name+".so")
	// Steps 1–2: manifest and fingerprint, before plugin.Open.
	raw, err := os.ReadFile(filepath.Join(dir, name+".module.json"))
	if err != nil {
		return nil, fmt.Errorf("%s: %w: no manifest: %v", name, errRefused, err)
	}
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("%s: %w: bad manifest: %v", name, errRefused, err)
	}
	if m.GOOS != runtime.GOOS || m.GOARCH != runtime.GOARCH || m.Go != runtime.Version() {
		return nil, fmt.Errorf("%s: %w: built for %s/%s with %s, host is %s/%s with %s",
			name, errRefused, m.GOOS, m.GOARCH, m.Go, runtime.GOOS, runtime.GOARCH, runtime.Version())
	}
	if m.ABI != hostABI {
		return nil, fmt.Errorf("%s: %w: ABI %s does not match host ABI %s; rebuild the module against this host release",
			name, errRefused, short(m.ABI), short(hostABI))
	}
	// Step 4.
	p, err := plugin.Open(so)
	if err != nil {
		return nil, fmt.Errorf("%s: plugin.Open: %w", name, err)
	}
	// Step 5: the stamp inside the .so must match too (catches a stale manifest).
	sym, err := p.Lookup("GopalABI")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if abi := *sym.(*string); abi != hostABI {
		return nil, fmt.Errorf("%s: opened, but its stamped ABI %s does not match host ABI %s (stale manifest); the code is now mapped and cannot be unloaded",
			name, short(abi), short(hostABI))
	}
	// Step 6.
	sym, err = p.Lookup("GopalModule")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	f, ok := sym.(func() sdk.Module)
	if !ok {
		return nil, fmt.Errorf("%s: GopalModule has type %T", name, sym)
	}
	h := &loaded{path: so, plugin: p, factory: f}
	l.mu.Lock()
	l.handles[so] = h
	l.mu.Unlock()
	return h, nil
}

func short(s string) string {
	if len(s) > 19 {
		return s[:19] + "…"
	}
	return s
}

// site holds the current snapshot. Requests pin a snapshot for their whole lifetime.
type site struct {
	ld   *loader
	dir  string
	gen  int
	snap atomic.Pointer[sdk.Kernel]
}

func (s *site) enable(names ...string) error {
	var mods []sdk.Module
	for _, n := range names {
		h, err := s.ld.load(s.dir, n)
		if err != nil {
			return err
		}
		mods = append(mods, h.factory())
	}
	s.gen++
	k, err := sdk.Build(s.gen, mods)
	if err != nil {
		return err
	}
	s.snap.Store(k)
	return nil
}

func (s *site) call(name, arg string) (string, error) {
	return s.snap.Load().Call(context.Background(), name, arg)
}

func newSite(dir string) *site {
	return &site{ld: &loader{handles: map[string]*loaded{}}, dir: dir}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: host scenario|load|open-raw|call|serve …")
		os.Exit(2)
	}
	args := os.Args[2:]
	switch os.Args[1] {
	case "scenario":
		os.Exit(scenario(args[0], args[1]))
	case "load":
		s := newSite(args[0])
		if err := s.enable(args[1:]...); err != nil {
			fmt.Println("LOAD-ERROR:", err)
			os.Exit(1)
		}
		out, err := s.call("alpha.greet_all", "world")
		fmt.Println("OK:", out, err)
	case "open-raw":
		for _, so := range args {
			_, err := plugin.Open(so)
			fmt.Printf("open-raw %s: err=%v\n", filepath.Base(so), err)
		}
	case "call":
		s := newSite(args[0])
		if err := s.enable("alpha", "beta"); err != nil {
			fmt.Println("LOAD-ERROR:", err)
			os.Exit(1)
		}
		out, err := s.call(args[1], args[2])
		fmt.Println("RESULT:", out, err)
	case "same-path":
		samePath(args[0], args[1])
	case "serve":
		serve(args[0], args[1])
	default:
		fmt.Fprintln(os.Stderr, "unknown command", os.Args[1])
		os.Exit(2)
	}
}

// ---------------------------------------------------------------- scenario

type checker struct{ failed int }

func (c *checker) check(id string, ok bool, what, detail string) {
	status := "PASS"
	if !ok {
		status = "FAIL"
		c.failed++
	}
	fmt.Printf("%s %-4s %s\n      %s\n", status, id, what, detail)
}

func scenario(v1, v2 string) int {
	c := &checker{}
	s := newSite(v1)

	// E1: two plugins sharing alpha/api; a service created in one plugin used through an interface in the other.
	err := s.enable("alpha", "beta")
	out, _ := s.call("alpha.greet_all", "world")
	c.check("E1a", err == nil && strings.Contains(out, "alpha says hello world") && strings.Contains(out, "beta(v1) greets world; alpha counter=1"),
		"host + alpha.so + beta.so; beta implements alpha's hook and uses alpha's service via alpha/api", out)
	out2, _ := s.call("alpha.greet_all", "again")
	c.check("E1b", strings.Contains(out2, "alpha counter=2"), "the service instance is shared across the plugin boundary", out2)

	// E3: panics inside plugin code are recovered at host→module call sites.
	out, err = s.call("alpha.greet_all", "panic")
	c.check("E3a", err == nil && strings.Contains(out, "alpha says hello panic") && strings.Contains(out, "module beta panicked in hook greeting"),
		"a panicking hook implementation is recovered; the other implementations still run", out)
	_, err = s.call("beta.panic", "")
	var pe *sdk.PanicError
	c.check("E3b", errors.As(err, &pe) && pe.Module == "beta", "a panicking controller becomes a *sdk.PanicError naming the module", fmt.Sprint(err))
	out, _ = s.call("alpha.greet_all", "after-panics")
	c.check("E3c", strings.Contains(out, "beta(v1) greets after-panics"), "the process and both modules keep working after recovered panics", out)

	// E4: disable and re-enable with no restart; in-flight requests keep their snapshot.
	pinned := s.snap.Load()
	betaHandle := s.ld.handles[filepath.Join(v1, "beta.so")].plugin
	err = s.enable("alpha")
	out, _ = s.call("alpha.greet_all", "x")
	c.check("E4a", err == nil && !strings.Contains(out, "beta"), "disable beta: new snapshot without beta", fmt.Sprintf("gen=%d modules=%v out=%q", s.snap.Load().Generation, s.snap.Load().Modules, out))
	outOld, _ := pinned.Call(context.Background(), "alpha.greet_all", "pinned")
	c.check("E4b", strings.Contains(outOld, "beta(v1) greets pinned"), "a request pinned to the old snapshot still sees beta", outOld)
	err = s.enable("alpha", "beta")
	out, _ = s.call("alpha.greet_all", "y")
	same := s.ld.handles[filepath.Join(v1, "beta.so")].plugin == betaHandle
	c.check("E4c", err == nil && same && strings.Contains(out, "beta(v1) greets y; alpha counter=1"),
		"re-enable beta: plugin.Open returns the same handle; fresh snapshot gets fresh services", fmt.Sprintf("same handle=%v out=%q", same, out))

	// E5: in-process upgrade attempts (doc 03 §1 says these need a restart).
	tmp, _ := os.MkdirTemp("", "spike-e5-")
	defer os.RemoveAll(tmp)
	copyFile(filepath.Join(v1, "beta.so"), filepath.Join(tmp, "beta.so"))
	_, err = plugin.Open(filepath.Join(tmp, "beta.so"))
	c.check("E5a", err != nil && strings.Contains(err.Error(), "plugin already loaded"),
		"a byte-identical copy of an already-loaded .so at another path: plugin.Open fails", fmt.Sprint(err))
	_, err = plugin.Open(filepath.Join(v2, "beta.so"))
	c.check("E5b", err != nil, "rebuilt .so at a DIFFERENT path: plugin.Open fails", fmt.Sprint(err))
	out, _ = s.call("alpha.greet_all", "after-failed-open")
	c.check("E5c", strings.Contains(out, "beta(v1) greets after-failed-open"), "the process keeps working after the failed open", out)

	fmt.Printf("\n%d check(s) failed\n", c.failed)
	if c.failed > 0 {
		return 1
	}
	return 0
}

// samePath opens v1's beta.so, atomically replaces the file with v2's build at the
// same path, and opens it again. Run it in a fresh process.
func samePath(v1, v2 string) {
	tmp, _ := os.MkdirTemp("", "spike-samepath-")
	defer os.RemoveAll(tmp)
	so := filepath.Join(tmp, "beta.so")
	copyFile(filepath.Join(v1, "beta.so"), so)
	p1, err1 := plugin.Open(so)
	ver1 := versionOf(p1)
	copyFile(filepath.Join(v2, "beta.so"), so+".new")
	os.Rename(so+".new", so)
	p2, err2 := plugin.Open(so)
	fmt.Printf("first open: version=%s err=%v; after replacing the file: same handle=%v version=%s err=%v\n",
		ver1, err1, p1 == p2, versionOf(p2), err2)
}

func versionOf(p *plugin.Plugin) string {
	if p == nil {
		return "<nil>"
	}
	sym, err := p.Lookup("GopalModule")
	if err != nil {
		return err.Error()
	}
	k, err := sdk.Build(0, []sdk.Module{sym.(func() sdk.Module)()})
	if err != nil {
		return err.Error()
	}
	v, err := k.Call(context.Background(), "beta.version", "")
	if err != nil {
		return err.Error()
	}
	return v
}

func copyFile(src, dst string) {
	b, err := os.ReadFile(src)
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(dst, b, 0o755); err != nil {
		panic(err)
	}
}

// ---------------------------------------------------------------- serve

// serve runs an HTTP server on the modules release that <link> points to.
// SIGHUP starts a new process that inherits the listening socket (fd 3) and loads
// whatever release <link> points to now. Once the child reports ready on fd 4, this
// process stops accepting and drains its in-flight requests. If the child fails, this
// process keeps serving.
func serve(link, addr string) {
	var ln net.Listener
	var err error
	if os.Getenv("SPIKE_LISTEN_FD") == "3" {
		ln, err = net.FileListener(os.NewFile(3, "listener"))
	} else {
		ln, err = net.Listen("tcp", addr)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "listen:", err)
		os.Exit(1)
	}
	dir, err := filepath.EvalSymlinks(link)
	if err != nil {
		fmt.Fprintln(os.Stderr, "resolve release:", err)
		os.Exit(1)
	}
	s := newSite(dir)
	if err := s.enable("alpha", "beta"); err != nil {
		fmt.Fprintf(os.Stderr, "[pid %d] cannot boot release %s: %v\n", os.Getpid(), filepath.Base(dir), err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	handle := func(path, controller string) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			k := s.snap.Load() // pin the snapshot for this request
			out, err := k.Call(r.Context(), controller, r.URL.Query().Get("arg"))
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			fmt.Fprintf(w, "pid=%d %s\n", os.Getpid(), out)
		})
	}
	handle("/version", "beta.version")
	handle("/slow", "beta.slow")
	handle("/greet", "alpha.greet_all")
	srv := &http.Server{Handler: mux}
	go srv.Serve(ln)

	fmt.Fprintf(os.Stderr, "[pid %d] serving release %s on %s\n", os.Getpid(), filepath.Base(dir), ln.Addr())
	os.WriteFile(link+".pid", []byte(fmt.Sprint(os.Getpid())), 0o644)
	if os.Getenv("SPIKE_READY_FD") == "4" {
		ready := os.NewFile(4, "ready")
		ready.Write([]byte("ready"))
		ready.Close()
	}

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT)
	for sig := range sigs {
		if sig == syscall.SIGHUP {
			if err := handOver(ln, link, addr); err != nil {
				fmt.Fprintf(os.Stderr, "[pid %d] restart failed, still serving: %v\n", os.Getpid(), err)
				continue
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		err := srv.Shutdown(ctx) // stops accepting, waits for in-flight requests
		cancel()
		fmt.Fprintf(os.Stderr, "[pid %d] drained and exiting (shutdown err=%v)\n", os.Getpid(), err)
		os.Exit(0)
	}
}

func handOver(ln net.Listener, link, addr string) error {
	lf, err := ln.(*net.TCPListener).File()
	if err != nil {
		return err
	}
	defer lf.Close()
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer r.Close()
	exe, _ := os.Executable()
	cmd := exec.Command(exe, "serve", link, addr)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.ExtraFiles = []*os.File{lf, w}
	cmd.Env = append(os.Environ(), "SPIKE_LISTEN_FD=3", "SPIKE_READY_FD=4")
	if err := cmd.Start(); err != nil {
		w.Close()
		return err
	}
	w.Close()
	done := make(chan error, 1)
	go func() {
		buf := make([]byte, 5)
		n, err := r.Read(buf)
		if err == nil && string(buf[:n]) != "ready" {
			err = fmt.Errorf("unexpected %q", buf[:n])
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			cmd.Process.Kill()
			cmd.Wait()
			return fmt.Errorf("new process did not become ready: %w", err)
		}
		go cmd.Wait()
		return nil
	case <-time.After(30 * time.Second):
		cmd.Process.Kill()
		return errors.New("new process timed out")
	}
}

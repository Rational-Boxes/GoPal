// Package server is Gopal's server tier (doc 13): the process-wide http.Handler chain in
// front of the sites. It runs the built-in middleware (recover, request_id, real_ip,
// access_log, metrics, health, max_body, timeout, compression), the optional middleware
// plugins named in gopal.server.yaml, the site.resolver (the built-in singlesite unless a
// plugin such as multisite provides one), and dispatches to the resolved site, whose own
// site tier (Drupal's http_middleware priorities, internal/site/middleware.go) and kernel
// run next:
//
//	net/http ─► server tier: edge ─► security ─► resolve ─► dispatch ─► site tier ─► kernel
//
// It has no Drupal counterpart: in Drupal the web server and settings.php do this part.
package server

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/metrics"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// Options configure a Server.
type Options struct {
	// Config is the parsed gopal.server.yaml; nil is the defaults.
	Config *Config
	// ConfigPath is re-read by Reload ("" keeps Config).
	ConfigPath string
	// Sites are the sites the host runs (for singlesite: exactly one).
	Sites mw.SiteDirectory
	// Logger is the server's logger (slog.Default when nil). AccessLog is where access_log
	// writes (os.Stderr when nil).
	Logger    *slog.Logger
	AccessLog io.Writer
	// Metrics, when set, is the collector to use whatever the chain requires (tests);
	// otherwise the chain gets an in-memory collector when a middleware requires
	// mw.CapMetrics, and the no-op one when none does.
	Metrics mw.Metrics
	// Info describes the host to the middleware (version, ABI, node ID). HostABI is the ABI
	// fingerprint middleware plugins must have (internal/buildinfo.ABI).
	Info mw.ServerInfo
}

// Server is the server tier. It is an http.Handler; Reload swaps its chain.
type Server struct {
	opts    Options
	logger  *slog.Logger
	cfg     *Config
	cur     atomic.Pointer[chain]
	reload  sync.Mutex
	closing atomic.Bool

	regOnce sync.Once
	reg     *metrics.Registry
}

// New compiles the server tier from opts (doc 13 §3) and starts its middleware.
func New(ctx context.Context, opts Options) (*Server, error) {
	s := &Server{opts: opts, logger: opts.Logger, cfg: opts.Config}
	if s.logger == nil {
		s.logger = slog.Default()
	}
	if s.cfg == nil {
		s.cfg = &Config{Source: "defaults"}
	}
	if opts.Sites == nil {
		return nil, errors.New("server: no sites")
	}
	c, err := s.compile(ctx, s.cfg, nil)
	if err != nil {
		return nil, err
	}
	s.cur.Store(c)
	return s, nil
}

// Plan is the chain opts.Config would compile to, outermost first, without building or
// starting anything (gopal mw:list). Plugins named in the configuration are loaded.
func Plan(opts Options) ([]Entry, error) {
	s := &Server{opts: opts, logger: cmp.Or(opts.Logger, slog.Default()), cfg: opts.Config}
	if s.cfg == nil {
		s.cfg = &Config{Source: "defaults"}
	}
	entries, err := s.plan(s.cfg)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, len(entries))
	for i, e := range entries {
		out[i] = *e
	}
	return out, nil
}

// Config is the configuration in use.
func (s *Server) Config() *Config { return s.cfg }

// Entries is the effective chain, outermost first (gopal mw:list).
func (s *Server) Entries() []Entry {
	c := s.cur.Load()
	out := make([]Entry, len(c.entries))
	for i, e := range c.entries {
		out[i] = *e
	}
	return out
}

// Metrics is the chain's collector (mw.Noop when collection is off).
func (s *Server) Metrics() mw.Metrics { return s.cur.Load().metrics }

// ServeHTTP runs the request through the current chain. A request that starts during a
// reload finishes on the chain it started on.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var c *chain
	for {
		c = s.cur.Load()
		if c.acquire() {
			break
		}
	}
	defer c.release()
	ctx := mw.WithMetrics(mw.Begin(r.Context()), c.metrics)
	c.handler.ServeHTTP(w, r.WithContext(ctx))
}

// Reload re-reads the configuration (ConfigPath), builds the new chain, swaps it in, lets
// the requests on the old chain finish, then stops the old instances that were not kept
// (doc 13 §3 step 5). On error the current chain stays.
func (s *Server) Reload(ctx context.Context) error {
	s.reload.Lock()
	defer s.reload.Unlock()
	cfg := s.cfg
	if s.opts.ConfigPath != "" {
		var err error
		if cfg, err = LoadConfig(s.opts.ConfigPath); err != nil {
			return err
		}
	}
	old := s.cur.Load()
	c, err := s.compile(ctx, cfg, old)
	if err != nil {
		return err
	}
	s.cfg = cfg
	s.cur.Store(c)
	old.retire()
	select {
	case <-old.drained:
	case <-ctx.Done():
		return fmt.Errorf("server: reload: old chain not drained: %w", ctx.Err())
	}
	kept := map[string]bool{}
	for _, e := range c.entries {
		if e.reused {
			kept[e.Def.ID] = true
		}
	}
	var stale []*Entry
	for _, e := range old.entries {
		if !kept[e.Def.ID] {
			stale = append(stale, e)
		}
	}
	stopAll(ctx, s.logger, stale, false)
	return nil
}

// BeginShutdown makes /_gopal/ready report 503, before the listeners close.
func (s *Server) BeginShutdown() { s.closing.Store(true) }

// Stop stops the chain's middleware; call it after the HTTP servers have shut down.
func (s *Server) Stop(ctx context.Context) {
	s.closing.Store(true)
	stopAll(ctx, s.logger, s.cur.Load().entries, false)
}

func (s *Server) registry() *metrics.Registry {
	s.regOnce.Do(func() { s.reg = metrics.New() })
	return s.reg
}

func (s *Server) info() mw.ServerInfo {
	i := s.opts.Info
	i.PluginPaths = s.cfg.PluginPaths
	return i
}

// pluginDefinitions are plugin name's definitions: compiled in first (the static-link
// fallback, doc 03 §8), then each plugin_paths directory.
func (s *Server) pluginDefinitions(cfg *Config, name string) ([]mw.Definition, string, error) {
	if f := ext.StaticMiddleware(name); f != nil {
		return f(), "plugin " + name + " (compiled in)", nil
	}
	if len(cfg.PluginPaths) == 0 {
		return nil, "", fmt.Errorf("plugin %s is not compiled in, and gopal.server.yaml has no plugin_paths", name)
	}
	var errs []error
	for _, dir := range cfg.PluginPaths {
		if _, err := os.Stat(ext.PluginPath(dir, name)); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", dir, err))
			continue
		}
		f, so, err := ext.LoadMiddleware(dir, name, s.opts.Info.ABI)
		if err != nil {
			return nil, "", err
		}
		return f(), "plugin " + name + " (" + filepath.Base(so) + " from " + filepath.Dir(so) + ")", nil
	}
	return nil, "", fmt.Errorf("plugin %s is not compiled in nor in plugin_paths: %w", name, errors.Join(errs...))
}

// SingleSite is the site directory of a host that runs one site (singlesite's).
type SingleSite struct {
	SiteID  string
	Handler http.Handler
	// Patterns are the site's trusted_host_patterns.
	Patterns []string
}

func (s *SingleSite) ID() string                    { return s.SiteID }
func (s *SingleSite) BasePath() string              { return "" }
func (s *SingleSite) Kernel() http.Handler          { return s.Handler }
func (s *SingleSite) TrustedHostPatterns() []string { return s.Patterns }

// Sites implements mw.SiteDirectory.
func (s *SingleSite) Sites() []mw.SiteHandle { return []mw.SiteHandle{s} }

// Site implements mw.SiteDirectory.
func (s *SingleSite) Site(id string) mw.SiteHandle {
	if id == s.SiteID {
		return s
	}
	return nil
}

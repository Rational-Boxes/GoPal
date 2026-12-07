package server

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/Rational-Boxes/GoPal/go-implentation/internal/metrics"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// Entry is one middleware of a compiled chain, with what placed it there (gopal mw:list).
type Entry struct {
	Def mw.Definition
	// Source is "built-in" or "plugin NAME (compiled in)" / "plugin NAME (FILE)".
	Source string
	// ConfigSource is the configuration file, or "default".
	ConfigSource string
	// Matcher describes the match: block ("" for every request).
	Matcher string
	// Placed explains the position: the phase, an ordering constraint, or the priority.
	Placed string

	cfg     any
	match   mw.Matcher
	inst    mw.Middleware
	reused  bool
	started bool
}

// chain is an immutable compiled server tier, with its in-flight request count for the
// drain on reload (doc 13 §3 step 5).
type chain struct {
	entries []*Entry
	handler http.Handler
	metrics mw.Metrics

	mu       sync.Mutex
	inflight int
	retired  bool
	drained  chan struct{}
}

func (c *chain) acquire() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.retired {
		return false
	}
	c.inflight++
	return true
}

func (c *chain) release() {
	c.mu.Lock()
	c.inflight--
	if c.retired && c.inflight == 0 {
		close(c.drained)
	}
	c.mu.Unlock()
}

// retire stops new requests from entering; drained closes when the last one leaves.
func (c *chain) retire() {
	c.mu.Lock()
	c.retired = true
	if c.inflight == 0 {
		close(c.drained)
	}
	c.mu.Unlock()
}

// candidate is a definition with its block, before ordering.
type candidate struct {
	def    mw.Definition
	block  *Block
	source string
}

// collect gathers the definitions (doc 13 §3 step 1): the built-ins, minus disabled ones,
// and the plugins' middleware named in the configuration. singlesite is kept only when no
// other middleware provides site.resolver.
func (s *Server) collect(cfg *Config) ([]candidate, error) {
	var out []candidate
	seen := map[string]string{}
	builtins := s.builtins()
	builtinIDs := map[string]bool{}
	for _, d := range builtins {
		builtinIDs[d.ID] = true
	}
	for _, d := range builtins {
		b := cfg.Middleware[d.ID]
		if b != nil && b.Plugin != "" {
			return nil, fmt.Errorf("middleware %s: %s is a built-in middleware; a plugin's middleware needs its own ID", d.ID, d.ID)
		}
		if b != nil && !b.Enabled || b == nil && d.DisabledByDefault {
			continue
		}
		out = append(out, candidate{def: d, block: b, source: "built-in"})
		seen[d.ID] = "built-in"
	}
	for _, id := range cfg.blockIDs() {
		b := cfg.Middleware[id]
		if builtinIDs[id] {
			continue
		}
		if b.Plugin == "" {
			return nil, fmt.Errorf("middleware %s: not a built-in middleware, and its block names no plugin (plugin: NAME)", id)
		}
		if !b.Enabled {
			continue
		}
		defs, source, err := s.pluginDefinitions(cfg, b.Plugin)
		if err != nil {
			return nil, fmt.Errorf("middleware %s: %w", id, err)
		}
		i := slices.IndexFunc(defs, func(d mw.Definition) bool { return d.ID == id })
		if i < 0 {
			ids := make([]string, len(defs))
			for j, d := range defs {
				ids[j] = d.ID
			}
			return nil, fmt.Errorf("middleware %s: plugin %s does not define it (it defines %v)", id, b.Plugin, ids)
		}
		if prev, dup := seen[id]; dup {
			return nil, fmt.Errorf("middleware %s is defined twice (%s and %s)", id, prev, source)
		}
		seen[id] = source
		out = append(out, candidate{def: defs[i], block: b, source: source})
	}
	// site.resolver is exclusive and mandatory: singlesite is the default provider.
	resolvers := 0
	for _, c := range out {
		if c.def.ID != singlesiteID && slices.Contains(c.def.Provides, mw.CapSiteResolver) {
			resolvers++
		}
	}
	if resolvers > 0 {
		if b := cfg.Middleware[singlesiteID]; b != nil && b.Enabled && b.Config != nil {
			return nil, fmt.Errorf("middleware %s is configured, but another middleware provides %s", singlesiteID, mw.CapSiteResolver)
		}
		out = slices.DeleteFunc(out, func(c candidate) bool { return c.def.ID == singlesiteID })
	}
	return out, nil
}

// plan is doc 13 §3 steps 1–3: the definitions collected, their configs decoded and
// validated, the capabilities checked, and the chain ordered. Nothing is built.
func (s *Server) plan(cfg *Config) ([]*Entry, error) {
	cands, err := s.collect(cfg)
	if err != nil {
		return nil, err
	}
	entries := make([]*Entry, 0, len(cands))
	for _, c := range cands {
		d := c.def
		if d.Tier != mw.TierServer {
			return nil, fmt.Errorf("middleware %s is a %s-tier middleware; gopal.server.yaml configures the server tier", d.ID, d.Tier)
		}
		if !slices.Contains(mw.Phases, d.Phase) {
			return nil, fmt.Errorf("middleware %s: unknown phase %q (want one of %v)", d.ID, d.Phase, mw.Phases)
		}
		if d.New == nil {
			return nil, fmt.Errorf("middleware %s has no New function", d.ID)
		}
		e := &Entry{Def: d, Source: c.source, ConfigSource: "default", match: d.Match}
		var raw *yaml.Node
		if c.block != nil {
			raw, e.ConfigSource = c.block.Config, cfg.Source
		}
		if e.cfg, err = decodeConfig(d, raw); err != nil {
			return nil, err
		}
		if c.block != nil && c.block.Match != nil {
			if e.match, err = c.block.Match.Matcher(); err != nil {
				return nil, fmt.Errorf("middleware %s: %w", d.ID, err)
			}
			e.Matcher = describeMatch(c.block.Match)
		} else if d.Match != nil {
			e.Matcher = "(set by the middleware)"
		}
		entries = append(entries, e)
	}
	if err := validateCapabilities(entries, false); err != nil {
		return nil, err
	}
	if entries, err = order(entries); err != nil {
		return nil, err
	}
	if err := validateCapabilities(entries, true); err != nil {
		return nil, err
	}
	return entries, nil
}

// compile builds a chain from the configuration (doc 13 §3 steps 1–4). Instances of old
// that implement Reconfigurer are kept and reconfigured.
func (s *Server) compile(ctx context.Context, cfg *Config, old *chain) (*chain, error) {
	entries, err := s.plan(cfg)
	if err != nil {
		return nil, err
	}

	// The collector: a real one when a middleware requires it, else a no-op.
	m := s.opts.Metrics
	if m == nil {
		m = mw.Noop
		for _, e := range entries {
			if slices.Contains(e.Def.Requires, mw.CapMetrics) {
				m = s.registry()
				break
			}
		}
	}

	c := &chain{entries: entries, metrics: m, drained: make(chan struct{})}
	var oldByID map[string]*Entry
	if old != nil {
		oldByID = map[string]*Entry{}
		for _, e := range old.entries {
			oldByID[e.Def.ID] = e
		}
	}
	for _, e := range entries {
		if prev := oldByID[e.Def.ID]; prev != nil && prev.Source == e.Source {
			if r, ok := prev.inst.(mw.Reconfigurer); ok {
				if !sameConfig(prev.cfg, e.cfg) {
					if err := r.Reconfigure(e.cfg); err != nil {
						stopAll(ctx, s.logger, entries, true)
						return nil, fmt.Errorf("middleware %s: reconfigure: %w", e.Def.ID, err)
					}
				}
				e.inst, e.reused, e.started = prev.inst, true, prev.started
				continue
			}
		}
		b := &buildContext{s: s, e: e, root: m, metrics: metrics.Namespaced(m, "gopal_mw_"+e.Def.ID)}
		inst, err := e.Def.New(b)
		if err == nil && inst == nil {
			err = errors.New("New returned no middleware")
		}
		if err != nil {
			stopAll(ctx, s.logger, entries, true)
			return nil, fmt.Errorf("middleware %s: %w", e.Def.ID, err)
		}
		e.inst = inst
		if st, ok := inst.(mw.Starter); ok {
			if err := st.Start(ctx); err != nil {
				stopAll(ctx, s.logger, entries, true)
				return nil, fmt.Errorf("middleware %s: start: %w", e.Def.ID, err)
			}
		}
		e.started = true
	}
	c.handler = s.compose(entries, m)
	return c, nil
}

// stopAll stops the started instances, innermost first; with keepReused, not those shared
// with the previous chain (a failed compile).
func stopAll(ctx context.Context, logger *slog.Logger, entries []*Entry, keepReused bool) {
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if e.inst == nil || !e.started || keepReused && e.reused {
			continue
		}
		if st, ok := e.inst.(mw.Stopper); ok {
			if err := st.Stop(ctx); err != nil {
				logger.Error("stopping middleware", "middleware", e.Def.ID, "error", err)
			}
		}
		e.started = false
	}
}

// validateCapabilities checks Exclusive (always) and Requires (once ordered: provided by a
// middleware earlier in the chain) (doc 13 §3 step 2).
func validateCapabilities(entries []*Entry, ordered bool) error {
	providers := map[mw.Capability][]string{}
	for _, e := range entries {
		for _, c := range e.Def.Provides {
			providers[c] = append(providers[c], e.Def.ID)
		}
	}
	exclusive := map[mw.Capability]bool{mw.CapSiteResolver: true}
	for _, e := range entries {
		for _, c := range e.Def.Exclusive {
			exclusive[c] = true
		}
	}
	for c := range exclusive {
		if p := providers[c]; len(p) > 1 {
			return fmt.Errorf("capability %s is exclusive, but %s all provide it; configure one", c, strings.Join(p, ", "))
		}
	}
	if len(providers[mw.CapSiteResolver]) == 0 {
		return fmt.Errorf("no middleware provides %s (enable singlesite or a resolver plugin such as multisite)", mw.CapSiteResolver)
	}
	if !ordered {
		return nil
	}
	have := map[mw.Capability]bool{}
	for _, e := range entries {
		for _, c := range e.Def.Requires {
			if !have[c] {
				if p := providers[c]; len(p) > 0 {
					return fmt.Errorf("middleware %s requires %s, which %s provides only after it in the chain; order it after them", e.Def.ID, c, strings.Join(p, ", "))
				}
				return fmt.Errorf("middleware %s requires %s, which no configured middleware provides", e.Def.ID, c)
			}
		}
		for _, c := range e.Def.Provides {
			have[c] = true
		}
	}
	return nil
}

// order sorts by phase, then a topological sort on Before/After, then priority
// (descending), then ID (doc 13 §3 step 3).
func order(entries []*Entry) ([]*Entry, error) {
	phaseOf := func(p mw.Phase) int { return slices.Index(mw.Phases, p) }
	byID := map[string]*Entry{}
	for _, e := range entries {
		byID[e.Def.ID] = e
	}
	// edges[a] = b: a must be outer to (before) b.
	type edge struct{ from, to, why string }
	var edges []edge
	for _, e := range entries {
		for _, b := range e.Def.Before {
			if byID[b] != nil {
				edges = append(edges, edge{e.Def.ID, b, e.Def.ID + " is declared before " + b})
			}
		}
		for _, a := range e.Def.After {
			if byID[a] != nil {
				edges = append(edges, edge{a, e.Def.ID, e.Def.ID + " is declared after " + a})
			}
		}
	}
	for _, ed := range edges {
		pf, pt := phaseOf(byID[ed.from].Def.Phase), phaseOf(byID[ed.to].Def.Phase)
		if pf > pt {
			return nil, fmt.Errorf("ordering contradiction: %s, but %s is in phase %s and %s in phase %s, which runs earlier",
				ed.why, ed.from, byID[ed.from].Def.Phase, ed.to, byID[ed.to].Def.Phase)
		}
	}
	less := func(a, b *Entry) int {
		if c := cmp.Compare(phaseOf(a.Def.Phase), phaseOf(b.Def.Phase)); c != 0 {
			return c
		}
		if c := cmp.Compare(b.Def.Priority, a.Def.Priority); c != 0 {
			return c
		}
		return cmp.Compare(a.Def.ID, b.Def.ID)
	}
	indeg := map[string]int{}
	out := map[string][]edge{}
	for _, ed := range edges {
		indeg[ed.to]++
		out[ed.from] = append(out[ed.from], ed)
	}
	constrained := map[string]string{}
	ready := []*Entry{}
	for _, e := range entries {
		if indeg[e.Def.ID] == 0 {
			ready = append(ready, e)
		}
	}
	sorted := make([]*Entry, 0, len(entries))
	for len(ready) > 0 {
		slices.SortFunc(ready, less)
		e := ready[0]
		ready = ready[1:]
		sorted = append(sorted, e)
		for _, ed := range out[e.Def.ID] {
			constrained[ed.to] = ed.why
			if indeg[ed.to]--; indeg[ed.to] == 0 {
				ready = append(ready, byID[ed.to])
			}
		}
	}
	if len(sorted) != len(entries) {
		var cyc []string
		for _, e := range entries {
			if indeg[e.Def.ID] > 0 {
				cyc = append(cyc, e.Def.ID)
			}
		}
		slices.Sort(cyc)
		var why []string
		for _, ed := range edges {
			if indeg[ed.to] > 0 && indeg[ed.from] > 0 {
				why = append(why, ed.why)
			}
		}
		return nil, fmt.Errorf("ordering cycle between %s: %s", strings.Join(cyc, ", "), strings.Join(why, "; "))
	}
	for _, e := range sorted {
		if why := constrained[e.Def.ID]; why != "" {
			e.Placed = fmt.Sprintf("phase %s, constraint: %s", e.Def.Phase, why)
		} else {
			e.Placed = fmt.Sprintf("phase %s, priority %d", e.Def.Phase, e.Def.Priority)
		}
	}
	return sorted, nil
}

// compose wraps the dispatcher in the entries, the first outermost (doc 13 §3 step 4). A
// matcher bypasses its middleware for other requests. With a collector, every middleware
// records its own duration (without the handlers inside it) and its short circuits.
func (s *Server) compose(entries []*Entry, m mw.Metrics) http.Handler {
	var h http.Handler = http.HandlerFunc(dispatch)
	timed := !mw.IsNoop(m)
	var dur mw.Histogram
	var short mw.Counter
	if timed {
		dur = m.Histogram("gopal_middleware_duration_seconds", "Time spent in a server-tier middleware, excluding the handlers it wraps.",
			[]float64{.00001, .00005, .0001, .0005, .001, .005, .01, .05, .1, .5, 1}, "middleware")
		short = m.Counter("gopal_middleware_short_circuits_total", "Requests a server-tier middleware answered without calling the next handler.", "middleware")
	}
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		next := h
		var wrapped http.Handler
		if timed {
			wrapped = timedWrap(e.Def.ID, e.inst, next, dur, short)
		} else {
			wrapped = e.inst.Wrap(next)
		}
		if e.match != nil {
			match, inner := e.match, wrapped
			wrapped = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if match.Match(r) {
					inner.ServeHTTP(w, r)
				} else {
					next.ServeHTTP(w, r)
				}
			})
		}
		h = wrapped
	}
	return h
}

type timingKey struct{ id string }

type timing struct {
	called bool
	inner  time.Duration
}

func timedWrap(id string, inst mw.Middleware, next http.Handler, dur mw.Histogram, short mw.Counter) http.Handler {
	key := timingKey{id}
	inner := inst.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t, _ := r.Context().Value(key).(*timing)
		start := time.Now()
		next.ServeHTTP(w, r)
		if t != nil {
			t.called = true
			t.inner += time.Since(start)
		}
	}))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := &timing{}
		start := time.Now()
		inner.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), key, t)))
		dur.Observe((time.Since(start) - t.inner).Seconds(), id)
		if !t.called {
			short.Add(1, id)
		}
	})
}

// dispatch is the end of the server tier (doc 13 §5.4): the resolved site's kernel, which
// runs its site tier. Without a site the request is misdirected.
func dispatch(w http.ResponseWriter, r *http.Request) {
	h := mw.Site(r.Context())
	if h == nil {
		mw.Fail(w, r, mw.Errorf(http.StatusMisdirectedRequest, "No site is configured for this host."))
		return
	}
	h.Kernel().ServeHTTP(w, r)
}

func describeMatch(m *mw.MatchConfig) string {
	var parts []string
	if len(m.Host) > 0 {
		parts = append(parts, "host="+strings.Join(m.Host, ","))
	}
	if len(m.PathPrefix) > 0 {
		parts = append(parts, "path_prefix="+strings.Join(m.PathPrefix, ","))
	}
	if len(m.Method) > 0 {
		parts = append(parts, "method="+strings.Join(m.Method, ","))
	}
	for _, k := range sortedKeys(m.Header) {
		parts = append(parts, "header "+k+"="+m.Header[k])
	}
	if len(m.Site) > 0 {
		parts = append(parts, "site="+strings.Join(m.Site, ","))
	}
	if m.Not != nil {
		parts = append(parts, "not("+describeMatch(m.Not)+")")
	}
	return strings.Join(parts, " ")
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// buildContext is mw.BuildContext for one entry.
type buildContext struct {
	s             *Server
	e             *Entry
	root, metrics mw.Metrics // root: the collector itself, for the built-ins' own names
}

func (b *buildContext) Config() any { return b.e.cfg }
func (b *buildContext) Logger() *slog.Logger {
	return b.s.logger.With("middleware", b.e.Def.ID)
}
func (b *buildContext) Metrics() mw.Metrics     { return b.metrics }
func (b *buildContext) Server() mw.ServerInfo   { return b.s.info() }
func (b *buildContext) Sites() mw.SiteDirectory { return b.s.opts.Sites }

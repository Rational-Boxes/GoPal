package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// The built-in server-tier middleware (doc 13 §4), and their places in the edge phase
// (higher is outer).
const (
	recoverID     = "recover"
	requestIDID   = "request_id"
	realIPID      = "real_ip"
	healthID      = "health"
	accessLogID   = "access_log"
	metricsID     = "metrics"
	maxBodyID     = "max_body"
	timeoutID     = "timeout"
	compressionID = "compression"
	singlesiteID  = "singlesite"
)

func (s *Server) builtins() []mw.Definition {
	return []mw.Definition{
		{ID: recoverID, Tier: mw.TierServer, Phase: mw.PhaseEdge, Priority: 1000, New: s.newRecover},
		{ID: requestIDID, Tier: mw.TierServer, Phase: mw.PhaseEdge, Priority: 900, Provides: []mw.Capability{mw.CapRequestID},
			ConfigType: &RequestIDConfig{Header: "X-Request-Id"}, New: newRequestID},
		{ID: realIPID, Tier: mw.TierServer, Phase: mw.PhaseEdge, Priority: 800, Provides: []mw.Capability{mw.CapClientIP},
			ConfigType: &RealIPConfig{Headers: defaultForwardedHeaders}, New: newRealIP},
		{ID: healthID, Tier: mw.TierServer, Phase: mw.PhaseEdge, Priority: 750, New: s.newHealth},
		{ID: accessLogID, Tier: mw.TierServer, Phase: mw.PhaseEdge, Priority: 700, Requires: []mw.Capability{mw.CapRequestID},
			ConfigType: &AccessLogConfig{Format: "text"}, New: s.newAccessLog},
		{ID: metricsID, Tier: mw.TierServer, Phase: mw.PhaseEdge, Priority: 600, Provides: []mw.Capability{mw.CapMetrics}, New: newMetrics},
		{ID: maxBodyID, Tier: mw.TierServer, Phase: mw.PhaseEdge, Priority: 500,
			ConfigType: &MaxBodyConfig{Limit: 32 << 20}, New: newMaxBody},
		{ID: timeoutID, Tier: mw.TierServer, Phase: mw.PhaseEdge, Priority: 400,
			ConfigType: &TimeoutConfig{Request: 60 * time.Second}, New: newTimeout},
		{ID: compressionID, Tier: mw.TierServer, Phase: mw.PhaseEdge, Priority: 300,
			ConfigType: &CompressionConfig{MinSize: 1024, Types: defaultCompressionTypes, Level: -1}, New: newCompression},
		{ID: singlesiteID, Tier: mw.TierServer, Phase: mw.PhaseResolve, Provides: []mw.Capability{mw.CapSiteResolver},
			ConfigType: &SingleSiteConfig{}, New: newSingleSite},
	}
}

// recover turns a panic into a 500 and logs it with the request ID and the stack.
func (s *Server) newRecover(b mw.BuildContext) (mw.Middleware, error) {
	logger := b.Logger()
	return mw.Func(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			iw := mw.Intercept(w, mw.Hooks{})
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				if v == http.ErrAbortHandler {
					panic(v)
				}
				logger.Error("panic serving request", "request_id", mw.RequestID(r.Context()), "method", r.Method, "path", r.URL.Path,
					"panic", fmt.Sprint(v), "stack", string(debug.Stack()))
				if iw.Status() == 0 {
					mw.Fail(iw, r, mw.Errorf(http.StatusInternalServerError, "The website encountered an unexpected error. Try again later."))
				}
			}()
			next.ServeHTTP(iw, r)
		})
	}), nil
}

// RequestIDConfig is request_id's configuration.
type RequestIDConfig struct {
	// Header carries the ID on the response (and, with TrustIncoming, on the request).
	Header string `yaml:"header"`
	// TrustIncoming keeps a well-formed ID the client (a proxy) sent.
	TrustIncoming bool `yaml:"trust_incoming"`
}

func (c *RequestIDConfig) Validate() error {
	if c.Header == "" {
		return fmt.Errorf("header is empty")
	}
	return nil
}

func newRequestID(b mw.BuildContext) (mw.Middleware, error) {
	cfg := b.Config().(*RequestIDConfig)
	header := http.CanonicalHeaderKey(cfg.Header)
	return mw.Func(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := ""
			if cfg.TrustIncoming {
				if in := r.Header.Get(header); validRequestID(in) {
					id = in
				}
			}
			if id == "" {
				var raw [12]byte
				_, _ = rand.Read(raw[:])
				id = hex.EncodeToString(raw[:])
			}
			w.Header().Set(header, id)
			next.ServeHTTP(w, r.WithContext(mw.WithRequestID(r.Context(), id)))
		})
	}), nil
}

func validRequestID(s string) bool {
	if s == "" || len(s) > 128 {
		return false
	}
	for _, c := range s {
		if c <= ' ' || c > '~' {
			return false
		}
	}
	return true
}

// AccessLogConfig is access_log's configuration.
type AccessLogConfig struct {
	// Format is "text" (slog's key=value) or "json".
	Format string `yaml:"format"`
}

func (c *AccessLogConfig) Validate() error {
	if c.Format != "text" && c.Format != "json" {
		return fmt.Errorf("format %q: want text or json", c.Format)
	}
	return nil
}

// access_log writes one line per request: the request ID, client, method, path, status,
// bytes, duration, and the site and route the request reached.
func (s *Server) newAccessLog(b mw.BuildContext) (mw.Middleware, error) {
	cfg := b.Config().(*AccessLogConfig)
	out := s.opts.AccessLog
	if out == nil {
		out = os.Stderr
	}
	var h slog.Handler
	if cfg.Format == "json" {
		h = slog.NewJSONHandler(out, nil)
	} else {
		h = slog.NewTextHandler(out, nil)
	}
	logger := slog.New(h)
	return mw.Func(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			iw := mw.Intercept(w, mw.Hooks{})
			defer func() {
				ctx := r.Context()
				site := ""
				if h := mw.Site(ctx); h != nil {
					site = h.ID()
				}
				status := iw.Status()
				if status == 0 {
					status = http.StatusOK
				}
				logger.LogAttrs(ctx, slog.LevelInfo, "request",
					slog.String("request_id", mw.RequestID(ctx)), slog.String("client_ip", mw.ClientIP(ctx)),
					slog.String("method", r.Method), slog.String("host", r.Host), slog.String("path", r.URL.RequestURI()),
					slog.Int("status", status), slog.Int64("bytes", iw.Written()), slog.Duration("duration", time.Since(start)),
					slog.String("site", site), slog.String("route", mw.Route(ctx)), slog.String("user_agent", r.UserAgent()))
			}()
			next.ServeHTTP(iw, r)
		})
	}), nil
}

// metrics records request counts and durations by site, route, method and status into the
// collector. It exports nothing (doc 13 §4); without a middleware that requires the
// collector it is a no-op and adds nothing to the chain.
func newMetrics(b mw.BuildContext) (mw.Middleware, error) {
	m := b.(*buildContext).root
	if mw.IsNoop(m) {
		return mw.Func(func(next http.Handler) http.Handler { return next }), nil
	}
	requests := m.Counter("gopal_http_requests_total", "HTTP requests served, by site, route, method and status.", "site", "route", "method", "status")
	duration := m.Histogram("gopal_http_request_duration_seconds", "HTTP request durations, by site, route and method.", nil, "site", "route", "method")
	inflight := m.Gauge("gopal_http_requests_in_flight", "HTTP requests being served.")
	return mw.Func(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			inflight.Add(1)
			iw := mw.Intercept(w, mw.Hooks{})
			defer func() {
				inflight.Add(-1)
				ctx := r.Context()
				site := ""
				if h := mw.Site(ctx); h != nil {
					site = h.ID()
				}
				status := iw.Status()
				if status == 0 {
					status = http.StatusOK
				}
				route := mw.Route(ctx)
				requests.Add(1, site, route, r.Method, strconv.Itoa(status))
				duration.Observe(time.Since(start).Seconds(), site, route, r.Method)
			}()
			next.ServeHTTP(iw, r)
		})
	}), nil
}

// Size is a byte count: an integer, or a number with a unit (KB, MB, GB; KiB, MiB, GiB).
type Size int64

// UnmarshalYAML reads a Size.
func (s *Size) UnmarshalYAML(n *yaml.Node) error {
	v, err := ParseSize(n.Value)
	if err != nil {
		return err
	}
	*s = Size(v)
	return nil
}

// ParseSize parses a Size.
func ParseSize(v string) (int64, error) {
	v = strings.TrimSpace(v)
	units := []struct {
		suffix string
		mult   int64
	}{{"KiB", 1 << 10}, {"MiB", 1 << 20}, {"GiB", 1 << 30}, {"KB", 1000}, {"MB", 1000 * 1000}, {"GB", 1000 * 1000 * 1000}, {"K", 1 << 10}, {"M", 1 << 20}, {"G", 1 << 30}, {"B", 1}}
	mult := int64(1)
	for _, u := range units {
		if strings.HasSuffix(v, u.suffix) {
			v, mult = strings.TrimSpace(strings.TrimSuffix(v, u.suffix)), u.mult
			break
		}
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("size %q: want a byte count such as 1048576 or 32MiB", v)
	}
	return n * mult, nil
}

// MaxBodyConfig is max_body's configuration.
type MaxBodyConfig struct {
	// Limit is the largest request body; 0 is no limit.
	Limit Size `yaml:"limit"`
}

// max_body refuses a request whose declared body is over the limit with 413, and cuts off
// a body that grows past it while being read.
func newMaxBody(b mw.BuildContext) (mw.Middleware, error) {
	limit := int64(b.Config().(*MaxBodyConfig).Limit)
	return mw.Func(func(next http.Handler) http.Handler {
		if limit <= 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > limit {
				mw.Fail(w, r, mw.Errorf(http.StatusRequestEntityTooLarge, "The request body is larger than %d bytes.", limit))
				return
			}
			if r.Body != nil && r.Body != http.NoBody {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}), nil
}

// TimeoutConfig is timeout's configuration.
type TimeoutConfig struct {
	// Request is the deadline of the request's context; 0 is none.
	Request time.Duration `yaml:"request"`
}

// timeout puts a deadline on the request's context, which database queries and outgoing
// requests honour. It does not buffer the response (http.TimeoutHandler would, and break
// streaming), so a handler that ignores its context is not cut off.
func newTimeout(b mw.BuildContext) (mw.Middleware, error) {
	d := b.Config().(*TimeoutConfig).Request
	return mw.Func(func(next http.Handler) http.Handler {
		if d <= 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}), nil
}

// health answers /_gopal/health (the HealthReporter middleware, aggregated) and
// /_gopal/ready (503 while shutting down). These paths never reach a site.
func (s *Server) newHealth(mw.BuildContext) (mw.Middleware, error) {
	return mw.Func(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/_gopal/health":
				checks := map[string]string{}
				for _, e := range s.cur.Load().entries {
					if hr, ok := e.inst.(mw.HealthReporter); ok {
						if err := hr.Health(r.Context()); err != nil {
							checks[e.Def.ID] = err.Error()
						}
					}
				}
				if len(checks) > 0 {
					writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "fail", "checks": checks})
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
			case "/_gopal/ready":
				if s.closing.Load() {
					writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "shutting down"})
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{"status": "ready"})
			default:
				next.ServeHTTP(w, r)
			}
		})
	}), nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

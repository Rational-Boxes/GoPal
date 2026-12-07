// Package testmw is a test-only server-tier middleware plugin (doc 13 §4). It proves the
// plugin contract end to end, compiled in (internal/server's tests) and as a .so
// (internal/server/plugintest): its config block is decoded and validated, it is ordered
// in the security phase, it requires request.id, it starts, reports health and stops, and
// it records a metric.
//
// It adds the configured header to every response and answers /_testmw itself.
package testmw

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// Config is testmw's configuration.
type Config struct {
	Header string `yaml:"header"`
	Value  string `yaml:"value"`
	// Unhealthy makes Health fail.
	Unhealthy bool `yaml:"unhealthy"`
}

// Validate refuses an empty header.
func (c *Config) Validate() error {
	if c.Header == "" {
		return errors.New("header is required")
	}
	return nil
}

// Definitions are the plugin's middleware (GopalMiddleware).
func Definitions() []mw.Definition {
	return []mw.Definition{{
		ID: "testmw", Tier: mw.TierServer, Phase: mw.PhaseSecurity, Priority: 10,
		Requires:   []mw.Capability{mw.CapRequestID},
		Provides:   []mw.Capability{"test.header"},
		ConfigType: &Config{Value: "on"},
		New: func(b mw.BuildContext) (mw.Middleware, error) {
			cfg := *b.Config().(*Config)
			m := &middleware{hits: b.Metrics().Counter("hits_total", "Requests testmw answered itself.")}
			m.cfg.Store(&cfg)
			return m, nil
		},
	}}
}

// Started and Stopped count lifecycle calls, for the tests.
var Started, Stopped atomic.Int32

type middleware struct {
	cfg  atomic.Pointer[Config]
	hits mw.Counter
}

func (m *middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg := m.cfg.Load()
		w.Header().Set(cfg.Header, cfg.Value)
		if r.URL.Path == "/_testmw" {
			m.hits.Add(1)
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("testmw " + mw.RequestID(r.Context())))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (m *middleware) Start(context.Context) error { Started.Add(1); return nil }
func (m *middleware) Stop(context.Context) error  { Stopped.Add(1); return nil }

// Reconfigure takes a new config without a rebuild.
func (m *middleware) Reconfigure(cfg any) error {
	c := *cfg.(*Config)
	m.cfg.Store(&c)
	return nil
}

func (m *middleware) Health(context.Context) error {
	if m.cfg.Load().Unhealthy {
		return errors.New("configured unhealthy")
	}
	return nil
}

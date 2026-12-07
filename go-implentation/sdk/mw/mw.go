// Package mw is the middleware contract (doc 13 §2): the shape of a middleware definition,
// its lifecycle, the request-scoped values the server tier sets, matchers, streaming-safe
// response interception, errors and the metrics collector interface.
//
// It has no Drupal counterpart. Drupal's http_middleware services (StackMiddleware) are
// the site tier; the server tier runs before a site is known (doc 13 §1).
//
// Like package sdk, every exported identifier here is part of the plugin ABI: a middleware
// plugin is built against it (doc 13 §4).
package mw

import (
	"context"
	"log/slog"
	"net/http"
)

// Tier is where a middleware runs: the process-wide server tier, before a site is known,
// or a site's own chain (doc 13 §1).
type Tier uint8

const (
	// TierServer is the server tier, configured in gopal.server.yaml.
	TierServer Tier = iota
	// TierSite is the site tier, the enabled modules' http_middleware (Drupal priorities).
	// (Doc 13 names the tiers Server and Site; Site is the request's site accessor here.)
	TierSite
)

func (t Tier) String() string {
	if t == TierSite {
		return "site"
	}
	return "server"
}

// Phase groups server-tier middleware; the phases run in this order: edge, security,
// resolve, dispatch. Site-tier middleware has the single phase "site".
type Phase string

const (
	PhaseEdge     Phase = "edge"
	PhaseSecurity Phase = "security"
	PhaseResolve  Phase = "resolve"
	PhaseDispatch Phase = "dispatch"
	PhaseSite     Phase = "site"
)

// Phases are the server tier's phases, outermost first.
var Phases = []Phase{PhaseEdge, PhaseSecurity, PhaseResolve, PhaseDispatch}

// Capability is something a middleware provides or requires, such as "client.ip".
type Capability string

// The capabilities of the built-in server-tier middleware.
const (
	// CapSiteResolver binds the request to a site (mw.Site). It is exclusive and
	// mandatory: without a configured provider the built-in singlesite is added.
	CapSiteResolver Capability = "site.resolver"
	CapRequestID    Capability = "request.id"
	CapClientIP     Capability = "client.ip"
	// CapMetrics is the metrics collector (the built-in metrics middleware). Requiring it
	// turns collection on: without a middleware that requires it, the collector is a no-op.
	CapMetrics Capability = "metrics"
)

// Definition describes a middleware; the framework builds instances from it (doc 13 §2).
type Definition struct {
	// ID is unique, e.g. "multisite", "ban.middleware". In gopal.server.yaml it is the key
	// of the middleware's block.
	ID    string
	Tier  Tier
	Phase Phase
	// Priority orders within a phase; higher is outer (Drupal's convention).
	Priority int
	// Before and After are ordering constraints by ID, applied after the phase and before
	// the priority. IDs that are not in the chain are ignored.
	Before, After []string
	// Provides, Requires and Exclusive are capabilities. A Requires capability must be
	// provided by a middleware earlier (outer) in the chain; an Exclusive one may have at
	// most one provider.
	Provides, Requires, Exclusive []Capability
	// Match, when set, wraps only matching requests; the others bypass the middleware.
	// A match: block in the configuration overrides it.
	Match Matcher
	// ConfigType is a pointer to a zero config struct (or nil for none). The middleware's
	// YAML is decoded into a copy, then its Validate() error method, if any, is called.
	ConfigType any
	// New builds an instance.
	New func(b BuildContext) (Middleware, error)
	// DisabledByDefault keeps a built-in out of the chain unless its block is configured.
	DisabledByDefault bool
}

// Middleware is a built instance.
type Middleware interface {
	Wrap(next http.Handler) http.Handler
}

// Func is a Middleware from a function.
type Func func(next http.Handler) http.Handler

// Wrap calls f.
func (f Func) Wrap(next http.Handler) http.Handler { return f(next) }

// Optional lifecycle interfaces, detected by type assertion.
type (
	// Starter is started after the chain is built, before it serves.
	Starter interface {
		Start(ctx context.Context) error
	}
	// Stopper is stopped after its chain is swapped out and drained.
	Stopper interface {
		Stop(ctx context.Context) error
	}
	// Reconfigurer is updated in place on a reload whose config for it changed, instead of
	// being rebuilt.
	Reconfigurer interface{ Reconfigure(cfg any) error }
	// HealthReporter is aggregated into /_gopal/health.
	HealthReporter interface {
		Health(ctx context.Context) error
	}
)

// BuildContext is what New gets.
type BuildContext interface {
	// Config is the validated config struct (a pointer of ConfigType's type), or nil.
	Config() any
	// Logger is tagged with the middleware ID.
	Logger() *slog.Logger
	// Metrics records into the collector, with names namespaced by the middleware ID. On
	// the host it also implements Gatherer, which an exporter reads.
	Metrics() Metrics
	// Server describes the host.
	Server() ServerInfo
	// Sites is the site directory: on the server tier, the sites the host was started with.
	Sites() SiteDirectory
}

// ServerInfo describes the host.
type ServerInfo struct {
	Version, ABI, NodeID string
	PluginPaths          []string
}

// SiteHandle is a site the server tier dispatches to: Kernel runs the site's tier and
// kernel (doc 13 §5.4).
type SiteHandle interface {
	ID() string
	// BasePath is the site's base path ("" at the root; "/blog" for a path-prefix site).
	BasePath() string
	Kernel() http.Handler
}

// TrustedHosts is implemented by a SiteHandle whose settings have trusted_host_patterns.
type TrustedHosts interface {
	TrustedHostPatterns() []string
}

// SiteDirectory lists the sites the host knows.
type SiteDirectory interface {
	Sites() []SiteHandle
	// Site is the site id, or nil.
	Site(id string) SiteHandle
}

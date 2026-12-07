package mw

import "context"

// scope holds the request-scoped values of the server tier. It is created once per request
// at the outer edge (Begin); later setters change it in place, so outer middleware (the
// access log, metrics) see what inner ones learned (the site, the route) after next returns.
type scope struct {
	requestID, clientIP, scheme, route string
	site                               SiteHandle
	metrics                            Metrics
}

type scopeKey struct{}

func get(ctx context.Context) *scope {
	s, _ := ctx.Value(scopeKey{}).(*scope)
	return s
}

// Begin returns ctx with a request scope, which the setters below fill. A ctx that has one
// is returned as is.
func Begin(ctx context.Context) context.Context {
	if get(ctx) != nil {
		return ctx
	}
	return context.WithValue(ctx, scopeKey{}, &scope{})
}

func set(ctx context.Context, f func(*scope)) context.Context {
	ctx = Begin(ctx)
	f(get(ctx))
	return ctx
}

// RequestID is the request's ID (the request_id middleware), or "".
func RequestID(ctx context.Context) string {
	if s := get(ctx); s != nil {
		return s.requestID
	}
	return ""
}

// WithRequestID sets the request ID.
func WithRequestID(ctx context.Context, id string) context.Context {
	return set(ctx, func(s *scope) { s.requestID = id })
}

// ClientIP is the client's address (real_ip: behind trusted proxies, the forwarded one), or
// "" when no server tier ran.
func ClientIP(ctx context.Context) string {
	if s := get(ctx); s != nil {
		return s.clientIP
	}
	return ""
}

// WithClientIP sets the client IP.
func WithClientIP(ctx context.Context, ip string) context.Context {
	return set(ctx, func(s *scope) { s.clientIP = ip })
}

// Scheme is "http" or "https" as the client used it (real_ip honours a trusted
// X-Forwarded-Proto), or "".
func Scheme(ctx context.Context) string {
	if s := get(ctx); s != nil {
		return s.scheme
	}
	return ""
}

// WithScheme sets the scheme.
func WithScheme(ctx context.Context, scheme string) context.Context {
	return set(ctx, func(s *scope) { s.scheme = scheme })
}

// Site is the site the request is bound to (after the resolve phase), or nil.
func Site(ctx context.Context) SiteHandle {
	if s := get(ctx); s != nil {
		return s.site
	}
	return nil
}

// WithSite binds the request to a site; the site.resolver calls it.
func WithSite(ctx context.Context, h SiteHandle) context.Context {
	return set(ctx, func(s *scope) { s.site = h })
}

// Route is the name of the route the site matched, or "" (no site, a static file, or no
// route matched yet).
func Route(ctx context.Context) string {
	if s := get(ctx); s != nil {
		return s.route
	}
	return ""
}

// SetRoute records the matched route's name for the server tier (metrics, access log). It
// changes the scope in place and does nothing without one.
func SetRoute(ctx context.Context, name string) {
	if s := get(ctx); s != nil {
		s.route = name
	}
}

// MetricsOf is the collector the request records into: sites and server-tier code alike.
// It is a no-op outside a server tier, or when collection is off.
func MetricsOf(ctx context.Context) Metrics {
	if s := get(ctx); s != nil && s.metrics != nil {
		return s.metrics
	}
	return Noop
}

// WithMetrics sets the collector for the request.
func WithMetrics(ctx context.Context, m Metrics) context.Context {
	return set(ctx, func(s *scope) { s.metrics = m })
}

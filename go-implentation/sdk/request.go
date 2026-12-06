package sdk

import (
	"context"
	"net/http"
)

// Request is the per-request scope (doc 02 §5), carried in context.Context and read with
// FromContext. It replaces Symfony's RequestStack and request attributes, and the services
// that only exist per request in Drupal (current_user, the session).
//
// Stage 1 holds what ported code needs so far; doc 02 §5 lists the rest (site, language,
// route match, render context, static caches, HTML IDs).
type Request struct {
	// HTTP is the request being handled.
	HTTP *http.Request
	// Error is the error being turned into an error page (Symfony's "exception" request
	// attribute), or nil.
	Error error
	// Session is the request's session, or nil when it has none.
	Session Session
	// User is the current user (the current_user service); never nil once authentication
	// has run (anonymous is an Account too).
	User Account
	// CurrentPath is the path.current service: the internal path being served, such as
	// /user/login, after inbound path processing.
	CurrentPath string
	// FrontPage is path.matcher's isFrontPage() for the request.
	FrontPage bool
}

// Session is the part of SessionInterface ported code uses so far.
type Session interface {
	ID() string
}

// Account is AccountInterface: the current user, or another account. IDs are Drupal's user
// IDs; 0 is anonymous and 1 the superuser.
type Account interface {
	ID() int64
	Roles() []string
	IsAuthenticated() bool
	// HasPermission is hasPermission(): whether one of the account's roles grants
	// permission (the superuser and admin roles have every permission).
	HasPermission(permission string) bool
	// DisplayName is getDisplayName().
	DisplayName() string
}

// HTTPError is an error with an HTTP status code (Symfony's HttpExceptionInterface).
type HTTPError interface {
	error
	StatusCode() int
}

type requestKey struct{}

// NewContext returns ctx carrying r.
func NewContext(ctx context.Context, r *Request) context.Context {
	return context.WithValue(ctx, requestKey{}, r)
}

// FromContext returns the request scope in ctx, or nil outside a request.
func FromContext(ctx context.Context) *Request {
	r, _ := ctx.Value(requestKey{}).(*Request)
	return r
}

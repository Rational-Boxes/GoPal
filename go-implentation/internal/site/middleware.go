package site

import (
	"cmp"
	"net/http"
	"slices"
)

// Middleware is a site-tier HTTP middleware, the http_middleware services of the enabled
// modules. It is the minimal shape of doc 13's mw.Definition: an ID and Drupal's priority
// (higher is outer), wrapping the next handler.
type Middleware struct {
	ID       string
	Priority int
	Wrap     func(next http.Handler) http.Handler
}

// middlewares are the site's middlewares: core's kernel_pre_handle (100, its request
// sanitizing; request_sanitizer.go) and those the enabled sdk modules registered
// (ban.middleware, 250) when the database is there (modules.go). Drupal's other ones
// (negotiation 400, reverse_proxy 300, page_cache 200, session 50) are not separate yet:
// serve does their part.
func (s *Site) middlewares() []Middleware {
	list := []Middleware{{ID: kernelPreHandleID, Priority: kernelPreHandlePriority, Wrap: s.kernelPreHandle}}
	return append(list, s.moduleMiddlewares...)
}

// buildHandler wraps serve in the middlewares, ordered as doc 13 §3 orders them: priority
// descending (the highest is outermost), then ID.
func (s *Site) buildHandler() http.Handler {
	list := s.middlewares()
	slices.SortStableFunc(list, func(a, b Middleware) int {
		if c := cmp.Compare(b.Priority, a.Priority); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	var h http.Handler = http.HandlerFunc(s.serve)
	for i := len(list) - 1; i >= 0; i-- {
		h = list[i].Wrap(h)
	}
	return h
}

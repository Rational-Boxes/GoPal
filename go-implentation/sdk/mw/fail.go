package mw

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Error is an error with an HTTP status, for Fail. The server tier uses 400, 403, 404,
// 413, 421, 429 and 503 (doc 13 §2).
type Error struct {
	Status  int
	Message string
	// Header holds extra response headers, such as Retry-After.
	Header http.Header
}

func (e *Error) Error() string { return e.Message }

// StatusCode is the status (sdk.HTTPError's method).
func (e *Error) StatusCode() int { return e.Status }

// Errorf is an *Error with status and a formatted message.
func Errorf(status int, format string, args ...any) *Error {
	return &Error{Status: status, Message: fmt.Sprintf(format, args...)}
}

type failKey struct{}

// WithFailHandler installs the error rendering Fail uses for requests in ctx: a site sets
// its format-aware error handling (doc 13 §2, doc 05 §10).
func WithFailHandler(ctx context.Context, f func(http.ResponseWriter, *http.Request, error)) context.Context {
	return context.WithValue(ctx, failKey{}, f)
}

// Fail writes err as the response. Inside a site with a fail handler, the site renders it.
// Otherwise (the server tier) a minimal plain-text error is written, or JSON when the
// client accepts JSON and not HTML; the status is err's StatusCode() if it has one, else
// 500.
func Fail(w http.ResponseWriter, r *http.Request, err error) {
	if f, _ := r.Context().Value(failKey{}).(func(http.ResponseWriter, *http.Request, error)); f != nil {
		f(w, r, err)
		return
	}
	status, msg := http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError)
	var coded interface{ StatusCode() int }
	if errors.As(err, &coded) {
		status, msg = coded.StatusCode(), err.Error()
	}
	var e *Error
	if errors.As(err, &e) {
		for k, v := range e.Header {
			w.Header()[k] = v
		}
	}
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Del("Content-Length")
	accept := r.Header.Get("Accept")
	if strings.Contains(accept, "json") && !strings.Contains(accept, "html") {
		h.Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": status, "message": msg})
		return
	}
	h.Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprintln(w, msg)
}

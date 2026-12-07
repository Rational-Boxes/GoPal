package site

import (
	"context"
	"errors"
	"net/http"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
)

// httpErrorStatus is the status of an HTTP exception a controller or form threw.
func httpErrorStatus(err error) (int, bool) {
	var e *form.HTTPException
	if errors.As(err, &e) {
		return e.Status, true
	}
	return 0, false
}

// httpErrorPage is the error page of an HTTP exception (Http4xxController).
func (s *Site) httpErrorPage(ctx context.Context, status int) (*response, error) {
	switch status {
	case http.StatusNotFound:
		return s.errorPage(ctx, status, "Page not found", "The requested page could not be found.")
	case http.StatusForbidden:
		return s.errorPage(ctx, status, "Access denied", "You are not authorized to access this page.")
	}
	return s.errorPage(ctx, status, http.StatusText(status), http.StatusText(status))
}

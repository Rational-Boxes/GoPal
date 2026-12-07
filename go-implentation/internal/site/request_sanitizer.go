package site

import (
	"errors"
	"net/http"
	"net/url"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/security"
)

// This file is the container wiring of http_middleware.kernel_pre_handle
// (KernelPreHandle), as far as Gopal has it: DrupalKernel::preHandle() sanitizes the
// request with RequestSanitizer. The rest of preHandle (the module list, the ephemeral
// session) is serve's.

const (
	kernelPreHandleID       = "http_middleware.kernel_pre_handle"
	kernelPreHandlePriority = 100
)

// kernelPreHandle is the middleware. $settings['sanitize_input_safe_keys'] and
// ['sanitize_input_logging'] are not configurable: no safe keys, no logging (Drupal's
// defaults).
func (s *Site) kernelPreHandle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r, err := sanitizeRequest(r, nil)
		var bad *security.BadRequestError
		switch {
		case errors.As(err, &bad):
			// DrupalKernel::handleException(): an HTTP exception thrown before the kernel's
			// exception subscribers becomes a plain response with its message.
			w.Header().Set("Content-Type", "text/html; charset=UTF-8")
			w.WriteHeader(bad.StatusCode())
			_, _ = w.Write([]byte(bad.Message))
			return
		case err != nil:
			s.fail(w, err)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// sanitizeRequest is RequestSanitizer::sanitize() on r: keys starting with "#" and unsafe
// destination parameters are removed from the query string, the form body (parsed here, as
// PHP has it parsed before the kernel runs) and the cookies. r is returned unchanged when
// nothing was removed, and a changed copy otherwise.
func sanitizeRequest(r *http.Request, safeKeys []string) (*http.Request, error) {
	if r.PostForm == nil {
		if err := r.ParseForm(); err != nil {
			// The form builder reads a body that does not parse as no input.
			r.PostForm, r.Form = nil, nil
		}
	}
	before := security.FromHTTP(r)
	query, body, cookies := before.Query.Copy(), before.Request.Copy(), before.Cookies.Copy()
	after, err := security.Sanitize(before, safeKeys, nil)
	if err != nil {
		return r, err
	}
	queryChanged := !sameParameters(query, after.Query)
	bodyChanged := !sameParameters(body, after.Request)
	cookiesChanged := !sameParameters(cookies, after.Cookies)
	if !queryChanged && !bodyChanged && !cookiesChanged {
		return r, nil
	}
	r = r.Clone(r.Context())
	if queryChanged {
		r.URL.RawQuery = phparray.BuildQuery(after.Query, phparray.RFC1738)
	}
	if bodyChanged || queryChanged {
		if bodyChanged {
			r.PostForm, _ = url.ParseQuery(phparray.BuildQuery(after.Request, phparray.RFC1738))
		}
		// Form is the body's values followed by the query's, as ParseForm() makes it.
		form := url.Values{}
		for k, v := range r.PostForm {
			form[k] = append(form[k], v...)
		}
		q, _ := url.ParseQuery(r.URL.RawQuery)
		for k, v := range q {
			form[k] = append(form[k], v...)
		}
		r.Form = form
	}
	if cookiesChanged {
		kept := r.Cookies()
		r.Header.Del("Cookie")
		for _, c := range kept {
			if after.Cookies.Has(c.Name) {
				r.AddCookie(c)
			}
		}
	}
	return r, nil
}

// sameParameters is whether a parameter bag came through the sanitizer unchanged (it only
// removes entries).
func sameParameters(a, b *phparray.Array) bool {
	return phparray.BuildQuery(a, phparray.RFC1738) == phparray.BuildQuery(b, phparray.RFC1738)
}

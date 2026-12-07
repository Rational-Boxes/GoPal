package corehttp

import (
	"net/http"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// CacheableHTTPError is CacheableHttpException and its subclasses: an HTTP error (Symfony's
// HttpException) that carries cacheability, so the error response can be cached.
type CacheableHTTPError struct {
	*cache.CacheableMetadata
	// Class is the PHP class the error stands for, such as
	// Drupal\Core\Http\Exception\CacheableNotFoundHttpException.
	Class    string
	Status   int
	Message  string
	Previous error
	// Headers are getHeaders().
	Headers *phparray.Array
	// Code is getCode().
	Code int
}

func (e *CacheableHTTPError) Error() string { return e.Message }

// StatusCode is getStatusCode().
func (e *CacheableHTTPError) StatusCode() int { return e.Status }

// Unwrap is getPrevious().
func (e *CacheableHTTPError) Unwrap() error { return e.Previous }

// ClassName is the PHP class name.
func (e *CacheableHTTPError) ClassName() string { return e.Class }

const exceptionNS = `Drupal\Core\Http\Exception\`

func newError(class string, cacheability any, status int, message string, previous error, headers *phparray.Array, code int) *CacheableHTTPError {
	if headers == nil {
		headers = phparray.New()
	}
	// setCacheability(): the dependency's contexts, tags and max-age.
	return &CacheableHTTPError{
		CacheableMetadata: cache.CreateFromObject(cacheability),
		Class:             exceptionNS + class, Status: status, Message: message,
		Previous: previous, Headers: headers, Code: code,
	}
}

// NewCacheableHTTPException is new CacheableHttpException().
func NewCacheableHTTPException(cacheability any, statusCode int, message string, previous error, headers *phparray.Array, code int) *CacheableHTTPError {
	return newError("CacheableHttpException", cacheability, statusCode, message, previous, headers, code)
}

// NewCacheableBadRequest is new CacheableBadRequestHttpException() (400).
func NewCacheableBadRequest(cacheability any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableBadRequestHttpException", cacheability, http.StatusBadRequest, message, previous, nil, code)
}

// NewCacheableUnauthorized is new CacheableUnauthorizedHttpException() (401, with the
// WWW-Authenticate challenge).
func NewCacheableUnauthorized(cacheability any, challenge, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableUnauthorizedHttpException", cacheability, http.StatusUnauthorized, message, previous, phparray.Of("WWW-Authenticate", challenge), code)
}

// NewCacheableAccessDenied is new CacheableAccessDeniedHttpException() (403).
func NewCacheableAccessDenied(cacheability any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableAccessDeniedHttpException", cacheability, http.StatusForbidden, message, previous, nil, code)
}

// NewCacheableNotFound is new CacheableNotFoundHttpException() (404).
func NewCacheableNotFound(cacheability any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableNotFoundHttpException", cacheability, http.StatusNotFound, message, previous, nil, code)
}

// NewCacheableMethodNotAllowed is new CacheableMethodNotAllowedHttpException() (405, with the
// Allow header).
func NewCacheableMethodNotAllowed(cacheability any, allow []string, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableMethodNotAllowedHttpException", cacheability, http.StatusMethodNotAllowed, message, previous,
		phparray.Of("Allow", strings.ToUpper(strings.Join(allow, ", "))), code)
}

// NewCacheableNotAcceptable is new CacheableNotAcceptableHttpException() (406).
func NewCacheableNotAcceptable(cacheability any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableNotAcceptableHttpException", cacheability, http.StatusNotAcceptable, message, previous, nil, code)
}

// NewCacheableConflict is new CacheableConflictHttpException() (409).
func NewCacheableConflict(cacheability any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableConflictHttpException", cacheability, http.StatusConflict, message, previous, nil, code)
}

// NewCacheableGone is new CacheableGoneHttpException() (410).
func NewCacheableGone(cacheability any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableGoneHttpException", cacheability, http.StatusGone, message, previous, nil, code)
}

// NewCacheableLengthRequired is new CacheableLengthRequiredHttpException() (411).
func NewCacheableLengthRequired(cacheability any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableLengthRequiredHttpException", cacheability, http.StatusLengthRequired, message, previous, nil, code)
}

// NewCacheablePreconditionFailed is new CacheablePreconditionFailedHttpException() (412).
func NewCacheablePreconditionFailed(cacheability any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheablePreconditionFailedHttpException", cacheability, http.StatusPreconditionFailed, message, previous, nil, code)
}

// NewCacheableUnsupportedMediaType is new CacheableUnsupportedMediaTypeHttpException() (415).
func NewCacheableUnsupportedMediaType(cacheability any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableUnsupportedMediaTypeHttpException", cacheability, http.StatusUnsupportedMediaType, message, previous, nil, code)
}

// NewCacheableUnprocessableEntity is new CacheableUnprocessableEntityHttpException() (422).
func NewCacheableUnprocessableEntity(cacheability any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableUnprocessableEntityHttpException", cacheability, http.StatusUnprocessableEntity, message, previous, nil, code)
}

// NewCacheablePreconditionRequired is new CacheablePreconditionRequiredHttpException() (428).
func NewCacheablePreconditionRequired(cacheability any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheablePreconditionRequiredHttpException", cacheability, http.StatusPreconditionRequired, message, previous, nil, code)
}

// retryAfterHeaders is Symfony's `if ($retryAfter) $headers['Retry-After'] = $retryAfter;`:
// retryAfter is an int, a string (an HTTP date) or nil.
func retryAfterHeaders(retryAfter any) *phparray.Array {
	h := phparray.New()
	if phparray.ToBool(retryAfter) {
		h.Set("Retry-After", retryAfter)
	}
	return h
}

// NewCacheableTooManyRequests is new CacheableTooManyRequestsHttpException() (429).
func NewCacheableTooManyRequests(cacheability any, retryAfter any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableTooManyRequestsHttpException", cacheability, http.StatusTooManyRequests, message, previous, retryAfterHeaders(retryAfter), code)
}

// NewCacheableServiceUnavailable is new CacheableServiceUnavailableHttpException() (503).
func NewCacheableServiceUnavailable(cacheability any, retryAfter any, message string, previous error, code int) *CacheableHTTPError {
	return newError("CacheableServiceUnavailableHttpException", cacheability, http.StatusServiceUnavailable, message, previous, retryAfterHeaders(retryAfter), code)
}

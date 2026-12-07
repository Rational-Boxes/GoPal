package httpfoundation

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Response is Symfony\Component\HttpFoundation\Response: a status code, headers and content.
type Response struct {
	Headers    *ResponseHeaderBag
	content    string
	statusCode int
	// Charset is setCharset(); "" is UTF-8 when the response is prepared.
	Charset string
}

// ResponseInterface is a Response or a type built on one (RedirectResponse, Drupal's
// CacheableResponse): what kernel.response listeners receive.
type ResponseInterface interface {
	// HTTPResponse is the Response itself.
	HTTPResponse() *Response
}

// HTTPResponse is the response itself.
func (r *Response) HTTPResponse() *Response { return r }

// NewResponse is new Response($content, $status).
func NewResponse(content string, status int) *Response {
	return &Response{Headers: NewResponseHeaderBag(), content: content, statusCode: status}
}

// Content is getContent().
func (r *Response) Content() string { return r.content }

// SetContent is setContent().
func (r *Response) SetContent(content string) { r.content = content }

// StatusCode is getStatusCode().
func (r *Response) StatusCode() int { return r.statusCode }

// SetStatusCode is setStatusCode().
func (r *Response) SetStatusCode(code int) { r.statusCode = code }

// IsInformational is isInformational().
func (r *Response) IsInformational() bool { return r.statusCode >= 100 && r.statusCode < 200 }

// IsClientError is isClientError().
func (r *Response) IsClientError() bool { return r.statusCode >= 400 && r.statusCode < 500 }

// IsServerError is isServerError().
func (r *Response) IsServerError() bool { return r.statusCode >= 500 && r.statusCode < 600 }

// IsEmpty is isEmpty(): 204 or 304.
func (r *Response) IsEmpty() bool { return r.statusCode == 204 || r.statusCode == 304 }

// IsRedirect is isRedirect() without a location: one of the redirect status codes.
func (r *Response) IsRedirect() bool {
	return slices.Contains([]int{201, 301, 302, 303, 307, 308}, r.statusCode)
}

// httpDate is the format Response writes dates in ('D, d M Y H:i:s' GMT).
func httpDate(t time.Time) string { return t.UTC().Format(http.TimeFormat) }

// SetExpires is setExpires(): nil removes the header.
func (r *Response) SetExpires(date *time.Time) {
	if date == nil {
		r.Headers.Remove("Expires")
		return
	}
	r.Headers.Set("Expires", httpDate(*date))
}

// SetLastModified is setLastModified(): nil removes the header.
func (r *Response) SetLastModified(date *time.Time) {
	if date == nil {
		r.Headers.Remove("Last-Modified")
		return
	}
	r.Headers.Set("Last-Modified", httpDate(*date))
}

// LastModified is getLastModified(): nil when there is no Last-Modified header. A header
// that does not parse is an error (HeaderBag::getDate()'s RuntimeException).
func (r *Response) LastModified() (*time.Time, error) {
	v, ok := r.Headers.Get("Last-Modified")
	if !ok {
		return nil, nil
	}
	t, err := http.ParseTime(v)
	if err != nil {
		return nil, fmt.Errorf("the \"Last-Modified\" HTTP header is not parseable (%s)", v)
	}
	return &t, nil
}

// SetEtag is setEtag(): "" (PHP's NULL) removes the header; a tag not starting with a
// double quote is quoted.
func (r *Response) SetEtag(etag string, weak bool) {
	if etag == "" {
		r.Headers.Remove("Etag")
		return
	}
	if !strings.HasPrefix(etag, `"`) {
		etag = `"` + etag + `"`
	}
	if weak {
		etag = "W/" + etag
	}
	r.Headers.Set("ETag", etag)
}

// HasVary is hasVary().
func (r *Response) HasVary() bool { return r.Headers.Has("Vary") }

// SetVary is setVary().
func (r *Response) SetVary(headers []string, replace bool) {
	r.Headers.SetValues("Vary", headers, replace)
}

// Prepare is prepare($request): the Content-Type with its charset, no content for 1xx, 204
// and 304 responses and for HEAD requests.
//
// adapt: the request format's MIME type is not consulted (Gopal's responses all set their
// Content-Type), and the HTTP/1.0 Pragma and Expires headers are not added.
func (r *Response) Prepare(request *http.Request) {
	headers := r.Headers
	if r.IsInformational() || r.IsEmpty() {
		r.content = ""
		headers.Remove("Content-Type")
		headers.Remove("Content-Length")
		return
	}
	charset := r.Charset
	if charset == "" {
		charset = "utf-8"
	}
	if !headers.Has("Content-Type") {
		headers.Set("Content-Type", "text/html; charset="+charset)
	} else if ct := headers.Value("Content-Type"); strings.HasPrefix(strings.ToLower(ct), "text/") && !strings.Contains(strings.ToLower(ct), "charset") {
		headers.Set("Content-Type", ct+"; charset="+charset)
	}
	if headers.Has("Transfer-Encoding") {
		headers.Remove("Content-Length")
	}
	if request != nil && request.Method == http.MethodHead {
		length := headers.Value("Content-Length")
		r.content = ""
		if length != "" {
			headers.Set("Content-Length", length)
		}
	}
}

// Send is send(): the headers under the names they were set with, the status line and the
// content.
//
// adapt: the Content-Length of the content is set (as the web server in front of PHP
// does), and nothing is written for a HEAD request.
func (r *Response) Send(w http.ResponseWriter, request *http.Request) {
	h := w.Header()
	for _, header := range r.Headers.AllPreserveCase() {
		// The name as it was set: Go writes header map keys as they are.
		h[header.Name] = header.Values
	}
	if !r.Headers.Has("Transfer-Encoding") && !r.Headers.Has("Content-Length") && !r.IsEmpty() && !r.IsInformational() &&
		(request == nil || request.Method != http.MethodHead) {
		h["Content-Length"] = []string{strconv.Itoa(len(r.content))}
	}
	w.WriteHeader(r.statusCode)
	if request == nil || request.Method != http.MethodHead {
		_, _ = w.Write([]byte(r.content))
	}
}

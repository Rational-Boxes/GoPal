package routing

import (
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// RequestContext is Drupal\Core\Routing\RequestContext (a Symfony RequestContext): the
// request information URL generation uses.
type RequestContext struct {
	BaseURL     string
	PathInfo    string
	Method      string
	Host        string
	Scheme      string
	HTTPPort    int
	HTTPSPort   int
	QueryString string
	// Parameters are the context's route parameters (getParameters()).
	Parameters *phparray.Array
	// CompleteBaseURL is getCompleteBaseUrl() ($GLOBALS['base_url']).
	CompleteBaseURL string
}

// NewRequestContext is new RequestContext(): Symfony's defaults.
func NewRequestContext() *RequestContext {
	return &RequestContext{
		PathInfo:   "/",
		Method:     "GET",
		Host:       "localhost",
		Scheme:     "http",
		HTTPPort:   80,
		HTTPSPort:  443,
		Parameters: phparray.New(),
	}
}

// RequestContextFromRequest is (new RequestContext())->fromRequest($request). The base URL
// (the front controller's directory) stays "": Gopal has no front-controller script.
func RequestContextFromRequest(r *http.Request) *RequestContext {
	c := NewRequestContext()
	if r == nil {
		return c
	}
	c.PathInfo = r.URL.Path
	if c.PathInfo == "" {
		c.PathInfo = "/"
	}
	c.Method = r.Method
	secure := r.TLS != nil
	if secure {
		c.Scheme = "https"
	}
	host, port := r.Host, ""
	if h, p, err := net.SplitHostPort(r.Host); err == nil {
		host, port = h, p
	}
	c.Host = strings.ToLower(host)
	if n, err := strconv.Atoi(port); err == nil {
		if secure {
			c.HTTPSPort = n
		} else {
			c.HTTPPort = n
		}
	}
	c.QueryString = r.URL.RawQuery
	return c
}

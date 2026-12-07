package routing

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// RedirectGenerator is the part of UrlGeneratorInterface RedirectDestination uses.
type RedirectGenerator interface {
	GenerateFromRoute(ctx context.Context, name string, parameters, options *phparray.Array) (string, error)
}

// RedirectDestination is Drupal\Core\Routing\RedirectDestination: the destination query
// argument of the current request, or the current path with its query.
type RedirectDestination struct {
	requestStack *RequestStack
	urlGenerator RedirectGenerator
	destination  *string
}

// NewRedirectDestination is new RedirectDestination($request_stack, $url_generator).
func NewRedirectDestination(requestStack *RequestStack, urlGenerator RedirectGenerator) *RedirectDestination {
	return &RedirectDestination{requestStack: requestStack, urlGenerator: urlGenerator}
}

// GetAsArray is getAsArray(): ['destination' => get()].
func (d *RedirectDestination) GetAsArray(ctx context.Context) (*phparray.Array, error) {
	dest, err := d.Get(ctx)
	if err != nil {
		return nil, err
	}
	return phparray.Of("destination", dest), nil
}

// Get is get(), computed once.
func (d *RedirectDestination) Get(ctx context.Context) (string, error) {
	if d.destination == nil {
		var dest string
		query := d.requestStack.CurrentRequest().Query
		if query.Has("destination") {
			dest = phparray.ScalarString(query.Value("destination"))
			if utility.IsExternal(dest) {
				// See https://www.drupal.org/node/2454955 for external redirects.
				dest = "/"
			}
		} else {
			var err error
			dest, err = d.urlGenerator.GenerateFromRoute(ctx, "<current>", phparray.New(),
				phparray.Of("query", utility.FilterQueryParameters(query, []string{"q"}, "")))
			if err != nil {
				return "", err
			}
		}
		d.destination = &dest
	}
	return *d.destination, nil
}

// Set is set().
func (d *RedirectDestination) Set(destination string) *RedirectDestination {
	d.destination = &destination
	return d
}

// Redirect is the part of Symfony's RedirectResponse that a redirect is created from.
type Redirect interface {
	TargetURL() string
	StatusCode() int
}

// CacheableResponse is CacheableResponseInterface.
type CacheableResponse interface {
	CacheableMetadata() *cache.CacheableMetadata
}

// TrustedRedirectResponse is Drupal\Core\Routing\TrustedRedirectResponse: a cacheable
// redirect only to local URLs or to URLs explicitly trusted.
type TrustedRedirectResponse struct {
	targetURL      string
	status         int
	trustedURLs    map[string]bool
	requestContext *RequestContext
	cacheability   *cache.CacheableMetadata
}

var (
	_ Redirect          = (*TrustedRedirectResponse)(nil)
	_ CacheableResponse = (*TrustedRedirectResponse)(nil)
)

// NewTrustedRedirectResponse is new TrustedRedirectResponse($url, $status): url is trusted.
// status 0 is 302.
func NewTrustedRedirectResponse(url string, status int) *TrustedRedirectResponse {
	if status == 0 {
		status = http.StatusFound
	}
	r := &TrustedRedirectResponse{status: status, trustedURLs: map[string]bool{url: true}, cacheability: cache.NewCacheableMetadata()}
	r.targetURL = url
	return r
}

// TrustedRedirectFromRedirect is TrustedRedirectResponse::createFromRedirectResponse(): only
// cacheable when the response is.
func TrustedRedirectFromRedirect(response Redirect) *TrustedRedirectResponse {
	r := NewTrustedRedirectResponse(response.TargetURL(), response.StatusCode())
	if c, ok := response.(CacheableResponse); ok {
		r.cacheability.AddCacheableDependency(c.CacheableMetadata())
	} else {
		r.cacheability.SetCacheMaxAge(0)
	}
	return r
}

// TargetURL is getTargetUrl().
func (r *TrustedRedirectResponse) TargetURL() string { return r.targetURL }

// StatusCode is getStatusCode().
func (r *TrustedRedirectResponse) StatusCode() int { return r.status }

// CacheableMetadata is getCacheableMetadata().
func (r *TrustedRedirectResponse) CacheableMetadata() *cache.CacheableMetadata { return r.cacheability }

// SetTargetURL is setTargetUrl(): ErrInvalidArgument unless the URL is local or trusted. The
// request context is the one set, or the Services' in ctx.
func (r *TrustedRedirectResponse) SetTargetURL(ctx context.Context, url string) error {
	if !r.isSafe(ctx, url) {
		return fmt.Errorf("%w: It is not safe to redirect to %s", ErrInvalidArgument, url)
	}
	if url == "" {
		return fmt.Errorf("%w: Cannot redirect to an empty URL.", ErrInvalidArgument)
	}
	r.targetURL = url
	return nil
}

// SetTrustedTargetURL is setTrustedTargetUrl().
func (r *TrustedRedirectResponse) SetTrustedTargetURL(ctx context.Context, url string) error {
	r.trustedURLs[url] = true
	return r.SetTargetURL(ctx, url)
}

// SetRequestContext is setRequestContext().
func (r *TrustedRedirectResponse) SetRequestContext(c *RequestContext) *TrustedRedirectResponse {
	r.requestContext = c
	return r
}

// isSafe is isSafe().
func (r *TrustedRedirectResponse) isSafe(ctx context.Context, url string) bool {
	return r.trustedURLs[url] || r.isLocal(ctx, url)
}

// isLocal is LocalAwareRedirectResponseTrait::isLocal().
func (r *TrustedRedirectResponse) isLocal(ctx context.Context, url string) bool {
	if !utility.IsExternal(url) {
		return true
	}
	c := r.requestContext
	if c == nil {
		c = ServicesFrom(ctx).RequestContext
	}
	if c == nil {
		return false
	}
	local, err := utility.ExternalIsLocal(url, c.CompleteBaseURL)
	return err == nil && local
}

// PathChangedHelper is Drupal\Core\Routing\PathChangedHelper: the redirect from a ".bc" route
// to the route that replaced it.
type PathChangedHelper struct {
	newURL, oldURL *URL
}

// NewPathChangedHelper is new PathChangedHelper($route_match, $request).
func NewPathChangedHelper(routeMatch RouteMatchInterface, request *Request) (*PathChangedHelper, error) {
	bcRouteName := routeMatch.RouteName()
	if !strings.HasSuffix(bcRouteName, ".bc") {
		return nil, fmt.Errorf(`%w: Drupal\Core\Routing\PathChangedHelper expects a route name that ends with ".bc".`, ErrInvalidArgument)
	}
	// Strip '.bc' from the end of the route name.
	routeName := strings.TrimSuffix(bcRouteName, ".bc")
	args := routeMatch.RawParameters().Copy()
	query := request.Query.Copy()
	query.Delete("destination")
	options := phparray.Of("absolute", true, "query", query)
	return &PathChangedHelper{
		newURL: FromRoute(routeName, args, options),
		oldURL: FromRoute(bcRouteName, args.Copy(), options.Copy()),
	}, nil
}

// OldPath is oldPath().
func (h *PathChangedHelper) OldPath(ctx context.Context) (string, error) {
	return h.oldURL.InternalPath(ctx)
}

// NewPath is newPath().
func (h *PathChangedHelper) NewPath(ctx context.Context) (string, error) {
	return h.newURL.InternalPath(ctx)
}

// RedirectURL is redirect(): the URL to redirect to with a 301.
func (h *PathChangedHelper) RedirectURL(ctx context.Context) (string, error) {
	return h.newURL.ToString(ctx)
}

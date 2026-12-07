package routing

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// RouteProviderInterface is Drupal\Core\Routing\RouteProviderInterface (the parts ported).
type RouteProviderInterface interface {
	// RouteCollectionForRequest is getRouteCollectionForRequest(): the candidate routes.
	RouteCollectionForRequest(ctx context.Context, request *Request) (*RouteCollection, error)
	// RouteByName is getRouteByName(): ErrRouteNotFound when there is none.
	RouteByName(name string) (*Route, error)
	// RoutesByNames is getRoutesByNames(): every route when names is nil.
	RoutesByNames(names []string) *RouteCollection
}

// Enhancer is Drupal\Core\Routing\EnhancerInterface: it changes the matched route's
// parameters (defaults) for a request.
type Enhancer interface {
	Enhance(ctx context.Context, defaults *phparray.Array, request *Request) (*phparray.Array, error)
}

// CurrentPathStack is the part of Drupal\Core\Path\CurrentPathStack the router uses.
type CurrentPathStack interface {
	// Path is getPath($request): the internal path being served.
	Path(request *Request) string
}

// RequestPath is a CurrentPathStack that serves the request's path info.
type RequestPath struct{}

// Path is getPath().
func (RequestPath) Path(request *Request) string { return request.GetPathInfo() }

// CoreRouter is Drupal\Core\Routing\Router (Gopal's Router type is the route registry the
// site serves from): the route provider's candidates, narrowed by the route filters, sorted
// by fit, matched against the current path and enhanced.
type CoreRouter struct {
	provider    RouteProviderInterface
	currentPath CurrentPathStack
	filters     []Filter
	enhancers   []Enhancer
	context     *RequestContext
}

// NewCoreRouter is new Router($route_provider, $current_path); currentPath nil serves the
// request's path info.
func NewCoreRouter(provider RouteProviderInterface, currentPath CurrentPathStack) *CoreRouter {
	if currentPath == nil {
		currentPath = RequestPath{}
	}
	return &CoreRouter{provider: provider, currentPath: currentPath}
}

// AddRouteFilter is addRouteFilter().
func (r *CoreRouter) AddRouteFilter(f Filter) { r.filters = append(r.filters, f) }

// AddRouteEnhancer is addRouteEnhancer().
func (r *CoreRouter) AddRouteEnhancer(e Enhancer) { r.enhancers = append(r.enhancers, e) }

// SetContext is setContext().
func (r *CoreRouter) SetContext(c *RequestContext) { r.context = c }

// Context is getContext().
func (r *CoreRouter) Context() *RequestContext { return r.context }

// Match is match($pathinfo).
func (r *CoreRouter) Match(ctx context.Context, pathinfo string) (*phparray.Array, error) {
	request, err := CreateRequest(pathinfo, "GET", nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotFound, err)
	}
	return r.MatchRequest(ctx, request)
}

// MatchRequest is matchRequest(): the route's parameters, with _route and _route_object.
func (r *CoreRouter) MatchRequest(ctx context.Context, request *Request) (*phparray.Array, error) {
	collection, err := r.provider.RouteCollectionForRequest(ctx, request)
	if err != nil {
		return nil, err
	}
	if collection.Count() == 0 {
		return nil, fmt.Errorf(`%w: No routes found for "%s".`, ErrNotFound, r.currentPath.Path(request))
	}
	// Route filters are expected to fail themselves if they end up filtering the list down
	// to 0.
	for _, f := range r.filters {
		if collection, err = f.Filter(ctx, collection, request); err != nil {
			return nil, err
		}
	}
	collection = applyFitOrder(collection)
	path, err := url.PathUnescape(r.currentPath.Path(request))
	if err != nil {
		path = r.currentPath.Path(request)
	}
	ret, err := r.matchCollection(path, collection, request)
	if err != nil {
		return nil, err
	}
	for _, e := range r.enhancers {
		if ret, err = e.Enhance(ctx, ret, request); err != nil {
			return nil, err
		}
	}
	return ret, nil
}

// Generate is generate(): not supported; use a URL.
func (r *CoreRouter) Generate(name string) (string, error) {
	return "", fmt.Errorf(`%w: Drupal\Core\Routing\Router::generate() is not supported. Use the \Drupal\Core\Url object instead. See https://www.drupal.org/node/2820197`, ErrBadMethodCall)
}

// RouteCollection is getRouteCollection().
func (r *CoreRouter) RouteCollection() *LazyRouteCollection {
	return NewLazyRouteCollection(r.provider)
}

// matchCollection is matchCollection(): a case-sensitive match, else a case-insensitive one.
func (r *CoreRouter) matchCollection(path string, routes *RouteCollection, request *Request) (*phparray.Array, error) {
	var allow []string
	match := r.doMatchCollection(path, routes, true, request, &allow)
	if match == nil && routes.Count() > 0 {
		match = r.doMatchCollection(path, routes, false, request, &allow)
	}
	if match == nil {
		if len(allow) > 0 {
			return nil, &MethodNotAllowedError{Allowed: unique(allow)}
		}
		return nil, fmt.Errorf(`%w: No routes found for "%s".`, ErrNotFound, r.currentPath.Path(request))
	}
	return match, nil
}

// doMatchCollection is doMatchCollection().
func (r *CoreRouter) doMatchCollection(path string, routes *RouteCollection, caseSensitive bool, request *Request, allow *[]string) *phparray.Array {
	for name, route := range routes.All() {
		compiled, err := route.Compile()
		if err != nil {
			continue
		}
		re := compiled.pathREi
		if caseSensitive {
			re = compiled.pathRE
		}
		if re == nil {
			continue
		}
		m := re.FindStringSubmatchIndex(path)
		if m == nil {
			continue
		}
		attributes := phparray.New()
		for i, n := range re.SubexpNames() {
			if n != "" && m[2*i] >= 0 {
				attributes.Set(n, path[m[2*i]:m[2*i+1]])
			}
		}
		if compiled.HostRegex != "" {
			host := request.Host
			if r.context != nil {
				host = r.context.Host
			}
			hm := []int(nil)
			if compiled.hostRE != nil {
				hm = compiled.hostRE.FindStringSubmatchIndex(host)
			}
			if hm == nil {
				routes.Remove(name)
				continue
			}
			for i, n := range compiled.hostRE.SubexpNames() {
				if n != "" && hm[2*i] >= 0 {
					attributes.Set(n, host[hm[2*i]:hm[2*i+1]])
				}
			}
		}
		// Check HTTP method requirement.
		if len(route.Methods) > 0 {
			method := request.GetMethod()
			if r.context != nil {
				method = r.context.Method
			}
			// HEAD and GET are equivalent as per RFC.
			if method == "HEAD" {
				method = "GET"
			}
			if !slices.Contains(route.Methods, method) {
				*allow = append(*allow, route.Methods...)
				routes.Remove(name)
				continue
			}
		}
		// Symfony's handleRouteRequirements(): an expression condition is not evaluated in
		// Gopal, so a route with one never matches.
		if route.Condition != "" {
			routes.Remove(name)
			continue
		}
		return matchAttributes(route, name, attributes)
	}
	return nil
}

// matchAttributes is getAttributes() and mergeDefaults(): the defaults, overridden by the
// non-null matched values, with _route and _route_object.
func matchAttributes(route *Route, name string, attributes *phparray.Array) *phparray.Array {
	attributes.Set(RouteNameAttribute, name)
	attributes.Set(RouteObjectAttribute, route)
	out := copyOrNew(route.Defaults)
	for k, v := range attributes.All() {
		if _, isInt := k.(int64); !isInt && v != nil {
			out.Set(k, v)
		}
	}
	return out
}

// applyFitOrder is applyFitOrder(): the routes sorted by fit, descending; routes with the
// same fit keep their order.
func applyFitOrder(collection *RouteCollection) *RouteCollection {
	type entry struct {
		name  string
		route *Route
		fit   int
	}
	var entries []entry
	for name, route := range collection.All() {
		fit := 0
		if c, err := route.Compile(); err == nil {
			fit = c.Fit
		}
		entries = append(entries, entry{name, route, fit})
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].fit > entries[j].fit })
	out := NewRouteCollection()
	for _, e := range entries {
		out.Add(e.name, e.route)
	}
	return out
}

// LazyRouteCollection is Drupal\Core\Routing\LazyRouteCollection: the route provider's routes,
// loaded when asked for.
type LazyRouteCollection struct {
	provider RouteProviderInterface
}

// NewLazyRouteCollection is new LazyRouteCollection($provider).
func NewLazyRouteCollection(provider RouteProviderInterface) *LazyRouteCollection {
	return &LazyRouteCollection{provider: provider}
}

// Iterator is getIterator(): all().
func (c *LazyRouteCollection) Iterator() *RouteCollection { return c.All() }

// Count is count().
func (c *LazyRouteCollection) Count() int { return c.All().Count() }

// All is all(): every route of the provider.
func (c *LazyRouteCollection) All() *RouteCollection { return c.provider.RoutesByNames(nil) }

// Get is get(): nil when there is no such route.
func (c *LazyRouteCollection) Get(name string) *Route {
	route, err := c.provider.RouteByName(name)
	if err != nil {
		return nil
	}
	return route
}

// AccessResult is the part of AccessResultInterface the access-aware router uses.
type AccessResult interface {
	IsAllowed() bool
}

// AccessResultReason is AccessResultReasonInterface.
type AccessResultReason interface {
	Reason() string
}

// RequestAccessChecker is the part of AccessManagerInterface the access-aware router uses:
// checkRequest($request, $account, TRUE).
type RequestAccessChecker interface {
	CheckRequest(ctx context.Context, request *Request, account sdk.Account) (AccessResult, error)
}

// MatchingRouter is the part of RouterInterface the access-aware router wraps.
type MatchingRouter interface {
	MatchRequest(ctx context.Context, request *Request) (*phparray.Array, error)
}

// AccessAwareRouter is Drupal\Core\Routing\AccessAwareRouter: it matches with the wrapped
// router and denies the request unless the access manager allows it. (PHP forwards every
// other method with __call; use Router() for the wrapped router.)
type AccessAwareRouter struct {
	router        MatchingRouter
	accessManager RequestAccessChecker
	account       sdk.Account
}

// NewAccessAwareRouter is new AccessAwareRouter($router, $access_manager, $account).
func NewAccessAwareRouter(router MatchingRouter, accessManager RequestAccessChecker, account sdk.Account) *AccessAwareRouter {
	return &AccessAwareRouter{router: router, accessManager: accessManager, account: account}
}

// Router is the wrapped router.
func (r *AccessAwareRouter) Router() MatchingRouter { return r.router }

// MatchRequest is matchRequest(): the request's attributes after the access check, which
// may change them.
func (r *AccessAwareRouter) MatchRequest(ctx context.Context, request *Request) (*phparray.Array, error) {
	parameters, err := r.router.MatchRequest(ctx, request)
	if err != nil {
		return nil, err
	}
	for k, v := range parameters.All() {
		request.Attributes.Set(k, v)
	}
	if err := r.checkAccess(ctx, request); err != nil {
		return nil, err
	}
	return request.Attributes, nil
}

// Match is match($pathinfo).
func (r *AccessAwareRouter) Match(ctx context.Context, pathinfo string) (*phparray.Array, error) {
	request, err := CreateRequest(pathinfo, "GET", nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotFound, err)
	}
	return r.MatchRequest(ctx, request)
}

// checkAccess is checkAccess().
func (r *AccessAwareRouter) checkAccess(ctx context.Context, request *Request) error {
	// The cacheability (if any) of this request's access check result must be applied to
	// the response.
	result, err := r.accessManager.CheckRequest(ctx, request, r.account)
	if err != nil {
		return err
	}
	// Allow a master request to set the access result for a subrequest: if an access result
	// attribute is already set, don't overwrite it.
	if !request.Attributes.Has(AccessResultAttribute) {
		request.Attributes.Set(AccessResultAttribute, result)
	}
	if !result.IsAllowed() {
		reason := ""
		if rr, ok := result.(AccessResultReason); ok {
			reason = rr.Reason()
		}
		// PHP throws a CacheableAccessDeniedHttpException for a cacheable result on a
		// cacheable request; both are 403s.
		return &HTTPException{Status: ErrAccessDenied.Status, Message: reason}
	}
	return nil
}

// ---- *Router as a route provider ----------------------------------------------------------

var _ RouteProviderInterface = (*Router)(nil)

// RouteByName is getRouteByName().
func (r *Router) RouteByName(name string) (*Route, error) {
	if route := r.byName[name]; route != nil {
		return route, nil
	}
	return nil, fmt.Errorf(`%w: Route "%s" does not exist.`, ErrRouteNotFound, name)
}

// RoutesByNames is getRoutesByNames(): every route when names is nil; unknown names are
// left out.
func (r *Router) RoutesByNames(names []string) *RouteCollection {
	out := NewRouteCollection()
	if names == nil {
		for _, route := range r.routes {
			out.Add(route.Name, route)
		}
		return out
	}
	for _, n := range names {
		if route := r.byName[n]; route != nil {
			out.Add(n, route)
		}
	}
	return out
}

// RouteCollectionForRequest is getRouteCollectionForRequest(): the routes whose path matches
// the request's path, ignoring case (RouteProvider::getRoutesByPath()).
func (r *Router) RouteCollectionForRequest(_ context.Context, request *Request) (*RouteCollection, error) {
	path := request.GetPathInfo()
	if p, err := url.PathUnescape(path); err == nil {
		path = p
	}
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
	}
	out := NewRouteCollection()
	for _, route := range r.routes {
		c, err := route.Compile()
		if err != nil || c.pathREi == nil {
			continue
		}
		if c.pathREi.MatchString(path) {
			out.Add(route.Name, route)
		}
	}
	return out, nil
}

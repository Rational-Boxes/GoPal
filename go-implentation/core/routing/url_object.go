package routing

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// UnroutedURLAssembler is Drupal\Core\Utility\UnroutedUrlAssemblerInterface.
type UnroutedURLAssembler interface {
	// Assemble is assemble($uri, $options).
	Assemble(ctx context.Context, uri string, options *phparray.Array) (string, error)
	// AssembleCollect is assemble($uri, $options, TRUE).
	AssembleCollect(ctx context.Context, uri string, options *phparray.Array) (*render.GeneratedURL, error)
}

// PathValidator is the part of Drupal\Core\Path\PathValidatorInterface Url uses.
type PathValidator interface {
	// URLIfValidWithoutAccessCheck is getUrlIfValidWithoutAccessCheck(): nil for FALSE.
	URLIfValidWithoutAccessCheck(ctx context.Context, path string) *URL
}

// RequestMatcher is Symfony's RequestMatcherInterface: matchRequest() returns the route's
// parameters (with _route, _route_object and _raw_variables) or ErrNotFound.
type RequestMatcher interface {
	MatchRequest(ctx context.Context, request *Request) (*phparray.Array, error)
}

// NamedRouteAccessChecker is the part of AccessManagerInterface Url uses: checkNamedRoute().
type NamedRouteAccessChecker interface {
	CheckNamedRoute(ctx context.Context, routeName string, parameters *phparray.Array, account sdk.Account) (bool, error)
}

// Services are the services Drupal's routing code fetches from the container (\Drupal::…).
// Gopal has no global container: they travel in the context (WithServices). Any may be nil.
type Services struct {
	// URLGenerator is the url_generator service.
	URLGenerator render.URLGenerator
	// UnroutedURLAssembler is the unrouted_url_assembler service.
	UnroutedURLAssembler UnroutedURLAssembler
	// PathValidator is the path.validator service.
	PathValidator PathValidator
	// Router is the router.no_access_checks service.
	Router RequestMatcher
	// AccessManager is the access_manager service.
	AccessManager NamedRouteAccessChecker
	// RequestContext is the router.request_context service.
	RequestContext *RequestContext
}

type servicesKey struct{}

// WithServices returns ctx carrying s.
func WithServices(ctx context.Context, s *Services) context.Context {
	return context.WithValue(ctx, servicesKey{}, s)
}

// ServicesFrom returns the services in ctx; never nil (empty when ctx has none).
func ServicesFrom(ctx context.Context) *Services {
	if ctx != nil {
		if s, _ := ctx.Value(servicesKey{}).(*Services); s != nil {
			return s
		}
	}
	return &Services{}
}

// URL is Drupal\Core\Url: a routed URL (route name, parameters, options) or an unrouted one
// (a URI: external, or base: relative to the site).
type URL struct {
	routeName       string
	routeParameters *phparray.Array
	options         *phparray.Array
	external        bool
	unrouted        bool
	uri             string
	internalPath    *string

	urlGenerator  render.URLGenerator
	urlAssembler  UnroutedURLAssembler
	accessManager NamedRouteAccessChecker
}

// NewURL is new Url($route_name, $route_parameters, $options); nil arrays are empty.
func NewURL(routeName string, routeParameters, options *phparray.Array) *URL {
	if routeParameters == nil {
		routeParameters = phparray.New()
	}
	if options == nil {
		options = phparray.New()
	}
	return &URL{routeName: routeName, routeParameters: routeParameters, options: options}
}

// FromRoute is Url::fromRoute().
func FromRoute(name string, params, options *phparray.Array) *URL {
	return NewURL(name, params, options)
}

// FromExternal is Url::fromUri() for an external URI (http, https, …): it never fails.
func FromExternal(uri string, options *phparray.Array) *URL {
	if options == nil {
		options = phparray.New()
	}
	u := NewURL(uri, nil, options)
	u.external = true
	u.SetOption("external", true)
	return u.setUnrouted()
}

// FromRouteMatch is Url::fromRouteMatch().
func FromRouteMatch(m RouteMatchInterface) (*URL, error) {
	if m.RouteObject() == nil {
		return nil, fmt.Errorf("%w: Route required", ErrInvalidArgument)
	}
	return NewURL(m.RouteName(), m.RawParameters().Copy(), nil), nil
}

// FromUserInput is Url::fromUserInput(): a path beginning with "/", "?" or "#".
func FromUserInput(ctx context.Context, userInput string, options *phparray.Array) (*URL, error) {
	// Ensuring one of these initial characters also enforces that what is passed is a
	// relative URI reference rather than an absolute URI, because these are URI reserved
	// characters that a scheme name may not start with.
	if !strings.HasPrefix(userInput, "/") && !strings.HasPrefix(userInput, "#") && !strings.HasPrefix(userInput, "?") {
		return nil, fmt.Errorf("%w: The user-entered string '%s' must begin with a '/', '?', or '#'.", ErrInvalidArgument, userInput)
	}
	// fromUri() requires an absolute URI, so prepend the appropriate scheme name.
	return FromURI(ctx, "internal:"+userInput, options)
}

var baseDigit = regexp.MustCompile(`^base:\d`)

// FromURI is Url::fromUri(): entity:, internal:, route:, base: and external URIs. internal:
// URIs use the path validator of the Services in ctx.
func FromURI(ctx context.Context, uri string, options *phparray.Array) (*URL, error) {
	options = copyOrNew(options)
	// parse_url() incorrectly parses base:number/... as hostname:port/... and not the
	// scheme. Prevent that by prefixing the path with a slash.
	if baseDigit.MatchString(uri) {
		uri = strings.ReplaceAll(uri, "base:", "base:/")
	}
	parts, ok := utility.ParseURLPHP(uri)
	if !ok {
		return nil, fmt.Errorf("%w: The URI '%s' is malformed.", ErrInvalidArgument, uri)
	}
	// We support protocol-relative URLs.
	if strings.HasPrefix(uri, "//") {
		parts.Scheme, parts.HasScheme = "", true
	} else if parts.Scheme == "" || parts.Scheme == "0" {
		return nil, fmt.Errorf("%w: The URI '%s' is invalid. You must use a valid URI scheme.", ErrInvalidArgument, uri)
	}
	// Discard empty fragment in options for consistency with parse_url().
	if f, ok := options.Get("fragment"); ok && f != nil && phparray.ScalarString(f) == "" {
		options.Delete("fragment")
	}
	// Extract query parameters and fragment and merge them into uriOptions, but preserve the
	// original options for the fallback case.
	uriOptions := options.Copy()
	if parts.HasFragment && parts.Fragment != "" {
		if !uriOptions.Has("fragment") {
			uriOptions.Set("fragment", parts.Fragment)
		}
	}
	if parts.HasQuery && parts.Query != "" && parts.Query != "0" {
		uriQuery := utility.ParseStr(parts.Query)
		if q, ok := uriOptions.Get("query"); ok && q != nil {
			merged, _ := q.(*phparray.Array)
			merged = copyOrNew(merged)
			union(merged, uriQuery)
			uriOptions.Set("query", merged)
		} else {
			uriOptions.Set("query", uriQuery)
		}
	}
	switch parts.Scheme {
	case "entity":
		return fromEntityURI(parts.Path, uriOptions, uri)
	case "internal":
		return fromInternalURI(ctx, parts.Path, uriOptions)
	case "route":
		return fromRouteURI(parts.Path, uriOptions, uri)
	}
	u := NewURL(uri, nil, options)
	if parts.Scheme != "base" {
		u.external = true
		u.SetOption("external", true)
	}
	return u.setUnrouted(), nil
}

// fromEntityURI is fromEntityUri().
func fromEntityURI(path string, options *phparray.Array, uri string) (*URL, error) {
	entityTypeID, entityID, found := strings.Cut(path, "/")
	if found && entityID == "" {
		return nil, fmt.Errorf("%w: The entity URI '%s' is invalid. You must specify the entity id in the URL. e.g., entity:node/1 for loading the canonical path to node entity with id 1.", ErrInvalidArgument, uri)
	}
	var id any = entityID
	if !found {
		// PHP's list() leaves the missing element NULL.
		id = nil
	}
	return NewURL("entity."+entityTypeID+".canonical", phparray.Of(entityTypeID, id), options), nil
}

// fromInternalURI is fromInternalUri().
func fromInternalURI(ctx context.Context, path string, options *phparray.Array) (*URL, error) {
	// Both PathValidator::getUrlIfValidWithoutAccessCheck() and 'base:' URIs only
	// accept/contain paths without a leading slash, unlike 'internal:' URIs, for which the
	// leading slash means "relative to Drupal root" and "relative to Symfony app root" (just
	// like in Symfony/Drupal routes).
	switch {
	case path == "" || path == "0":
		path = "<none>"
	case path == "/":
		path = "<front>"
	default:
		if path[0] != '/' {
			return nil, fmt.Errorf("%w: The internal path component '%s' is invalid. Its path component must have a leading slash, e.g. internal:/foo.", ErrInvalidArgument, path)
		}
		// Remove the leading slash.
		path = path[1:]
		if utility.IsExternal(path) {
			return nil, fmt.Errorf("%w: The internal path component '%s' is external. You are not allowed to specify an external URL together with internal:/.", ErrInvalidArgument, path)
		}
	}
	var u *URL
	if v := ServicesFrom(ctx).PathValidator; v != nil {
		u = v.URLIfValidWithoutAccessCheck(ctx, path)
	}
	if u == nil {
		var err error
		if u, err = FromURI(ctx, "base:"+path, options); err != nil {
			return nil, err
		}
	}
	// Allow specifying additional options.
	merged := options.Copy()
	union(merged, u.Options())
	u.SetOptions(merged)
	return u, nil
}

// fromRouteURI is fromRouteUri().
func fromRouteURI(path string, options *phparray.Array, uri string) (*URL, error) {
	routeName, params, _ := strings.Cut(path, ";")
	if routeName == "" {
		return nil, fmt.Errorf("%w: The route URI '%s' is invalid. You must have a route name in the URI. e.g., route:system.admin", ErrInvalidArgument, uri)
	}
	routeParameters := phparray.New()
	if params != "" && params != "0" {
		routeParameters = utility.ParseStr(params)
	}
	return NewURL(routeName, routeParameters, options), nil
}

// CreateFromRequest is Url::createFromRequest(): the request matched by the router of the
// Services in ctx (router.no_access_checks), with the request's query.
func CreateFromRequest(ctx context.Context, request *Request) (*URL, error) {
	router := ServicesFrom(ctx).Router
	if router == nil {
		return nil, errors.New("routing: no router.no_access_checks service in the context")
	}
	// We use the router without access checks because URL objects might be created and stored
	// for different users.
	result, err := router.MatchRequest(ctx, request)
	if err != nil {
		return nil, err
	}
	routeName := phparray.ScalarString(result.Value(RouteNameAttribute))
	routeParameters, _ := result.Value(RawVariablesAttribute).(*phparray.Array)
	return NewURL(routeName, copyOrNew(routeParameters), phparray.Of("query", copyOrNew(request.Query))), nil
}

// setUnrouted is setUnrouted(): what was passed in as the route name is actually the URI.
func (u *URL) setUnrouted() *URL {
	u.unrouted = true
	u.uri = u.routeName
	u.routeName = ""
	u.routeParameters = phparray.New()
	return u
}

// ToURIString is toUriString().
func (u *URL) ToURIString() string {
	var uri string
	if u.IsRouted() {
		uri = "route:" + u.routeName
		if u.routeParameters.Len() > 0 {
			uri += ";" + utility.BuildQuery(u.routeParameters, "")
		}
	} else {
		uri = u.uri
	}
	query := ""
	if q, ok := u.options.Value("query").(*phparray.Array); ok && q.Len() > 0 {
		query = "?" + utility.BuildQuery(q, "")
	}
	fragment := ""
	if f, ok := u.options.Get("fragment"); ok && f != nil && phparray.ScalarString(f) != "" {
		fragment = "#" + phparray.ScalarString(f)
	}
	return uri + query + fragment
}

// IsExternal is isExternal().
func (u *URL) IsExternal() bool { return u.external }

// IsRouted is isRouted().
func (u *URL) IsRouted() bool { return !u.unrouted }

// RouteName is getRouteName() for callers that checked IsRouted(): "" for an unrouted URL.
func (u *URL) RouteName() string { return u.routeName }

// RouteParameters is getRouteParameters() for callers that checked IsRouted(): empty for an
// unrouted URL.
func (u *URL) RouteParameters() *phparray.Array { return u.routeParameters }

// GetRouteName is getRouteName(): ErrUnexpectedValue for an unrouted URL.
func (u *URL) GetRouteName() (string, error) {
	if u.unrouted {
		return "", u.noRoute()
	}
	return u.routeName, nil
}

// GetRouteParameters is getRouteParameters(): ErrUnexpectedValue for an unrouted URL.
func (u *URL) GetRouteParameters() (*phparray.Array, error) {
	if u.unrouted {
		return nil, u.noRoute()
	}
	return u.routeParameters, nil
}

// SetRouteParameters is setRouteParameters().
func (u *URL) SetRouteParameters(parameters *phparray.Array) error {
	if u.unrouted {
		return u.noRoute()
	}
	u.routeParameters = copyOrNew(parameters)
	return nil
}

// SetRouteParameter is setRouteParameter().
func (u *URL) SetRouteParameter(key string, value any) error {
	if u.unrouted {
		return u.noRoute()
	}
	u.routeParameters.Set(key, value)
	return nil
}

func (u *URL) noRoute() error {
	return fmt.Errorf("%w: %s has no corresponding route.", ErrUnexpectedValue, u.uri)
}

// Options is getOptions().
func (u *URL) Options() *phparray.Array { return u.options }

// Option is getOption(): nil when unset or NULL.
func (u *URL) Option(name string) any { return u.options.Value(name) }

// SetOptions is setOptions().
func (u *URL) SetOptions(o *phparray.Array) *URL { u.options = copyOrNew(o); return u }

// SetOption is setOption().
func (u *URL) SetOption(name string, v any) *URL { u.options.Set(name, v); return u }

// MergeOptions is mergeOptions(): NestedArray::mergeDeep().
func (u *URL) MergeOptions(options *phparray.Array) *URL {
	u.options = utility.MergeDeep(u.options, options)
	return u
}

// GetURI is getUri(): ErrUnexpectedValue for a routed URL.
func (u *URL) GetURI() (string, error) {
	if !u.unrouted {
		return "", fmt.Errorf("%w: This URL has a Drupal route, so the canonical form is not a URI.", ErrUnexpectedValue)
	}
	return u.uri, nil
}

// SetAbsolute is setAbsolute().
func (u *URL) SetAbsolute(absolute bool) *URL { return u.SetOption("absolute", absolute) }

// Clone is clone $url.
func (u *URL) Clone() *URL {
	c := *u
	c.routeParameters, c.options = copyOrNew(u.routeParameters), copyOrNew(u.options)
	return &c
}

// ClassName is the PHP class, for Twig tests and debugging.
func (u *URL) ClassName() string { return `Drupal\Core\Url` }

// ToString is toString(). An unrouted URL is assembled by the unrouted URL assembler (set,
// or from the Services in ctx; without one, Gopal appends the query and fragment itself).
func (u *URL) ToString(ctx context.Context) (string, error) {
	if u.unrouted {
		if a := u.unroutedURLAssembler(ctx); a != nil {
			return a.Assemble(ctx, u.uri, u.options)
		}
		return externalString(u), nil
	}
	g := u.generator(ctx)
	if g == nil {
		return "", errNoURLGenerator
	}
	return g.GenerateFromRoute(ctx, u.routeName, u.routeParameters, u.options)
}

// ToGeneratedURL is toString(TRUE): the URL with its bubbleable metadata.
func (u *URL) ToGeneratedURL(ctx context.Context) (*render.GeneratedURL, error) {
	if u.unrouted {
		if a := u.unroutedURLAssembler(ctx); a != nil {
			return a.AssembleCollect(ctx, u.uri, u.options)
		}
		return render.NewGeneratedURL().SetGeneratedURL(externalString(u)), nil
	}
	g := u.generator(ctx)
	if g == nil {
		return nil, errNoURLGenerator
	}
	return g.GenerateFromRouteCollect(ctx, u.routeName, u.routeParameters, u.options)
}

var errNoURLGenerator = errors.New("routing: no URL generator is set on the Url or in the context")

// InternalPath is getInternalPath(), computed once.
func (u *URL) InternalPath(ctx context.Context) (string, error) {
	if u.unrouted {
		return "", fmt.Errorf("%w: Unrouted URIs do not have internal representations.", ErrUnexpectedValue)
	}
	if u.internalPath == nil {
		g := u.generator(ctx)
		if g == nil {
			return "", errNoURLGenerator
		}
		p, err := g.PathFromRoute(ctx, u.routeName, u.routeParameters)
		if err != nil {
			return "", err
		}
		u.internalPath = &p
	}
	return *u.internalPath, nil
}

// Access is access($account): an unrouted URL is always accessible.
func (u *URL) Access(ctx context.Context, account sdk.Account) (bool, error) {
	if !u.IsRouted() {
		return true, nil
	}
	m := u.accessManager
	if m == nil {
		m = ServicesFrom(ctx).AccessManager
	}
	if m == nil {
		return false, errors.New("routing: no access manager is set on the Url or in the context")
	}
	return m.CheckNamedRoute(ctx, u.routeName, u.routeParameters, account)
}

// SetAccessManager sets the access manager (Drupal's tests do so through a subclass).
func (u *URL) SetAccessManager(m NamedRouteAccessChecker) *URL { u.accessManager = m; return u }

// SetURLGenerator is setUrlGenerator(): it forgets the computed internal path.
func (u *URL) SetURLGenerator(g render.URLGenerator) *URL {
	u.urlGenerator = g
	u.internalPath = nil
	return u
}

// SetUnroutedURLAssembler is setUnroutedUrlAssembler().
func (u *URL) SetUnroutedURLAssembler(a UnroutedURLAssembler) *URL { u.urlAssembler = a; return u }

func (u *URL) generator(ctx context.Context) render.URLGenerator {
	if u.urlGenerator != nil {
		return u.urlGenerator
	}
	return ServicesFrom(ctx).URLGenerator
}

func (u *URL) unroutedURLAssembler(ctx context.Context) UnroutedURLAssembler {
	if u.urlAssembler != nil {
		return u.urlAssembler
	}
	return ServicesFrom(ctx).UnroutedURLAssembler
}

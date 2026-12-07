package access

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// DefaultAccessCheck is Drupal\Core\Access\DefaultAccessCheck, for the _access requirement.
type DefaultAccessCheck struct{}

// Access is access().
func (DefaultAccessCheck) Access(_ context.Context, args *Arguments) (Result, error) {
	return DefaultAccess(args.Route), nil
}

// DefaultAccess is DefaultAccessCheck::access($route): allowed for _access "TRUE", forbidden
// for "FALSE", neutral otherwise.
func DefaultAccess(route Route) *AccessResult {
	v, ok := requirement(route, "_access")
	switch {
	case ok && v == "TRUE":
		return Allowed()
	case ok && v == "FALSE":
		return Forbidden()
	default:
		return Neutral()
	}
}

// ErrBadMethodCall is BadMethodCallException.
var ErrBadMethodCall = errors.New("access: bad method call")

// CallableResolver is the part of Drupal\Core\Utility\CallableResolver that
// CustomAccessCheck uses: the access callback a _custom_access definition names. An error
// is its InvalidArgumentException.
type CallableResolver interface {
	CallableFromDefinition(definition string) (CheckFunc, error)
}

// CustomAccessCheck is Drupal\Core\Access\CustomAccessCheck, for the _custom_access
// requirement.
type CustomAccessCheck struct {
	CallableResolver         CallableResolver
	ArgumentsResolverFactory ArgumentsResolverFactory
}

// Access is access(): the named callback's result.
func (c *CustomAccessCheck) Access(ctx context.Context, args *Arguments) (Result, error) {
	return c.AccessRoute(ctx, args.Route, args.RouteMatch, args.Account, args.Request)
}

// AccessRoute is access($route, $route_match, $account, $request).
func (c *CustomAccessCheck) AccessRoute(ctx context.Context, route Route, routeMatch *RouteMatch, account sdk.Account, request *http.Request) (Result, error) {
	definition, _ := requirement(route, "_custom_access")
	callable, err := c.CallableResolver.CallableFromDefinition(definition)
	if err != nil {
		// The custom access controller method was not found.
		return nil, fmt.Errorf("%w: The \"%s\" method is not callable as a _custom_access callback in route \"%s\"", ErrBadMethodCall, definition, route.GetPath())
	}
	factory := c.ArgumentsResolverFactory
	if factory == nil {
		factory = DefaultArgumentsResolverFactory{}
	}
	resolved := factory.ArgumentsResolver(routeMatch, account, request)
	return callable(ctx, resolved)
}

// CSRFTokens is the part of CsrfTokenGenerator that the CSRF access check and route processor
// use. *CsrfTokenGenerator is one.
type CSRFTokens interface {
	Get(ctx context.Context, value string) (string, error)
	Validate(ctx context.Context, token, value string) (bool, error)
}

// CsrfAccessCheck is Drupal\Core\Access\CsrfAccessCheck, for the _csrf_token requirement:
// the token query argument must be the token of the route's path.
type CsrfAccessCheck struct {
	CsrfToken CSRFTokens
}

// Access is access() as a Check: it needs the request.
func (c *CsrfAccessCheck) Access(ctx context.Context, args *Arguments) (Result, error) {
	return c.AccessRoute(ctx, args.Route, args.Request, args.RouteMatch)
}

// AccessRoute is access($route, $request, $route_match).
func (c *CsrfAccessCheck) AccessRoute(ctx context.Context, route Route, request *http.Request, routeMatch *RouteMatch) (*AccessResult, error) {
	path := GenerateRoutePath(route, routeMatch.RawParameters())
	var query map[string][]string
	if request != nil {
		query = request.URL.Query()
	}
	token := ""
	if v, ok := query["token"]; ok && len(v) > 0 {
		token = v[len(v)-1]
	}
	valid, err := c.CsrfToken.Validate(ctx, token, path)
	if err != nil {
		return nil, err
	}
	var result *AccessResult
	if valid {
		result = Allowed()
	} else if _, ok := query["token"]; ok {
		result = Forbidden("'csrf_token' URL query argument is invalid.")
	} else {
		result = Forbidden("'csrf_token' URL query argument is missing.")
	}
	// Not cacheable because the CSRF token is highly dynamic.
	return result.SetCacheMaxAge(0), nil
}

var unreplacedPlaceholder = regexp.MustCompile(`/\{[^}]+\}`)

// GenerateRoutePath is RoutePathGenerationTrait::generateRoutePath(): the route's path
// without its leading slash, with the parameters substituted; placeholders left over are
// removed with the slash before them, and trailing slashes are trimmed.
func GenerateRoutePath(route Route, parameters *phparray.Array) string {
	path := strings.TrimLeft(route.GetPath(), "/")
	if parameters != nil {
		for k, v := range parameters.All() {
			if v != nil {
				path = strings.ReplaceAll(path, "{"+phparray.ScalarString(k)+"}", phparray.ScalarString(v))
			}
		}
	}
	path = unreplacedPlaceholder.ReplaceAllString(path, "")
	return strings.TrimRight(path, "/")
}

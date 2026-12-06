package routing

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// URL is Drupal\Core\Url: a routed URL (route name, parameters, options) or an external one.
type URL struct {
	route    string
	params   *phparray.Array
	options  *phparray.Array
	external string
}

// FromRoute is Url::fromRoute().
func FromRoute(name string, params, options *phparray.Array) *URL {
	if params == nil {
		params = phparray.New()
	}
	if options == nil {
		options = phparray.New()
	}
	return &URL{route: name, params: params, options: options}
}

// FromExternal is Url::fromUri() for an external URI (http, https, ...).
func FromExternal(uri string, options *phparray.Array) *URL {
	if options == nil {
		options = phparray.New()
	}
	options.Set("external", true)
	return &URL{external: uri, options: options}
}

// IsExternal is isExternal().
func (u *URL) IsExternal() bool { return u.external != "" }

// IsRouted is isRouted().
func (u *URL) IsRouted() bool { return u.external == "" }

// RouteName is getRouteName().
func (u *URL) RouteName() string { return u.route }

// RouteParameters is getRouteParameters().
func (u *URL) RouteParameters() *phparray.Array { return u.params }

// Options is getOptions().
func (u *URL) Options() *phparray.Array { return u.options }

// SetOptions is setOptions().
func (u *URL) SetOptions(o *phparray.Array) *URL { u.options = o; return u }

// SetOption is setOption().
func (u *URL) SetOption(name string, v any) *URL { u.options.Set(name, v); return u }

// Clone is clone $url.
func (u *URL) Clone() *URL {
	return &URL{route: u.route, params: u.params.Copy(), options: u.options.Copy(), external: u.external}
}

// ClassName is the PHP class, for Twig tests and debugging.
func (u *URL) ClassName() string { return `Drupal\Core\Url` }

// CSRFTokenGenerator is the csrf_token service's get().
type CSRFTokenGenerator interface {
	Get(ctx context.Context, value string) string
}

// Generator is Drupal\Core\Routing\UrlGenerator with the outbound route processors Gopal
// has: <current> and _csrf_token (CsrfRouteProcessor, which adds the token query argument).
type Generator struct {
	Router *Router
	CSRF   CSRFTokenGenerator
}

// decodedChars are the characters UrlGenerator keeps unencoded in paths.
var decodedChars = strings.NewReplacer(
	"%2F", "/", "%40", "@", "%3A", ":", "%3B", ";", "%2C", ",", "%3D", "=", "%2B", "+",
	"%21", "!", "%2A", "*", "%7C", "|",
)

// path is the route's path with its parameters, without the base path; extra parameters are
// dropped (Drupal paths never carry parameters in the query string).
func (g *Generator) path(ctx context.Context, name string, params *phparray.Array) (*Route, string, error) {
	if name == "<current>" {
		if req := sdk.FromContext(ctx); req != nil && req.HTTP != nil {
			return &Route{Name: name, Requirements: phparray.New(), Options: phparray.New()}, req.HTTP.URL.EscapedPath(), nil
		}
		return nil, "/", nil
	}
	route := g.Router.Route(name)
	if route == nil {
		return nil, "", fmt.Errorf("routing: route %q does not exist", name)
	}
	path := route.Path
	for _, v := range route.variables {
		value, ok := params.Get(v)
		if !ok || value == nil {
			value = route.Defaults.Value(v)
		}
		if value == nil {
			return nil, "", fmt.Errorf("routing: route %q needs parameter %q", name, v)
		}
		path = strings.Replace(path, "{"+v+"}", decodedChars.Replace(url.PathEscape(paramString(value))), 1)
	}
	return route, path, nil
}

func paramString(v any) string {
	if id, ok := v.(interface{ ID() int64 }); ok {
		return fmt.Sprint(id.ID())
	}
	return phparray.ScalarString(v)
}

// InternalPath is getPathFromRoute(): the route's path without the leading slash, as Url's
// getInternalPath() gives it.
func (g *Generator) InternalPath(ctx context.Context, name string, params *phparray.Array) (string, error) {
	_, path, err := g.path(ctx, name, params)
	return strings.TrimPrefix(path, "/"), err
}

// GenerateFromRoute is generateFromRoute(): the URL of a route, with the options query,
// fragment and absolute.
func (g *Generator) GenerateFromRoute(ctx context.Context, name string, params, options *phparray.Array) (string, error) {
	if params == nil {
		params = phparray.New()
	}
	if options == nil {
		options = phparray.New()
	} else {
		options = options.Copy()
	}
	route, path, err := g.path(ctx, name, params)
	if err != nil {
		return "", err
	}
	if route != nil {
		if _, ok := route.Requirement("_csrf_token"); ok && g.CSRF != nil {
			query, _ := options.Value("query").(*phparray.Array)
			if query == nil {
				query = phparray.New()
				options.Set("query", query)
			}
			query.Set("token", g.CSRF.Get(ctx, strings.TrimPrefix(path, "/")))
		}
	}
	return g.finish(ctx, path, options), nil
}

// finish adds the query, fragment and scheme and host (absolute) to a path.
func (g *Generator) finish(ctx context.Context, path string, options *phparray.Array) string {
	out := path
	if query, ok := options.Value("query").(*phparray.Array); ok && query.Len() > 0 {
		out += "?" + utility.BuildQuery(query, "")
	}
	if fragment := phparray.ScalarString(options.Value("fragment")); fragment != "" {
		out += "#" + fragment
	}
	if phparray.ToBool(options.Value("absolute")) {
		out = baseURL(ctx) + out
	}
	return out
}

// baseURL is the request's scheme and host.
func baseURL(ctx context.Context) string {
	req := sdk.FromContext(ctx)
	if req == nil || req.HTTP == nil {
		return "http://localhost"
	}
	scheme := "http"
	if req.HTTP.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + req.HTTP.Host
}

// ToString is Url::toString(): the URL as a string.
func (g *Generator) ToString(ctx context.Context, u *URL) (string, error) {
	if u.IsExternal() {
		out := u.external
		if query, ok := u.options.Value("query").(*phparray.Array); ok && query.Len() > 0 {
			sep := "?"
			if strings.Contains(out, "?") {
				sep = "&"
			}
			out += sep + utility.BuildQuery(query, "")
		}
		if fragment := phparray.ScalarString(u.options.Value("fragment")); fragment != "" {
			out += "#" + fragment
		}
		return out, nil
	}
	return g.GenerateFromRoute(ctx, u.route, u.params, u.options)
}

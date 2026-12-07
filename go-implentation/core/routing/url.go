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

// Generator is Drupal\Core\Routing\UrlGenerator with <current> and the outbound route
// processors (route_processor_manager).
type Generator struct {
	Router *Router
	// RouteProcessor is the route_processor_manager service (such as RouteProcessorCsrf, which
	// adds the token parameter to _csrf_token routes); nil runs none. It is called without
	// bubbleable metadata.
	RouteProcessor OutboundRouteProcessor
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
	// UrlGenerator::doGenerate(): trailing optional variables whose value is their default
	// are left out, with the separator before them.
	matches := placeholder.FindAllStringSubmatchIndex(path, -1)
	for i := len(matches) - 1; i >= route.firstOptional(matches); i-- {
		v := path[matches[i][2]:matches[i][3]]
		if value, ok := params.Get(v); ok && value != nil && paramString(value) != paramString(route.Defaults.Value(v)) {
			break
		}
		path = path[:matches[i][0]-1]
	}
	for _, v := range route.variables {
		if !strings.Contains(path, "{"+v+"}") {
			continue
		}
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
	if route != nil && g.RouteProcessor != nil {
		processed := params.Copy()
		g.RouteProcessor.ProcessOutbound(ctx, name, route, processed, nil)
		// doGenerate(): $query_params += array_diff_key($parameters, $variables, $defaults),
		// where $query_params is the query option. adapt: only the parameters the processors
		// added become query arguments; callers' other extra parameters are still dropped.
		for k, v := range processed.All() {
			if params.Has(k) {
				continue
			}
			query, _ := options.Value("query").(*phparray.Array)
			if query == nil {
				query = phparray.New()
			} else {
				query = query.Copy()
			}
			if !query.Has(k) {
				query.Set(k, v)
			}
			options.Set("query", query)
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
	if !u.IsRouted() {
		return externalString(u), nil
	}
	return g.GenerateFromRoute(ctx, u.routeName, u.routeParameters, u.options)
}

// externalString is an unrouted URL with its options' query and fragment: what Gopal uses
// when there is no unrouted URL assembler. A base: URI becomes a root-relative path.
func externalString(u *URL) string {
	out := u.uri
	if rest, ok := strings.CutPrefix(out, "base:"); ok {
		out = "/" + strings.TrimLeft(rest, "/")
	}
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
	return out
}

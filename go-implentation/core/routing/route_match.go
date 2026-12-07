package routing

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// RouteMatchInterface is Drupal\Core\Routing\RouteMatchInterface. The parameter bags are
// their all(): a PHP array the caller must not change. A NULL route name is "".
type RouteMatchInterface interface {
	RouteName() string
	RouteObject() *Route
	Parameter(name string) any
	Parameters() *phparray.Array
	RawParameter(name string) any
	RawParameters() *phparray.Array
}

// RouteMatch is Drupal\Core\Routing\RouteMatch.
type RouteMatch struct {
	routeName     string
	route         *Route
	parameters    *phparray.Array
	rawParameters *phparray.Array
}

var _ RouteMatchInterface = (*RouteMatch)(nil)

// NewRouteMatch is new RouteMatch($route_name, $route, $parameters, $raw_parameters): the
// parameters are filtered to the route's (its path and host variables, and its defaults not
// starting with "_"). parameters and rawParameters may be nil.
func NewRouteMatch(routeName string, route *Route, parameters, rawParameters *phparray.Array) *RouteMatch {
	m := &RouteMatch{routeName: routeName, route: route}
	names := m.parameterNames()
	m.parameters = intersectKey(parameters, names)
	m.rawParameters = intersectKey(rawParameters, names)
	return m
}

// intersectKey is array_intersect_key($a, $names).
func intersectKey(a *phparray.Array, names *phparray.Array) *phparray.Array {
	out := phparray.New()
	for k, v := range a.All() {
		if names.Has(k) {
			out.Set(k, v)
		}
	}
	return out
}

// RouteMatchFromRequest is RouteMatch::createFromRequest(): a NullRouteMatch when the request
// has not been routed.
func RouteMatchFromRequest(request *Request) RouteMatchInterface {
	route, _ := request.Attributes.Value(RouteObjectAttribute).(*Route)
	if route == nil {
		return NullRouteMatch{}
	}
	raw := phparray.New()
	if r, ok := request.Attributes.Value(RawVariablesAttribute).(*phparray.Array); ok {
		raw = r
	}
	name := phparray.ScalarString(request.Attributes.Value(RouteNameAttribute))
	return NewRouteMatch(name, route, request.Attributes, raw)
}

// RouteName is getRouteName().
func (m *RouteMatch) RouteName() string { return m.routeName }

// RouteObject is getRouteObject().
func (m *RouteMatch) RouteObject() *Route { return m.route }

// Parameter is getParameter().
func (m *RouteMatch) Parameter(name string) any { return m.parameters.Value(name) }

// Parameters is getParameters()->all().
func (m *RouteMatch) Parameters() *phparray.Array { return m.parameters }

// RawParameter is getRawParameter().
func (m *RouteMatch) RawParameter(name string) any { return m.rawParameters.Value(name) }

// RawParameters is getRawParameters()->all().
func (m *RouteMatch) RawParameters() *phparray.Array { return m.rawParameters }

// parameterNames is getParameterNames(): name => name.
func (m *RouteMatch) parameterNames() *phparray.Array {
	names := phparray.New()
	if m.route == nil {
		return names
	}
	// Variables defined in path and host patterns are route parameters.
	if c, err := m.route.Compile(); err == nil {
		for _, v := range c.Variables {
			names.Set(v, v)
		}
	}
	// Route defaults that do not start with a leading "_" are also parameters, even if they
	// are not included in path or host patterns.
	for k := range m.route.Defaults.All() {
		name := phparray.ScalarString(k)
		if !names.Has(k) && !strings.HasPrefix(name, "_") {
			names.Set(k, name)
		}
	}
	return names
}

// NullRouteMatch is Drupal\Core\Routing\NullRouteMatch: no route.
type NullRouteMatch struct{}

var _ RouteMatchInterface = NullRouteMatch{}

func (NullRouteMatch) RouteName() string              { return "" }
func (NullRouteMatch) RouteObject() *Route            { return nil }
func (NullRouteMatch) Parameter(string) any           { return nil }
func (NullRouteMatch) Parameters() *phparray.Array    { return phparray.New() }
func (NullRouteMatch) RawParameter(string) any        { return nil }
func (NullRouteMatch) RawParameters() *phparray.Array { return phparray.New() }

// CurrentRouteMatch is Drupal\Core\Routing\CurrentRouteMatch: the route match of the request
// stack's current request, kept per request once it has a route.
type CurrentRouteMatch struct {
	requestStack *RequestStack
	routeMatches map[*Request]RouteMatchInterface
}

var _ RouteMatchInterface = (*CurrentRouteMatch)(nil)

// NewCurrentRouteMatch is new CurrentRouteMatch($request_stack).
func NewCurrentRouteMatch(requestStack *RequestStack) *CurrentRouteMatch {
	return &CurrentRouteMatch{requestStack: requestStack, routeMatches: map[*Request]RouteMatchInterface{}}
}

func (c *CurrentRouteMatch) RouteName() string   { return c.CurrentRouteMatch().RouteName() }
func (c *CurrentRouteMatch) RouteObject() *Route { return c.CurrentRouteMatch().RouteObject() }
func (c *CurrentRouteMatch) Parameter(name string) any {
	return c.CurrentRouteMatch().Parameter(name)
}
func (c *CurrentRouteMatch) Parameters() *phparray.Array { return c.CurrentRouteMatch().Parameters() }
func (c *CurrentRouteMatch) RawParameter(name string) any {
	return c.CurrentRouteMatch().RawParameter(name)
}
func (c *CurrentRouteMatch) RawParameters() *phparray.Array {
	return c.CurrentRouteMatch().RawParameters()
}

// CurrentRouteMatch is getCurrentRouteMatch(): a NullRouteMatch without a request.
func (c *CurrentRouteMatch) CurrentRouteMatch() RouteMatchInterface {
	request := c.requestStack.CurrentRequest()
	if request == nil {
		return NullRouteMatch{}
	}
	return c.routeMatch(request)
}

// routeMatch is getRouteMatch().
func (c *CurrentRouteMatch) routeMatch(request *Request) RouteMatchInterface {
	if request == nil {
		return NullRouteMatch{}
	}
	if m, ok := c.routeMatches[request]; ok {
		return m
	}
	m := RouteMatchFromRequest(request)
	// Since getRouteMatch() might be invoked both before and after routing is completed, only
	// statically cache the route match after there's a matched route.
	if m.RouteObject() != nil {
		c.routeMatches[request] = m
	}
	return m
}

// ResetRouteMatch is resetRouteMatch().
func (c *CurrentRouteMatch) ResetRouteMatch() { c.routeMatches = map[*Request]RouteMatchInterface{} }

// MasterRouteMatch is getMasterRouteMatch().
func (c *CurrentRouteMatch) MasterRouteMatch() RouteMatchInterface {
	return c.routeMatch(c.requestStack.MainRequest())
}

// ParentRouteMatch is getParentRouteMatch().
func (c *CurrentRouteMatch) ParentRouteMatch() RouteMatchInterface {
	return c.routeMatch(c.requestStack.ParentRequest())
}

// RouteMatchFromRequest is getRouteMatchFromRequest().
func (c *CurrentRouteMatch) RouteMatchFromRequest(request *Request) RouteMatchInterface {
	return c.routeMatch(request)
}

package access

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// ErrAccess is AccessException.
var ErrAccess = errors.New("access: access exception")

// ErrInvalidArgument is the InvalidArgumentException of CheckProvider::loadCheck().
var ErrInvalidArgument = errors.New("access: invalid argument")

// ErrParamNotConverted is ParamNotConvertedException, which a ParamConverterManager returns
// (wrapped) when a parameter cannot be upcast.
var ErrParamNotConverted = errors.New("access: parameter not converted")

// Route is the part of Symfony's Route that access checking reads. *routing.Route
// implements it (GetPath, GetDefaults, GetRequirements, GetOptions); access does not import
// core/routing so the two packages can change independently. GetOptions must return the
// route's own array, as _access_checks is stored in it.
type Route interface {
	GetPath() string
	GetDefaults() *phparray.Array
	GetRequirements() *phparray.Array
	GetOptions() *phparray.Array
}

// requirement is $route->getRequirement($key): the requirement as a string, and whether the
// route has it.
func requirement(route Route, key string) (string, bool) {
	v, ok := route.GetRequirements().Get(key)
	return phparray.ScalarString(v), ok
}

// ErrRouteNotFound is RouteNotFoundException.
var ErrRouteNotFound = errors.New("access: route not found")

// RouteProvider is the part of RouteProviderInterface the access manager uses:
// getRouteByName(), returning an error wrapping ErrRouteNotFound for an unknown route.
type RouteProvider interface {
	RouteByName(name string) (Route, error)
}

// RouteProviderFunc adapts a function to RouteProvider.
type RouteProviderFunc func(name string) (Route, error)

// RouteByName calls f.
func (f RouteProviderFunc) RouteByName(name string) (Route, error) { return f(name) }

// Route object keys of RouteObjectInterface.
const (
	RouteName   = "_route"
	RouteObject = "_route_object"
)

// RouteMatch is Drupal\Core\Routing\RouteMatch (RouteMatchInterface): a route with its
// upcast and raw parameters, both filtered to the route's parameter names.
//
// It lives here until core/routing has a RouteMatch; routing.Match carries raw parameters
// only.
type RouteMatch struct {
	routeName     string
	route         Route
	parameters    *phparray.Array
	rawParameters *phparray.Array
}

// NewRouteMatch is `new RouteMatch($route_name, $route, $parameters, $raw_parameters)`.
func NewRouteMatch(routeName string, route Route, parameters, rawParameters *phparray.Array) *RouteMatch {
	names := parameterNames(route)
	filter := func(a *phparray.Array) *phparray.Array {
		out := phparray.New()
		if a == nil {
			return out
		}
		for k, v := range a.All() {
			if slices.Contains(names, phparray.ScalarString(k)) {
				out.Set(k, v)
			}
		}
		return out
	}
	return &RouteMatch{routeName: routeName, route: route, parameters: filter(parameters), rawParameters: filter(rawParameters)}
}

var pathVariable = regexp.MustCompile(`\{!?(\w+)\}`)

// parameterNames is RouteMatch::getParameterNames(): the path's variables and the defaults
// that do not start with "_".
func parameterNames(route Route) []string {
	var names []string
	if route == nil {
		return names
	}
	for _, m := range pathVariable.FindAllStringSubmatch(route.GetPath(), -1) {
		if !slices.Contains(names, m[1]) {
			names = append(names, m[1])
		}
	}
	if route.GetDefaults() != nil {
		for k := range route.GetDefaults().All() {
			name := phparray.ScalarString(k)
			if !slices.Contains(names, name) && !strings.HasPrefix(name, "_") {
				names = append(names, name)
			}
		}
	}
	return names
}

// RouteName is getRouteName().
func (m *RouteMatch) RouteName() string { return m.routeName }

// RouteObject is getRouteObject().
func (m *RouteMatch) RouteObject() Route { return m.route }

// Parameters is getParameters()->all(): the upcast parameters.
func (m *RouteMatch) Parameters() *phparray.Array { return m.parameters }

// Parameter is getParameter().
func (m *RouteMatch) Parameter(name string) any { return m.parameters.Value(name) }

// RawParameters is getRawParameters()->all().
func (m *RouteMatch) RawParameters() *phparray.Array { return m.rawParameters }

// Arguments is what an ArgumentsResolver offers an access check: the route, route match,
// account and request (PHP's wildcard arguments, matched by type) and the route's parameters
// by name. PHP resolves a callable's parameters by reflection; a Go check reads what it needs.
type Arguments struct {
	Route      Route
	RouteMatch *RouteMatch
	Account    sdk.Account
	// Request is nil when the check runs without the incoming request.
	Request *http.Request
	// RawParameters are the raw route parameters plus the route defaults.
	RawParameters *phparray.Array
	// Parameters are the upcast route parameters.
	Parameters *phparray.Array
}

// Get is ArgumentsResolver's lookup of a named argument: the upcast parameter, or else the
// raw one; nil when there is neither.
func (a *Arguments) Get(name string) any {
	if a.Parameters != nil {
		if v, ok := a.Parameters.Get(name); ok {
			return v
		}
	}
	if a.RawParameters != nil {
		return a.RawParameters.Value(name)
	}
	return nil
}

// ArgumentsResolverFactory is AccessArgumentsResolverFactoryInterface.
type ArgumentsResolverFactory interface {
	ArgumentsResolver(routeMatch *RouteMatch, account sdk.Account, request *http.Request) *Arguments
}

// DefaultArgumentsResolverFactory is AccessArgumentsResolverFactory.
type DefaultArgumentsResolverFactory struct{}

// ArgumentsResolver is getArgumentsResolver().
func (DefaultArgumentsResolverFactory) ArgumentsResolver(routeMatch *RouteMatch, account sdk.Account, request *http.Request) *Arguments {
	route := routeMatch.RouteObject()
	raw := union(routeMatch.RawParameters().Copy(), route.GetDefaults())
	return &Arguments{
		Route:         route,
		RouteMatch:    routeMatch,
		Account:       account,
		Request:       request,
		RawParameters: raw,
		Parameters:    routeMatch.Parameters().Copy(),
	}
}

// Check is an access check service (RoutingAccessInterface with its access method).
type Check interface {
	Access(ctx context.Context, args *Arguments) (Result, error)
}

// AppliesCheck is AccessCheckInterface: a dynamic access check that decides itself which
// routes it applies to.
type AppliesCheck interface {
	Check
	Applies(route Route) bool
}

// CheckFunc adapts a function to Check.
type CheckFunc func(ctx context.Context, args *Arguments) (Result, error)

// Access calls f.
func (f CheckFunc) Access(ctx context.Context, args *Arguments) (Result, error) { return f(ctx, args) }

// CheckProvider is Drupal\Core\Access\CheckProvider: the access check services, and which
// of them apply to a route (stored in the route's _access_checks option).
//
// PHP registers a service ID and a method name and loads the service from the container;
// Go registers the check itself.
type CheckProvider struct {
	checkIDs              []string
	checks                map[string]Check
	checksNeedRequest     map[string]string
	staticRequirementMap  map[string][]string
	dynamicRequirementMap []string
}

// NewCheckProvider is `new CheckProvider($dynamic_requirements_map, $container)`: the IDs of
// the dynamic checks, which must implement AppliesCheck.
func NewCheckProvider(dynamic []string) *CheckProvider {
	return &CheckProvider{
		checks:                map[string]Check{},
		checksNeedRequest:     map[string]string{},
		staticRequirementMap:  map[string][]string{},
		dynamicRequirementMap: slices.Clone(dynamic),
	}
}

// AddCheckService is addCheckService().
func (p *CheckProvider) AddCheckService(serviceID string, check Check, appliesChecks []string, needsIncomingRequest bool) {
	p.checkIDs = append(p.checkIDs, serviceID)
	p.checks[serviceID] = check
	if needsIncomingRequest {
		p.checksNeedRequest[serviceID] = serviceID
	}
	for _, a := range appliesChecks {
		p.staticRequirementMap[a] = append(p.staticRequirementMap[a], serviceID)
	}
}

// ChecksNeedRequest is getChecksNeedRequest().
func (p *CheckProvider) ChecksNeedRequest() map[string]string { return p.checksNeedRequest }

// SetChecks is setChecks(): stores the applicable checks in each route's _access_checks
// option.
func (p *CheckProvider) SetChecks(routes []Route) error {
	for _, route := range routes {
		checks, err := p.applies(route)
		if err != nil {
			return err
		}
		if len(checks) > 0 {
			options := route.GetOptions()
			if options == nil {
				return fmt.Errorf("%w: route %s has no options array", ErrInvalidArgument, route.GetPath())
			}
			options.Set("_access_checks", phparray.List(toAny(checks)...))
		}
	}
	return nil
}

// union is PHP's $a + $b: b's entries whose keys a lacks are appended to a.
func union(a, b *phparray.Array) *phparray.Array {
	if b == nil {
		return a
	}
	for k, v := range b.All() {
		if !a.Has(k) {
			a.Set(k, v)
		}
	}
	return a
}

func toAny(s []string) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

// LoadCheck is loadCheck().
func (p *CheckProvider) LoadCheck(serviceID string) (Check, error) {
	if !slices.Contains(p.checkIDs, serviceID) {
		return nil, fmt.Errorf("%w: No check has been registered for %s", ErrInvalidArgument, serviceID)
	}
	check := p.checks[serviceID]
	if check == nil {
		return nil, fmt.Errorf("%w: All access checks must implement AccessInterface.", ErrAccess)
	}
	return check, nil
}

func (p *CheckProvider) applies(route Route) ([]string, error) {
	var checks []string
	if route.GetRequirements() != nil {
		for k := range route.GetRequirements().All() {
			for _, id := range p.staticRequirementMap[phparray.ScalarString(k)] {
				if _, err := p.LoadCheck(id); err != nil {
					return nil, err
				}
				checks = append(checks, id)
			}
		}
	}
	for _, id := range p.dynamicRequirementMap {
		check, err := p.LoadCheck(id)
		if err != nil {
			return nil, err
		}
		a, ok := check.(AppliesCheck)
		if !ok {
			return nil, fmt.Errorf("%w: dynamic access check %s has no applies() method", ErrAccess, id)
		}
		if a.Applies(route) {
			checks = append(checks, id)
		}
	}
	return checks, nil
}

// ParamConverterManager is the part of ParamConverterManagerInterface the access manager
// uses: convert() of the defaults (parameters, route defaults, _route and _route_object).
// An error wrapping ErrParamNotConverted is ParamNotConvertedException.
type ParamConverterManager interface {
	Convert(ctx context.Context, defaults *phparray.Array) (*phparray.Array, error)
}

// Manager is Drupal\Core\Access\AccessManager: a route is accessible when the AND of its
// _access_checks allows it; with no checks the result is neutral (denied).
//
// PHP's $return_as_object flag is gone: the methods return the result, and callers that want
// a boolean call IsAllowed().
type Manager struct {
	RouteProvider            RouteProvider
	ParamConverter           ParamConverterManager
	ArgumentsResolverFactory ArgumentsResolverFactory
	// CurrentUser is the current_user service. When nil, the request scope's user
	// (sdk.FromContext) is used.
	CurrentUser   sdk.Account
	CheckProvider *CheckProvider
}

// NewManager is `new AccessManager(...)`.
func NewManager(routeProvider RouteProvider, paramConverter ParamConverterManager, argumentsResolverFactory ArgumentsResolverFactory, currentUser sdk.Account, checkProvider *CheckProvider) *Manager {
	return &Manager{RouteProvider: routeProvider, ParamConverter: paramConverter, ArgumentsResolverFactory: argumentsResolverFactory, CurrentUser: currentUser, CheckProvider: checkProvider}
}

// CheckNamedRoute is checkNamedRoute(). parameters may be nil.
func (m *Manager) CheckNamedRoute(ctx context.Context, routeName string, parameters *phparray.Array, account sdk.Account) (Result, error) {
	route, err := m.RouteProvider.RouteByName(routeName)
	if errors.Is(err, ErrRouteNotFound) {
		// Cacheable until extensions change.
		return Forbidden().AddCacheTags([]string{"config:core.extension"}), nil
	}
	if err != nil {
		return nil, err
	}
	if parameters == nil {
		parameters = phparray.New()
	} else {
		parameters = parameters.Copy()
	}
	parameters.Set(RouteName, routeName)
	parameters.Set(RouteObject, route)
	defaults := union(parameters.Copy(), route.GetDefaults())
	upcasted := defaults
	if m.ParamConverter != nil {
		upcasted, err = m.ParamConverter.Convert(ctx, defaults)
		if errors.Is(err, ErrParamNotConverted) {
			// Uncacheable because conversion of the parameter may not have been possible
			// due to dynamic circumstances.
			return Forbidden().SetCacheMaxAge(0), nil
		}
		if err != nil {
			return nil, err
		}
	}
	return m.Check(ctx, NewRouteMatch(routeName, route, upcasted, parameters), account, nil)
}

// Check is check(). account nil means the current user; request nil leaves out the checks
// that need the incoming request.
func (m *Manager) Check(ctx context.Context, routeMatch *RouteMatch, account sdk.Account, request *http.Request) (Result, error) {
	if account == nil {
		account = m.CurrentUser
		if account == nil {
			if r := sdk.FromContext(ctx); r != nil {
				account = r.User
			}
		}
	}
	route := routeMatch.RouteObject()
	var checks []string
	if options := route.GetOptions(); options != nil {
		if list, ok := options.Value("_access_checks").(*phparray.Array); ok {
			for _, v := range list.All() {
				checks = append(checks, phparray.ScalarString(v))
			}
		}
	}
	// Filter out checks which require the incoming request.
	if request == nil {
		checks = slices.DeleteFunc(checks, func(id string) bool {
			for _, need := range m.CheckProvider.ChecksNeedRequest() {
				if need == id {
					return true
				}
			}
			return false
		})
	}
	if len(checks) == 0 {
		return Neutral(), nil
	}
	factory := m.ArgumentsResolverFactory
	if factory == nil {
		factory = DefaultArgumentsResolverFactory{}
	}
	args := factory.ArgumentsResolver(routeMatch, account, request)
	result := Allowed()
	for _, id := range checks {
		r, err := m.performCheck(ctx, id, args)
		if err != nil {
			return nil, err
		}
		result = result.And(r)
	}
	return result, nil
}

func (m *Manager) performCheck(ctx context.Context, serviceID string, args *Arguments) (Result, error) {
	check, err := m.CheckProvider.LoadCheck(serviceID)
	if err != nil {
		return nil, err
	}
	r, err := check.Access(ctx, args)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, fmt.Errorf("%w: Access error in %s. Access services must return an object that implements AccessResultInterface.", ErrAccess, serviceID)
	}
	return r, nil
}

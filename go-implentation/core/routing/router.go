// Package routing is Drupal\Core\Routing with the parts of Symfony routing Drupal uses: the
// routes of the modules' *.routing.yml files, matching a request to a route, and generating
// URLs and links.
//
// Routes come from Drupal's own routing.yml files, read from the Drupal root; Go supplies
// what PHP classes supply (controllers, forms, title callbacks, access checks). Not ported
// yet: route_callbacks (dynamic routes), route subscribers and alters, inbound and outbound
// path processors (path aliases), parameter converters other than raw values, and
// requirements other than the access checks a Router is given.
package routing

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// Route is a Symfony Route as Drupal defines it in routing.yml.
type Route struct {
	Name         string
	Path         string
	Defaults     *phparray.Array
	Requirements *phparray.Array
	Options      *phparray.Array
	// Methods are the allowed HTTP methods; empty allows every method.
	Methods []string
	// Module is the module whose routing.yml defined the route.
	Module string
	// Schemes are the allowed URI schemes (routing.yml "schemes"); empty allows any.
	Schemes []string
	// Host is the host pattern (routing.yml "host"); "" matches any host.
	Host string
	// Condition is the route condition (an expression Gopal does not evaluate).
	Condition string

	pattern   *regexp.Regexp
	variables []string
	compiled  *CompiledRoute
}

// Default is a route default, such as _title or _form; "" when unset.
func (r *Route) Default(name string) string { return phparray.ScalarString(r.Defaults.Value(name)) }

// Requirement is a route requirement; ok is false when unset.
func (r *Route) Requirement(name string) (string, bool) {
	v, ok := r.Requirements.Get(name)
	return phparray.ScalarString(v), ok
}

// Option is a route option.
func (r *Route) Option(name string) any { return r.Options.Value(name) }

// IsAdmin is the _admin_route option (AdminContext::isAdminRoute()).
func (r *Route) IsAdmin() bool { return phparray.ToBool(r.Options.Value("_admin_route")) }

// Variables are the path's {placeholders}.
func (r *Route) Variables() []string { return r.variables }

var placeholder = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)

func (r *Route) compile() {
	r.variables = nil
	var pattern strings.Builder
	pattern.WriteString("^")
	last := 0
	matches := placeholder.FindAllStringSubmatchIndex(r.Path, -1)
	firstOptional := r.firstOptional(matches)
	for i, m := range matches {
		prefix := r.Path[last:m[0]]
		if i >= firstOptional {
			// The separator before an optional variable is optional with it.
			prefix = prefix[:len(prefix)-1]
		}
		pattern.WriteString(regexp.QuoteMeta(prefix))
		name := r.Path[m[2]:m[3]]
		r.variables = append(r.variables, name)
		req := "[^/]+"
		if v, ok := r.Requirement(name); ok && v != "" {
			req = v
		}
		if i >= firstOptional {
			pattern.WriteString("(?:/")
		}
		pattern.WriteString("(" + req + ")")
		last = m[1]
	}
	pattern.WriteString(regexp.QuoteMeta(r.Path[last:]))
	pattern.WriteString(strings.Repeat(")?", len(matches)-firstOptional))
	pattern.WriteString("$")
	// A requirement Go's regexp cannot compile (PCRE lookarounds) leaves the route usable for
	// URL generation only: it matches no request.
	r.pattern, _ = regexp.Compile(pattern.String())
}

// firstOptional is the index of the first optional variable, as Symfony's RouteCompiler
// decides: the trailing variables that have a default, each right after a "/", with nothing
// after the last one (/admin/config/people/ban/{default_ip} matches
// /admin/config/people/ban). len(matches) when no variable is optional.
func (r *Route) firstOptional(matches [][]int) int {
	first := len(matches)
	if first == 0 || matches[first-1][1] != len(r.Path) {
		return first
	}
	for i := len(matches) - 1; i >= 0; i-- {
		name := r.Path[matches[i][2]:matches[i][3]]
		if r.Defaults == nil || !r.Defaults.Has(name) {
			break
		}
		start := matches[i][0]
		if start == 0 || r.Path[start-1] != '/' {
			break
		}
		if i < len(matches)-1 && matches[i][1]+1 != matches[i+1][0] {
			break
		}
		first = i
	}
	return first
}

// Router holds the routes: RouteProvider, the matcher and the URL generator.
type Router struct {
	routes []*Route
	byName map[string]*Route
}

// NewRouter returns an empty router.
func NewRouter() *Router { return &Router{byName: map[string]*Route{}} }

// Add adds a route; a route with the same name replaces it.
func (r *Router) Add(route *Route) {
	if route.Defaults == nil {
		route.Defaults = phparray.New()
	}
	if route.Requirements == nil {
		route.Requirements = phparray.New()
	}
	if route.Options == nil {
		route.Options = phparray.New()
	}
	// AdminRouteSubscriber: HTML routes under /admin are admin routes.
	if (route.Path == "/admin" || strings.HasPrefix(route.Path, "/admin/")) && !route.Options.Has("_admin_route") {
		if f, ok := route.Requirement("_format"); !ok || slices.Contains(strings.Split(f, "|"), "html") {
			route.Options.Set("_admin_route", true)
		}
	}
	route.compile()
	if old, ok := r.byName[route.Name]; ok {
		r.routes = slices.DeleteFunc(r.routes, func(x *Route) bool { return x == old })
	}
	r.routes = append(r.routes, route)
	r.byName[route.Name] = route
}

// Route is getRouteByName(): nil when there is none.
func (r *Router) Route(name string) *Route { return r.byName[name] }

// LoadModuleRoutes reads a module's MODULE.routing.yml from root (the Drupal root) and adds
// its static routes. keep, when not nil, chooses the routes to add.
func (r *Router) LoadModuleRoutes(root fs.FS, module, path string, keep func(*Route) bool) error {
	data, err := fs.ReadFile(root, path+"/"+module+".routing.yml")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	decoded, err := serialization.YAMLDecode(string(data))
	if err != nil {
		return fmt.Errorf("routing: %s.routing.yml: %w", module, err)
	}
	routes, _ := decoded.(*phparray.Array)
	if routes == nil {
		return nil
	}
	for name, v := range routes.All() {
		def, ok := v.(*phparray.Array)
		n := phparray.ScalarString(name)
		if !ok || n == "route_callbacks" {
			continue
		}
		route := &Route{Name: n, Path: phparray.ScalarString(def.Value("path")), Module: module}
		route.Defaults, _ = def.Value("defaults").(*phparray.Array)
		route.Requirements, _ = def.Value("requirements").(*phparray.Array)
		route.Options, _ = def.Value("options").(*phparray.Array)
		if m, ok := def.Value("methods").(*phparray.Array); ok {
			for _, x := range m.Values() {
				route.Methods = append(route.Methods, strings.ToUpper(phparray.ScalarString(x)))
			}
		}
		if m, ok := def.Value("schemes").(*phparray.Array); ok {
			for _, x := range m.Values() {
				route.Schemes = append(route.Schemes, strings.ToLower(phparray.ScalarString(x)))
			}
		}
		if keep != nil {
			if route.Defaults == nil {
				route.Defaults = phparray.New()
			}
			if route.Requirements == nil {
				route.Requirements = phparray.New()
			}
			if route.Options == nil {
				route.Options = phparray.New()
			}
			if !keep(route) {
				continue
			}
		}
		r.Add(route)
	}
	return nil
}

// Match is the result of matching a request: the route and its raw path parameters.
type Match struct {
	Route      *Route
	Parameters map[string]string
}

// RouteName is the matched route's name.
func (m *Match) RouteName() string { return m.Route.Name }

// ErrNotFound is ResourceNotFoundException: no route has the path.
var ErrNotFound = errors.New("routing: no route found")

// MethodNotAllowedError is MethodNotAllowedException.
type MethodNotAllowedError struct{ Allowed []string }

func (e *MethodNotAllowedError) Error() string {
	return "routing: method not allowed; allowed: " + strings.Join(e.Allowed, ", ")
}

// Match is matchRequest() for an HTML request: the first route, in definition order, whose
// path and method match. Routes that require a non-HTML _format are skipped.
func (r *Router) Match(method, path string) (*Match, error) {
	if path == "" {
		path = "/"
	}
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
	}
	var allowed []string
	for _, route := range r.routes {
		if route.pattern == nil {
			continue
		}
		m := route.pattern.FindStringSubmatch(path)
		if m == nil {
			continue
		}
		if f, ok := route.Requirement("_format"); ok && !slices.Contains(strings.Split(f, "|"), "html") {
			continue
		}
		if len(route.Methods) > 0 && !slices.Contains(route.Methods, method) &&
			!(method == http.MethodHead && slices.Contains(route.Methods, http.MethodGet)) {
			allowed = append(allowed, route.Methods...)
			continue
		}
		params := map[string]string{}
		for i, name := range route.variables {
			params[name] = m[i+1]
			if m[i+1] == "" && route.Defaults != nil && route.Defaults.Has(name) {
				// An optional variable left out takes its default.
				params[name] = route.Default(name)
			}
		}
		return &Match{Route: route, Parameters: params}, nil
	}
	if allowed != nil {
		return nil, &MethodNotAllowedError{Allowed: allowed}
	}
	return nil, ErrNotFound
}

// ---- the current route --------------------------------------------------------------------

type matchKey struct{}

// WithMatch returns ctx carrying the current route match (current_route_match).
func WithMatch(ctx context.Context, m *Match) context.Context {
	return context.WithValue(ctx, matchKey{}, m)
}

// CurrentMatch is the current route match, or nil.
func CurrentMatch(ctx context.Context) *Match {
	m, _ := ctx.Value(matchKey{}).(*Match)
	return m
}

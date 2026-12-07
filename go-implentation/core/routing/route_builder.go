package routing

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
)

// The routing events (RoutingEvents).
const (
	RoutingEventStatic   = "routing.route_static"
	RoutingEventDynamic  = "routing.route_dynamic"
	RoutingEventAlter    = "routing.route_alter"
	RoutingEventFinished = "routing.route_finished"
)

// RouteBuildListener handles a route build event; collection is nil for the finished event.
type RouteBuildListener func(ctx context.Context, collection *RouteCollection) error

// RouteEventDispatcher is the event dispatcher for the routing events: listeners by event, the
// highest priority first, in subscription order within a priority.
type RouteEventDispatcher struct {
	listeners map[string][]prioritized
}

type prioritized struct {
	priority int
	listener RouteBuildListener
}

// NewRouteEventDispatcher is new EventDispatcher().
func NewRouteEventDispatcher() *RouteEventDispatcher {
	return &RouteEventDispatcher{listeners: map[string][]prioritized{}}
}

// AddListener is addListener($event, $listener, $priority).
func (d *RouteEventDispatcher) AddListener(event string, listener RouteBuildListener, priority int) {
	l := append(d.listeners[event], prioritized{priority, listener})
	sort.SliceStable(l, func(i, j int) bool { return l[i].priority > l[j].priority })
	d.listeners[event] = l
}

// Dispatch is dispatch(new RouteBuildEvent($collection), $event).
func (d *RouteEventDispatcher) Dispatch(ctx context.Context, event string, collection *RouteCollection) error {
	for _, l := range d.listeners[event] {
		if err := l.listener(ctx, collection); err != nil {
			return err
		}
	}
	return nil
}

// MatcherDumper is MatcherDumperInterface.
type MatcherDumper interface {
	AddRoutes(collection *RouteCollection)
	Dump(ctx context.Context) error
}

// CheckProvider is the part of CheckProviderInterface the route builder uses.
type CheckProvider interface {
	SetChecks(collection *RouteCollection)
}

// RouteBuilder is Drupal\Core\Routing\RouteBuilder: it rebuilds the router from the routing
// events under the router_rebuild lock.
type RouteBuilder struct {
	dumper        MatcherDumper
	lock          lock.Backend
	dispatcher    *RouteEventDispatcher
	checkProvider CheckProvider
	building      bool
	rebuildNeeded bool
}

// NewRouteBuilder is new RouteBuilder($dumper, $lock, $dispatcher, $check_provider).
func NewRouteBuilder(dumper MatcherDumper, lock lock.Backend, dispatcher *RouteEventDispatcher, checkProvider CheckProvider) *RouteBuilder {
	return &RouteBuilder{dumper: dumper, lock: lock, dispatcher: dispatcher, checkProvider: checkProvider}
}

// ErrRecursiveRebuild is the \RuntimeException of a recursive rebuild.
var ErrRecursiveRebuild = errors.New("RuntimeException: Recursive router rebuild detected.")

// SetRebuildNeeded is setRebuildNeeded().
func (b *RouteBuilder) SetRebuildNeeded() { b.rebuildNeeded = true }

// Rebuild is rebuild(): false when another request holds the lock (after waiting for it).
func (b *RouteBuilder) Rebuild(ctx context.Context) (bool, error) {
	if b.building {
		return false, ErrRecursiveRebuild
	}
	acquired, err := b.lock.Acquire(ctx, "router_rebuild", 30.0)
	if err != nil {
		return false, err
	}
	if !acquired {
		// Wait for another request that is already doing this work. We choose to block here
		// since otherwise the routes might not be available, resulting in a 404.
		_, err := b.lock.Wait(ctx, "router_rebuild", 30)
		return false, err
	}
	b.building = true
	defer func() { b.building = false }()
	collection := NewRouteCollection()
	// STATIC is supposed to be used to add new routes based static information like
	// routing.yml files or PHP attributes. DYNAMIC is supposed to be used to add new routes
	// based upon all the static defined ones. ALTER is the final step to alter all the
	// existing routes.
	for _, event := range []string{RoutingEventStatic, RoutingEventDynamic, RoutingEventAlter} {
		if err := b.dispatcher.Dispatch(ctx, event, collection); err != nil {
			return false, err
		}
	}
	b.checkProvider.SetChecks(collection)
	b.dumper.AddRoutes(collection)
	if err := b.dumper.Dump(ctx); err != nil {
		return false, err
	}
	if err := b.lock.Release(ctx, "router_rebuild"); err != nil {
		return false, err
	}
	if err := b.dispatcher.Dispatch(ctx, RoutingEventFinished, nil); err != nil {
		return false, err
	}
	b.rebuildNeeded = false
	return true, nil
}

// RebuildIfNeeded is rebuildIfNeeded().
func (b *RouteBuilder) RebuildIfNeeded(ctx context.Context) (bool, error) {
	if b.rebuildNeeded {
		return b.Rebuild(ctx)
	}
	return false, nil
}

// ControllerResolver is the part of ControllerResolverInterface YamlRouteDiscovery uses:
// getControllerFromDefinition() for a route callback. The callable returns a
// *RouteCollection, or a *phparray.Array of route name => *Route.
type ControllerResolver interface {
	ControllerFromDefinition(definition string) (func() any, error)
}

// YamlRouteDiscovery is Drupal\Core\Routing\YamlRouteDiscovery: the routes of the modules'
// routing.yml files, added on the STATIC event (priority 100, before attribute discovery).
type YamlRouteDiscovery struct {
	// Definitions is getRouteDefinitions(): provider => the parsed routing.yml.
	Definitions func(ctx context.Context) (*phparray.Array, error)
	Resolver    ControllerResolver
}

// Subscribe is getSubscribedEvents().
func (y *YamlRouteDiscovery) Subscribe(d *RouteEventDispatcher) {
	d.AddListener(RoutingEventStatic, y.OnRouteBuild, 100)
}

// OnRouteBuild is onRouteBuild().
func (y *YamlRouteDiscovery) OnRouteBuild(ctx context.Context, collection *RouteCollection) error {
	collections, err := y.collectRoutes(ctx)
	if err != nil {
		return err
	}
	for _, c := range collections {
		collection.AddCollection(c)
	}
	return nil
}

// collectRoutes is collectRoutes().
func (y *YamlRouteDiscovery) collectRoutes(ctx context.Context) ([]*RouteCollection, error) {
	definitions, err := y.Definitions(ctx)
	if err != nil {
		return nil, err
	}
	var out []*RouteCollection
	for _, v := range definitions.All() {
		routes, _ := v.(*phparray.Array)
		routes = copyOrNew(routes)
		collection := NewRouteCollection()
		// The top-level 'route_callbacks' is a list of methods in controller syntax. These
		// methods return routes, either in an array keyed by the route name, which are added
		// to the collection for this provider, or as a RouteCollection, which is added to the
		// collection.
		if callbacks, ok := routes.Value("route_callbacks").(*phparray.Array); ok {
			for _, cb := range callbacks.Values() {
				callback, err := y.Resolver.ControllerFromDefinition(phparray.ScalarString(cb))
				if err != nil {
					return nil, err
				}
				switch r := callback().(type) {
				case *RouteCollection:
					// An object is truthy even when empty.
					if r != nil {
						out = append(out, r)
					}
				case *phparray.Array:
					for name, route := range r.All() {
						if rt, ok := route.(*Route); ok {
							collection.Add(phparray.ScalarString(name), rt)
						}
					}
				}
			}
			routes.Delete("route_callbacks")
		}
		for k, v := range routes.All() {
			name := phparray.ScalarString(k)
			info, _ := v.(*phparray.Array)
			info = copyOrNew(info)
			if alias, ok := info.Get("alias"); ok && alias != nil {
				a := collection.AddAlias(name, phparray.ScalarString(alias))
				if dep, ok := info.Value("deprecated").(*phparray.Array); ok {
					a.SetDeprecated(phparray.ScalarString(dep.Value("package")), phparray.ScalarString(dep.Value("version")), phparray.ScalarString(dep.Value("message")))
				}
				continue
			}
			route, err := createRoute(info)
			if err != nil {
				return nil, fmt.Errorf("routing: route %s: %w", name, err)
			}
			collection.Add(name, route)
		}
		out = append(out, collection)
	}
	return out, nil
}

// createRoute is StaticRouteDiscoveryBase::createRoute() for a routing.yml entry (with the
// globals of resetGlobals() as defaults): routes default to Drupal's route compiler.
func createRoute(info *phparray.Array) (*Route, error) {
	options := copyOrNew(arrayValue(info, "options"))
	if !options.Has("compiler_class") {
		options.Set("compiler_class", RouteCompilerClass)
	}
	route := NewRoute(phparray.ScalarString(info.Value("path")))
	route.AddDefaults(arrayValue(info, "defaults"))
	route.AddRequirements(arrayValue(info, "requirements"))
	route.SetOptions(options)
	route.SetHost(phparray.ScalarString(info.Value("host")))
	route.SetSchemes(stringList(info.Value("schemes"))...)
	route.SetMethods(stringList(info.Value("methods"))...)
	route.SetCondition(phparray.ScalarString(info.Value("condition")))
	return route, nil
}

func arrayValue(a *phparray.Array, key string) *phparray.Array {
	v, _ := a.Value(key).(*phparray.Array)
	return v
}

// stringList is (array) $value for a string or a list of strings.
func stringList(v any) []string {
	switch x := v.(type) {
	case nil:
		return nil
	case *phparray.Array:
		var out []string
		for _, s := range x.Values() {
			out = append(out, phparray.ScalarString(s))
		}
		return out
	default:
		return []string{phparray.ScalarString(x)}
	}
}

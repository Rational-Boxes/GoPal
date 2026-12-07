package routing

import (
	"iter"
	"slices"
)

// Alias is Symfony\Component\Routing\Alias: another name for a route.
type Alias struct {
	ID         string
	Deprecated bool
	Package    string
	Version    string
	Message    string
}

// SetDeprecated is setDeprecated().
func (a *Alias) SetDeprecated(pkg, version, message string) *Alias {
	a.Deprecated, a.Package, a.Version, a.Message = true, pkg, version, message
	return a
}

// RouteCollection is Symfony\Component\Routing\RouteCollection: routes by name, in the order
// they were added.
type RouteCollection struct {
	names   []string
	routes  map[string]*Route
	aliases map[string]*Alias
}

// NewRouteCollection is new RouteCollection().
func NewRouteCollection() *RouteCollection {
	return &RouteCollection{routes: map[string]*Route{}, aliases: map[string]*Alias{}}
}

// Add is add(): a route with the same name (or an alias) is replaced, and the route goes to
// the end.
func (c *RouteCollection) Add(name string, route *Route) {
	c.unset(name)
	c.names = append(c.names, name)
	c.routes[name] = route
}

// All is all(): the routes by name, in order (a snapshot, so the collection may be changed
// while iterating, as PHP's foreach over a copy allows).
func (c *RouteCollection) All() iter.Seq2[string, *Route] {
	names := slices.Clone(c.names)
	return func(yield func(string, *Route) bool) {
		for _, n := range names {
			if !yield(n, c.routes[n]) {
				return
			}
		}
	}
}

// Names is array_keys($collection->all()).
func (c *RouteCollection) Names() []string { return slices.Clone(c.names) }

// Count is count().
func (c *RouteCollection) Count() int { return len(c.names) }

// Get is get(): the route by name or alias, or nil.
func (c *RouteCollection) Get(name string) *Route {
	visited := map[string]bool{}
	for {
		alias, ok := c.aliases[name]
		if !ok || visited[name] {
			break
		}
		visited[name] = true
		name = alias.ID
	}
	return c.routes[name]
}

// unset is unset($this->routes[$name], $this->aliases[$name]).
func (c *RouteCollection) unset(name string) bool {
	_, had := c.routes[name]
	if had {
		delete(c.routes, name)
		c.names = slices.DeleteFunc(c.names, func(n string) bool { return n == name })
	}
	delete(c.aliases, name)
	return had
}

// Remove is remove(): routes and aliases with these names, and aliases of removed routes.
func (c *RouteCollection) Remove(names ...string) {
	removed := map[string]bool{}
	for _, name := range names {
		if c.unset(name) {
			removed[name] = true
		}
	}
	for n, a := range c.aliases {
		if removed[a.ID] {
			delete(c.aliases, n)
		}
	}
}

// AddCollection is addCollection(): the other collection's routes are added at the end (a
// route already here moves to the end).
func (c *RouteCollection) AddCollection(other *RouteCollection) {
	for name, route := range other.All() {
		c.Add(name, route)
	}
	for name, alias := range other.aliases {
		c.unset(name)
		c.aliases[name] = alias
	}
}

// AddAlias is addAlias().
func (c *RouteCollection) AddAlias(name, alias string) *Alias {
	c.unset(name)
	a := &Alias{ID: alias}
	c.aliases[name] = a
	return a
}

// Aliases is getAliases().
func (c *RouteCollection) Aliases() map[string]*Alias { return c.aliases }

// GetAlias is getAlias().
func (c *RouteCollection) GetAlias(name string) *Alias { return c.aliases[name] }

// Clone is clone $collection: the routes are cloned too.
func (c *RouteCollection) Clone() *RouteCollection {
	out := NewRouteCollection()
	for name, route := range c.All() {
		out.Add(name, route.Clone())
	}
	for name, a := range c.aliases {
		cp := *a
		out.aliases[name] = &cp
	}
	return out
}

// Equal reports whether two collections hold equal routes under the same names, as
// PHPUnit's assertEquals() compares them: the order of the routes does not count (compare
// Names() for that).
func (c *RouteCollection) Equal(other *RouteCollection) bool {
	if c == nil || other == nil {
		return c == other
	}
	if len(c.names) != len(other.names) || len(c.aliases) != len(other.aliases) {
		return false
	}
	for _, n := range c.names {
		if o, ok := other.routes[n]; !ok || !c.routes[n].Equal(o) {
			return false
		}
	}
	for n, a := range c.aliases {
		if b, ok := other.aliases[n]; !ok || *a != *b {
			return false
		}
	}
	return true
}

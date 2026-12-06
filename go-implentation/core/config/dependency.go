package config

import (
	"slices"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/graph"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// EntityDependency is Drupal\Core\Config\Entity\ConfigEntityDependency: the dependencies
// of one configuration object, read from its raw data. It lives in package config (not
// config/entity) because the storage comparer needs it and config/entity imports config.
type EntityDependency struct {
	name         string
	dependencies *phparray.Array // type => list of names
}

// NewEntityDependency is `new ConfigEntityDependency($name, $values)`. Enforced dependencies
// (dependencies.enforced) are merged into the others.
func NewEntityDependency(name string, values *phparray.Array) *EntityDependency {
	d := &EntityDependency{name: name, dependencies: phparray.New()}
	deps, ok := values.Value("dependencies").(*phparray.Array)
	if !ok {
		return d
	}
	deps = deps.Copy()
	if enforced, ok := deps.Value("enforced").(*phparray.Array); ok {
		deps.Delete("enforced")
		deps = utility.MergeDeep(deps, enforced)
	}
	d.dependencies = deps
	return d
}

// Dependencies is getDependencies($type). Every configuration object depends on the module
// named by the first part of its name, so "module" always includes it.
func (d *EntityDependency) Dependencies(typ string) []string {
	out := []string{}
	if list, ok := d.dependencies.Value(typ).(*phparray.Array); ok {
		for _, v := range list.Values() {
			out = append(out, phpKeyString(v))
		}
	}
	if typ == "module" {
		provider, _, _ := strings.Cut(d.name, ".")
		if !strings.Contains(d.name, ".") {
			provider = "" // substr($name, 0, strpos($name, '.')) with no "."
		}
		out = append(out, provider)
	}
	return out
}

// HasDependency is hasDependency($type, $name).
func (d *EntityDependency) HasDependency(typ, name string) bool {
	if typ == "module" && strings.HasPrefix(d.name, name+".") {
		return true
	}
	list, ok := d.dependencies.Value(typ).(*phparray.Array)
	if !ok {
		return false
	}
	for _, v := range list.Values() {
		if phpKeyString(v) == name {
			return true
		}
	}
	return false
}

// ConfigDependencyName is getConfigDependencyName().
func (d *EntityDependency) ConfigDependencyName() string { return d.name }

// DependencyManager is Drupal\Core\Config\Entity\ConfigDependencyManager: it orders
// configuration so dependencies come before what depends on them, and finds the
// configuration that depends on a module, theme, content entity or other configuration.
// Not safe for concurrent use, like the PHP object.
type DependencyManager struct {
	data  []*EntityDependency // in data order, which decides ties
	graph []graphRow          // nil until built
}

type graphRow struct {
	name   string
	vertex *graph.Vertex
}

// SetData is setData(): data is name => raw configuration, in storage order.
func (m *DependencyManager) SetData(data *phparray.Array) *DependencyManager {
	m.data = m.data[:0]
	for k, v := range data.All() {
		values, _ := v.(*phparray.Array)
		m.data = append(m.data, NewEntityDependency(phpKeyString(k), values))
	}
	m.graph = nil
	return m
}

// UpdateData is updateData(): replaces (or adds) one object's dependencies.
func (m *DependencyManager) UpdateData(name string, dependencies *phparray.Array) *DependencyManager {
	m.graph = nil
	d := NewEntityDependency(name, phparray.Of("dependencies", dependencies))
	for i, e := range m.data {
		if e.name == name {
			m.data[i] = d
			return m
		}
	}
	m.data = append(m.data, d)
	return m
}

func (m *DependencyManager) entity(name string) *EntityDependency {
	for _, e := range m.data {
		if e.name == name {
			return e
		}
	}
	return nil
}

// buildGraph is getGraph(): a vertex per object and per dependency, with an edge from each
// dependency to its dependents, searched in reverse key order (krsort).
func (m *DependencyManager) buildGraph() []graphRow {
	if m.graph != nil {
		return m.graph
	}
	edges := phparray.New() // name => list of dependent names, in insertion order
	// add ensures the vertex exists and, unless dependent is "", records an edge to it.
	add := func(vertex, dependent string) {
		list, ok := edges.Value(vertex).(*phparray.Array)
		if !ok {
			list = phparray.New()
			edges.Set(vertex, list)
		}
		if dependent != "" && !slices.Contains(list.Values(), any(dependent)) {
			list.Append(dependent)
		}
	}
	for _, e := range m.data {
		add(e.name, "")
		for _, typ := range []string{"config", "module", "theme"} {
			for _, dep := range e.Dependencies(typ) {
				add(dep, e.name)
			}
		}
	}
	keys := phparray.Ksort(edges).Keys()
	slices.Reverse(keys) // krsort
	g := graph.New()
	names := make([]string, len(keys))
	for i, k := range keys {
		names[i] = phpKeyString(k)
		var targets []string
		for _, v := range edges.Value(k).(*phparray.Array).Values() {
			targets = append(targets, v.(string))
		}
		g.Add(names[i], targets...)
	}
	result := g.SearchAndSort()
	m.graph = make([]graphRow, len(names))
	for i, n := range names {
		m.graph[i] = graphRow{name: n, vertex: result[n]}
	}
	return m.graph
}

// sorted is array_multisort() of the graph by weight (ascending or descending) and then by
// name (SORT_NATURAL | SORT_FLAG_CASE); PHP's sort is stable.
func (m *DependencyManager) sorted(weightDesc bool) []graphRow {
	rows := slices.Clone(m.buildGraph())
	sort.SliceStable(rows, func(i, j int) bool {
		wi, wj := rows[i].vertex.Weight, rows[j].vertex.Weight
		if wi != wj {
			if weightDesc {
				return wi > wj
			}
			return wi < wj
		}
		return phparray.NatCompare(rows[i].name, rows[j].name, true) < 0
	})
	return rows
}

// SortAll is sortAll(): the object names in dependency order.
func (m *DependencyManager) SortAll() []string {
	out := []string{}
	for _, r := range m.sorted(false) {
		if m.entity(r.name) != nil {
			out = append(out, r.name)
		}
	}
	return out
}

// DependentEntities is getDependentEntities($type, $name): the objects depending on the
// given module, theme, content entity or configuration object, directly or indirectly, with
// the most dependent first.
func (m *DependencyManager) DependentEntities(typ, name string) []*EntityDependency {
	var direct []*EntityDependency
	var toCheck []string
	if typ == "config" {
		toCheck = append(toCheck, name)
	} else {
		if typ == "module" || typ == "theme" || typ == "content" {
			for _, e := range m.data {
				if e.HasDependency(typ, name) {
					direct = append(direct, e)
				}
			}
		}
		for _, e := range direct {
			toCheck = append(toCheck, e.name)
		}
	}
	found := map[string]*EntityDependency{}
	rows := m.buildGraph()
	for _, check := range toCheck {
		for _, r := range rows {
			if r.name != check || r.vertex == nil {
				continue
			}
			for dep := range r.vertex.Paths {
				if e := m.entity(dep); e != nil {
					found[dep] = e
				}
			}
		}
	}
	for _, e := range direct {
		found[e.name] = e
	}
	out := []*EntityDependency{}
	for _, r := range m.sorted(true) {
		if e, ok := found[r.name]; ok {
			out = append(out, e)
		}
	}
	return out
}

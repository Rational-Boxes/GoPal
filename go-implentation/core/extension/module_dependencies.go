package extension

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/graph"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// BuildModuleDependencies is ModuleHandler::buildModuleDependencies(): it sorts out what
// each extension requires and is required by, from the "dependencies" of their info. Each
// gets the dynamic properties requires and required_by (name => *Dependency, in Drupal's
// order; a path's value is the dependency that reached it) and sort (its graph weight).
// Dependencies on extensions not in the list appear in requires only.
func BuildModuleDependencies(modules *Extensions) *Extensions {
	g := graph.New()
	for _, m := range modules.All() {
		g.Add(m.Name())
		if m.Info == nil {
			continue
		}
		deps, _ := m.Info.Value("dependencies").(*phparray.Array) // is_array()
		if deps == nil {
			continue
		}
		for _, d := range deps.Values() {
			dep := ParseDependency(phpString(d))
			g.AddEdge(m.Name(), dep.Name, &dep)
		}
	}
	result := g.SearchAndSort()
	for _, m := range modules.All() {
		v := result[m.Name()]
		m.Set("required_by", pathArray(v.ReversePathList))
		m.Set("requires", pathArray(v.PathList))
		m.Set("sort", int64(v.Weight))
	}
	return modules
}

func pathArray(paths []graph.Path) *phparray.Array {
	out := phparray.New()
	for _, p := range paths {
		out.Set(p.To, p.Value)
	}
	return out
}

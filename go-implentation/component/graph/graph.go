package graph

import "slices"

// Vertex is one vertex's result. PHP stores the results in the input array under the keys
// 'paths', 'reverse_paths', 'weight' and 'component'.
type Vertex struct {
	Edges        []string        // direct successors, in input order
	Paths        map[string]bool // every vertex reachable from this one
	ReversePaths map[string]bool // every vertex this one is reachable from
	Weight       int             // topological weight: successors are lighter
	Component    string          // the connected component, named by one of its vertices

	// PathList and ReversePathList are Paths and ReversePaths as PHP's arrays hold them: in
	// PHP's order, each with the value of the edge that first reached it (AddEdge's value;
	// nil for edges added with Add). Drupal keeps Dependency objects there.
	PathList        []Path
	ReversePathList []Path
}

// Path is one entry of a vertex's paths or reverse paths: the other vertex and an edge value.
type Path struct {
	To    string
	Value any
}

// Graph is Drupal\Component\Graph\Graph. Vertices are kept in insertion order, which the
// search follows as PHP follows array order.
type Graph struct {
	order  []string
	edges  map[string][]string
	values map[[2]string]any
}

// New returns an empty graph.
func New() *Graph { return &Graph{edges: map[string][]string{}, values: map[[2]string]any{}} }

// AddEdge adds an edge with a value ($graph[$from]['edges'][$to] = $value), creating the
// vertex from; setting an edge again replaces its value and keeps its place.
func (g *Graph) AddEdge(from, to string, value any) {
	g.Add(from, to)
	g.values[[2]string{from, to}] = value
}

// Add adds a vertex and its outgoing edges (an edge to a vertex not added is followed but
// does not create that vertex, as in PHP).
func (g *Graph) Add(id string, edges ...string) {
	if _, ok := g.edges[id]; !ok {
		g.order = append(g.order, id)
		g.edges[id] = []string{}
	}
	for _, e := range edges {
		if !slices.Contains(g.edges[id], e) {
			g.edges[id] = append(g.edges[id], e)
		}
	}
}

// SearchAndSort is Graph::searchAndSort().
// It finds, for every vertex, the vertices reachable from it (Paths) and those it is reachable
// from (ReversePaths), groups vertices into connected components, and gives each a weight
// such that a vertex is heavier than everything it reaches (weights are 0, -1, -2, … per
// component, in reverse depth-first finishing order).
func (g *Graph) SearchAndSort() map[string]*Vertex {
	out := make(map[string]*Vertex, len(g.order))
	for _, id := range g.order {
		out[id] = &Vertex{Edges: slices.Clone(g.edges[id]), ReversePaths: map[string]bool{}}
	}
	s := &search{g: g, out: out, components: map[string][]string{}}
	for _, id := range g.order {
		component := id
		s.dfs(id, &component)
	}
	weights := map[string]int{}
	for _, id := range s.lastVisit {
		c := out[id].Component
		out[id].Weight = weights[c]
		weights[c]--
	}
	return out
}

type search struct {
	g          *Graph
	out        map[string]*Vertex
	components map[string][]string
	lastVisit  []string
}

// dfs is Graph::depthFirstSearch().
func (s *search) dfs(start string, component *string) {
	v := s.out[start]
	if v.Paths != nil {
		return
	}
	v.Paths = map[string]bool{}
	v.PathList = []Path{}
	v.Component = *component
	s.components[*component] = append(s.components[*component], start)
	for _, end := range v.Edges {
		v.setPath(end, s.g.values[[2]string{start, end}], true)
		if ev, ok := s.out[end]; ok && ev.Paths != nil && ev.Component != *component {
			// The two components are connected: merge the current one into end's.
			merged := ev.Component
			for _, vertex := range s.components[*component] {
				s.out[vertex].Component = merged
				s.components[merged] = append(s.components[merged], vertex)
			}
			delete(s.components, *component)
			*component = merged
		}
		if _, ok := s.out[end]; ok {
			s.dfs(end, component)
			for _, p := range s.out[end].PathList { // $paths += $end's paths
				v.setPath(p.To, p.Value, false)
			}
		}
	}
	for _, p := range v.PathList {
		if ev, ok := s.out[p.To]; ok {
			ev.ReversePaths[start] = true
			ev.setReversePath(start, p.Value)
		}
	}
	s.lastVisit = append(s.lastVisit, start)
}

// setPath is $paths[$to] = $value (replace true) or $paths += [$to => $value].
func (v *Vertex) setPath(to string, value any, replace bool) {
	v.Paths[to] = true
	for i := range v.PathList {
		if v.PathList[i].To == to {
			if replace {
				v.PathList[i].Value = value
			}
			return
		}
	}
	v.PathList = append(v.PathList, Path{To: to, Value: value})
}

// setReversePath is $reverse_paths[$from] = $value.
func (v *Vertex) setReversePath(from string, value any) {
	for i := range v.ReversePathList {
		if v.ReversePathList[i].To == from {
			v.ReversePathList[i].Value = value
			return
		}
	}
	v.ReversePathList = append(v.ReversePathList, Path{To: from, Value: value})
}

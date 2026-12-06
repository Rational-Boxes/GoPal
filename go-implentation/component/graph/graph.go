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
}

// Graph is Drupal\Component\Graph\Graph. Vertices are kept in insertion order, which the
// search follows as PHP follows array order.
type Graph struct {
	order []string
	edges map[string][]string
}

// New returns an empty graph.
func New() *Graph { return &Graph{edges: map[string][]string{}} }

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
	v.Component = *component
	s.components[*component] = append(s.components[*component], start)
	for _, end := range v.Edges {
		v.Paths[end] = true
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
			for p := range s.out[end].Paths {
				v.Paths[p] = true
			}
		}
	}
	for end := range v.Paths {
		if ev, ok := s.out[end]; ok {
			ev.ReversePaths[start] = true
		}
	}
	s.lastVisit = append(s.lastVisit, start)
}

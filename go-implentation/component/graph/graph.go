package graph

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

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
func (g *Graph) Add(id string, edges ...string) {}

// SearchAndSort is Graph::searchAndSort().
func (g *Graph) SearchAndSort() map[string]*Vertex { return nil }

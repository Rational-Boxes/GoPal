package graph_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/graph"
)

// TestGraphPHPValues replays testdata/graph_values.json: paths and reverse paths in PHP's
// order with the edge value that reached them (Drupal keeps Dependency objects there), plus
// weights and components, as Drupal's Graph gives them.
func TestGraphPHPValues(t *testing.T) {
	raw, err := os.ReadFile("testdata/graph_values.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Graphs  map[string]map[string][]string `json:"graphs"`
		Results map[string][]struct {
			Vertex       string     `json:"vertex"`
			Paths        [][]string `json:"paths"`
			ReversePaths [][]string `json:"reverse_paths"`
			Weight       int        `json:"weight"`
			Component    string     `json:"component"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	// JSON objects lose key order; the fixture's vertex order is PHP's insertion order.
	for name, want := range doc.Results {
		t.Run(name, func(t *testing.T) {
			g := graph.New()
			for _, w := range want {
				g.Add(w.Vertex)
				for _, to := range doc.Graphs[name][w.Vertex] {
					g.AddEdge(w.Vertex, to, w.Vertex+">"+to)
				}
			}
			got := g.SearchAndSort()
			for _, w := range want {
				v := got[w.Vertex]
				pairs := func(ps []graph.Path) [][]string {
					out := [][]string{}
					for _, p := range ps {
						out = append(out, []string{p.To, p.Value.(string)})
					}
					return out
				}
				g1, _ := json.Marshal(pairs(v.PathList))
				w1, _ := json.Marshal(w.Paths)
				g2, _ := json.Marshal(pairs(v.ReversePathList))
				w2, _ := json.Marshal(w.ReversePaths)
				if string(g1) != string(w1) || string(g2) != string(w2) || v.Weight != w.Weight || v.Component != w.Component {
					t.Errorf("%s: paths %s reverse %s weight %d component %s; PHP %s %s %d %s", w.Vertex, g1, g2, v.Weight, v.Component, w1, w2, w.Weight, w.Component)
				}
			}
		})
	}
}

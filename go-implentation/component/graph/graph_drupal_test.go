// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Graph/GraphTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package graph_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/graph"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// graphVertices and graphEdges are the test graph that PHP builds with normalizeGraph():
//
//	1 --> 2 --> 3     5 ---> 6
//	      |     ^     ^
//	      |     |     |
//	      |     |     |
//	      +---> 4 <-- 7      8 ---> 9
//
// Vertex 6 is only an edge target: it is not added.
var graphVertices = []string{"1", "2", "3", "4", "5", "7", "8", "9"}

var graphEdges = map[string][]string{
	"1": {"2"},
	"2": {"3", "4"},
	"3": {},
	"4": {"3"},
	"5": {"6"},
	"7": {"4", "5"},
	"8": {"9"},
	"9": {},
}

// vertexOf is $graph[$vertex]: a missing vertex reads as empty, as PHP's ?? [] does in the
// helpers, so the assertions fail rather than the test panicking.
func vertexOf(g map[string]*graph.Vertex, id string) *graph.Vertex {
	if v, ok := g[id]; ok && v != nil {
		return v
	}
	return &graph.Vertex{}
}

// pathSet is array_fill_keys($paths, TRUE). PHPUnit's assertEquals ignores key order.
func pathSet(ids ...string) map[string]bool {
	out := map[string]bool{}
	for _, id := range ids {
		out[id] = true
	}
	return out
}

func displayKeys(m map[string]bool) string {
	if len(m) == 0 {
		return "(empty)"
	}
	keys := slices.Sorted(maps.Keys(m))
	return strings.Join(keys, ", ")
}

// assertPaths is GraphTest::assertPaths() (reverse selects assertReversePaths()).
func assertPaths(t *testing.T, g map[string]*graph.Vertex, expected map[string][]string, reverse bool) {
	t.Helper()
	label := "paths"
	if reverse {
		label = "reverse paths"
	}
	for _, vertex := range slices.Sorted(maps.Keys(expected)) {
		want := pathSet(expected[vertex]...)
		got := vertexOf(g, vertex).Paths
		if reverse {
			got = vertexOf(g, vertex).ReversePaths
		}
		if got == nil {
			got = map[string]bool{}
		}
		assert.Equal(t, want, got, fmt.Sprintf("Expected %s for vertex %s: %s, got %s", label, vertex, displayKeys(want), displayKeys(got)))
	}
}

// assertComponents is GraphTest::assertComponents().
func assertComponents(t *testing.T, g map[string]*graph.Vertex, expected [][]string) {
	t.Helper()
	unassigned := map[string]bool{}
	for id := range g {
		unassigned[id] = true
	}
	for _, component := range expected {
		seen := map[string]bool{}
		var results []string
		for _, vertex := range component {
			c := vertexOf(g, vertex).Component
			results = append(results, c)
			seen[c] = true
			delete(unassigned, vertex)
		}
		assert.Equal(t, 1, len(seen), fmt.Sprintf("Expected one unique component for vertices %s, got %s", strings.Join(component, ", "), strings.Join(results, ", ")))
	}
	assert.Equal(t, map[string]bool{}, unassigned, "Vertices not assigned to a component: "+displayKeys(unassigned))
}

// assertWeights is GraphTest::assertWeights(): each vertex is lighter than the next.
func assertWeights(t *testing.T, g map[string]*graph.Vertex, expected [][]string) {
	t.Helper()
	for _, order := range expected {
		previous := order[0]
		for _, vertex := range order[1:] {
			assert.True(t, vertexOf(g, previous).Weight < vertexOf(g, vertex).Weight,
				fmt.Sprintf("Weight of vertex %s should be less than vertex %s.", previous, vertex))
		}
	}
}

// GraphTest_testDepthFirstSearch ports:
//
//	public function testDepthFirstSearch(): void {
//	  // The sample graph used is:
//	  // @code
//	  // 1 --> 2 --> 3     5 ---> 6
//	  //       |     ^     ^
//	  //       |     |     |
//	  //       |     |     |
//	  //       +---> 4 <-- 7      8 ---> 9
//	  // @endcode
//	  $graph = $this->normalizeGraph([
//	    1 => [2],
//	    2 => [3, 4],
//	    3 => [],
//	    4 => [3],
//	    5 => [6],
//	    7 => [4, 5],
//	    8 => [9],
//	    9 => [],
//	  ]);
//	  $graph_object = new Graph($graph);
//	  $graph = $graph_object->searchAndSort();
//
//	  $expected_paths = [
//	    1 => [2, 3, 4],
//	    2 => [3, 4],
//	    3 => [],
//	    4 => [3],
//	    5 => [6],
//	    7 => [4, 3, 5, 6],
//	    8 => [9],
//	    9 => [],
//	  ];
//	  $this->assertPaths($graph, $expected_paths);
//
//	  $expected_reverse_paths = [
//	    1 => [],
//	    2 => [1],
//	    3 => [2, 1, 4, 7],
//	    4 => [2, 1, 7],
//	    5 => [7],
//	    7 => [],
//	    8 => [],
//	    9 => [8],
//	  ];
//	  $this->assertReversePaths($graph, $expected_reverse_paths);
//
//	  // Assert that DFS didn't created "missing" vertexes automatically.
//	  $this->assertFalse(isset($graph[6]), 'Vertex 6 has not been created');
//
//	  $expected_components = [
//	    [1, 2, 3, 4, 5, 7],
//	    [8, 9],
//	  ];
//	  $this->assertComponents($graph, $expected_components);
//
//	  $expected_weights = [
//	    [1, 2, 3],
//	    [2, 4, 3],
//	    [7, 4, 3],
//	    [7, 5],
//	    [8, 9],
//	  ];
//	  $this->assertWeights($graph, $expected_weights);
//	}
func GraphTest_testDepthFirstSearch(t *testing.T) {
	// adapt: PHP vertex IDs are the integers 1..9; Gopal's graph uses string IDs (module names).
	graphObject := graph.New()
	for _, v := range graphVertices {
		graphObject.Add(v, graphEdges[v]...)
	}
	g := graphObject.SearchAndSort()

	assertPaths(t, g, map[string][]string{
		"1": {"2", "3", "4"},
		"2": {"3", "4"},
		"3": {},
		"4": {"3"},
		"5": {"6"},
		"7": {"4", "3", "5", "6"},
		"8": {"9"},
		"9": {},
	}, false)

	assertPaths(t, g, map[string][]string{
		"1": {},
		"2": {"1"},
		"3": {"2", "1", "4", "7"},
		"4": {"2", "1", "7"},
		"5": {"7"},
		"7": {},
		"8": {},
		"9": {"8"},
	}, true)

	// Assert that DFS didn't create "missing" vertexes automatically.
	_, has6 := g["6"]
	assert.False(t, has6, "Vertex 6 has not been created")

	assertComponents(t, g, [][]string{
		{"1", "2", "3", "4", "5", "7"},
		{"8", "9"},
	})

	assertWeights(t, g, [][]string{
		{"1", "2", "3"},
		{"2", "4", "3"},
		{"7", "4", "3"},
		{"7", "5"},
		{"8", "9"},
	})
}

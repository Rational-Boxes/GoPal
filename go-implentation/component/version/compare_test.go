package version_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/version"
)

// TestComparePHP replays testdata/version_compare.json: version_compare() of every pair of
// 45 versions (special forms, core prefixes, odd separators, empty strings) on PHP 8.4.28.
func TestComparePHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/version_compare.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Versions []string `json:"versions"`
		Matrix   [][]int  `json:"matrix"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for i, a := range doc.Versions {
		for j, b := range doc.Versions {
			if got, want := version.Compare(a, b), doc.Matrix[i][j]; got != want {
				t.Errorf("Compare(%q, %q) = %d, PHP gives %d", a, b, got, want)
			}
		}
	}
}

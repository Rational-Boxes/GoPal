package semver_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/semver"
)

// TestSatisfiesPHP replays testdata/satisfies.json: Semver::satisfies() for every pair of
// 18 versions and 49 constraints, as composer/semver 3.4.4 answers on PHP 8.4.28.
func TestSatisfiesPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/satisfies.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Versions    []string `json:"versions"`
		Constraints []string `json:"constraints"`
		Results     [][]any  `json:"results"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for i, v := range doc.Versions {
		for j, c := range doc.Constraints {
			got, err := semver.Satisfies(v, c)
			switch want := doc.Results[i][j].(type) {
			case bool:
				if err != nil || got != want {
					t.Errorf("Satisfies(%q, %q) = %v, %v; PHP gives %v", v, c, got, err, want)
				}
			case string:
				msg := strings.TrimPrefix(want, "UnexpectedValueException: ")
				if err == nil || err.Error() != msg {
					t.Errorf("Satisfies(%q, %q) error = %v; PHP gives %q", v, c, err, msg)
				}
			}
		}
	}
}

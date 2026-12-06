package utility_test

import (
	"encoding/json"
	"math"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// TestRoundPHP replays testdata/php_round.json, bit for bit.
func TestRoundPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/php_round.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases [][3]float64 `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	bad := 0
	for _, c := range doc.Cases {
		got := utility.RoundPHP(c[0], int(c[1]))
		if math.Float64bits(got) != math.Float64bits(c[2]) && !(got == 0 && c[2] == 0) {
			bad++
			if bad <= 10 {
				t.Errorf("round(%v, %v): PHP %v, Go %v", c[0], c[1], c[2], got)
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d of %d differ", bad, len(doc.Cases))
	}
}

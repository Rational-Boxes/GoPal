package phparray_test

// Not a ported Drupal test: expected signs are strnatcmp()/strnatcasecmp() results from
// PHP 8.4.28 in reference-env (2026-12-05).

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

func TestNatCompareLikePHP(t *testing.T) {
	for _, c := range []struct {
		a, b       string
		cmp, icase int
	}{
		{"img12", "img10", 1, 1}, {"img2", "img10", -1, -1}, {"IMG2", "img10", -1, -1},
		{"a", "B", 1, -1}, {"0001", "1", 0, 0}, {"x01", "x1", -1, -1}, {"1.010", "1.01", 1, 1},
		{"a  b", "a b", 0, 0}, {"", "a", -1, -1}, {"abc", "abcd", -1, -1}, {"  x", "x", 0, 0},
		{"provider.entity_a", "block.block.b", 1, 1}, {"Block", "block", -1, 0},
		{"z0.5", "z0.45", -1, -1}, {"a9b", "a10", -1, -1}, {"007", "7", 0, 0}, {"1a", "1", 1, 1},
		{"a_b", "a.b", 1, 1}, {"A", "a", -1, 0}, {"file 10", "file 9", 1, 1},
	} {
		assert.Equal(t, c.cmp, phparray.NatCompare(c.a, c.b, false), c.a+" vs "+c.b)
		assert.Equal(t, c.icase, phparray.NatCompare(c.a, c.b, true), c.a+" vs "+c.b+" (case-insensitive)")
	}
}

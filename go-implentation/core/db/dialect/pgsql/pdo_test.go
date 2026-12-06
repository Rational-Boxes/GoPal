package pgsql

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestBindPHP checks the SQL the emulated prepares send. The expected SQL is what the
// server showed in its "LINE" excerpt for the same query run through PHP (or follows from
// the PHP result in testdata/query_php.json).
func TestBindPHP(t *testing.T) {
	for _, c := range []struct {
		name, sql string
		args      *phparray.Array
		want      string
	}{
		{"dollar digit tag", "SELECT $1a$ :y $1a$ AS a", phparray.Of(":y", "p"), "SELECT $1a$ 'p' $1a$ AS a"},
		{"E after word", `SELECT 1 AS a WHERE'a\':x' = 'a'':x' OR :y = 'q'`, phparray.Of(":y", "q"), `SELECT 1 AS a WHERE'a\':x' = 'a'':x' OR 'q' = 'q'`},
		{"line comment CR", "SELECT :x AS a -- c\r, :x AS b", phparray.Of(":x", "p"), "SELECT 'p' AS a -- c\r, :x AS b"},
		{"unterminated quote", "SELECT 1 AS a WHERE 'b = :x", phparray.Of(":x", "p"), "SELECT 1 AS a WHERE 'b = 'p'"},
		{"no arguments", "SELECT :x::text AS a", phparray.New(), "SELECT :x::text AS a"},
		{"NUL ends a value", "SELECT :x", phparray.Of(":x", "a\x00b"), "SELECT 'a'"},
		{"null and numbers", "SELECT :a, :b, :c", phparray.Of(":a", nil, ":b", int64(5), ":c", 0.1), "SELECT NULL, '5', '0.1'"},
	} {
		p, err := prepare(c.sql)
		if !assert.NoError(t, err, c.name) {
			continue
		}
		got, err := p.bind(c.args)
		assert.NoError(t, err, c.name)
		assert.Equal(t, c.want, got, c.name)
	}
}

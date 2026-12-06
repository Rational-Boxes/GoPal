package testkit

import (
	"encoding/json"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// PHPJSON is json_encode($v) in a canonical form for comparing values with a PHP probe's
// output: PHP lists as JSON arrays, other PHP arrays as objects in their order, and Go
// slices as lists.
func PHPJSON(v any) string {
	var b strings.Builder
	var write func(any)
	write = func(v any) {
		switch x := v.(type) {
		case *phparray.Array:
			if x.IsList() {
				b.WriteByte('[')
				for i, e := range x.Values() {
					if i > 0 {
						b.WriteByte(',')
					}
					write(e)
				}
				b.WriteByte(']')
				return
			}
			b.WriteByte('{')
			for i, k := range x.Keys() {
				if i > 0 {
					b.WriteByte(',')
				}
				write(phparray.ScalarString(k))
				b.WriteByte(':')
				write(x.Value(k))
			}
			b.WriteByte('}')
		case []any:
			write(phparray.List(x...))
		case []string:
			l := phparray.New()
			for _, s := range x {
				l.Append(s)
			}
			write(l)
		default:
			out, _ := json.Marshal(x)
			b.Write(out)
		}
	}
	write(v)
	return b.String()
}

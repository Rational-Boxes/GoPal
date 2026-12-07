package serialization

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// PHPSerialize is PHP's serialize() for the values a phparray holds: NULL, booleans,
// integers, floats, strings and arrays. Drupal hashes serialize() output (for example
// AssetGroupSetHashTrait::generateHash()), so the bytes must be PHP's. Other values
// (objects) are an error.
func PHPSerialize(v any) (string, error) {
	var b strings.Builder
	if err := phpSerialize(&b, v); err != nil {
		return "", err
	}
	return b.String(), nil
}

func phpSerialize(b *strings.Builder, v any) error {
	switch x := v.(type) {
	case nil:
		b.WriteString("N;")
	case bool:
		if x {
			b.WriteString("b:1;")
		} else {
			b.WriteString("b:0;")
		}
	case int:
		b.WriteString("i:" + strconv.Itoa(x) + ";")
	case int64:
		b.WriteString("i:" + strconv.FormatInt(x, 10) + ";")
	case float64:
		b.WriteString("d:" + serializeFloat(x) + ";")
	case string:
		b.WriteString("s:" + strconv.Itoa(len(x)) + `:"` + x + `";`)
	case *phparray.Array:
		if x == nil {
			b.WriteString("a:0:{}")
			return nil
		}
		b.WriteString("a:" + strconv.Itoa(x.Len()) + ":{")
		for k, val := range x.All() {
			if err := phpSerialize(b, k); err != nil {
				return err
			}
			if err := phpSerialize(b, val); err != nil {
				return err
			}
		}
		b.WriteString("}")
	default:
		return fmt.Errorf("serialization: cannot serialize %T", v)
	}
	return nil
}

// serializeFloat is a float as serialize() writes it with serialize_precision -1: the
// shortest representation that reads back as the same float, in "1.0E+17" style from an
// exponent of 17 up or below -4.
func serializeFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NAN"
	case math.IsInf(f, 1):
		return "INF"
	case math.IsInf(f, -1):
		return "-INF"
	case f == 0:
		if math.Signbit(f) {
			return "-0"
		}
		return "0"
	}
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mant, expStr, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expStr)
	if exp < -4 || exp >= 17 {
		if !strings.Contains(mant, ".") {
			mant += ".0"
		}
		sign := "+"
		if exp < 0 {
			sign = "-"
			exp = -exp
		}
		return mant + "E" + sign + strconv.Itoa(exp)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

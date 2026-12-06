// Package phpjson encodes values byte-for-byte like Drupal's
// Drupal\Component\Serialization\Json::encode(), which is PHP's json_encode() with
// JSON_HEX_TAG | JSON_HEX_APOS | JSON_HEX_AMP | JSON_HEX_QUOT and serialize_precision = -1.
//
// The rules differ from encoding/json:
//   - the characters < > & ' " become \u003C \u003E \u0026 \u0027 \u0022 (uppercase hex)
//   - '/' becomes \/
//   - every non-ASCII rune becomes \uxxxx (lowercase hex; surrogate pairs above U+FFFF)
//   - control characters below 0x20 use \b \f \n \r \t or \u00xx; DEL (0x7f) is written raw
//   - floats use the shortest round-trip digits, no ".0" on whole numbers, and PHP's
//     scientific form (1.0e+20, 1.5e-5) when the value is >= 1e17 or < 1e-4 in magnitude
//
// Member order is preserved with Object. Empty Object encodes as {} and empty slice as [].
package phpjson

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Member is one key/value pair of an Object.
type Member struct {
	Key   string
	Value any
}

// Object is a JSON object with a fixed member order.
type Object []Member

// Marshal encodes v. Supported: nil, bool, string, all int types, float32/64, Object,
// []any, []Object, []string, map[string]any (keys in insertion order are not available,
// so maps are rejected to avoid accidental random order).
func Marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	if err := encode(&b, v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func encode(b *bytes.Buffer, v any) error {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case string:
		return encodeString(b, x)
	case int:
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case int32:
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case uint32:
		b.WriteString(strconv.FormatUint(uint64(x), 10))
	case float64:
		return encodeFloat(b, x)
	case float32:
		return encodeFloat(b, float64(x))
	case Object:
		b.WriteByte('{')
		for i, m := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := encodeString(b, m.Key); err != nil {
				return err
			}
			b.WriteByte(':')
			if err := encode(b, m.Value); err != nil {
				return fmt.Errorf("%s: %w", m.Key, err)
			}
		}
		b.WriteByte('}')
	case []any:
		return encodeList(b, len(x), func(i int) any { return x[i] })
	case []Object:
		return encodeList(b, len(x), func(i int) any { return x[i] })
	case []string:
		return encodeList(b, len(x), func(i int) any { return x[i] })
	default:
		return fmt.Errorf("phpjson: unsupported type %T", v)
	}
	return nil
}

func encodeList(b *bytes.Buffer, n int, at func(int) any) error {
	b.WriteByte('[')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		if err := encode(b, at(i)); err != nil {
			return err
		}
	}
	b.WriteByte(']')
	return nil
}

const hexDigits = "0123456789abcdef"

func encodeString(b *bytes.Buffer, s string) error {
	if !utf8.ValidString(s) {
		// json_encode() fails on malformed UTF-8 (Json::encode then returns false).
		return fmt.Errorf("phpjson: malformed UTF-8 in %q", s)
	}
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\u0022`)
		case '\\':
			b.WriteString(`\\`)
		case '/':
			b.WriteString(`\/`)
		case '<':
			b.WriteString(`\u003C`)
		case '>':
			b.WriteString(`\u003E`)
		case '&':
			b.WriteString(`\u0026`)
		case '\'':
			b.WriteString(`\u0027`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			switch {
			case r < 0x20:
				writeU(b, r)
			case r < 0x80:
				b.WriteByte(byte(r))
			case r <= 0xFFFF:
				writeU(b, r)
			default:
				r -= 0x10000
				writeU(b, 0xD800+(r>>10))
				writeU(b, 0xDC00+(r&0x3FF))
			}
		}
	}
	b.WriteByte('"')
	return nil
}

func writeU(b *bytes.Buffer, r rune) {
	b.WriteString(`\u`)
	b.WriteByte(hexDigits[(r>>12)&0xF])
	b.WriteByte(hexDigits[(r>>8)&0xF])
	b.WriteByte(hexDigits[(r>>4)&0xF])
	b.WriteByte(hexDigits[r&0xF])
}

// encodeFloat mirrors PHP's smart_str_append_double(num, precision=17, zero_frac=false)
// with serialize_precision=-1, i.e. zend_gcvt over the shortest round-trip digits.
func encodeFloat(b *bytes.Buffer, f float64) error {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return fmt.Errorf("phpjson: %v is not encodable", f) // json_encode fails too
	}
	if f == 0 {
		if math.Signbit(f) {
			b.WriteString("-0")
		} else {
			b.WriteString("0")
		}
		return nil
	}
	// Shortest digits and decimal exponent: d.ddddde±X
	e := strconv.FormatFloat(f, 'e', -1, 64)
	neg := strings.HasPrefix(e, "-")
	e = strings.TrimPrefix(e, "-")
	mant, expStr, _ := strings.Cut(e, "e")
	digits := strings.Replace(mant, ".", "", 1)
	exp, _ := strconv.Atoi(expStr)
	decpt := exp + 1 // position of the decimal point relative to the digits
	if neg {
		b.WriteByte('-')
	}
	const precision = 17
	if decpt < -3 || decpt > precision {
		// Scientific: first digit, '.', rest (or "0"), 'e', sign, exponent.
		b.WriteByte(digits[0])
		b.WriteByte('.')
		if len(digits) > 1 {
			b.WriteString(digits[1:])
		} else {
			b.WriteByte('0')
		}
		b.WriteByte('e')
		if exp < 0 {
			b.WriteByte('-')
			exp = -exp
		} else {
			b.WriteByte('+')
		}
		b.WriteString(strconv.Itoa(exp))
		return nil
	}
	switch {
	case decpt <= 0:
		b.WriteString("0.")
		b.WriteString(strings.Repeat("0", -decpt))
		b.WriteString(digits)
	case decpt >= len(digits):
		b.WriteString(digits)
		b.WriteString(strings.Repeat("0", decpt-len(digits)))
	default:
		b.WriteString(digits[:decpt])
		b.WriteByte('.')
		b.WriteString(digits[decpt:])
	}
	return nil
}

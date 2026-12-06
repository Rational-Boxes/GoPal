package serialization

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// JSON is Drupal\Component\Serialization\Json. The output matches PHP's json_encode()
// byte for byte (checked with PHP 8.4.28 in reference-env): "/" is escaped, non-ASCII is
// written as \uXXXX, and floats use PHP's shortest form ("1", "0.1", "1.0e+17").

// JSONFileExtension is Json::getFileExtension().
const JSONFileExtension = "json"

// JSONEncode is Json::encode(): json_encode() with JSON_HEX_TAG | JSON_HEX_APOS |
// JSON_HEX_AMP | JSON_HEX_QUOT, so the result is safe to embed in HTML. PHP arrays are
// *phparray.Array (a list encodes as a JSON array, anything else as an object). Where PHP
// returns FALSE (invalid UTF-8, INF or NAN, unsupported types) this returns an error that
// wraps ErrInvalidDataType.
func JSONEncode(v any) (string, error) {
	var b strings.Builder
	if err := encodeJSON(&b, v); err != nil {
		return "", err
	}
	return b.String(), nil
}

func jsonError(format string, args ...any) error {
	return &yamlError{fmt.Sprintf(format, args...)}
}

func encodeJSON(b *strings.Builder, v any) error {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(x))
	case int:
		b.WriteString(strconv.Itoa(x))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return jsonError("Inf and NaN cannot be JSON encoded")
		}
		b.WriteString(jsonFloat(x))
	case string:
		return encodeJSONString(b, x)
	case *phparray.Array:
		if x.IsList() {
			b.WriteByte('[')
			for i, val := range x.Values() {
				if i > 0 {
					b.WriteByte(',')
				}
				if err := encodeJSON(b, val); err != nil {
					return err
				}
			}
			b.WriteByte(']')
			return nil
		}
		b.WriteByte('{')
		first := true
		for k, val := range x.All() {
			if !first {
				b.WriteByte(',')
			}
			first = false
			if err := encodeJSONString(b, fmt.Sprint(k)); err != nil {
				return err
			}
			b.WriteByte(':')
			if err := encodeJSON(b, val); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	default:
		return jsonError("Type is not supported: %T", v)
	}
	return nil
}

func encodeJSONString(b *strings.Builder, s string) error {
	if !utf8.ValidString(s) {
		return jsonError("Malformed UTF-8 characters, possibly incorrectly encoded")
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
		case '<':
			b.WriteString(`\u003C`)
		case '>':
			b.WriteString(`\u003E`)
		case '&':
			b.WriteString(`\u0026`)
		case '\'':
			b.WriteString(`\u0027`)
		default:
			switch {
			case r < 0x20:
				fmt.Fprintf(b, `\u%04x`, r)
			case r < 0x80:
				b.WriteRune(r)
			case r > 0xFFFF:
				hi, lo := utf16.EncodeRune(r)
				fmt.Fprintf(b, `\u%04x\u%04x`, hi, lo)
			default:
				fmt.Fprintf(b, `\u%04x`, r)
			}
		}
	}
	b.WriteByte('"')
	return nil
}

// jsonFloat is PHP's json_encode() of a float (serialize_precision -1): the shortest
// round-trip digits, in exponent form when the decimal exponent is below -4 or above 16.
func jsonFloat(f float64) string {
	if f == 0 {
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
			sign, exp = "-", -exp
		}
		return mant + "e" + sign + strconv.Itoa(exp)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// JSONDecode is Json::decode(): json_decode($string, TRUE). Objects and arrays become
// *phparray.Array, integers int64 (float64 when they overflow), other numbers float64.
// PHP returns NULL for invalid JSON; this also returns an error wrapping ErrInvalidDataType.
func JSONDecode(s string) (any, error) {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	v, err := decodeJSON(dec)
	if err != nil {
		return nil, jsonError("Syntax error: %v", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, jsonError("Syntax error")
	}
	return v, nil
}

func decodeJSON(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch x := tok.(type) {
	case json.Delim:
		out := phparray.New()
		if x == '[' {
			for dec.More() {
				v, err := decodeJSON(dec)
				if err != nil {
					return nil, err
				}
				out.Append(v)
			}
		} else {
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				v, err := decodeJSON(dec)
				if err != nil {
					return nil, err
				}
				out.Set(kt.(string), v)
			}
		}
		if _, err := dec.Token(); err != nil { // closing delimiter
			return nil, err
		}
		return out, nil
	case json.Number:
		if n, err := strconv.ParseInt(string(x), 10, 64); err == nil {
			return n, nil
		}
		f, _ := strconv.ParseFloat(string(x), 64)
		return f, nil
	}
	return tok, nil // string, bool or nil
}

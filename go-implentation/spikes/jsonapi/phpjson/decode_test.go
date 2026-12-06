package phpjson

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func stringsReader(s string) io.Reader { return strings.NewReader(s) }

// decodeOrdered decodes one JSON value, keeping object member order, into phpjson types.
// Integers become int64, other numbers float64 (the vector inputs were written by PHP with
// JSON_PRESERVE_ZERO_FRACTION, so "1.0" is a float and "1" is an int).
func decodeOrdered(d *json.Decoder) (any, error) {
	tok, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch x := tok.(type) {
	case json.Delim:
		switch x {
		case '{':
			obj := Object{}
			for d.More() {
				k, err := d.Token()
				if err != nil {
					return nil, err
				}
				v, err := decodeOrdered(d)
				if err != nil {
					return nil, err
				}
				obj = append(obj, Member{k.(string), v})
			}
			_, err := d.Token()
			return obj, err
		case '[':
			list := []any{}
			for d.More() {
				v, err := decodeOrdered(d)
				if err != nil {
					return nil, err
				}
				list = append(list, v)
			}
			_, err := d.Token()
			return list, err
		}
	case json.Number:
		s := x.String()
		if !strings.ContainsAny(s, ".eE") {
			return strconv.ParseInt(s, 10, 64)
		}
		return strconv.ParseFloat(s, 64)
	case string, bool, nil:
		return x, nil
	}
	return nil, fmt.Errorf("unexpected token %v", tok)
}

package phparray

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// DecodeJSON is json_decode($json, TRUE): objects and arrays become ordered Arrays (an
// object's numeric-string keys become integer keys, as in PHP), integers int64 (floats
// when they do not fit), other numbers float64, and null nil.
func DecodeJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := decodeJSONValue(dec)
	if err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("phparray: trailing data after the JSON value")
	}
	return v, nil
}

func decodeJSONValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch x := tok.(type) {
	case json.Delim:
		out := New()
		for dec.More() {
			if x == '{' {
				k, err := dec.Token()
				if err != nil {
					return nil, err
				}
				v, err := decodeJSONValue(dec)
				if err != nil {
					return nil, err
				}
				out.Set(k.(string), v)
				continue
			}
			v, err := decodeJSONValue(dec)
			if err != nil {
				return nil, err
			}
			out.Append(v)
		}
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		return out, nil
	case json.Number:
		if n, err := x.Int64(); err == nil {
			return n, nil
		}
		f, err := x.Float64()
		return f, err
	}
	return tok, nil
}

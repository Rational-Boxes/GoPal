package utility

import "fmt"

// FilterArray is Drupal\Component\Utility\FilterArray.

// RemoveEmptyStrings is FilterArray::removeEmptyStrings(): drops values whose PHP string
// conversion is "" (empty strings, nil, false), keeping order. PHP keeps the original keys;
// a Go slice renumbers them.
func RemoveEmptyStrings(values []any) []any {
	out := []any{}
	for _, v := range values {
		if phpStringOf(v) != "" {
			out = append(out, v)
		}
	}
	return out
}

// phpStringOf is PHP's (string) cast for scalars and Stringable values.
func phpStringOf(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case bool:
		if x {
			return "1"
		}
		return ""
	case string:
		return x
	case fmt.Stringer:
		return x.String()
	}
	return fmt.Sprint(v)
}

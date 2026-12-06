package phparray

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// ParseQuery is Symfony's HeaderUtils::parseQuery(): PHP's parse_str() of a query string,
// including bracket nesting ("a[b][]=1"), but without parse_str()'s mangling of "." and " "
// in names. Values are strings; nested values are *Array.
func ParseQuery(query string) *Array {
	out := New()
	if query == "" {
		return out
	}
	for _, part := range strings.Split(query, "&") {
		if i := strings.IndexByte(part, 0); i >= 0 {
			part = part[:i]
		}
		rawKey, rawVal, _ := strings.Cut(part, "=")
		key := urldecode(rawKey)
		if i := strings.IndexByte(key, 0); i >= 0 {
			key = key[:i]
		}
		key = strings.TrimLeft(key, " ")
		if key == "" {
			continue
		}
		setPath(out, splitKey(key), urldecode(rawVal))
	}
	return out
}

// splitKey splits "a[b][]" into ["a", "b", ""]. A "[" without a closing "]" ends the
// nesting, as in PHP, and the rest is ignored.
func splitKey(key string) []string {
	i := strings.IndexByte(key, '[')
	if i <= 0 {
		return []string{key}
	}
	parts := []string{key[:i]}
	rest := key[i:]
	for strings.HasPrefix(rest, "[") {
		j := strings.IndexByte(rest, ']')
		if j < 0 {
			break
		}
		parts = append(parts, rest[1:j])
		rest = rest[j+1:]
	}
	return parts
}

func setPath(a *Array, path []string, value string) {
	head := path[0]
	if len(path) == 1 {
		if head == "" {
			a.Append(value)
		} else {
			a.Set(head, value)
		}
		return
	}
	var child *Array
	if head != "" {
		if existing, ok := a.Get(head); ok {
			child, _ = existing.(*Array)
		}
	}
	if child == nil {
		child = New()
		if head == "" {
			a.Append(child)
		} else {
			a.Set(head, child)
		}
	}
	setPath(child, path[1:], value)
}

func urldecode(s string) string {
	if v, err := url.QueryUnescape(s); err == nil {
		return v
	}
	return s
}

// QueryEncoding selects http_build_query()'s encoding.
type QueryEncoding int

const (
	// RFC1738 is PHP_QUERY_RFC1738, the default: urlencode(), spaces as "+".
	RFC1738 QueryEncoding = iota
	// RFC3986 is PHP_QUERY_RFC3986: rawurlencode(), spaces as "%20".
	RFC3986
)

// BuildQuery is http_build_query($data, ”, '&', $encoding): nested arrays become
// "key%5Bsub%5D=value"; nil values and empty arrays are left out; booleans are "1" and "0".
func BuildQuery(data *Array, enc QueryEncoding) string {
	var parts []string
	buildQuery(&parts, data, "", enc)
	return strings.Join(parts, "&")
}

func buildQuery(parts *[]string, data *Array, parent string, enc QueryEncoding) {
	for k, v := range data.All() {
		name := encode(fmt.Sprint(k), enc)
		if parent != "" {
			name = parent + "%5B" + name + "%5D"
		}
		switch x := v.(type) {
		case nil:
			continue
		case *Array:
			buildQuery(parts, x, name, enc)
			continue
		case bool:
			if x {
				v = "1"
			} else {
				v = "0"
			}
		}
		sv, ok := v.(string)
		if !ok {
			sv = phpNumberString(v)
		}
		*parts = append(*parts, name+"="+encode(sv, enc))
	}
}

// encode is urlencode() or rawurlencode().
func encode(s string, enc QueryEncoding) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_', c == '.':
			b.WriteByte(c)
		case c == '~' && enc == RFC3986:
			b.WriteByte(c)
		case c == ' ' && enc == RFC1738:
			b.WriteByte('+')
		default:
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// NormalizeQueryString is Symfony's Request::normalizeQueryString(), which getQueryString()
// returns: parsed, sorted by top-level key, and rebuilt with RFC 3986 encoding.
func NormalizeQueryString(qs string) string {
	if qs == "" {
		return ""
	}
	parsed := ParseQuery(qs)
	return BuildQuery(Ksort(parsed), RFC3986)
}

// Ksort is ksort() with PHP 8's default flags on a copy: integer keys compare as numbers;
// string keys, or a mix, compare as PHP 8 compares them.
func Ksort(a *Array) *Array {
	keys := a.Keys()
	sort.SliceStable(keys, func(i, j int) bool { return compareKeys(keys[i], keys[j]) < 0 })
	out := New()
	for _, k := range keys {
		out.Set(k, a.Value(k))
	}
	return out
}

// compareKeys is PHP 8's <=> on array keys: two ints numerically; an int and a numeric
// string numerically (array keys never hold numeric decimal strings); otherwise as strings.
func compareKeys(x, y any) int {
	xi, xInt := x.(int64)
	yi, yInt := y.(int64)
	switch {
	case xInt && yInt:
		return cmp(xi, yi)
	case xInt || yInt:
		xs, ys := fmt.Sprint(x), fmt.Sprint(y)
		if xn, ok := numeric(xs); ok {
			if yn, ok := numeric(ys); ok {
				return cmp(xn, yn)
			}
		}
		return strings.Compare(xs, ys)
	}
	return strings.Compare(x.(string), y.(string))
}

func cmp[T int64 | float64](a, b T) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

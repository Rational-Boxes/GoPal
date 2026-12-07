// Package httpfoundation holds the parts of Symfony's HttpFoundation component (symfony/http-foundation
// 7.x as Drupal 11.4.14 ships it) that Drupal's response handling depends on: Response with its
// ResponseHeaderBag (the computed Cache-Control header Drupal's FinishResponseSubscriber relies
// on) and RedirectResponse (its meta-refresh HTML page). Drupal\Component\HttpFoundation
// (SecuredRedirectResponse) belongs here too when it is ported.
//
// adapt: cookies are not kept in the header bag; Gopal's session manager writes its own
// Set-Cookie header on the http.ResponseWriter.
package httpfoundation

import (
	"slices"
	"strings"
)

// HeaderBag is Symfony\Component\HttpFoundation\HeaderBag: headers by lower-cased name, in
// the order they were first set, with the Cache-Control directives parsed.
type HeaderBag struct {
	names   []string // lower-cased, in insertion order (a PHP array's order)
	headers map[string][]string
	// cacheControl are the Cache-Control directives: a string value or true.
	cacheControl map[string]any
}

func newHeaderBag() HeaderBag {
	return HeaderBag{headers: map[string][]string{}, cacheControl: map[string]any{}}
}

func lower(key string) string { return strings.ToLower(key) }

// All is all($key): the values of the header key (none when it is not set).
func (b *HeaderBag) All(key string) []string { return slices.Clone(b.headers[lower(key)]) }

// Keys are the lower-cased names of the headers that are set, in insertion order.
func (b *HeaderBag) Keys() []string { return slices.Clone(b.names) }

// Get is get(): the first value of key, or "" and false when it is not set.
func (b *HeaderBag) Get(key string) (string, bool) {
	v := b.headers[lower(key)]
	if len(v) == 0 {
		return "", false
	}
	return v[0], true
}

// Value is get($key) as a string ("" when it is not set).
func (b *HeaderBag) Value(key string) string {
	v, _ := b.Get(key)
	return v
}

// Has is has().
func (b *HeaderBag) Has(key string) bool {
	_, ok := b.headers[lower(key)]
	return ok
}

// set is HeaderBag::set() with one value or several.
func (b *HeaderBag) set(key string, values []string, replace bool) {
	key = lower(key)
	if _, ok := b.headers[key]; !ok {
		b.names = append(b.names, key)
		b.headers[key] = nil
	}
	if replace {
		b.headers[key] = slices.Clone(values)
	} else {
		b.headers[key] = append(b.headers[key], values...)
	}
	if key == "cache-control" {
		b.cacheControl = parseCacheControl(strings.Join(b.headers[key], ", "))
	}
}

// remove is HeaderBag::remove().
func (b *HeaderBag) remove(key string) {
	key = lower(key)
	if _, ok := b.headers[key]; !ok {
		return
	}
	delete(b.headers, key)
	b.names = slices.DeleteFunc(b.names, func(n string) bool { return n == key })
	if key == "cache-control" {
		b.cacheControl = map[string]any{}
	}
}

// HasCacheControlDirective is hasCacheControlDirective().
func (b *HeaderBag) HasCacheControlDirective(key string) bool {
	_, ok := b.cacheControl[key]
	return ok
}

// CacheControlDirective is getCacheControlDirective(): a string value or true; nil when the
// directive is not set.
func (b *HeaderBag) CacheControlDirective(key string) any { return b.cacheControl[key] }

// cacheControlHeader is getCacheControlHeader(): the directives sorted by name (ksort) and
// joined by HeaderUtils::toString($directives, ',').
func (b *HeaderBag) cacheControlHeader() string {
	keys := make([]string, 0, len(b.cacheControl))
	for k := range b.cacheControl {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		if v, ok := b.cacheControl[k].(string); ok {
			parts = append(parts, k+"="+quote(v))
		} else {
			parts = append(parts, k)
		}
	}
	return strings.Join(parts, ", ")
}

// quote is HeaderUtils::quote().
func quote(s string) string {
	if s != "" && strings.IndexFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("!#$%&'*.^_`|~-", r))
	}) < 0 {
		return s
	}
	return `"` + strings.NewReplacer(`"`, `\"`, `\`, `\\`).Replace(s) + `"`
}

// parseCacheControl is parseCacheControl(): HeaderUtils::combine(HeaderUtils::split($header,
// ',=')). Directive names are lower-cased; a directive without "=" is true.
//
// adapt: the split is a direct reading of HeaderUtils::split() for Cache-Control (comma
// separated directives, "=" values, quoted strings unquoted), not a port of its regular
// expression.
func parseCacheControl(header string) map[string]any {
	out := map[string]any{}
	for _, part := range splitQuoted(strings.TrimSpace(header), ',') {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, value, hasValue := strings.Cut(part, "=")
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" {
			continue
		}
		if !hasValue {
			out[name] = true
			continue
		}
		out[name] = unquote(strings.TrimSpace(value))
	}
	return out
}

// splitQuoted splits s at sep outside double-quoted strings.
func splitQuoted(s string, sep byte) []string {
	var parts []string
	start, inQuote := 0, false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\\' && inQuote:
			i++
		case c == '"':
			inQuote = !inQuote
		case c == sep && !inQuote:
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	return append(parts, s[start:])
}

// unquote is HeaderUtils::unquote(): a quoted string's content, with its escapes removed.
func unquote(s string) string {
	if len(s) < 2 || s[0] != '"' {
		return s
	}
	s = strings.TrimSuffix(s[1:], `"`)
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// String is __toString(): the headers sorted by name, "Name: value" lines padded to the
// longest name.
func (b *HeaderBag) String() string {
	if len(b.names) == 0 {
		return ""
	}
	keys := slices.Clone(b.names)
	slices.Sort(keys)
	maxLen := 0
	for _, k := range keys {
		maxLen = max(maxLen, len(k)+1)
	}
	var sb strings.Builder
	for _, k := range keys {
		name := ucwords(k) + ":"
		for _, v := range b.headers[k] {
			sb.WriteString(name + strings.Repeat(" ", maxLen-len(name)) + " " + v + "\r\n")
		}
	}
	return sb.String()
}

// ucwords is ucwords($name, '-').
func ucwords(name string) string {
	bs := []byte(name)
	for i := range bs {
		if (i == 0 || bs[i-1] == '-') && bs[i] >= 'a' && bs[i] <= 'z' {
			bs[i] -= 'a' - 'A'
		}
	}
	return string(bs)
}

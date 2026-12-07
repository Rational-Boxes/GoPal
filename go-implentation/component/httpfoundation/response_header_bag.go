package httpfoundation

import (
	"net/http"
	"time"
)

// Now is the clock of the Date header a new header bag gets (a variable for tests).
var Now = time.Now

// ResponseHeaderBag is Symfony\Component\HttpFoundation\ResponseHeaderBag: a HeaderBag that
// keeps the names as they were set and always has a Cache-Control header, computed from the
// directives set and from the ETag, Last-Modified and Expires headers.
type ResponseHeaderBag struct {
	HeaderBag
	headerNames          map[string]string
	computedCacheControl map[string]any
}

// NewResponseHeaderBag is new ResponseHeaderBag(): a bag with a Date header and the
// default Cache-Control ("no-cache, private").
func NewResponseHeaderBag() *ResponseHeaderBag {
	b := &ResponseHeaderBag{HeaderBag: newHeaderBag(), headerNames: map[string]string{}, computedCacheControl: map[string]any{}}
	b.Set("Cache-Control", "")
	b.initDate()
	return b
}

func (b *ResponseHeaderBag) initDate() {
	b.Set("Date", Now().UTC().Format(http.TimeFormat))
}

// Set is set($key, $value): the header replaces any value it had.
func (b *ResponseHeaderBag) Set(key, value string) { b.SetValues(key, []string{value}, true) }

// Add is set($key, $value, FALSE): the value is added to those the header has.
func (b *ResponseHeaderBag) Add(key, value string) { b.SetValues(key, []string{value}, false) }

// SetValues is set($key, $values, $replace).
func (b *ResponseHeaderBag) SetValues(key string, values []string, replace bool) {
	unique := lower(key)
	b.headerNames[unique] = key
	b.set(key, values, replace)
	// Ensure the cache-control header has sensible defaults.
	switch unique {
	case "cache-control", "etag", "last-modified", "expires":
		if computed := b.computeCacheControlValue(); computed != "" {
			b.headers["cache-control"] = []string{computed}
			b.headerNames["cache-control"] = "Cache-Control"
			b.computedCacheControl = parseCacheControl(computed)
		}
	}
}

// Remove is remove().
func (b *ResponseHeaderBag) Remove(key string) {
	unique := lower(key)
	delete(b.headerNames, unique)
	b.remove(key)
	if unique == "cache-control" {
		b.computedCacheControl = map[string]any{}
	}
	if unique == "date" {
		b.initDate()
	}
}

// HasCacheControlDirective is hasCacheControlDirective(): of the computed header.
func (b *ResponseHeaderBag) HasCacheControlDirective(key string) bool {
	_, ok := b.computedCacheControl[key]
	return ok
}

// CacheControlDirective is getCacheControlDirective(): of the computed header.
func (b *ResponseHeaderBag) CacheControlDirective(key string) any { return b.computedCacheControl[key] }

// AddCacheControlDirective is addCacheControlDirective().
func (b *ResponseHeaderBag) AddCacheControlDirective(key string, value any) {
	if value == nil {
		value = true
	}
	b.cacheControl[key] = value
	b.Set("Cache-Control", b.cacheControlHeader())
}

// RemoveCacheControlDirective is removeCacheControlDirective().
func (b *ResponseHeaderBag) RemoveCacheControlDirective(key string) {
	delete(b.cacheControl, key)
	b.Set("Cache-Control", b.cacheControlHeader())
}

// computeCacheControlValue is computeCacheControlValue().
func (b *ResponseHeaderBag) computeCacheControlValue() string {
	if len(b.cacheControl) == 0 {
		if b.Has("Last-Modified") || b.Has("Expires") {
			// Allows for heuristic expiration (RFC 7234 Section 4.2.2) in the case of
			// "Last-Modified".
			return "private, must-revalidate"
		}
		// Conservative by default.
		return "no-cache, private"
	}
	header := b.cacheControlHeader()
	_, public := b.cacheControl["public"]
	_, private := b.cacheControl["private"]
	if public || private {
		return header
	}
	// Public if s-maxage is defined, private otherwise.
	if _, ok := b.cacheControl["s-maxage"]; !ok {
		return header + ", private"
	}
	return header
}

// AllPreserveCase is allPreserveCase(): the headers under the names they were set with, in
// insertion order.
func (b *ResponseHeaderBag) AllPreserveCase() []Header {
	out := make([]Header, 0, len(b.names))
	for _, k := range b.names {
		name := b.headerNames[k]
		if name == "" {
			name = k
		}
		out = append(out, Header{Name: name, Values: b.All(k)})
	}
	return out
}

// Header is a header's name and values.
type Header struct {
	Name   string
	Values []string
}

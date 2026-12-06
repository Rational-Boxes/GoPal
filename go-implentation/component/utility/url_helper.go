package utility

import (
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// UrlHelper is Drupal\Component\Utility\UrlHelper. PHP keeps the allowed protocols in a
// static (UrlHelper::setAllowedProtocols(), set from config at boot); with several sites in
// one Gopal process that list is per site, so functions that need it take it as a parameter.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// DefaultAllowedProtocols is UrlHelper's built-in list (before configuration overrides it).
var DefaultAllowedProtocols = []string{"http", "https"}

// BuildQuery is UrlHelper::buildQuery(): http_build_query() with RFC 3986 encoding, keeping
// '/' unencoded in values and leaving NULL values as bare keys.
func BuildQuery(query *phparray.Array, parent string) string { return "" }

// FilterQueryParameters is UrlHelper::filterQueryParameters(): removes the excluded keys
// ("a[b]" addresses nested keys).
func FilterQueryParameters(query *phparray.Array, exclude []string, parent string) *phparray.Array {
	return nil
}

// URLParts is what UrlHelper::parse() returns.
type URLParts struct {
	Path     string
	Query    *phparray.Array
	Fragment string
}

// ParseURL is UrlHelper::parse().
func ParseURL(url string) URLParts { return URLParts{} }

// EncodePath is UrlHelper::encodePath().
func EncodePath(path string) string { return "" }

// IsExternal is UrlHelper::isExternal().
func IsExternal(path string) bool { return false }

// ExternalIsLocal is UrlHelper::externalIsLocal(): whether url points inside baseURL. An
// invalid baseURL is an error (PHP's \InvalidArgumentException).
func ExternalIsLocal(url, baseURL string) (bool, error) { return false, nil }

// FilterBadProtocol is UrlHelper::filterBadProtocol(): strips disallowed protocols and
// returns the result HTML-escaped.
func FilterBadProtocol(uri string, allowedProtocols []string) string {
	return Escape(StripDangerousProtocols(DecodeEntities(uri), allowedProtocols))
}

// StripDangerousProtocols is UrlHelper::stripDangerousProtocols(): it removes leading
// "protocol:" parts, repeatedly, unless the protocol (compared in lower case) is allowed. A
// colon after "/", "?" or "#" does not start a protocol. nil allowedProtocols means
// DefaultAllowedProtocols.
func StripDangerousProtocols(uri string, allowedProtocols []string) string {
	if allowedProtocols == nil {
		allowedProtocols = DefaultAllowedProtocols
	}
	for {
		before := uri
		if colon := strings.IndexByte(uri, ':'); colon > 0 {
			protocol := uri[:colon]
			if strings.ContainsAny(protocol, "/?#") {
				break
			}
			if !slices.Contains(allowedProtocols, asciiLower(protocol)) {
				uri = uri[colon+1:]
			}
		}
		if uri == before {
			return uri
		}
	}
	return uri
}

// IsValidURL is UrlHelper::isValid().
func IsValidURL(url string, absolute bool) bool { return false }

// CompressQueryParameter is UrlHelper::compressQueryParameter().
func CompressQueryParameter(data string) string { return "" }

// UncompressQueryParameter is UrlHelper::uncompressQueryParameter(): returns compressed
// unchanged when it is not valid compressed data or would expand beyond the length limit.
func UncompressQueryParameter(compressed string) string { return "" }

// asciiLower is PHP 8's strtolower(): ASCII letters only.
func asciiLower(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

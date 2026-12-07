package utility

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// UrlHelper is Drupal\Component\Utility\UrlHelper. PHP keeps the allowed protocols in a
// static (UrlHelper::setAllowedProtocols(), set from config at boot); with several sites in
// one Gopal process that list is per site, so functions that need it take it as a parameter.
//

// DefaultAllowedProtocols is UrlHelper's built-in list (before configuration overrides it).
var DefaultAllowedProtocols = []string{"http", "https"}

// BuildQuery is UrlHelper::buildQuery(): http_build_query() with RFC 3986 encoding, keeping
// '/' unencoded in values and leaving NULL values as bare keys.
func BuildQuery(query *phparray.Array, parent string) string {
	var params []string
	for k, value := range query.All() {
		key := phparray.ScalarString(k)
		if parent != "" {
			key = parent + rawURLEncode("["+key+"]")
		} else {
			key = rawURLEncode(key)
		}
		switch v := value.(type) {
		case *phparray.Array:
			params = append(params, BuildQuery(v, key))
		case nil:
			params = append(params, key)
		default:
			params = append(params, key+"="+strings.ReplaceAll(rawURLEncode(queryValue(v)), "%2F", "/"))
		}
	}
	return strings.Join(params, "&")
}

// rawURLEncode is rawurlencode(): every byte but [A-Za-z0-9_.~-] percent-encoded in upper case.
func rawURLEncode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '.' || c == '~' || c == '-' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

// queryValue is (string) for a query value.
func queryValue(v any) string {
	switch x := v.(type) {
	case bool:
		if x {
			return "1"
		}
		return ""
	case interface{ String() string }:
		return x.String()
	}
	return phparray.ScalarString(v)
}

// FilterQueryParameters is UrlHelper::filterQueryParameters(): removes the excluded keys
// ("a[b]" addresses nested keys).
//
// Like PHP, a parent that is falsy ("" or "0", which a top-level key 0 becomes) both drops the
// prefix of the nested keys and flips the exclude list again, so keys nested under 0 are
// matched against the flipped-back list.
func FilterQueryParameters(query *phparray.Array, exclude []string, parent string) *phparray.Array {
	list := phparray.New()
	for _, e := range exclude {
		list.Append(e)
	}
	return filterQueryParameters(query, list, parent)
}

func filterQueryParameters(query, exclude *phparray.Array, parent string) *phparray.Array {
	// If $exclude is empty, there is nothing to filter.
	if exclude.Len() == 0 {
		return query.Copy()
	} else if !phpTruthyString(parent) {
		exclude = arrayFlip(exclude)
	}
	params := phparray.New()
	for key, value := range query.All() {
		stringKey := phparray.ScalarString(key)
		if phpTruthyString(parent) {
			stringKey = parent + "[" + stringKey + "]"
		}
		if exclude.Has(stringKey) {
			continue
		}
		if sub, ok := value.(*phparray.Array); ok {
			params.Set(key, filterQueryParameters(sub, exclude, stringKey))
		} else {
			params.Set(key, value)
		}
	}
	return params
}

// arrayFlip is array_flip() for arrays of strings and ints.
func arrayFlip(a *phparray.Array) *phparray.Array {
	out := phparray.New()
	for k, v := range a.All() {
		out.Set(v, k)
	}
	return out
}

// URLParts is what UrlHelper::parse() returns.
type URLParts struct {
	Path     string
	Query    *phparray.Array
	Fragment string
}

// ParseURL is UrlHelper::parse(). PHP's NULL path (an external URL without a path, like
// "http://") is "".
func ParseURL(url string) URLParts {
	options := URLParts{Query: phparray.New()}
	scheme := strings.Index(url, "://")
	query := strings.Index(url, "?")
	fragment := strings.Index(url, "#")
	if scheme >= 0 && (query < 0 || scheme < query) && (fragment < 0 || scheme < fragment) {
		// External URLs: split off the fragment, then the query string.
		if fragment >= 0 {
			url, options.Fragment, _ = strings.Cut(url, "#")
		}
		before, after, hasQuery := strings.Cut(url, "?")
		if _, path, _ := strings.Cut(before, "://"); path != "" {
			options.Path = before
		}
		if hasQuery {
			options.Query = parseStr(after)
		}
		return options
	}
	// Internal URLs: parse_url() does not support relative URLs, so make it absolute.
	parts, _ := ParseURLPHP("https://example.com/" + url)
	if len(parts.Path) > 0 {
		options.Path = parts.Path[1:]
	}
	if parts.HasQuery {
		options.Query = parseStr(parts.Query)
	}
	if parts.HasFragment {
		options.Fragment = parts.Fragment
	}
	return options
}

// EncodePath is UrlHelper::encodePath().
func EncodePath(path string) string {
	return strings.ReplaceAll(rawURLEncode(path), "%2F", "/")
}

// IsExternal is UrlHelper::isExternal() with DefaultAllowedProtocols. PHP checks against
// UrlHelper's configured protocols; code that has a site's list uses IsExternalProtocols.
func IsExternal(path string) bool { return IsExternalProtocols(path, nil) }

// IsExternalProtocols is UrlHelper::isExternal() with the allowed protocols given (nil means
// DefaultAllowedProtocols).
func IsExternalProtocols(path string, allowedProtocols []string) bool {
	colon := strings.IndexByte(path, ':')
	// Some browsers treat \ as / so normalize to forward slashes.
	path = strings.ReplaceAll(path, "\\", "/")
	// If the path starts with 2 slashes then it is always considered an external URL without
	// an explicit protocol part.
	return strings.HasPrefix(path, "//") ||
		// Leading control characters may be ignored or mishandled by browsers, so assume such
		// a path may lead to an external location.
		startsWithPCREOther(path) ||
		// Avoid calling stripDangerousProtocols() if there is any slash (/), hash (#) or
		// question mark (?) before the colon (:) occurrence - if any - as this would clearly
		// mean it is not a URL. (The colon position is taken before the backslashes are
		// replaced, as in PHP.) == is safe as a string comparison: path contains a colon.
		(colon >= 0 && !strings.ContainsAny(path[:colon], "/?#") &&
			StripDangerousProtocols(path, allowedProtocols) == path)
}

// startsWithPCREOther is preg_match('/^\p{C}/u', $s) !== 0: true when the first character is
// in \p{C}, and also when s is not valid UTF-8, as preg_match() then returns FALSE.
func startsWithPCREOther(s string) bool {
	if !utf8.ValidString(s) {
		return true
	}
	if s == "" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s)
	_, found := slices.BinarySearchFunc(pcreOther, r, func(rg [2]rune, r rune) int {
		switch {
		case rg[1] < r:
			return -1
		case rg[0] > r:
			return 1
		}
		return 0
	})
	return found
}

// ExternalIsLocal is UrlHelper::externalIsLocal(): whether url points inside baseURL. An
// invalid baseURL is an error (PHP's \InvalidArgumentException).
func ExternalIsLocal(url, baseURL string) (bool, error) {
	// Some browsers treat \ as / so normalize to forward slashes.
	url = strings.ReplaceAll(url, "\\", "/")
	// Leading control characters may be ignored or mishandled by browsers, so assume such a
	// path may lead to a non-local location.
	if startsWithPCREOther(url) {
		return false, nil
	}
	urlParts, _ := ParseURLPHP(url)
	baseParts, _ := ParseURLPHP(baseURL)
	// empty(): unset, "" or "0". A failed parse_url() (FALSE) has no host either.
	if !baseParts.HasHost || !phpTruthyString(baseParts.Host) || !urlParts.HasHost || !phpTruthyString(urlParts.Host) {
		return false, errors.New("A path was passed when a fully qualified domain was expected.")
	}
	// PHP compares hosts and paths with ==, which compares numeric strings as numbers.
	sameHost := phparray.LooseEqual(urlParts.Host, baseParts.Host)
	if !urlParts.HasPath || !baseParts.HasPath {
		return (!baseParts.HasPath || phparray.LooseEqual(baseParts.Path, "/")) && sameHost, nil
	}
	// When comparing base paths, we need a trailing slash to make sure a partial URL match
	// isn't occurring. Since base_path() always returns with a trailing slash, we don't need
	// to add the trailing slash here. (stripos(...) === 0.)
	return sameHost && strings.HasPrefix(asciiLower(urlParts.Path), asciiLower(baseParts.Path)), nil
}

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

// The patterns of UrlHelper::isValid(), rewritten for RE2. PHP matches them with /i in PCRE's
// byte mode, so case-insensitivity is ASCII only: RE2's (?i) would also let the Kelvin sign
// match "k", so every class and the schemes are spelled out in both cases instead. \w is
// [0-9A-Za-z_] in both. PCRE's $ also matches before a final newline, hence \n?$.
// Both patterns are regular, so RE2 accepts exactly the strings PCRE accepts; only PCRE's
// backtracking limit (pcre.backtrack_limit), which could make PHP report FALSE on
// pathological input, is not reproduced.
const (
	urlHex      = `%[0-9a-fA-F]{2}`
	urlPathChar = `(?:[\w#!:.?+=&@$'~*,;/()\[\]\-]|` + urlHex + `)`
)

var (
	urlValidAbsolute = regexp.MustCompile(`^` +
		// Look for ftp, http, https or feed schemes.
		`(?:[fF][tT][pP]|[hH][tT][tT][pP][sS]?|[fF][eE][eE][dD])://` +
		// Userinfo (optional), typically a username or a username and password combination.
		`(?:` +
		`(?:(?:[\w.\-+!$&'()*+,;=]|` + urlHex + `)+:)*` +
		`(?:[\w.\-+%!$&'()*+,;=]|` + urlHex + `)+@` +
		`)?` +
		`(?:` +
		// A domain name or a IPv4 address
		`(?:[a-zA-Z0-9\-.]|` + urlHex + `)+` +
		// or a well formed IPv6 address.
		`|(?:\[(?:[0-9a-fA-F]{0,4}:)*(?:[0-9a-fA-F]{0,4})\])` +
		`)` +
		// Server port number (optional).
		`(?::[0-9]+)?` +
		// The path and query (optional).
		`(?:[/|?]` + urlPathChar + `*)?` +
		`\n?$`)
	urlValidRelative = regexp.MustCompile(`^` + urlPathChar + `+\n?$`)
)

// IsValidURL is UrlHelper::isValid().
func IsValidURL(url string, absolute bool) bool {
	if absolute {
		return urlValidAbsolute.MatchString(url)
	}
	return urlValidRelative.MatchString(url)
}

// gzuncompressLimit is UrlHelper::GZUNCOMPRESS_LIMIT.
const gzuncompressLimit = 10000

// CompressQueryParameter is UrlHelper::compressQueryParameter(): gzcompress() (zlib format,
// default level) in base64url without padding.
//
// adapt: Go's compress/zlib produces a valid zlib stream that zlib (and so PHP) decompresses,
// but its deflate encoder does not emit the same bytes as zlib's, so the string can differ
// from PHP's. Both sides decode either.
func CompressQueryParameter(data string) string {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	w.Write([]byte(data)) // writes to a bytes.Buffer cannot fail
	w.Close()
	return strings.NewReplacer("+", "-", "/", "_", "=", "").Replace(base64.StdEncoding.EncodeToString(buf.Bytes()))
}

// UncompressQueryParameter is UrlHelper::uncompressQueryParameter(): returns compressed
// unchanged when it is not valid compressed data or would expand beyond the length limit.
//
//	$return = @gzuncompress(base64_decode(str_replace(['-', '_'], ['+', '/'], $compressed)), static::GZUNCOMPRESS_LIMIT);
//	return $return === FALSE ? $compressed : $return;
func UncompressQueryParameter(compressed string) string {
	data := phpBase64Decode(strings.NewReplacer("-", "+", "_", "/").Replace(compressed))
	out, ok := gzuncompress(data, gzuncompressLimit)
	if !ok {
		return compressed
	}
	return out
}

// gzuncompress is gzuncompress($data, $max) (ext/zlib/zlib.c php_zlib_inflate_rounds()).
// PHP's limit is not a plain cap on the output: it inflates in rounds into a buffer that
// starts at min($max, strlen($data) + 1) bytes (php_zlib_decode() counts the terminating NUL
// as input) and grows by an eighth plus one after each round,
// and fails only when a round would start with at least $max bytes already produced (or
// after 100 rounds). So output somewhat longer than $max can succeed. Each round fills the
// buffer when more output is pending, which lets the outcome be computed from the total
// length. A stream that is invalid or does not end (adler32 checked) fails; input after the
// stream's end is ignored, as zlib does.
func gzuncompress(data []byte, max int) (string, bool) {
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return "", false
	}
	// No successful run can produce more than the last round's buffer, which is below
	// max*9/8+2; reading a little beyond that is enough to know the run fails.
	limit := int64(max) + int64(max)/8 + 64
	out, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || int64(len(out)) > limit {
		return "", false
	}
	total := len(out)
	used, size := 0, min(max, len(data)+1)
	for round := 0; round < 100; round++ {
		if used >= max {
			return "", false // Z_MEM_ERROR
		}
		used += min(size-used, total-used)
		if used == total {
			return string(out), true // Z_STREAM_END
		}
		size += size>>3 + 1
	}
	return "", false
}

// phpBase64Decode is base64_decode() in its default, non-strict mode: "=" and characters
// outside the alphabet are skipped, and bits of an incomplete final group are dropped. It
// never fails.
func phpBase64Decode(s string) []byte {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	out := make([]byte, 0, len(s)*3/4+1)
	var cur byte
	i := 0
	for k := 0; k < len(s); k++ {
		v := strings.IndexByte(alphabet, s[k])
		if v < 0 {
			continue
		}
		ch := byte(v)
		switch i % 4 {
		case 0:
			cur = ch << 2
		case 1:
			out = append(out, cur|ch>>4)
			cur = (ch & 0x0f) << 4
		case 2:
			out = append(out, cur|ch>>2)
			cur = (ch & 0x03) << 6
		case 3:
			out = append(out, cur|ch)
		}
		i++
	}
	return out
}

// asciiLower is PHP 8's strtolower(): ASCII letters only.
func asciiLower(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

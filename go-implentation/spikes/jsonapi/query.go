package main

import (
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// qnode is one value of a PHP-parsed query string: a leaf string or an ordered map
// (PHP arrays keep insertion order; a repeated key keeps its first position, last value wins).
type qnode struct {
	leaf *string
	keys []string
	kids map[string]*qnode
}

func (n *qnode) child(k string) *qnode {
	if n.kids == nil {
		n.kids = map[string]*qnode{}
	}
	c, ok := n.kids[k]
	if !ok {
		c = &qnode{}
		n.kids[k] = c
		n.keys = append(n.keys, k)
	}
	return c
}

// parseQueryPHP parses a query string like Symfony's HeaderUtils::parseQuery / PHP's parse_str
// for the common cases: "a=1", "a[b]=1", "a[]=1", repeated keys (last value wins).
// Not covered (spike): unbalanced brackets and PHP's numeric-key comparison in ksort.
func parseQueryPHP(raw string) *qnode {
	root := &qnode{}
	for _, part := range strings.Split(raw, "&") {
		if part == "" {
			continue
		}
		k, v, _ := strings.Cut(part, "=")
		k = unescape(k)
		v = unescape(v)
		base, rest, hasBracket := strings.Cut(k, "[")
		if base == "" {
			continue
		}
		n := root.child(base)
		if hasBracket {
			for _, seg := range strings.Split(strings.TrimSuffix(rest, "]"), "][") {
				if seg == "" {
					seg = strconv.Itoa(len(n.keys)) // "[]" appends with the next index
				}
				n = n.child(seg)
			}
		}
		n.leaf, n.keys, n.kids = &v, nil, nil
	}
	return root
}

func unescape(s string) string {
	if u, err := url.QueryUnescape(s); err == nil {
		return u
	}
	return s // PHP keeps malformed escapes as they are
}

// normalizedQuery is Symfony's Request::normalizeQueryString(): parse, ksort the top level,
// then http_build_query(..., PHP_QUERY_RFC3986).
func normalizedQuery(raw string) string {
	root := parseQueryPHP(raw)
	keys := append([]string(nil), root.keys...)
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		buildQuery(&parts, rawurlencode(k), root.kids[k])
	}
	return strings.Join(parts, "&")
}

func buildQuery(parts *[]string, prefix string, n *qnode) {
	if n.leaf != nil {
		*parts = append(*parts, prefix+"="+rawurlencode(*n.leaf))
		return
	}
	for _, k := range n.keys {
		buildQuery(parts, prefix+"%5B"+rawurlencode(k)+"%5D", n.kids[k])
	}
}

// rawurlencode is PHP's rawurlencode(): everything except A-Z a-z 0-9 - _ . ~ is %XX (uppercase).
func rawurlencode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}

// JSON:API member names (JsonApiSpec::MEMBER_NAME_REGEXP) and custom query parameters
// (JsonApiSpec::isValidCustomQueryParameter: a valid member name with at least one non a-z char).
var (
	memberName    = regexp.MustCompile(`^[a-zA-Z0-9\x{80}-\x{10FFFF}](?:[a-zA-Z0-9\x{80}-\x{10FFFF}\-_ ]*[a-zA-Z0-9\x{80}-\x{10FFFF}])?$`)
	notLowerAlpha = regexp.MustCompile(`[^a-z]`)
	reserved      = map[string]bool{"filter": true, "sort": true, "page": true, "fields": true, "include": true}
)

// invalidQueryParams mirrors JsonApiRequestValidator::validateQueryParams.
func invalidQueryParams(raw string) []string {
	var bad []string
	for _, k := range parseQueryPHP(raw).keys {
		if reserved[k] {
			continue
		}
		if !(memberName.MatchString(k) && notLowerAlpha.MatchString(k)) {
			bad = append(bad, k)
		}
	}
	return bad
}

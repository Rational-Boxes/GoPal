package mw

import (
	"fmt"
	"net"
	"net/http"
	"path"
	"slices"
	"strings"
)

// Matcher selects the requests a middleware wraps (doc 13 §2); others bypass it.
type Matcher interface {
	Match(r *http.Request) bool
}

// MatchFunc is a Matcher from a function.
type MatchFunc func(r *http.Request) bool

// Match calls f.
func (f MatchFunc) Match(r *http.Request) bool { return f(r) }

// HostGlob matches the request host (without the port, lowercase) against path.Match
// patterns such as "*.example.com".
func HostGlob(patterns ...string) Matcher {
	for i, p := range patterns {
		patterns[i] = strings.ToLower(p)
	}
	return MatchFunc(func(r *http.Request) bool {
		host := strings.ToLower(r.Host)
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		for _, p := range patterns {
			if ok, _ := path.Match(p, host); ok {
				return true
			}
		}
		return false
	})
}

// PathPrefix matches paths equal to a prefix or below it ("/jsonapi" matches "/jsonapi"
// and "/jsonapi/node", not "/jsonapix").
func PathPrefix(prefixes ...string) Matcher {
	return MatchFunc(func(r *http.Request) bool {
		p := r.URL.Path
		for _, pre := range prefixes {
			pre = strings.TrimSuffix(pre, "/")
			if p == pre || strings.HasPrefix(p, pre+"/") || pre == "" {
				return true
			}
		}
		return false
	})
}

// Method matches request methods (case-insensitive).
func Method(methods ...string) Matcher {
	return MatchFunc(func(r *http.Request) bool {
		return slices.ContainsFunc(methods, func(m string) bool { return strings.EqualFold(m, r.Method) })
	})
}

// Header matches a request that has header name; with values, one of them exactly.
func Header(name string, values ...string) Matcher {
	return MatchFunc(func(r *http.Request) bool {
		got, ok := r.Header[http.CanonicalHeaderKey(name)]
		if !ok {
			return false
		}
		if len(values) == 0 {
			return true
		}
		for _, g := range got {
			if slices.Contains(values, g) {
				return true
			}
		}
		return false
	})
}

// SiteIs matches requests bound to one of the sites (so only after the resolve phase).
// Doc 13 calls it Site(ids…); the name Site is the request-scope accessor here.
func SiteIs(ids ...string) Matcher {
	return MatchFunc(func(r *http.Request) bool {
		h := Site(r.Context())
		return h != nil && slices.Contains(ids, h.ID())
	})
}

// Not inverts m.
func Not(m Matcher) Matcher {
	return MatchFunc(func(r *http.Request) bool { return !m.Match(r) })
}

// Any matches when one of ms matches.
func Any(ms ...Matcher) Matcher {
	return MatchFunc(func(r *http.Request) bool {
		return slices.ContainsFunc(ms, func(m Matcher) bool { return m.Match(r) })
	})
}

// All matches when every one of ms matches.
func All(ms ...Matcher) Matcher {
	return MatchFunc(func(r *http.Request) bool {
		for _, m := range ms {
			if !m.Match(r) {
				return false
			}
		}
		return true
	})
}

// MatchConfig is a match: block of gopal.server.yaml. Every key that is set must match
// (All); within a key, any value matches.
type MatchConfig struct {
	Host       []string          `yaml:"host"`
	PathPrefix []string          `yaml:"path_prefix"`
	Method     []string          `yaml:"method"`
	Header     map[string]string `yaml:"header"`
	Site       []string          `yaml:"site"`
	Not        *MatchConfig      `yaml:"not"`
}

// Matcher builds the matcher; an empty block matches every request.
func (c *MatchConfig) Matcher() (Matcher, error) {
	var ms []Matcher
	if len(c.Host) > 0 {
		for _, h := range c.Host {
			if _, err := path.Match(h, ""); err != nil {
				return nil, fmt.Errorf("match.host %q: %v", h, err)
			}
		}
		ms = append(ms, HostGlob(slices.Clone(c.Host)...))
	}
	if len(c.PathPrefix) > 0 {
		ms = append(ms, PathPrefix(c.PathPrefix...))
	}
	if len(c.Method) > 0 {
		ms = append(ms, Method(c.Method...))
	}
	for name, v := range c.Header {
		if v == "" {
			ms = append(ms, Header(name))
		} else {
			ms = append(ms, Header(name, v))
		}
	}
	if len(c.Site) > 0 {
		ms = append(ms, SiteIs(c.Site...))
	}
	if c.Not != nil {
		m, err := c.Not.Matcher()
		if err != nil {
			return nil, err
		}
		ms = append(ms, Not(m))
	}
	return All(ms...), nil
}

package utility

import (
	"net/netip"
	"strconv"
	"strings"
)

// This file ports PHP's parse_url() (php-src ext/standard/url.c, php_url_parse_ex2) and
// filter_var($url, FILTER_VALIDATE_URL) (ext/filter/logical_filters.c), which Drupal code
// calls directly. They are checked against PHP on testdata/php_url_corpus.json.

// PHPURL is the result of parse_url(): a part is present only when its Has flag is set
// (PHP leaves the array key out otherwise).
type PHPURL struct {
	Scheme, User, Pass, Host, Path, Query, Fragment string
	Port                                            int

	HasScheme, HasUser, HasPass, HasHost, HasPort, HasPath, HasQuery, HasFragment bool
}

// replaceControlChars is php_replace_controlchars_ex(): control characters become "_".
func replaceControlChars(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c < 0x20 || c == 0x7F {
			b[i] = '_'
		}
	}
	return string(b)
}

func isAlpha(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

// parsePort is the ZEND_STRTOL() port check: digits only were collected, so it is the
// value and whether it is a valid port.
func parsePort(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil && n >= 0 && n <= 65535
}

// ParseURLPHP is PHP's parse_url($url). ok is false where PHP returns FALSE.
func ParseURLPHP(str string) (PHPURL, bool) {
	var u PHPURL
	s, ue := 0, len(str)
	e := -1 // position of the scheme's ":" (or -1)
	// strcspn(s, "?#") from s, as an index.
	cspn := func(from int, set string) int {
		if i := strings.IndexAny(str[from:], set); i >= 0 {
			return from + i
		}
		return ue
	}

	if i := strings.IndexByte(str, ':'); i > 0 {
		e = i
		// Validate the scheme: 1*[ alpha | digit | "+" | "-" | "." ].
		for p := s; p < e; p++ {
			c := str[p]
			if !isAlpha(c) && !isDigit(c) && c != '+' && c != '.' && c != '-' {
				switch {
				case e+1 < ue && e < cspn(s, "?#"):
					return parsePortThenHost(str, &u, s, e)
				case s+1 < ue && str[s] == '/' && str[s+1] == '/':
					return parseHost(str, &u, s+2)
				default:
					return justPath(str, &u, s)
				}
			}
		}
		if e+1 == ue { // only a scheme
			u.Scheme, u.HasScheme = replaceControlChars(str[s:e]), true
			return u, true
		}
		if str[e+1] != '/' {
			// "a.com:80": what follows may be a port.
			p := e + 1
			for p < ue && isDigit(str[p]) {
				p++
			}
			if (p == ue || str[p] == '/') && p-e < 7 {
				return parsePortThenHost(str, &u, s, e)
			}
			u.Scheme, u.HasScheme = replaceControlChars(str[s:e]), true
			return justPath(str, &u, e+1)
		}
		u.Scheme, u.HasScheme = replaceControlChars(str[s:e]), true
		if e+2 < ue && str[e+2] == '/' {
			s = e + 3
			if strings.EqualFold(u.Scheme, "file") && e+3 < ue && str[e+3] == '/' {
				// Windows drive letters as in file:///c:/dir/file.txt.
				if e+5 < ue && str[e+5] == ':' {
					s = e + 4
				}
				return justPath(str, &u, s)
			}
			return parseHost(str, &u, s)
		}
		return justPath(str, &u, e+1)
	} else if i == 0 {
		return parsePortThenHost(str, &u, s, 0)
	}
	if s+1 < ue && str[s] == '/' && str[s+1] == '/' {
		return parseHost(str, &u, s+2)
	}
	return justPath(str, &u, s)
}

// parsePortThenHost is the parse_port label: a port after the ":" at e.
func parsePortThenHost(str string, u *PHPURL, s, e int) (PHPURL, bool) {
	ue := len(str)
	p := e + 1
	pp := p
	for pp < ue && pp-p < 6 && isDigit(str[pp]) {
		pp++
	}
	switch {
	case pp-p > 0 && pp-p < 6 && (pp == ue || str[pp] == '/'):
		port, ok := parsePort(str[p:pp])
		if !ok {
			return PHPURL{}, false
		}
		u.Port, u.HasPort = port, true
		if s+1 < ue && str[s] == '/' && str[s+1] == '/' {
			s += 2
		}
	case p == pp && pp == ue:
		return PHPURL{}, false
	case s+1 < ue && str[s] == '/' && str[s+1] == '/':
		s += 2
	default:
		return justPath(str, u, s)
	}
	return parseHost(str, u, s)
}

// parseHost is the parse_host label: user, password, host and port up to "/", "?" or "#".
func parseHost(str string, u *PHPURL, s int) (PHPURL, bool) {
	ue := len(str)
	e := ue
	if i := strings.IndexAny(str[s:], "/?#"); i >= 0 {
		e = s + i
	}
	if at := strings.LastIndexByte(str[s:e], '@'); at >= 0 {
		at += s
		if colon := strings.IndexByte(str[s:at], ':'); colon >= 0 {
			colon += s
			u.User, u.HasUser = replaceControlChars(str[s:colon]), true
			u.Pass, u.HasPass = replaceControlChars(str[colon+1:at]), true
		} else {
			u.User, u.HasUser = replaceControlChars(str[s:at]), true
		}
		s = at + 1
	}
	p := -1
	if !(s < ue && str[s] == '[' && e > 0 && str[e-1] == ']') { // not an IPv6 literal
		if i := strings.LastIndexByte(str[s:e], ':'); i >= 0 {
			p = s + i
		}
	}
	if p >= 0 {
		if !u.HasPort {
			q := p + 1
			if e-q > 5 {
				return PHPURL{}, false
			}
			if e-q > 0 {
				// ZEND_STRTOL: the leading digits are the port, the rest is ignored.
				d := q
				for d < e && isDigit(str[d]) {
					d++
				}
				port, ok := parsePort(str[q:d])
				if !ok {
					return PHPURL{}, false
				}
				u.Port, u.HasPort = port, true
			}
		}
	} else {
		p = e
	}
	if p-s < 1 {
		return PHPURL{}, false
	}
	u.Host, u.HasHost = replaceControlChars(str[s:p]), true
	if e == ue {
		return *u, true
	}
	return justPath(str, u, e)
}

// justPath is the just_path label: path, query and fragment from s.
func justPath(str string, u *PHPURL, s int) (PHPURL, bool) {
	ue := len(str)
	e := ue
	if i := strings.IndexByte(str[s:e], '#'); i >= 0 {
		p := s + i + 1
		u.Fragment, u.HasFragment = replaceControlChars(str[p:e]), true
		e = p - 1
	}
	if i := strings.IndexByte(str[s:e], '?'); i >= 0 {
		p := s + i + 1
		u.Query, u.HasQuery = replaceControlChars(str[p:e]), true
		e = p - 1
	}
	if s < e || s == ue {
		u.Path, u.HasPath = replaceControlChars(str[s:e]), true
	}
	return *u, true
}

// urlChars is what php_filter_url() keeps: everything else makes FILTER_VALIDATE_URL fail.
const urlChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789" +
	"$-_.+" + "!*'()," + "{}|\\^~[]`" + "<>#%\"" + ";/?:@&="

// validDomain is _php_filter_validate_domain() with FILTER_FLAG_HOSTNAME.
func validDomain(d string) bool {
	if d == "" {
		return false
	}
	if d[len(d)-1] == '.' { // a trailing dot is ignored
		d = d[:len(d)-1]
	}
	if len(d) > 253 {
		return false
	}
	at := func(i int) byte {
		if i < len(d) {
			return d[i]
		}
		return 0
	}
	if at(0) == '.' || !isAlnum(at(0)) {
		return false
	}
	label := 1
	for i := 0; i < len(d); i++ {
		if d[i] == '.' {
			if at(i+1) == '.' || !isAlnum(d[i-1]) || !isAlnum(at(i+1)) {
				return false
			}
			label = 1
			continue
		}
		if label > 63 || ((d[i] != '-' || at(i+1) == 0) && !isAlnum(d[i])) {
			return false
		}
		label++
	}
	return true
}

// validUserinfo is is_userinfo_valid().
func validUserinfo(s string) bool {
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case isAlnum(c) || strings.IndexByte("-._~!$&'()*+,;=:", c) >= 0:
			i++
		case c == '%' && i+2 < len(s) && isDigit(s[i+1]) && isHexDigit(s[i+2]):
			i += 3
		default:
			return false
		}
	}
	return true
}

// validIPv6 is _php_filter_validate_ipv6(), through net/netip (zones are not allowed).
func validIPv6(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Is6() && a.Zone() == ""
}

// ValidateURLPHP is filter_var($url, FILTER_VALIDATE_URL) !== FALSE with no flags.
func ValidateURLPHP(s string) bool {
	for i := 0; i < len(s); i++ {
		if strings.IndexByte(urlChars, s[i]) < 0 {
			return false
		}
	}
	u, ok := ParseURLPHP(s)
	if !ok {
		return false
	}
	if u.HasScheme && (strings.EqualFold(u.Scheme, "http") || strings.EqualFold(u.Scheme, "https")) {
		if !u.HasHost {
			return false
		}
		h := u.Host
		if !(len(h) > 1 && h[0] == '[' && h[len(h)-1] == ']' && validIPv6(h[1:len(h)-1])) && !validDomain(h) {
			return false
		}
	}
	if !u.HasScheme || (!u.HasHost && !strings.EqualFold(u.Scheme, "mailto") && !strings.EqualFold(u.Scheme, "news") && !strings.EqualFold(u.Scheme, "file")) {
		return false
	}
	if (u.HasUser && !validUserinfo(u.User)) || (u.HasPass && !validUserinfo(u.Pass)) {
		return false
	}
	return true
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

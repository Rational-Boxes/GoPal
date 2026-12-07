package asset

// A small backtracking matcher for the few PCRE patterns of CssOptimizer that use
// lookaheads, which Go's regexp does not support. It works on bytes, as PHP's preg_*
// functions do without the u modifier, and tries alternatives in PCRE's order, so the
// matches (and capture groups) are the ones PHP finds.

// pmatcher tries to match at s[i:], records captures in caps and calls k with the end
// position; it reports whether k (and so the whole pattern) succeeded.
type pmatcher func(s string, i int, caps []int, k func(int) bool) bool

// pSeq matches ms one after the other.
func pSeq(ms ...pmatcher) pmatcher {
	if len(ms) == 0 {
		return func(s string, i int, caps []int, k func(int) bool) bool { return k(i) }
	}
	head, tail := ms[0], pSeq(ms[1:]...)
	return func(s string, i int, caps []int, k func(int) bool) bool {
		return head(s, i, caps, func(j int) bool { return tail(s, j, caps, k) })
	}
}

// pAlt is a|b|…, tried left to right.
func pAlt(ms ...pmatcher) pmatcher {
	return func(s string, i int, caps []int, k func(int) bool) bool {
		for _, m := range ms {
			if m(s, i, caps, k) {
				return true
			}
		}
		return false
	}
}

// pLit matches lit, ASCII case-insensitively when ci (the i modifier).
func pLit(lit string, ci bool) pmatcher {
	return func(s string, i int, caps []int, k func(int) bool) bool {
		if len(s)-i < len(lit) {
			return false
		}
		for n := 0; n < len(lit); n++ {
			a, b := s[i+n], lit[n]
			if ci {
				a, b = lowerASCII(a), lowerASCII(b)
			}
			if a != b {
				return false
			}
		}
		return k(i + len(lit))
	}
}

// pClass matches one byte for which in is true.
func pClass(in func(byte) bool) pmatcher {
	return func(s string, i int, caps []int, k func(int) bool) bool {
		return i < len(s) && in(s[i]) && k(i+1)
	}
}

// pRep is a greedy repetition of a one-byte class, at least min times.
func pRep(in func(byte) bool, min int) pmatcher {
	return func(s string, i int, caps []int, k func(int) bool) bool {
		n := 0
		for i+n < len(s) && in(s[i+n]) {
			n++
		}
		for ; n >= min; n-- {
			if k(i + n) {
				return true
			}
		}
		return false
	}
}

// pOpt is the greedy (…)?.
func pOpt(m pmatcher) pmatcher {
	return func(s string, i int, caps []int, k func(int) bool) bool {
		return m(s, i, caps, k) || k(i)
	}
}

// pNot is the negative lookahead (?!…).
func pNot(m pmatcher) pmatcher {
	return func(s string, i int, caps []int, k func(int) bool) bool {
		scratch := make([]int, len(caps))
		if m(s, i, scratch, func(int) bool { return true }) {
			return false
		}
		return k(i)
	}
}

// pCap is capture group n.
func pCap(n int, m pmatcher) pmatcher {
	return func(s string, i int, caps []int, k func(int) bool) bool {
		oldStart, oldEnd := caps[2*n], caps[2*n+1]
		if m(s, i, caps, func(j int) bool {
			caps[2*n], caps[2*n+1] = i, j
			if k(j) {
				return true
			}
			caps[2*n], caps[2*n+1] = oldStart, oldEnd
			return false
		}) {
			return true
		}
		return false
	}
}

// pReplaceCallback is preg_replace_callback() with a pattern of groups capture groups:
// f gets the matches ($matches[n] is "" for a group that did not take part).
func pReplaceCallback(m pmatcher, groups int, s string, f func(matches []string) string) string {
	var out []byte
	last := 0
	for i := 0; i <= len(s); {
		caps := make([]int, 2*(groups+1))
		for n := range caps {
			caps[n] = -1
		}
		end := -1
		m(s, i, caps, func(j int) bool { end = j; return true })
		if end < 0 || end == i {
			i++
			continue
		}
		matches := make([]string, groups+1)
		matches[0] = s[i:end]
		for n := 1; n <= groups; n++ {
			if caps[2*n] >= 0 {
				matches[n] = s[caps[2*n]:caps[2*n+1]]
			}
		}
		out = append(out, s[last:i]...)
		out = append(out, f(matches)...)
		last, i = end, end
	}
	return string(append(out, s[last:]...))
}

func lowerASCII(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

// pcreSpace is \s in PCRE2: space, \t, \n, \v, \f and \r.
func pcreSpace(c byte) bool { return c == ' ' || (c >= '\t' && c <= '\r') }

func notIn(set string) func(byte) bool {
	return func(c byte) bool {
		for n := 0; n < len(set); n++ {
			if set[n] == c {
				return false
			}
		}
		return true
	}
}

func isQuote(c byte) bool { return c == '\'' || c == '"' }

// asciiLetter is [a-z] under the i modifier.
func asciiLetter(c byte) bool { c = lowerASCII(c); return c >= 'a' && c <= 'z' }

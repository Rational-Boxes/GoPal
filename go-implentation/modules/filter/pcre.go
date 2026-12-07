package filter

import (
	"errors"
	"regexp/syntax"
	"strings"
	"unicode"
	"unicode/utf8"
)

// pcreRegexp is a backtracking matcher for the PCRE patterns the filters use with the u
// modifier, where RE2 (Go's regexp) differs: PHP sets PCRE2_UCP with /u, so \b and \w are
// Unicode-aware, while RE2's \b is ASCII-only (filter_url's TLD pattern ends with \b, and
// IDN domains such as http://例え.テスト/ depend on it). Patterns are parsed with
// regexp/syntax and matched by backtracking in PCRE's leftmost-first order. Lookaround is not
// supported (regexp/syntax does not parse it).
type pcreRegexp struct {
	re   *syntax.Regexp
	ncap int
}

// errBacktrackLimit is PREG_BACKTRACK_LIMIT_ERROR: preg_* then returns NULL.
var errBacktrackLimit = errors.New("pcre: backtrack limit exhausted")

// pcreBacktrackLimit bounds the work of one match attempt (pcre.backtrack_limit).
//
// adapt: the steps counted are this matcher's, not PCRE's match() calls, so the default is
// ten times PHP's 1000000 to leave room for the difference.
var pcreBacktrackLimit = 10_000_000

// SetPCREBacktrackLimit is ini_set('pcre.backtrack_limit', n) for the filters' PCRE
// matching; the returned func restores the previous limit.
func SetPCREBacktrackLimit(n int) (restore func()) {
	old := pcreBacktrackLimit
	pcreBacktrackLimit = n
	return func() { pcreBacktrackLimit = old }
}

// compilePCRE parses a PCRE pattern (without delimiters); caseInsensitive is the i modifier.
func compilePCRE(pattern string, caseInsensitive bool) (*pcreRegexp, error) {
	flags := syntax.Perl
	if caseInsensitive {
		flags |= syntax.FoldCase
	}
	re, err := syntax.Parse(pattern, flags)
	if err != nil {
		return nil, err
	}
	return &pcreRegexp{re: re, ncap: re.MaxCap()}, nil
}

func mustCompilePCRE(pattern string, caseInsensitive bool) *pcreRegexp {
	re, err := compilePCRE(pattern, caseInsensitive)
	if err != nil {
		panic(err)
	}
	return re
}

type pcreMatcher struct {
	in    []rune
	caps  []int
	steps int
	err   error
}

func isUCPWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) }

func (m *pcreMatcher) atWordBoundary(i int) bool {
	before := i > 0 && isUCPWord(m.in[i-1])
	after := i < len(m.in) && isUCPWord(m.in[i])
	return before != after
}

func foldEqual(a, b rune) bool {
	if a == b {
		return true
	}
	for f := unicode.SimpleFold(a); f != a; f = unicode.SimpleFold(f) {
		if f == b {
			return true
		}
	}
	return false
}

func classMatches(re *syntax.Regexp, r rune) bool {
	for j := 0; j+1 < len(re.Rune); j += 2 {
		if r >= re.Rune[j] && r <= re.Rune[j+1] {
			return true
		}
	}
	return false
}

// single reports whether re matches exactly one rune, and the rune test.
func single(re *syntax.Regexp) (func(r rune) bool, bool) {
	switch re.Op {
	case syntax.OpCharClass:
		return func(r rune) bool { return classMatches(re, r) }, true
	case syntax.OpAnyChar:
		return func(rune) bool { return true }, true
	case syntax.OpAnyCharNotNL:
		return func(r rune) bool { return r != '\n' }, true
	case syntax.OpLiteral:
		if len(re.Rune) == 1 {
			want := re.Rune[0]
			if re.Flags&syntax.FoldCase != 0 {
				return func(r rune) bool { return foldEqual(r, want) }, true
			}
			return func(r rune) bool { return r == want }, true
		}
	}
	return nil, false
}

func (m *pcreMatcher) match(re *syntax.Regexp, i int, k func(int) bool) bool {
	if m.err != nil {
		return false
	}
	m.steps++
	if m.steps > pcreBacktrackLimit {
		m.err = errBacktrackLimit
		return false
	}
	switch re.Op {
	case syntax.OpNoMatch:
		return false
	case syntax.OpEmptyMatch:
		return k(i)
	case syntax.OpLiteral:
		if i+len(re.Rune) > len(m.in) {
			return false
		}
		fold := re.Flags&syntax.FoldCase != 0
		for j, r := range re.Rune {
			if c := m.in[i+j]; c != r && (!fold || !foldEqual(c, r)) {
				return false
			}
		}
		return k(i + len(re.Rune))
	case syntax.OpCharClass, syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		test, _ := single(re)
		if i < len(m.in) && test(m.in[i]) {
			return k(i + 1)
		}
		return false
	case syntax.OpBeginLine:
		if i == 0 || m.in[i-1] == '\n' {
			return k(i)
		}
		return false
	case syntax.OpEndLine:
		if i == len(m.in) || m.in[i] == '\n' {
			return k(i)
		}
		return false
	case syntax.OpBeginText:
		if i == 0 {
			return k(i)
		}
		return false
	case syntax.OpEndText:
		// PCRE's $ (without D) also matches before a final newline.
		if i == len(m.in) || (re.Flags&syntax.WasDollar != 0 && i == len(m.in)-1 && m.in[i] == '\n') {
			return k(i)
		}
		return false
	case syntax.OpWordBoundary:
		if m.atWordBoundary(i) {
			return k(i)
		}
		return false
	case syntax.OpNoWordBoundary:
		if !m.atWordBoundary(i) {
			return k(i)
		}
		return false
	case syntax.OpCapture:
		n := re.Cap
		oldStart, oldEnd := m.caps[2*n], m.caps[2*n+1]
		if m.match(re.Sub[0], i, func(j int) bool {
			s, e := m.caps[2*n], m.caps[2*n+1]
			m.caps[2*n], m.caps[2*n+1] = i, j
			if k(j) {
				return true
			}
			m.caps[2*n], m.caps[2*n+1] = s, e
			return false
		}) {
			return true
		}
		m.caps[2*n], m.caps[2*n+1] = oldStart, oldEnd
		return false
	case syntax.OpStar:
		return m.repeat(re.Sub[0], 0, -1, re.Flags&syntax.NonGreedy == 0, i, k)
	case syntax.OpPlus:
		return m.repeat(re.Sub[0], 1, -1, re.Flags&syntax.NonGreedy == 0, i, k)
	case syntax.OpQuest:
		return m.repeat(re.Sub[0], 0, 1, re.Flags&syntax.NonGreedy == 0, i, k)
	case syntax.OpRepeat:
		return m.repeat(re.Sub[0], re.Min, re.Max, re.Flags&syntax.NonGreedy == 0, i, k)
	case syntax.OpConcat:
		return m.seq(re.Sub, i, k)
	case syntax.OpAlternate:
		for _, sub := range re.Sub {
			if m.match(sub, i, k) {
				return true
			}
			if m.err != nil {
				return false
			}
		}
		return false
	}
	m.err = errors.New("pcre: unsupported operator " + re.Op.String())
	return false
}

func (m *pcreMatcher) seq(subs []*syntax.Regexp, i int, k func(int) bool) bool {
	if len(subs) == 0 {
		return k(i)
	}
	return m.match(subs[0], i, func(j int) bool { return m.seq(subs[1:], j, k) })
}

func (m *pcreMatcher) repeat(sub *syntax.Regexp, lo, hi int, greedy bool, i int, k func(int) bool) bool {
	if test, ok := single(sub); ok {
		// A run of single characters: count the longest run, then try each length.
		n := 0
		for i+n < len(m.in) && (hi < 0 || n < hi) && test(m.in[i+n]) {
			n++
		}
		if n < lo {
			return false
		}
		if greedy {
			for c := n; c >= lo; c-- {
				m.steps++
				if m.steps > pcreBacktrackLimit {
					m.err = errBacktrackLimit
					return false
				}
				if k(i + c) {
					return true
				}
				if m.err != nil {
					return false
				}
			}
			return false
		}
		for c := lo; c <= n; c++ {
			if k(i + c) {
				return true
			}
			if m.err != nil {
				return false
			}
		}
		return false
	}
	var rec func(count, pos int) bool
	rec = func(count, pos int) bool {
		more := func() bool {
			if hi >= 0 && count >= hi {
				return false
			}
			return m.match(sub, pos, func(j int) bool {
				if j == pos && count >= lo {
					return false // an empty iteration cannot repeat
				}
				return rec(count+1, j)
			})
		}
		if greedy {
			if more() {
				return true
			}
			return count >= lo && m.err == nil && k(pos)
		}
		if count >= lo && k(pos) {
			return true
		}
		return m.err == nil && more()
	}
	return rec(0, i)
}

// findAll is preg_match_all()'s matches with PREG_OFFSET_CAPTURE: each match's capture
// byte offsets (-1 when unset). An error is a preg failure.
func (p *pcreRegexp) findAll(s string) ([][]int, error) {
	in := []rune(s)
	offsets := make([]int, len(in)+1)
	o := 0
	for j, r := range in {
		offsets[j] = o
		o += utf8.RuneLen(r)
	}
	offsets[len(in)] = o
	var out [][]int
	m := &pcreMatcher{in: in, caps: make([]int, 2*(p.ncap+1))}
	for start := 0; start <= len(in); {
		for j := range m.caps {
			m.caps[j] = -1
		}
		end := -1
		m.steps = 0
		if m.match(p.re, start, func(j int) bool { end = j; return true }) {
			idx := make([]int, len(m.caps))
			idx[0], idx[1] = offsets[start], offsets[end]
			for j := 2; j < len(m.caps); j++ {
				if m.caps[j] < 0 {
					idx[j] = -1
				} else {
					idx[j] = offsets[m.caps[j]]
				}
			}
			out = append(out, idx)
			if end > start {
				start = end
			} else {
				start++
			}
			continue
		}
		if m.err != nil {
			return nil, m.err
		}
		start++
	}
	return out, nil
}

// splitDelim is preg_split($pattern, $s, -1, PREG_SPLIT_DELIM_CAPTURE) for a pattern whose
// first group is the delimiter.
func (p *pcreRegexp) splitDelim(s string) ([]string, error) {
	matches, err := p.findAll(s)
	if err != nil {
		return nil, err
	}
	var out []string
	last := 0
	for _, idx := range matches {
		out = append(out, s[last:idx[0]])
		if len(idx) >= 4 && idx[2] >= 0 {
			out = append(out, s[idx[2]:idx[3]])
		}
		last = idx[1]
	}
	return append(out, s[last:]), nil
}

// replaceAllFunc is preg_replace_callback(): fn gets the match and its groups ("" for
// unset groups).
func (p *pcreRegexp) replaceAllFunc(s string, fn func(groups []string) string) (string, error) {
	matches, err := p.findAll(s)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	last := 0
	for _, idx := range matches {
		b.WriteString(s[last:idx[0]])
		groups := make([]string, len(idx)/2)
		for g := range groups {
			if idx[2*g] >= 0 {
				groups[g] = s[idx[2*g]:idx[2*g+1]]
			}
		}
		b.WriteString(fn(groups))
		last = idx[1]
	}
	b.WriteString(s[last:])
	return b.String(), nil
}

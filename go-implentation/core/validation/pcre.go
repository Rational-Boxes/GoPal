package validation

import (
	"regexp"
	"strings"
	"sync"
)

var pregCache sync.Map

// PregMatch is preg_match($pattern, $subject) === 1 for a PCRE pattern with delimiters and
// modifiers. The pattern is translated to RE2: the modifiers i, m, s, x and u map to Go
// flags, and an unescaped "$" outside a character class also matches before a final
// newline, as PCRE's does without D. Constructs RE2 lacks (lookarounds, backreferences,
// possessive quantifiers) make the pattern invalid: preg_match() would return FALSE, which
// is an error here.
func PregMatch(pattern, subject string) (bool, error) {
	re, err := compilePreg(pattern)
	if err != nil {
		return false, err
	}
	return re.MatchString(subject), nil
}

func compilePreg(pattern string) (*regexp.Regexp, error) {
	if v, ok := pregCache.Load(pattern); ok {
		return v.(*regexp.Regexp), nil
	}
	p := strings.TrimLeft(pattern, " \t\n\r\v\f")
	if p == "" {
		return nil, Errorf(ErrRuntime, "preg_match(): Empty regular expression")
	}
	start := p[0]
	end := start
	switch start {
	case '(':
		end = ')'
	case '[':
		end = ']'
	case '{':
		end = '}'
	case '<':
		end = '>'
	}
	if (start >= 'a' && start <= 'z') || (start >= 'A' && start <= 'Z') || (start >= '0' && start <= '9') || start == '\\' {
		return nil, Errorf(ErrRuntime, "preg_match(): Delimiter must not be alphanumeric, backslash, or NUL")
	}
	i := strings.LastIndexByte(p, end)
	if i <= 0 {
		return nil, Errorf(ErrRuntime, "preg_match(): No ending delimiter '%c' found", end)
	}
	body, mods := p[1:i], p[i+1:]
	flags := ""
	dollarEndOnly := false
	for _, m := range mods {
		switch m {
		case 'i', 'm', 's':
			flags += string(m)
		case 'x':
			body = stripExtended(body)
		case 'u':
		case 'D':
			dollarEndOnly = true
		case '\n', '\r', ' ':
		default:
			return nil, Errorf(ErrRuntime, "preg_match(): Unknown modifier '%c'", m)
		}
	}
	if !dollarEndOnly && !strings.Contains(flags, "m") {
		body = translateDollar(body)
	}
	if flags != "" {
		body = "(?" + flags + ")" + body
	}
	re, err := regexp.Compile(body)
	if err != nil {
		return nil, Errorf(ErrRuntime, "preg_match(): Compilation failed: %s", err)
	}
	pregCache.Store(pattern, re)
	return re, nil
}

// translateDollar makes each unescaped "$" outside a character class match at the end
// or before a final newline.
func translateDollar(body string) string {
	var b strings.Builder
	inClass := false
	for i := 0; i < len(body); i++ {
		c := body[i]
		switch {
		case c == '\\' && i+1 < len(body):
			b.WriteByte(c)
			b.WriteByte(body[i+1])
			i++
			continue
		case c == '[' && !inClass:
			inClass = true
		case c == ']' && inClass:
			inClass = false
		case c == '$' && !inClass:
			b.WriteString(`(?:\n?\z)`)
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// stripExtended removes the whitespace and comments of an /x pattern.
func stripExtended(body string) string {
	var b strings.Builder
	inClass := false
	for i := 0; i < len(body); i++ {
		c := body[i]
		switch {
		case c == '\\' && i+1 < len(body):
			b.WriteByte(c)
			b.WriteByte(body[i+1])
			i++
			continue
		case c == '[':
			inClass = true
		case c == ']':
			inClass = false
		case !inClass && (c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'):
			continue
		case !inClass && c == '#':
			for i < len(body) && body[i] != '\n' {
				i++
			}
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

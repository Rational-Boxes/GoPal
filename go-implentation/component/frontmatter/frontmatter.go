package frontmatter

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
)

// Separator is FrontMatter::SEPARATOR.
const Separator = "---"

// ErrParse is FrontMatterParseException. Its message names the source line of the error:
// "An error occurred when attempting to parse front matter data on line N".
var ErrParse = errors.New("frontmatter: parse error")

// ParseError is a FrontMatterParseException. It matches ErrParse and, because the PHP class
// extends InvalidDataTypeException, serialization.ErrInvalidDataType.
type ParseError struct {
	msg        string
	sourceLine int
	err        error
}

func (e *ParseError) Error() string { return e.msg }

// Unwrap returns the serializer error (the PHP previous exception).
func (e *ParseError) Unwrap() error { return e.err }

// Is matches ErrParse and serialization.ErrInvalidDataType.
func (e *ParseError) Is(target error) bool {
	return target == ErrParse || target == serialization.ErrInvalidDataType
}

// SourceLine is getSourceLine().
func (e *ParseError) SourceLine() int { return e.sourceLine }

// reErrorLine is FrontMatterParseException's '/line:?\s?(\d+)/i'.
var reErrorLine = regexp.MustCompile(`(?i)line:?\s?(\d+)`)

// newParseError is FrontMatterParseException::__construct().
func newParseError(err error) *ParseError {
	e := &ParseError{sourceLine: 1, err: err}
	msg := "An error occurred when attempting to parse front matter data"
	if m := reErrorLine.FindStringSubmatch(err.Error()); m != nil && m[1] != "" && m[1] != "0" {
		n, _ := strconv.Atoi(m[1])
		e.sourceLine += n
		msg += fmt.Sprintf(" on line %d", e.sourceLine)
	}
	e.msg = msg
	return e
}

// FrontMatter is Drupal\Component\FrontMatter\FrontMatter: a YAML block between "---" lines
// at the start of a source (as in *.html.twig help topics). PHP takes the serializer as a
// class name; Gopal always uses YAML.
type FrontMatter struct {
	source string
	parsed bool
	result parsed
}

type parsed struct {
	content string
	data    *phparray.Array
	line    int
}

// New is FrontMatter::create(). Parsing happens on first access.
func New(source string) *FrontMatter { return &FrontMatter{source: source} }

// Content is getContent(): the source after the front matter.
func (f *FrontMatter) Content() (string, error) {
	p, err := f.parse()
	return p.content, err
}

// Data is getData(): the decoded front matter, empty when there is none.
func (f *FrontMatter) Data() (*phparray.Array, error) {
	p, err := f.parse()
	if err != nil {
		return nil, err
	}
	return p.data, nil
}

// Line is getLine(): the line where the content starts.
func (f *FrontMatter) Line() (int, error) {
	p, err := f.parse()
	return p.line, err
}

// parse is FrontMatter::parse().
func (f *FrontMatter) parse() (parsed, error) {
	if f.parsed {
		return f.result, nil
	}
	content := f.source
	data := phparray.New()
	line := 1

	if m1, m2, m3, ok := match(content); ok {
		content = ""
		if !phpEmpty(m3) {
			content = phpTrim(m3)
		}
		raw := ""
		if !phpEmpty(m2) {
			raw = phpTrim(m2)
		}
		if !phpEmpty(raw) {
			v, err := serialization.YAMLDecode(raw)
			if err != nil {
				return parsed{}, newParseError(err)
			}
			data = toArray(v)
		}
		if !phpEmpty(m1) {
			line += countNewlines(m1 + "\n")
		}
	}
	f.result = parsed{content: content, data: data, line: line}
	f.parsed = true
	return f.result, nil
}

// match is preg_match(FrontMatter::REGEXP, ...), with REGEXP
// '/\A(---(.*?)?\R---)(\R.*)?\Z/s'. RE2 has neither \R nor \Z, so the pattern is matched by
// hand: \R is PCRE's atomic (?>\r\n|\n|\x0b|\f|\r|\x85) on bytes, the lazy (.*?) takes the
// first separator that lets the rest match, and the rest matches (\R.*)?\Z when it is empty
// or starts with a newline (the greedy dotall .* then reaches the end).
func match(s string) (m1, m2, m3 string, ok bool) {
	if len(s) < len(Separator) || s[:len(Separator)] != Separator {
		return "", "", "", false
	}
	for i := len(Separator); i < len(s); i++ {
		n := newlineAt(s, i)
		if n == 0 {
			continue
		}
		j := i + n
		if len(s)-j < len(Separator) || s[j:j+len(Separator)] != Separator {
			continue
		}
		end := j + len(Separator)
		rest := s[end:]
		if rest == "" || newlineAt(rest, 0) > 0 {
			return s[:end], s[len(Separator):i], rest, true
		}
	}
	return "", "", "", false
}

// newlineAt is the length of a PCRE \R match at s[i] (0 for none).
func newlineAt(s string, i int) int {
	switch s[i] {
	case '\r':
		if i+1 < len(s) && s[i+1] == '\n' {
			return 2
		}
		return 1
	case '\n', '\v', '\f', 0x85:
		return 1
	}
	return 0
}

// countNewlines is preg_match_all('/\R/', $s).
func countNewlines(s string) int {
	c := 0
	for i := 0; i < len(s); {
		if n := newlineAt(s, i); n > 0 {
			c++
			i += n
			continue
		}
		i++
	}
	return c
}

// toArray is PHP's (array) cast of a decoded value.
func toArray(v any) *phparray.Array {
	switch x := v.(type) {
	case nil:
		return phparray.New()
	case *phparray.Array:
		return x
	default:
		return phparray.List(x)
	}
}

// phpEmpty is empty() on a string.
func phpEmpty(s string) bool { return s == "" || s == "0" }

// phpTrim is trim() with its default characters " \t\n\r\0\x0B".
func phpTrim(s string) string {
	isWS := func(c byte) bool {
		return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == 0 || c == '\v'
	}
	i, j := 0, len(s)
	for i < j && isWS(s[i]) {
		i++
	}
	for j > i && isWS(s[j-1]) {
		j--
	}
	return s[i:j]
}

package serialization

import (
	"encoding/base64"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// yamlIndent is the indentation Drupal gives Symfony's Dumper.
const yamlIndent = 2

// YAMLEncode is Yaml::encode(): Symfony Yaml::dump($data, PHP_INT_MAX, 2,
// DUMP_EXCEPTION_ON_INVALID_TYPE | DUMP_MULTI_LINE_LITERAL_BLOCK). Values may be
// *phparray.Array, string, int, int64, float64, bool, nil or TaggedValue; anything else is an
// object, which is refused.
func YAMLEncode(v any) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*yamlError)
			if !ok {
				panic(r)
			}
			err = e
		}
	}()
	return dumpBlock(v, 0, true), nil
}

func dumpBlock(input any, indent int, root bool) string {
	prefix := strings.Repeat(" ", indent)
	if tv, ok := input.(TaggedValue); ok {
		return dumpTaggedRoot(tv, prefix, indent)
	}
	a, ok := input.(*phparray.Array)
	if !ok || a.Len() == 0 {
		return prefix + inlineDump(input, root)
	}
	asMap := isHash(a)
	var b strings.Builder
	for k, v := range a.All() {
		if s := b.String(); s != "" && s[len(s)-1] != '\n' {
			b.WriteByte('\n')
		}
		lead := "-"
		if asMap {
			lead = inlineDump(k, false) + ":"
		}
		if s, ok := v.(string); ok && canBeLiteralBlock(s) {
			b.WriteString(prefix + lead + " |" + blockIndentIndicator(s) + blockChomping(s))
			b.WriteString(blockLines(s, prefix))
			continue
		}
		if tv, ok := v.(TaggedValue); ok {
			b.WriteString(prefix + lead + " !" + tv.Tag)
			if s, ok := tv.Value.(string); ok && canBeLiteralBlock(s) {
				b.WriteString(" |" + blockIndentIndicator(s) + blockChomping(s))
				b.WriteString(blockLines(s, prefix))
				continue
			}
			if _, isArr := tv.Value.(*phparray.Array); !isArr {
				b.WriteString(" " + dumpBlock(tv.Value, 0, false) + "\n")
			} else {
				b.WriteString("\n" + dumpBlock(tv.Value, indent+yamlIndent, false))
			}
			continue
		}
		child, isArr := v.(*phparray.Array)
		inlined := !isArr || child.Len() == 0
		if inlined {
			b.WriteString(prefix + lead + " " + dumpBlock(v, 0, false) + "\n")
		} else {
			b.WriteString(prefix + lead + "\n" + dumpBlock(v, indent+yamlIndent, false))
		}
	}
	return b.String()
}

func dumpTaggedRoot(tv TaggedValue, prefix string, indent int) string {
	out := "!" + tv.Tag
	if prefix != "" {
		out = prefix + " " + out
	}
	if s, ok := tv.Value.(string); ok && canBeLiteralBlock(s) {
		return out + " |" + blockIndentIndicator(s) + blockChomping(s) + blockLines(s, prefix)
	}
	if _, isArr := tv.Value.(*phparray.Array); !isArr {
		return out + " " + dumpBlock(tv.Value, 0, false) + "\n"
	}
	return out + "\n" + dumpBlock(tv.Value, indent, false)
}

func blockChomping(s string) string {
	n := len(s)
	if s == "\n" || (n >= 2 && s[n-2] == '\n' && s[n-1] == '\n') {
		return "+"
	}
	if s[n-1] == '\n' {
		return ""
	}
	return "-"
}

func blockLines(s, prefix string) string {
	var b strings.Builder
	for _, row := range strings.Split(s, "\n") {
		if row == "" {
			b.WriteByte('\n')
		} else {
			b.WriteString("\n" + prefix + strings.Repeat(" ", yamlIndent) + row)
		}
	}
	return b.String()
}

func blockIndentIndicator(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if line != "" {
			if strings.HasPrefix(line, " ") {
				return strconv.Itoa(yamlIndent)
			}
			return ""
		}
	}
	return ""
}

var reNotLiteral = regexp.MustCompile("[\x00-\x08\x0b-\x1f\x7f]|\u0085|\u2028|\u2029")

func canBeLiteralBlock(s string) bool {
	return strings.Contains(s, "\n") && utf8.ValidString(s) && !reNotLiteral.MatchString(s)
}

// isHash is Inline::isHash(): false only for a list with keys 0, 1, 2, ….
func isHash(a *phparray.Array) bool { return !a.IsList() }

// inlineDump is Inline::dump() with Drupal's flags.
func inlineDump(v any, root bool) string {
	switch x := v.(type) {
	case TaggedValue:
		return "!" + x.Tag + " " + inlineDump(x.Value, false)
	case *phparray.Array:
		if x.Len() > 0 && !isHash(x) {
			parts := make([]string, 0, x.Len())
			for _, val := range x.Values() {
				parts = append(parts, inlineDump(val, false))
			}
			return "[" + strings.Join(parts, ", ") + "]"
		}
		parts := make([]string, 0, x.Len())
		for k, val := range x.All() {
			parts = append(parts, inlineDump(k, false)+": "+inlineDump(val, false))
		}
		return "{ " + strings.Join(parts, ", ") + " }"
	case nil:
		return "null"
	case bool:
		if x {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return dumpFloat(x)
	case string:
		return dumpString(x)
	}
	panic(&yamlError{"Object support when dumping a YAML file has been disabled."})
}

func dumpFloat(f float64) string {
	if math.IsNaN(f) {
		return ".NaN"
	}
	repr := phpFloatString(f)
	if math.IsInf(f, 0) {
		return strings.Replace(repr, "INF", ".Inf", 1)
	}
	if math.Floor(f) == f && !strings.Contains(repr, "E") {
		repr += ".0"
	}
	return repr
}

var (
	reDoubleQuote = regexp.MustCompile("[\x00-\x1f]|\x7f|\u0085|\u00A0|\u2028|\u2029")
	reNumberLike  = regexp.MustCompile(`^[+-]?[0-9][0-9_]*(\.[0-9_]+)?$`)
	reOctalLike   = regexp.MustCompile(`^[+-]?0o[0-7_]+$`)
)

var singleQuoteWords = map[string]bool{
	"null": true, "~": true, "true": true, "false": true, "y": true, "n": true, "yes": true,
	"no": true, "on": true, "off": true, ".inf": true, ".nan": true, "...": true,
}

func dumpString(s string) string {
	switch {
	case IsNumeric(s) && !strings.ContainsAny(s, "\f\n\r\t\v"):
		return "'" + s + "'"
	case s == "":
		return "''"
	case isBinaryString(s):
		return "!!binary " + base64.StdEncoding.EncodeToString([]byte(s))
	case reDoubleQuote.MatchString(s):
		return escapeDouble(s)
	case requiresSingleQuoting(s):
		single := escapeSingle(s)
		if !strings.Contains(s, "'") {
			return single
		}
		if double := escapeDouble(s); len(double) < len(single) {
			return double
		}
		return single
	case reNumberLike.MatchString(s), reOctalLike.MatchString(s), reHex.MatchString(s), reTimestamp.MatchString(s):
		return escapeSingle(s)
	}
	return s
}

func isBinaryString(s string) bool {
	if !utf8.ValidString(s) {
		return true
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == 0 || (c >= 0x07 && c <= 0x0d) || c == 0x1b || c >= 0x20 {
			continue
		}
		return true
	}
	return false
}

func requiresSingleQuoting(s string) bool {
	if singleQuoteWords[strings.ToLower(s)] {
		return true
	}
	for _, r := range s {
		if unicode.IsSpace(r) || strings.ContainsRune(`'":{}[],&*#?`, r) {
			return true
		}
	}
	r, _ := utf8.DecodeRuneInString(s)
	return strings.ContainsRune("-?|<>=!%@`", r) || unicode.Is(unicode.Zs, r) || r == '\uFEFF'
}

func escapeSingle(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

var doubleEscapes = map[rune]string{
	'\\': `\\`, '"': `\"`, 0x00: `\0`, 0x07: `\a`, 0x08: `\b`, 0x09: `\t`, 0x0a: `\n`,
	0x0b: `\v`, 0x0c: `\f`, 0x0d: `\r`, 0x1b: `\e`, 0x7f: `\x7f`,
	'\u0085': `\N`, '\u00A0': `\_`, '\u2028': `\L`, '\u2029': `\P`,
}

func escapeDouble(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		if e, ok := doubleEscapes[r]; ok {
			b.WriteString(e)
		} else if r < 0x20 {
			b.WriteString(`\x` + strconv.FormatInt(int64(r)+0x100, 16)[1:])
		} else {
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// phpFloatString is PHP 8's (string) on a float, with the default precision of 14
// significant digits: "0.1", "1.0E+25", "-0", "INF", "NAN".
func phpFloatString(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NAN"
	case math.IsInf(f, 1):
		return "INF"
	case math.IsInf(f, -1):
		return "-INF"
	case f == 0:
		if math.Signbit(f) {
			return "-0"
		}
		return "0"
	}
	e := strconv.FormatFloat(f, 'e', 13, 64) // 14 significant digits
	mant, expStr, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expStr)
	if exp < -4 || exp >= 14 {
		mant = strings.TrimRight(strings.TrimRight(mant, "0"), ".")
		if !strings.Contains(mant, ".") {
			mant += ".0"
		}
		sign := "+"
		if exp < 0 {
			sign, exp = "-", -exp
		}
		return mant + "E" + sign + strconv.Itoa(exp)
	}
	r, _ := strconv.ParseFloat(e, 64)
	return strconv.FormatFloat(r, 'f', -1, 64)
}

// FloatString is PHP 8's (string) cast on a float (precision 14): 1.1 is "1.1", 1.0 is "1".
func FloatString(f float64) string { return phpFloatString(f) }

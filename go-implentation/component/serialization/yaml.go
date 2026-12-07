package serialization

import (
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// YAML is Drupal\Component\Serialization\Yaml (backed by Symfony YAML in PHP). Its output
// must match Symfony's byte for byte, because configuration exports are diffed and
// committed (doc 14).
//
// Decoding uses go.yaml.in/yaml/v3 for the document structure only; scalars, keys, tags,
// anchors and merge keys are resolved as Symfony's Parser and Inline::evaluateScalar() do.
// Encoding is a port of Symfony's Dumper and Inline::dump() (yaml_dump.go).

// ErrInvalidDataType is InvalidDataTypeException: the input cannot be parsed or dumped.
var ErrInvalidDataType = errors.New("serialization: invalid data type")

// YAMLFileExtension is Yaml::getFileExtension().
const YAMLFileExtension = "yml"

// TaggedValue is Symfony's TaggedValue: a value with a custom tag ("!my_tag value"), kept
// because Drupal parses with PARSE_CUSTOM_TAGS. Tag has no leading "!".
type TaggedValue struct {
	Tag   string
	Value any
}

// yamlError is the InvalidDataTypeException wrapping Symfony's ParseException or
// DumpException message.
type yamlError struct{ msg string }

func (e *yamlError) Error() string        { return e.msg }
func (e *yamlError) Is(target error) bool { return target == ErrInvalidDataType }

func parseError(line int, format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	if line > 0 {
		msg = fmt.Sprintf("%s at line %d", msg, line)
	}
	return &yamlError{msg}
}

// YAMLDecode is Yaml::decode(): mappings and sequences become *phparray.Array; an empty
// document is nil. Scalars are string, int64, float64, bool or nil; timestamps become Unix
// times (int64, or float64 with a fraction), as Symfony gives them without PARSE_DATETIME.
// Custom tags become TaggedValue. Errors wrap ErrInvalidDataType.
func YAMLDecode(s string) (any, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(s), &doc); err != nil {
		return nil, &yamlError{syntaxErrorMessage(err.Error())}
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return nil, nil
	}
	return (&decoder{}).value(doc.Content[0])
}

// reParserErrorLine matches go-yaml's parser-stage errors (parserc.go's
// yaml_parser_set_parser_error*). go-yaml prints their mark's 0-based line, unlike its
// scanner errors, which it increments to 1-based; Symfony reports the 1-based line of the
// offending text ("Unable to parse at line 3"), and FrontMatterParseException reads that
// line from the message.
var reParserErrorLine = regexp.MustCompile(`^line (\d+): ((?:did not find expected|found duplicate %|found incompatible YAML|found undefined tag).*)$`)

// syntaxErrorMessage is the InvalidDataTypeException message for a go-yaml syntax error,
// with the line made 1-based for parser-stage errors.
func syntaxErrorMessage(msg string) string {
	msg = strings.TrimPrefix(msg, "yaml: ")
	if m := reParserErrorLine.FindStringSubmatch(msg); m != nil {
		n, _ := strconv.Atoi(m[1])
		return fmt.Sprintf("line %d: %s", n+1, m[2])
	}
	return msg
}

type decoder struct {
	depth int
}

func (d *decoder) value(n *yaml.Node) (any, error) {
	d.depth++
	defer func() { d.depth-- }()
	if d.depth > 10000 {
		return nil, parseError(n.Line, "Maximum nesting depth exceeded")
	}
	tag, explicit := explicitTag(n)
	switch n.Kind {
	case yaml.AliasNode:
		v, err := d.value(n.Alias)
		if a, ok := v.(*phparray.Array); ok {
			v = a.Copy()
		}
		return v, err
	case yaml.ScalarNode:
		return d.scalar(n, tag, explicit)
	case yaml.SequenceNode:
		out := phparray.New()
		for _, c := range n.Content {
			v, err := d.value(c)
			if err != nil {
				return nil, err
			}
			out.Append(v)
		}
		return d.tagged(n, tag, explicit, out)
	case yaml.MappingNode:
		out, err := d.mapping(n)
		if err != nil {
			return nil, err
		}
		return d.tagged(n, tag, explicit, out)
	}
	return nil, parseError(n.Line, "Unable to parse")
}

// explicitTag returns the tag written in the document, if any.
func explicitTag(n *yaml.Node) (string, bool) {
	if n.Style&yaml.TaggedStyle == 0 {
		return "", false
	}
	return n.Tag, true
}

// tagged wraps a collection in its custom tag; built-in tags on collections are dropped.
func (d *decoder) tagged(n *yaml.Node, tag string, explicit bool, v any) (any, error) {
	if !explicit || strings.HasPrefix(tag, "!!") || tag == "!" {
		return v, nil
	}
	return customTag(n, tag, v)
}

func customTag(n *yaml.Node, tag string, v any) (any, error) {
	name := strings.TrimPrefix(tag, "!")
	switch {
	case name == "php/object" || strings.HasPrefix(name, "php/object"):
		return nil, parseError(n.Line, "Object support when parsing a YAML file has been disabled.")
	case strings.HasPrefix(name, "php/const"):
		return nil, parseError(n.Line, `The string "!%s %s" could not be parsed as a constant. Did you forget to pass the "Yaml::PARSE_CONSTANT" flag to the parser?`, name, n.Value)
	case strings.HasPrefix(name, "php/enum"):
		return nil, parseError(n.Line, `The string "!%s %s" could not be parsed as an enum. Did you forget to pass the "Yaml::PARSE_CONSTANT" flag to the parser?`, name, n.Value)
	}
	return TaggedValue{Tag: name, Value: v}, nil
}

func (d *decoder) scalar(n *yaml.Node, tag string, explicit bool) (any, error) {
	quoted := n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle|yaml.LiteralStyle|yaml.FoldedStyle) != 0
	if explicit {
		switch tag {
		case "!", "!!str":
			return n.Value, nil
		case "!!binary":
			b, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(n.Value), ""))
			if err != nil {
				return nil, parseError(n.Line, "The normalized base64 encoded data (data without whitespace characters) must be a multiple of four.")
			}
			return string(b), nil
		case "!!float":
			return phpFloatval(n.Value), nil
		}
		if strings.HasPrefix(tag, "!!") {
			return nil, parseError(n.Line, `The string "%s %s" could not be parsed as it uses an unsupported built-in tag.`, tag, n.Value)
		}
		var v any = n.Value
		if !quoted {
			ev, err := evaluateScalar(n.Value, n.Line)
			if err != nil {
				return nil, err
			}
			v = ev
		}
		return customTag(n, tag, v)
	}
	if quoted {
		return n.Value, nil
	}
	return evaluateScalar(n.Value, n.Line)
}

// mapping builds a mapping, applying Symfony's key rules and "<<" merge keys.
func (d *decoder) mapping(n *yaml.Node) (*phparray.Array, error) {
	out := phparray.New()
	allowOverwrite := false
	for i := 0; i+1 < len(n.Content); i += 2 {
		kn, vn := n.Content[i], n.Content[i+1]
		if kn.Kind == yaml.ScalarNode && kn.Style == 0 && kn.Value == "<<" {
			allowOverwrite = true
			if err := d.merge(out, vn); err != nil {
				return nil, err
			}
			continue
		}
		key, err := d.key(kn)
		if err != nil {
			return nil, err
		}
		v, err := d.value(vn)
		if err != nil {
			return nil, err
		}
		if existing, ok := out.Get(key); ok && existing != nil && !allowOverwrite {
			return nil, parseError(kn.Line, `Duplicate key "%v" detected.`, key)
		}
		out.Set(key, v)
	}
	return out, nil
}

// merge is "<<: *ref" (or a sequence of references, or an inline mapping): an array union,
// so keys already present win.
func (d *decoder) merge(out *phparray.Array, vn *yaml.Node) error {
	sources := []*yaml.Node{vn}
	if vn.Kind == yaml.SequenceNode {
		sources = vn.Content
	}
	for _, s := range sources {
		v, err := d.value(s)
		if err != nil {
			return err
		}
		a, ok := v.(*phparray.Array)
		if !ok {
			return parseError(vn.Line, "YAML merge keys used with a scalar value instead of an array.")
		}
		for k, val := range a.All() {
			if !out.Has(k) {
				out.Set(k, val)
			}
		}
	}
	return nil
}

// key is a mapping key: quoted keys are strings; plain keys are evaluated, and must give a
// string or an integer, as Symfony's Parser requires (it rejects float keys before its
// float-to-string conversion can apply).
func (d *decoder) key(kn *yaml.Node) (any, error) {
	if kn.Kind != yaml.ScalarNode {
		if kn.Kind == yaml.AliasNode && kn.Alias.Kind == yaml.ScalarNode {
			return d.key(kn.Alias)
		}
		return nil, parseError(kn.Line, "Complex mappings are not supported")
	}
	tag, explicit := explicitTag(kn)
	v, err := d.scalar(kn, tag, explicit)
	if err != nil {
		return nil, err
	}
	switch x := v.(type) {
	case string, int64:
		return x, nil
	}
	kind := "Non-string"
	if _, ok := v.(bool); !ok && v != nil {
		kind = "Numeric"
	}
	return nil, parseError(kn.Line, "%s keys are not supported. Quote your evaluable mapping keys instead.", kind)
}

var (
	reOctal     = regexp.MustCompile(`^[+-]?0o([0-7_]+)$`)
	reIntUnders = regexp.MustCompile(`^[+-]?[0-9][0-9_]*$`)
	reHex       = regexp.MustCompile(`^0x[0-9a-fA-F_]+$`)
	reFloatUnd  = regexp.MustCompile(`^[-+]?[0-9][0-9_]*(\.[0-9_]+)?$`)
	reTimestamp = regexp.MustCompile(`^([0-9]{4})-([0-9]{1,2})-([0-9]{1,2})(?:(?:[Tt]|[ \t]+)([0-9]{1,2}):([0-9]{2}):([0-9]{2})(?:\.([0-9]*))?(?:[ \t]*(Z|([-+])([0-9]{1,2})(?::([0-9]{2}))?))?)?$`)
)

// evaluateScalar is Inline::evaluateScalar() for a plain scalar.
func evaluateScalar(raw string, line int) (any, error) {
	scalar := strings.TrimSpace(raw)
	lower := strings.ToLower(scalar)
	switch {
	case lower == "null", scalar == "", scalar == "~":
		return nil, nil
	case lower == "true":
		return true, nil
	case lower == "false":
		return false, nil
	}
	if m := reOctal.FindStringSubmatch(scalar); m != nil {
		v := phpBaseDec(strings.ReplaceAll(m[1], "_", ""), 8)
		if scalar[0] == '-' {
			return negate(v), nil
		}
		return v, nil
	}
	c := scalar[0]
	if !(c == '+' || c == '-' || c == '.' || (c >= '0' && c <= '9')) {
		return scalar, nil
	}
	if reIntUnders.MatchString(scalar) {
		scalar = strings.ReplaceAll(scalar, "_", "")
		scalar = strings.TrimPrefix(scalar, "+")
	}
	switch {
	case isDigits(scalar), scalar[0] == '-' && isDigits(scalar[1:]):
		n, err := strconv.ParseInt(scalar, 10, 64)
		if err != nil || strconv.FormatInt(n, 10) != scalar {
			return scalar, nil
		}
		return n, nil
	case IsNumeric(scalar):
		return phpFloatval(scalar), nil
	case reHex.MatchString(scalar):
		return phpBaseDec(strings.ReplaceAll(scalar[2:], "_", ""), 16), nil
	case lower == ".inf", lower == "+.inf":
		return math.Inf(1), nil
	case lower == ".nan":
		return math.NaN(), nil
	case lower == "-.inf":
		return math.Inf(-1), nil
	case reFloatUnd.MatchString(scalar):
		return phpFloatval(strings.ReplaceAll(scalar, "_", "")), nil
	}
	if m := reTimestamp.FindStringSubmatch(scalar); m != nil {
		return timestamp(m, scalar, line)
	}
	return scalar, nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// phpBaseDec is octdec()/hexdec(): an int, or a float when it overflows.
func phpBaseDec(digits string, base int) any {
	if n, err := strconv.ParseInt(digits, base, 64); err == nil {
		return n
	}
	f := 0.0
	for _, r := range digits {
		d, _ := strconv.ParseInt(string(r), base, 64)
		f = f*float64(base) + float64(d)
	}
	return f
}

func negate(v any) any {
	switch x := v.(type) {
	case int64:
		return -x
	case float64:
		return -x
	}
	return v
}

// phpFloatval is (float) on a numeric string.
func phpFloatval(s string) float64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		var ne *strconv.NumError
		if errors.As(err, &ne) && errors.Is(ne.Err, strconv.ErrRange) {
			return f
		}
		return 0
	}
	return f
}

// timestamp turns a YAML timestamp into a Unix time, assuming UTC without a zone.
func timestamp(m []string, scalar string, line int) (any, error) {
	num := func(s string) int { n, _ := strconv.Atoi(s); return n }
	loc := time.UTC
	if m[8] != "" && m[8] != "Z" {
		off := num(m[10])*3600 + num(m[11])*60
		if m[9] == "-" {
			off = -off
		}
		loc = time.FixedZone("", off)
	}
	nsec := 0
	if m[7] != "" {
		frac := (m[7] + "000000")[:6] // PHP keeps microseconds
		nsec = num(frac) * 1000
	}
	year, month, day := num(m[1]), num(m[2]), num(m[3])
	hour, minute, sec := num(m[4]), num(m[5]), num(m[6])
	t := time.Date(year, time.Month(month), day, hour, minute, sec, nsec, loc)
	if month < 1 || month > 12 || day < 1 || day > 31 || hour > 24 || minute > 59 || sec > 59 {
		return nil, parseError(line, `The date "%s" could not be parsed as it is an invalid date.`, scalar)
	}
	if nsec != 0 {
		return float64(t.Unix()) + float64(nsec/1000)/1e6, nil
	}
	return t.Unix(), nil
}

// IsNumeric is PHP 8's is_numeric() on a string: optional leading and trailing whitespace,
// a sign, decimal digits with an optional fraction, and an optional exponent.
func IsNumeric(s string) bool {
	const ws = " \t\n\r\v\f"
	s = strings.TrimLeft(s, ws)
	s = strings.TrimRight(s, ws)
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		k := j
		for k < len(s) && s[k] >= '0' && s[k] <= '9' {
			k++
		}
		if k == j {
			return false
		}
		i = k
	}
	return i == len(s)
}

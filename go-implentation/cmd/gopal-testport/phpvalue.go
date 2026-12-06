package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/VKCOM/php-parser/pkg/ast"
)

// converter turns PHP literal expressions into Go source for testkit values. Anything it
// cannot evaluate statically becomes testkit.PHP{Source: "…"} so nothing is lost.
type converter struct {
	src      []byte
	locals   map[string]string // provider-local variables assigned a convertible value → Go source
	uses     map[string]string // short class name → FQCN, from the file's use statements
	ns       string            // the file's namespace, for unqualified names
	unknowns int
}

func (c *converter) text(n ast.Vertex) string {
	p := n.GetPosition()
	if p == nil {
		return ""
	}
	return string(c.src[p.StartPos:p.EndPos])
}

func (c *converter) php(n ast.Vertex) string {
	c.unknowns++
	return fmt.Sprintf("testkit.PHP{Source: %s}", strconv.Quote(c.text(n)))
}

// value returns Go source for n, and whether it was fully converted.
func (c *converter) value(n ast.Vertex) string {
	switch x := n.(type) {
	case *ast.ScalarString:
		s, ok := phpStringLiteral(string(x.Value))
		if !ok {
			return c.php(n)
		}
		return goString(s)
	case *ast.ScalarLnumber:
		v, err := strconv.ParseInt(strings.ReplaceAll(string(x.Value), "_", ""), 0, 64)
		if err != nil {
			return c.php(n)
		}
		return fmt.Sprintf("int64(%d)", v)
	case *ast.ScalarDnumber:
		f, err := strconv.ParseFloat(strings.ReplaceAll(string(x.Value), "_", ""), 64)
		if err != nil {
			return c.php(n)
		}
		return fmt.Sprintf("float64(%s)", strconv.FormatFloat(f, 'g', -1, 64))
	case *ast.ExprUnaryMinus:
		switch inner := x.Expr.(type) {
		case *ast.ScalarLnumber, *ast.ScalarDnumber:
			v := c.value(inner)
			return strings.Replace(v, "(", "(-", 1)
		}
		return c.php(n)
	case *ast.ExprConstFetch:
		switch strings.ToLower(c.text(x.Const)) {
		case "true":
			return "true"
		case "false":
			return "false"
		case "null":
			return "nil"
		}
		return c.php(n)
	case *ast.ExprVariable:
		name := strings.TrimPrefix(c.text(x), "$")
		if v, ok := c.locals[name]; ok {
			return v
		}
		return c.php(n)
	case *ast.ExprBinaryConcat:
		l, lok := c.stringOf(x.Left)
		r, rok := c.stringOf(x.Right)
		if lok && rok {
			return goString(l + r)
		}
		return c.php(n)
	case *ast.ExprArray:
		return c.array(x)
	case *ast.ExprClassConstFetch:
		if strings.EqualFold(c.text(x.Const), "class") {
			return goString(c.fqcn(c.text(x.Class)))
		}
		return c.php(n)
	}
	return c.php(n)
}

// stringOf evaluates n to a PHP string if it is a string/int literal, a known local, or a
// concatenation of those.
func (c *converter) stringOf(n ast.Vertex) (string, bool) {
	before := c.unknowns
	v := c.value(n)
	if c.unknowns != before {
		c.unknowns = before
		return "", false
	}
	if s, err := strconv.Unquote(v); err == nil {
		return s, true
	}
	if strings.HasPrefix(v, "int64(") {
		return strings.TrimSuffix(strings.TrimPrefix(v, "int64("), ")"), true
	}
	return "", false
}

func (c *converter) fqcn(short string) string {
	if strings.HasPrefix(short, `\`) {
		return short[1:]
	}
	head, rest, _ := strings.Cut(short, `\`)
	if full, ok := c.uses[head]; ok {
		if rest != "" {
			return full + `\` + rest
		}
		return full
	}
	if c.ns != "" {
		return c.ns + `\` + short
	}
	return short
}

// array converts a PHP array literal: a list (no keys, or keys 0..n-1) → testkit.List,
// otherwise testkit.Map with keys in order.
func (c *converter) array(a *ast.ExprArray) string {
	type item struct{ key, val string }
	var items []item
	list := true
	next := int64(0)
	for _, it := range a.Items {
		ai, ok := it.(*ast.ExprArrayItem)
		if !ok || ai == nil || ai.Val == nil {
			continue
		}
		var key string
		if ai.Key == nil {
			key = fmt.Sprintf("int64(%d)", next)
			next++
		} else {
			key = c.value(ai.Key)
			if strings.HasPrefix(key, "int64(") {
				n, _ := strconv.ParseInt(strings.TrimSuffix(strings.TrimPrefix(key, "int64("), ")"), 10, 64)
				if n >= next {
					next = n + 1
				}
			} else if s, err := strconv.Unquote(key); err == nil {
				// PHP casts decimal-integer string keys to int.
				if n, err := strconv.ParseInt(s, 10, 64); err == nil && strconv.FormatInt(n, 10) == s {
					key = fmt.Sprintf("int64(%d)", n)
					if n >= next {
						next = n + 1
					}
				}
			}
		}
		if key != fmt.Sprintf("int64(%d)", len(items)) {
			list = false
		}
		items = append(items, item{key, c.value(ai.Val)})
	}
	var b strings.Builder
	if list {
		b.WriteString("testkit.List{")
		for i, it := range items {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(it.val)
		}
		b.WriteString("}")
		return b.String()
	}
	b.WriteString("testkit.Map{")
	for i, it := range items {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "{Key: %s, Value: %s}", it.key, it.val)
	}
	b.WriteString("}")
	return b.String()
}

func goString(s string) string {
	if utf8.ValidString(s) {
		return strconv.Quote(s)
	}
	// Keep invalid UTF-8 bytes exactly (some providers test malformed input).
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c >= 0x20 && c < 0x7f:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, `\x%02x`, c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// phpStringLiteral decodes a PHP single- or double-quoted literal (quotes included).
// Double-quoted strings with interpolation are rejected.
func phpStringLiteral(lit string) (string, bool) {
	if len(lit) < 2 {
		return "", false
	}
	q := lit[0]
	body := lit[1 : len(lit)-1]
	var b strings.Builder
	if q == '\'' {
		for i := 0; i < len(body); i++ {
			if body[i] == '\\' && i+1 < len(body) && (body[i+1] == '\'' || body[i+1] == '\\') {
				i++
			}
			b.WriteByte(body[i])
		}
		return b.String(), true
	}
	if q != '"' {
		return "", false
	}
	for i := 0; i < len(body); i++ {
		ch := body[i]
		if ch == '$' && i+1 < len(body) && (body[i+1] == '{' || body[i+1] == '_' || isAlpha(body[i+1])) {
			return "", false
		}
		if ch == '{' && i+1 < len(body) && body[i+1] == '$' {
			return "", false
		}
		if ch != '\\' || i+1 >= len(body) {
			b.WriteByte(ch)
			continue
		}
		i++
		switch e := body[i]; e {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case 'v':
			b.WriteByte('\v')
		case 'e':
			b.WriteByte(0x1b)
		case 'f':
			b.WriteByte('\f')
		case '\\', '$', '"':
			b.WriteByte(e)
		case 'x':
			j := i + 1
			for j < len(body) && j < i+3 && isHex(body[j]) {
				j++
			}
			if j == i+1 {
				b.WriteString(`\x`)
				continue
			}
			v, _ := strconv.ParseUint(body[i+1:j], 16, 8)
			b.WriteByte(byte(v))
			i = j - 1
		case 'u':
			if i+1 < len(body) && body[i+1] == '{' {
				end := strings.IndexByte(body[i:], '}')
				if end < 0 {
					return "", false
				}
				v, err := strconv.ParseUint(body[i+2:i+end], 16, 32)
				if err != nil {
					return "", false
				}
				b.WriteRune(rune(v))
				i += end
			} else {
				b.WriteString(`\u`)
			}
		default:
			if e >= '0' && e <= '7' {
				j := i
				for j < len(body) && j < i+3 && body[j] >= '0' && body[j] <= '7' {
					j++
				}
				v, _ := strconv.ParseUint(body[i:j], 8, 16)
				b.WriteByte(byte(v))
				i = j - 1
			} else {
				b.WriteByte('\\')
				b.WriteByte(e)
			}
		}
	}
	return b.String(), true
}

func isAlpha(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80 }
func isHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

package main

import (
	"encoding/json"
	"fmt"
	"html"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/VKCOM/php-parser/pkg/ast"
	"github.com/VKCOM/php-parser/pkg/conf"
	"github.com/VKCOM/php-parser/pkg/parser"
	"github.com/VKCOM/php-parser/pkg/version"
)

// converter evaluates PHP constant expressions statically and renders them as Go source for
// testkit values. Anything it cannot evaluate becomes testkit.PHP{Source: "…"} so nothing is
// lost.
//
// Values are: string (PHP byte string), int64, float64, bool, nil, olist, omap, phpSrc.
type converter struct {
	src      []byte
	locals   map[string]any     // provider-local variables with fully known values
	uses     map[string]string  // short class name → FQCN, from the file's use statements
	ns       string             // the file's namespace, for unqualified names
	self     string             // FQCN of the class being converted (self::, static::)
	root     string             // Drupal root, to read class constants; "" disables that
	methods  map[string]*method // the class's methods, for self::helper() calls in providers
	depth    int                // nesting of interpreted helper calls
	unknowns int
}

type phpSrc string

type olist []any

type kv struct {
	key any // string or int64
	val any
}

type omap []kv

// phpNew is `new Class(args…)` with evaluated arguments; it renders as testkit.New.
type phpNew struct {
	class string
	args  []any
	calls []phpCall
}

// phpCall is a method call on a new object, `(new X())->setY(…)` or `$x->setY(…);` in a
// provider. The chain is taken to be fluent setters, each returning the object; the hand
// translation decides what the calls mean.
type phpCall struct {
	method string
	args   []any
}

func (c *converter) text(n ast.Vertex) string {
	p := n.GetPosition()
	if p == nil {
		return ""
	}
	return string(c.src[p.StartPos:p.EndPos])
}

func (c *converter) unknown(n ast.Vertex) any {
	c.unknowns++
	return phpSrc(c.text(n))
}

// value returns Go source for n.
func (c *converter) value(n ast.Vertex) string { return render(c.eval(n)) }

// stringOf evaluates n to a PHP string (integers are converted, as PHP would).
func (c *converter) stringOf(n ast.Vertex) (string, bool) {
	return toStr(c.evalQuiet(n))
}

func toStr(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, true
	case int64:
		return strconv.FormatInt(x, 10), true
	}
	return "", false
}

func known(v any) bool {
	switch x := v.(type) {
	case phpSrc:
		return false
	case phpNew:
		for _, e := range x.args {
			if !known(e) {
				return false
			}
		}
	case olist:
		for _, e := range x {
			if !known(e) {
				return false
			}
		}
	case omap:
		for _, e := range x {
			if !known(e.val) {
				return false
			}
		}
	}
	return true
}

func (c *converter) eval(n ast.Vertex) any {
	switch x := n.(type) {
	case *ast.ScalarString:
		if s, ok := phpStringLiteral(string(x.Value)); ok {
			return s
		}
	case *ast.ScalarHeredoc:
		if s, ok := heredoc(c.text(x)); ok {
			return s
		}
		if s, ok := c.interpolate(x.Parts); ok && strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(c.text(x), "<<<")), "\"") {
			return s
		}
	case *ast.ScalarEncapsed:
		if s, ok := c.interpolate(x.Parts); ok {
			return s
		}
	case *ast.ExprMethodCall:
		// (new Random())->string(n): Drupal's random printable-ASCII string. The generated
		// value is pseudo-random from a fixed seed, so regenerated tests stay identical.
		if obj, ok := c.evalQuiet(x.Var).(phpNew); ok && obj.class == `Drupal\Component\Utility\Random` &&
			strings.EqualFold(c.text(x.Method), "string") && len(x.Args) >= 1 {
			if ar, ok := x.Args[0].(*ast.Argument); ok {
				if n, ok := c.evalQuiet(ar.Expr).(int64); ok && n >= 0 && n <= 1000 && len(x.Args) == 1 {
					return seededRandomString(int(n))
				}
			}
		}
		if obj, ok := c.evalQuiet(x.Var).(phpNew); ok {
			call := phpCall{method: c.text(x.Method)}
			for _, a := range x.Args {
				ar, ok := a.(*ast.Argument)
				if !ok || ar.Name != nil || ar.VariadicTkn != nil {
					return c.unknown(n)
				}
				v, ok := c.evalQuietOK(ar.Expr)
				if !ok {
					return c.unknown(n)
				}
				call.args = append(call.args, v)
			}
			obj.calls = append(append([]phpCall(nil), obj.calls...), call)
			return obj
		}
	case *ast.ExprNew:
		cls := c.text(x.Class)
		if strings.HasPrefix(cls, "class") || strings.HasPrefix(cls, "$") || strings.EqualFold(cls, "static") {
			break // anonymous class or dynamic class name
		}
		if strings.EqualFold(cls, "self") {
			cls = c.self
		} else {
			cls = c.fqcn(cls)
		}
		var args []any
		for _, a := range x.Args {
			ar, ok := a.(*ast.Argument)
			if !ok || ar.Name != nil || ar.VariadicTkn != nil {
				return c.unknown(n)
			}
			args = append(args, c.evalQuiet(ar.Expr))
		}
		return phpNew{class: cls, args: args}
	case *ast.ScalarLnumber:
		if v, ok := phpInt(string(x.Value)); ok {
			return v
		}
	case *ast.ScalarDnumber:
		if f, err := strconv.ParseFloat(strings.ReplaceAll(string(x.Value), "_", ""), 64); err == nil {
			return f
		}
	case *ast.ExprUnaryMinus:
		switch v := c.evalQuiet(x.Expr).(type) {
		case int64:
			return -v
		case float64:
			return -v
		}
	case *ast.ExprConstFetch:
		switch strings.ToLower(strings.TrimPrefix(c.text(x.Const), `\`)) {
		case "true":
			return true
		case "false":
			return false
		case "null":
			return nil
		case "php_eol":
			return "\n"
		case "php_int_max":
			return int64(math.MaxInt64)
		case "php_int_min":
			return int64(math.MinInt64)
		}
		if v, ok := phpConstants[strings.TrimPrefix(c.text(x.Const), `\`)]; ok {
			return v
		}
	case *ast.ExprVariable:
		if v, ok := c.locals[strings.TrimPrefix(c.text(x), "$")]; ok {
			return v
		}
	case *ast.ExprBinaryConcat:
		l, lok := toStr(c.evalQuiet(x.Left))
		r, rok := toStr(c.evalQuiet(x.Right))
		if lok && rok {
			return l + r
		}
	case *ast.ExprBinaryPlus:
		l, r := c.evalQuiet(x.Left), c.evalQuiet(x.Right)
		if u, ok := arrayUnion(l, r); ok {
			return u
		}
		if v, ok := numOp("+", l, r); ok {
			return v
		}
	case *ast.ExprBinaryMinus:
		if v, ok := numOp("-", c.evalQuiet(x.Left), c.evalQuiet(x.Right)); ok {
			return v
		}
	case *ast.ExprBinaryMul:
		if v, ok := numOp("*", c.evalQuiet(x.Left), c.evalQuiet(x.Right)); ok {
			return v
		}
	case *ast.ExprBinaryDiv:
		if v, ok := numOp("/", c.evalQuiet(x.Left), c.evalQuiet(x.Right)); ok {
			return v
		}
	case *ast.ExprBinaryPow:
		if v, ok := numOp("**", c.evalQuiet(x.Left), c.evalQuiet(x.Right)); ok {
			return v
		}
	case *ast.ExprBinaryMod:
		// PHP's % converts both operands to int and keeps the dividend's sign, as Go's does.
		l, lok := toInt(c.evalQuiet(x.Left))
		r, rok := toInt(c.evalQuiet(x.Right))
		if lok && rok && r != 0 {
			return l % r
		}
	case *ast.ExprBinaryShiftLeft:
		if v, ok := numOp("<<", c.evalQuiet(x.Left), c.evalQuiet(x.Right)); ok {
			return v
		}
	case *ast.ExprBinaryBitwiseOr:
		if v, ok := numOp("|", c.evalQuiet(x.Left), c.evalQuiet(x.Right)); ok {
			return v
		}
	case *ast.ExprBrackets:
		return c.eval(x.Expr)
	case *ast.ExprArrayDimFetch:
		if x.Dim != nil {
			if k, ok := arrayKey(c.evalQuiet(x.Dim)); ok {
				if entries, ok := toEntries(c.evalQuiet(x.Var)); ok {
					for _, e := range entries {
						if e.key == k {
							return e.val
						}
					}
				}
			}
		}
	case *ast.ExprBooleanNot:
		if b, ok := c.evalQuiet(x.Expr).(bool); ok {
			return !b
		}
	case *ast.ExprTernary:
		if b, ok := c.evalQuiet(x.Cond).(bool); ok {
			if b {
				if x.IfTrue == nil {
					return true
				}
				return c.eval(x.IfTrue)
			}
			return c.eval(x.IfFalse)
		}
	case *ast.ExprBinarySmaller, *ast.ExprBinarySmallerOrEqual, *ast.ExprBinaryGreater, *ast.ExprBinaryGreaterOrEqual, *ast.ExprBinaryIdentical, *ast.ExprBinaryNotIdentical:
		if v, ok := c.compare(x); ok {
			return v
		}
	case *ast.ExprArray:
		return c.array(x.Items)
	case *ast.ExprClassConstFetch:
		name := c.text(x.Const)
		cls := c.text(x.Class)
		target := c.fqcn(cls)
		if strings.EqualFold(cls, "self") || strings.EqualFold(cls, "static") {
			target = c.self
		}
		if strings.EqualFold(name, "class") {
			return target
		}
		if v, ok := classConstant(c.root, target, name, 0); ok {
			return v
		}
	case *ast.ExprCastDouble:
		switch v := c.evalQuiet(x.Expr).(type) {
		case int64:
			return float64(v)
		case float64:
			return v
		}
	case *ast.ExprCastInt:
		switch v := c.evalQuiet(x.Expr).(type) {
		case int64:
			return v
		case float64:
			return int64(v)
		}
	case *ast.ExprCastString:
		if s, ok := toStr(c.evalQuiet(x.Expr)); ok {
			return s
		}
	case *ast.ExprFunctionCall:
		if v, ok := c.call(x); ok {
			return v
		}
	case *ast.ExprStaticCall:
		v, ok := c.staticCall(x)
		if ok && known(v) {
			return v
		}
		// A helper whose result cannot be evaluated (createTimestamp() calls PHP's
		// \DateTime) stays as the call, with its arguments, not as the helper's return
		// expression, which names the helper's own parameters.
		c.unknowns++
		return phpSrc(c.callSource(x))
	}
	return c.unknown(n)
}

// evalQuiet evaluates n as a sub-expression: unknown parts are not counted, because the
// caller turns the whole expression into one unknown if it cannot use the result.
func (c *converter) evalQuiet(n ast.Vertex) any {
	before := c.unknowns
	v := c.eval(n)
	c.unknowns = before
	return v
}

// numOp applies PHP integer/float arithmetic. Integer overflow turns into float, as in PHP.
// toFloat is a number as float64 (int64 or float64 only).
func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

// toInt is PHP's (int) of a number or bool (strings are not modelled here).
func toInt(v any) (int64, bool) {
	switch x := v.(type) {
	case int64:
		return x, true
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return 0, false
		}
		return int64(x), true
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

func numOp(op string, a, b any) (any, bool) {
	ai, aInt := a.(int64)
	bi, bInt := b.(int64)
	af, aF := a.(float64)
	bf, bF := b.(float64)
	if aInt {
		af, aF = float64(ai), true
	}
	if bInt {
		bf, bF = float64(bi), true
	}
	if !aF || !bF {
		return nil, false
	}
	const lim = 9.2e18
	if aInt && bInt {
		switch op {
		case "<<":
			return ai << uint(bi), true
		case "|":
			return ai | bi, true
		case "/":
			// PHP: int / int is an int when exact, otherwise a float.
			if bi != 0 && ai%bi == 0 {
				return ai / bi, true
			}
		case "**":
			if bi >= 0 {
				f := math.Pow(af, bf)
				if f < lim && f > -lim {
					return int64(f), true
				}
				return f, true
			}
		case "+", "-", "*":
			var res float64
			var ires int64
			switch op {
			case "+":
				res, ires = af+bf, ai+bi
			case "-":
				res, ires = af-bf, ai-bi
			case "*":
				res, ires = af*bf, ai*bi
			}
			if res < lim && res > -lim {
				return ires, true
			}
			return res, true
		}
	}
	switch op {
	case "+":
		return af + bf, true
	case "-":
		return af - bf, true
	case "*":
		return af * bf, true
	case "**":
		return math.Pow(af, bf), true
	case "/":
		if bf != 0 {
			return af / bf, true
		}
	}
	return nil, false
}

// call evaluates a few pure PHP functions that providers use to build values.
func (c *converter) call(x *ast.ExprFunctionCall) (any, bool) {
	name := strings.ToLower(strings.TrimPrefix(c.text(x.Function), `\`))
	if name == "html_entity_decode" && len(x.Args) >= 1 {
		// Only numeric references are decoded, which every flag and charset combination
		// treats alike for valid code points; other entities stay unevaluated.
		ar, ok := x.Args[0].(*ast.Argument)
		if !ok {
			return nil, false
		}
		s, ok := toStr(c.evalQuiet(ar.Expr))
		if !ok || strings.Contains(htmlNumericEntity.ReplaceAllString(s, ""), "&") {
			return nil, false
		}
		return html.UnescapeString(s), true
	}
	var args []any
	for _, a := range x.Args {
		ar, ok := a.(*ast.Argument)
		if !ok || ar.Name != nil || ar.VariadicTkn != nil {
			return nil, false
		}
		v := c.evalQuiet(ar.Expr)
		if !known(v) {
			return nil, false
		}
		args = append(args, v)
	}
	str := func(i int) (string, bool) {
		if i < len(args) {
			return toStr(args[i])
		}
		return "", false
	}
	switch name {
	case "chr":
		if len(args) == 1 {
			if n, ok := args[0].(int64); ok {
				return string([]byte{byte(((n % 256) + 256) % 256)}), true
			}
		}
	case "str_repeat":
		if len(args) == 2 {
			s, ok := str(0)
			if n, nok := args[1].(int64); ok && nok && n >= 0 {
				return strings.Repeat(s, int(n)), true
			}
		}
	case "strtolower", "strtoupper":
		if s, ok := str(0); ok && len(args) == 1 {
			// PHP 8: ASCII-only case mapping.
			b := []byte(s)
			for i, ch := range b {
				if name == "strtolower" && ch >= 'A' && ch <= 'Z' {
					b[i] = ch + 32
				} else if name == "strtoupper" && ch >= 'a' && ch <= 'z' {
					b[i] = ch - 32
				}
			}
			return string(b), true
		}
	case "implode":
		if len(args) == 2 {
			sep, ok := str(0)
			if l, lok := args[1].(olist); ok && lok {
				var parts []string
				for _, e := range l {
					s, sok := toStr(e)
					if !sok {
						return nil, false
					}
					parts = append(parts, s)
				}
				return strings.Join(parts, sep), true
			}
		}
	case "json_decode":
		// Only a JSON string literal decoding to a string (what providers use for escapes).
		if s, ok := str(0); ok && len(args) == 1 && strings.HasPrefix(s, `"`) {
			var out string
			if json.Unmarshal([]byte(s), &out) == nil {
				return out, true
			}
		}
	case "count":
		if len(args) == 1 {
			if e, ok := toEntries(args[0]); ok {
				return int64(len(e)), true
			}
		}
	case "array_values":
		if len(args) == 1 {
			if e, ok := toEntries(args[0]); ok {
				l := olist{}
				for _, x := range e {
					l = append(l, x.val)
				}
				return l, true
			}
		}
	case "array_keys":
		if len(args) == 1 {
			if e, ok := toEntries(args[0]); ok {
				l := olist{}
				for _, x := range e {
					l = append(l, x.key)
				}
				return l, true
			}
		}
	case "array_merge":
		// Integer keys are renumbered, string keys overwrite.
		var out []kv
		next := int64(0)
		for _, a := range args {
			e, ok := toEntries(a)
			if !ok {
				return nil, false
			}
			for _, x := range e {
				if _, isInt := x.key.(int64); isInt {
					out = append(out, kv{next, x.val})
					next++
					continue
				}
				replaced := false
				for i := range out {
					if out[i].key == x.key {
						out[i].val, replaced = x.val, true
					}
				}
				if !replaced {
					out = append(out, x)
				}
			}
		}
		return fromEntries(out), true
	case "range":
		if len(args) == 2 {
			lo, ok1 := args[0].(int64)
			hi, ok2 := args[1].(int64)
			if ok1 && ok2 && hi-lo < 100000 && lo-hi < 100000 {
				l := olist{}
				step := int64(1)
				if hi < lo {
					step = -1
				}
				for i := lo; ; i += step {
					l = append(l, i)
					if i == hi {
						break
					}
				}
				return l, true
			}
		}
	case "pow":
		if len(args) == 2 {
			return numOp("**", args[0], args[1])
		}
	case "floor", "ceil":
		if len(args) == 1 {
			if f, ok := toFloat(args[0]); ok {
				if name == "floor" {
					return math.Floor(f), true
				}
				return math.Ceil(f), true
			}
		}
	case "abs":
		if len(args) == 1 {
			switch v := args[0].(type) {
			case int64:
				if v == math.MinInt64 {
					return -float64(v), true
				}
				if v < 0 {
					return -v, true
				}
				return v, true
			case float64:
				return math.Abs(v), true
			}
		}
	case "intdiv":
		if len(args) == 2 {
			a, aok := args[0].(int64)
			b, bok := args[1].(int64)
			if aok && bok && b != 0 {
				return a / b, true
			}
		}
	case "max", "min":
		// Numbers only: PHP's comparison of mixed types is not modelled here.
		if len(args) >= 1 {
			best := args[0]
			for _, v := range args[1:] {
				bf, ok1 := toFloat(best)
				vf, ok2 := toFloat(v)
				if !ok1 || !ok2 {
					return nil, false
				}
				if (name == "max" && vf > bf) || (name == "min" && vf < bf) {
					best = v
				}
			}
			if _, ok := toFloat(best); ok {
				return best, true
			}
		}
	case "sprintf":
		if f, ok := str(0); ok {
			return phpSprintf(f, args[1:])
		}
	}
	return nil, false
}

// phpConstants are PHP's predefined constants that providers use (values from PHP 8.4 on
// 64-bit Linux, as in the reference container).
var phpConstants = map[string]any{
	"E_ERROR": int64(1), "E_WARNING": int64(2), "E_PARSE": int64(4), "E_NOTICE": int64(8),
	"E_USER_ERROR": int64(256), "E_USER_WARNING": int64(512), "E_USER_NOTICE": int64(1024),
	"E_DEPRECATED": int64(8192), "E_USER_DEPRECATED": int64(16384), "E_ALL": int64(32767),
	"ENT_COMPAT": int64(2), "ENT_QUOTES": int64(3), "ENT_NOQUOTES": int64(0),
	"ENT_HTML401": int64(0), "ENT_HTML5": int64(48), "ENT_SUBSTITUTE": int64(8),
	"DIRECTORY_SEPARATOR": "/", "PATH_SEPARATOR": ":", "PHP_INT_SIZE": int64(8),
	"PHP_FLOAT_EPSILON": 2.220446049250313e-16, "M_PI": 3.141592653589793,
	"JSON_PRETTY_PRINT": int64(128), "JSON_UNESCAPED_SLASHES": int64(64),
	"JSON_UNESCAPED_UNICODE": int64(256), "JSON_THROW_ON_ERROR": int64(4194304),
	"SORT_REGULAR": int64(0), "SORT_NUMERIC": int64(1), "SORT_STRING": int64(2),
	"LC_ALL": int64(6),
}

// seededRandomString stands in for Random::string(n): n characters from ASCII 32..126 (as
// mt_rand(32, 126) picks them), from a fixed linear congruential sequence.
func seededRandomString(n int) string {
	state := uint32(20261205)
	b := make([]byte, n)
	for i := range b {
		state = state*1664525 + 1013904223
		b[i] = byte(32 + (state>>16)%95)
	}
	return string(b)
}

// htmlNumericEntity matches the numeric character references html_entity_decode() is
// evaluated for here; any other entity leaves the call unevaluated.
var htmlNumericEntity = regexp.MustCompile(`&#(?:[xX][0-9a-fA-F]+|[0-9]+);`)

// interpolate evaluates the parts of a double-quoted string or heredoc with variables.
func (c *converter) interpolate(parts []ast.Vertex) (string, bool) {
	var b strings.Builder
	for _, p := range parts {
		var v any
		switch x := p.(type) {
		case *ast.ScalarEncapsedStringPart:
			s, ok := phpStringLiteral(`"` + string(x.Value) + `"`)
			if !ok {
				return "", false
			}
			b.WriteString(s)
			continue
		case *ast.ScalarEncapsedStringBrackets:
			v = c.evalQuiet(x.Var)
		case *ast.ScalarEncapsedStringVar:
			if x.Dim != nil {
				return "", false
			}
			v = c.locals[c.text(x.Name)]
			if v == nil {
				return "", false
			}
		default:
			v = c.evalQuiet(p)
		}
		s, ok := toStr(v)
		if !ok {
			if f, isFloat := v.(float64); isFloat {
				s, ok = strconv.FormatFloat(f, 'G', 14, 64), true
			} else if bv, isBool := v.(bool); isBool {
				s, ok = map[bool]string{true: "1", false: ""}[bv], true
			} else if v == nil {
				s, ok = "", false
			}
		}
		if !ok {
			return "", false
		}
		b.WriteString(s)
	}
	return b.String(), true
}

// staticCall interprets self::m(…) / static::m(…) when m is a method of the class being
// converted that only builds data.
func (c *converter) staticCall(x *ast.ExprStaticCall) (any, bool) {
	cls := strings.ToLower(c.text(x.Class))
	if (cls != "self" && cls != "static") || c.methods == nil || c.depth > 8 {
		return nil, false
	}
	m := c.methods[c.text(x.Call)]
	if m == nil {
		return nil, false
	}
	var args []any
	for _, a := range x.Args {
		ar, ok := a.(*ast.Argument)
		if !ok || ar.Name != nil || ar.VariadicTkn != nil {
			return nil, false
		}
		args = append(args, c.evalQuiet(ar.Expr))
	}
	if len(args) > len(m.params) {
		return nil, false
	}
	node, nc := methodNode(c, m)
	sl, ok := node.Stmt.(*ast.StmtStmtList)
	if !ok {
		return nil, false
	}
	nc.depth = c.depth + 1
	nc.locals = map[string]any{}
	for i, p := range m.params {
		if i < len(args) {
			nc.locals[p] = args[i]
		} else if !m.defaults[p] {
			return nil, false
		} else {
			return nil, false // default values are not evaluated; port by hand
		}
	}
	in := &interp{c: nc}
	if err := in.run(sl.Stmts); err != nil || !in.returned {
		return nil, false
	}
	return in.result, true
}

// callSource is the PHP source of a static call whose value is unknown, with each argument
// that evaluates to a plain value written as a PHP literal, so a call such as
// self::helper($local) keeps the value of a provider-local variable.
func (c *converter) callSource(x *ast.ExprStaticCall) string {
	args := make([]string, 0, len(x.Args))
	for _, a := range x.Args {
		ar, ok := a.(*ast.Argument)
		if !ok || ar.Name != nil || ar.VariadicTkn != nil {
			return c.text(x)
		}
		lit, ok := "", false
		if v, known := c.evalQuietOK(ar.Expr); known {
			lit, ok = phpLiteral(v)
		}
		if !ok {
			lit = c.text(ar.Expr)
		}
		args = append(args, lit)
	}
	return c.text(x.Class) + "::" + c.text(x.Call) + "(" + strings.Join(args, ", ") + ")"
}

// phpLiteral writes a plain value (string, int64, float64, bool, nil, olist, omap) as PHP
// source.
func phpLiteral(v any) (string, bool) {
	switch x := v.(type) {
	case nil:
		return "NULL", true
	case bool:
		if x {
			return "TRUE", true
		}
		return "FALSE", true
	case int64:
		return strconv.FormatInt(x, 10), true
	case float64:
		if math.IsInf(x, 0) || math.IsNaN(x) {
			return "", false
		}
		f := strconv.FormatFloat(x, 'g', -1, 64)
		if !strings.ContainsAny(f, ".eEn") {
			f += ".0"
		}
		return f, true
	case string:
		return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(x) + "'", true
	case olist, omap:
		entries, _ := toEntries(x)
		parts := make([]string, len(entries))
		for i, e := range entries {
			val, ok := phpLiteral(e.val)
			if !ok {
				return "", false
			}
			parts[i] = val
			if _, isList := x.(olist); !isList {
				key, _ := phpLiteral(e.key)
				parts[i] = key + " => " + val
			}
		}
		return "[" + strings.Join(parts, ", ") + "]", true
	}
	return "", false
}

// compare evaluates <, <=, >, >=, ===, !== on numbers and strings.
func (c *converter) compare(n ast.Vertex) (any, bool) {
	var l, r ast.Vertex
	var op string
	switch x := n.(type) {
	case *ast.ExprBinarySmaller:
		l, r, op = x.Left, x.Right, "<"
	case *ast.ExprBinarySmallerOrEqual:
		l, r, op = x.Left, x.Right, "<="
	case *ast.ExprBinaryGreater:
		l, r, op = x.Left, x.Right, ">"
	case *ast.ExprBinaryGreaterOrEqual:
		l, r, op = x.Left, x.Right, ">="
	case *ast.ExprBinaryIdentical:
		l, r, op = x.Left, x.Right, "==="
	case *ast.ExprBinaryNotIdentical:
		l, r, op = x.Left, x.Right, "!=="
	}
	a, b := c.evalQuiet(l), c.evalQuiet(r)
	if !known(a) || !known(b) {
		return nil, false
	}
	switch op {
	case "===":
		return render(a) == render(b), true
	case "!==":
		return render(a) != render(b), true
	}
	var cmp int
	if as, ok := a.(string); ok {
		bs, ok := b.(string)
		if !ok {
			return nil, false
		}
		cmp = strings.Compare(as, bs)
	} else {
		d, ok := numOp("-", a, b)
		if !ok {
			return nil, false
		}
		switch f := d.(type) {
		case int64:
			cmp = map[bool]int{true: -1, false: 0}[f < 0] + map[bool]int{true: 1, false: 0}[f > 0]
		case float64:
			cmp = map[bool]int{true: -1, false: 0}[f < 0] + map[bool]int{true: 1, false: 0}[f > 0]
		}
	}
	switch op {
	case "<":
		return cmp < 0, true
	case "<=":
		return cmp <= 0, true
	case ">":
		return cmp > 0, true
	}
	return cmp >= 0, true
}

// phpSprintf supports %s, %d and %% only.
func phpSprintf(f string, args []any) (any, bool) {
	var b strings.Builder
	n := 0
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			b.WriteByte(f[i])
			continue
		}
		if i+1 >= len(f) {
			return nil, false
		}
		i++
		switch f[i] {
		case '%':
			b.WriteByte('%')
		case 's', 'd':
			if n >= len(args) {
				return nil, false
			}
			s, ok := toStr(args[n])
			if !ok {
				return nil, false
			}
			b.WriteString(s)
			n++
		default:
			return nil, false
		}
	}
	return b.String(), true
}

func phpInt(lit string) (int64, bool) {
	lit = strings.ReplaceAll(lit, "_", "")
	if len(lit) > 1 && lit[0] == '0' && lit[1] >= '0' && lit[1] <= '9' {
		lit = "0o" + lit[1:] // PHP legacy octal
	}
	v, err := strconv.ParseInt(lit, 0, 64)
	return v, err == nil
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

// array evaluates a PHP array literal with PHP's key rules: a list (keys 0..n-1 in order)
// becomes olist, anything else omap.
func (c *converter) array(itemsIn []ast.Vertex) any {
	var items []kv
	index := map[string]int{}
	next := int64(0)
	for _, it := range itemsIn {
		ai, ok := it.(*ast.ExprArrayItem)
		if !ok || ai == nil || ai.Val == nil {
			continue
		}
		if ai.EllipsisTkn != nil { // ...$spread
			return c.unknown(ai)
		}
		var key any
		if ai.Key == nil {
			key = next
			next++
		} else {
			switch kk := c.evalQuiet(ai.Key).(type) {
			case int64:
				key = kk
			case string:
				if n, err := strconv.ParseInt(kk, 10, 64); err == nil && strconv.FormatInt(n, 10) == kk {
					key = n
				} else {
					key = kk
				}
			case bool:
				key = map[bool]int64{false: 0, true: 1}[kk]
			case nil:
				key = ""
			case float64:
				key = int64(kk)
			default:
				return c.unknown(ai.Key)
			}
			if n, isInt := key.(int64); isInt && n >= next {
				next = n + 1
			}
		}
		val := c.eval(ai.Val)
		id := fmt.Sprintf("%T:%v", key, key)
		if i, dup := index[id]; dup {
			items[i].val = val // a later duplicate key overwrites in place, as in PHP
			continue
		}
		index[id] = len(items)
		items = append(items, kv{key, val})
	}
	for i, it := range items {
		if n, ok := it.key.(int64); !ok || n != int64(i) {
			return omap(items)
		}
	}
	l := olist{}
	for _, it := range items {
		l = append(l, it.val)
	}
	return l
}

// render returns Go source for an evaluated value.
func render(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case bool:
		return strconv.FormatBool(x)
	case string:
		return goString(x)
	case int64:
		return fmt.Sprintf("int64(%d)", x)
	case float64:
		switch {
		case math.IsInf(x, 1):
			return "math.Inf(1)"
		case math.IsInf(x, -1):
			return "math.Inf(-1)"
		case math.IsNaN(x):
			return "math.NaN()"
		}
		return fmt.Sprintf("float64(%s)", strconv.FormatFloat(x, 'g', -1, 64))
	case phpSrc:
		return fmt.Sprintf("testkit.PHP{Source: %s}", strconv.Quote(string(x)))
	case phpNew:
		parts := make([]string, len(x.args))
		for i, e := range x.args {
			parts[i] = render(e)
		}
		calls := ""
		if len(x.calls) > 0 {
			cs := make([]string, len(x.calls))
			for i, cl := range x.calls {
				as := make([]string, len(cl.args))
				for j, e := range cl.args {
					as[j] = render(e)
				}
				cs[i] = fmt.Sprintf("{Method: %s, Args: testkit.Args{%s}}", strconv.Quote(cl.method), strings.Join(as, ", "))
			}
			calls = ", Calls: []testkit.Call{" + strings.Join(cs, ", ") + "}"
		}
		return fmt.Sprintf("testkit.New{Class: %s, Args: testkit.Args{%s}%s}", strconv.Quote(x.class), strings.Join(parts, ", "), calls)
	case olist:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = render(e)
		}
		return "testkit.List{" + strings.Join(parts, ", ") + "}"
	case omap:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = fmt.Sprintf("{Key: %s, Value: %s}", render(e.key), render(e.val))
		}
		return "testkit.Map{" + strings.Join(parts, ", ") + "}"
	}
	return fmt.Sprintf("testkit.PHP{Source: %q}", fmt.Sprint(v))
}

func goString(s string) string {
	if utf8.ValidString(s) {
		return strconv.Quote(s)
	}
	// Keep invalid UTF-8 bytes exactly (some providers test malformed input).
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size <= 1 {
			fmt.Fprintf(&b, `\x%02x`, s[i])
		} else {
			q := strconv.Quote(string(r))
			b.WriteString(q[1 : len(q)-1])
		}
		i += size
	}
	b.WriteByte('"')
	return b.String()
}

// heredoc decodes a heredoc or nowdoc without interpolation, with PHP 7.3 flexible
// closing-marker indentation.
func heredoc(src string) (string, bool) {
	nl := strings.IndexByte(src, '\n')
	if nl < 0 {
		return "", false
	}
	head := strings.TrimSpace(strings.TrimPrefix(src[:nl], "<<<"))
	nowdoc := strings.HasPrefix(head, "'")
	marker := strings.Trim(head, `'"`)
	rest := src[nl+1:]
	var bodyLines []string
	closing := rest
	if end := strings.LastIndex(rest, "\n"); end >= 0 {
		bodyLines = strings.Split(rest[:end], "\n")
		closing = rest[end+1:]
	}
	indent := strings.TrimSuffix(closing, marker)
	if strings.TrimLeft(indent, " \t") != "" {
		return "", false
	}
	for i, l := range bodyLines {
		if !strings.HasPrefix(l, indent) && strings.TrimSpace(l) != "" {
			return "", false
		}
		bodyLines[i] = strings.TrimPrefix(l, indent)
	}
	body := strings.Join(bodyLines, "\n")
	if nowdoc {
		return body, true
	}
	// Same escapes as a double-quoted string, but '"' needs no escaping.
	return phpStringLiteral(`"` + strings.ReplaceAll(body, `"`, `\"`) + `"`)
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

// ---------------------------------------------------------------- class constants

var constCache = map[string]map[string]any{}

// classConstant reads a class constant with a statically known value from Drupal's source
// (core/lib, a module's src/, or the test tree), following parent classes and interfaces.
func classConstant(root, fqcn, name string, depth int) (any, bool) {
	if root == "" || depth > 6 {
		return nil, false
	}
	consts, ok := constCache[fqcn]
	if !ok {
		consts = map[string]any{}
		constCache[fqcn] = consts
		file := libClassFile(root, fqcn)
		if file == "" {
			file = classFile(root, fqcn)
		}
		if file != "" {
			loadConstants(root, file, fqcn, consts, depth)
		}
	}
	v, ok := consts[name]
	return v, ok
}

func loadConstants(root, file, fqcn string, consts map[string]any, depth int) {
	src, err := os.ReadFile(file)
	if err != nil {
		return
	}
	tree, err := parser.Parse(src, conf.Config{Version: &version.Version{Major: 8, Minor: 1}})
	if err != nil || tree == nil {
		return
	}
	c := &converter{src: src, uses: map[string]string{}, self: fqcn, root: root}
	var parents []string
	addConsts := func(body []ast.Vertex) {
		for _, st := range body {
			cl, ok := st.(*ast.StmtClassConstList)
			if !ok {
				continue
			}
			for _, k := range cl.Consts {
				if sc, ok := k.(*ast.StmtConstant); ok {
					before := c.unknowns
					v := c.eval(sc.Expr)
					if c.unknowns == before {
						consts[c.text(sc.Name)] = v
					}
				}
			}
		}
	}
	var walk func([]ast.Vertex)
	walk = func(stmts []ast.Vertex) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *ast.StmtNamespace:
				if x.Name != nil {
					c.ns = c.text(x.Name)
				}
				walk(x.Stmts)
			case *ast.StmtUseList:
				for _, u := range x.Uses {
					if su, ok := u.(*ast.StmtUse); ok {
						full := strings.TrimPrefix(c.text(su.Use), `\`)
						alias := full[strings.LastIndex(full, `\`)+1:]
						if su.Alias != nil {
							alias = c.text(su.Alias)
						}
						c.uses[alias] = full
					}
				}
			case *ast.StmtClass:
				if x.Extends != nil {
					parents = append(parents, c.fqcn(c.text(x.Extends)))
				}
				for _, i := range x.Implements {
					parents = append(parents, c.fqcn(c.text(i)))
				}
				addConsts(x.Stmts)
			case *ast.StmtInterface:
				for _, i := range x.Extends {
					parents = append(parents, c.fqcn(c.text(i)))
				}
				addConsts(x.Stmts)
			}
		}
	}
	walk(tree.(*ast.Root).Stmts)
	for _, p := range parents {
		classConstant(root, p, "", depth+1) // loads p into constCache
		for k, v := range constCache[p] {
			if _, own := consts[k]; !own {
				consts[k] = v
			}
		}
	}
}

// libClassFile maps a runtime class (not a test class) to its file.
func libClassFile(root, fqcn string) string {
	parts := strings.Split(strings.TrimPrefix(fqcn, `\`), `\`)
	if len(parts) < 3 || parts[0] != "Drupal" {
		return ""
	}
	var cands []string
	switch parts[1] {
	case "Component", "Core":
		cands = append(cands, filepath.Join(root, "core/lib/Drupal", strings.Join(parts[1:], "/")+".php"))
	default:
		sub := strings.Join(parts[2:], "/") + ".php"
		for _, kind := range []string{"modules", "themes", "profiles"} {
			cands = append(cands, filepath.Join(root, "core", kind, parts[1], "src", sub))
		}
	}
	for _, f := range cands {
		if _, err := os.Stat(f); err == nil {
			return f
		}
	}
	return ""
}

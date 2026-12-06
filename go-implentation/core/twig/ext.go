// This file is part of the Go port of Twig.
//
// (c) Fabien Potencier
//
// For the full copyright and license information, please view the LICENSE
// file that was distributed with this source code.

package twig

import (
	gocontext "context"
	"errors"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig/php"
)

// The extension API: the Go counterpart of Twig's ExtensionInterface (getFilters, getFunctions, getTests,
// getTokenParsers, getNodeVisitors). Everything an application adds goes through it; the engine itself knows only
// Twig's core extension. An application's own filter, function or test replaces a core one of the same name, as an
// extension registered after the core extension does in Twig (Drupal replaces "escape" this way).

// Call describes one call of an application filter, function or test.
type Call struct {
	Env *Environment
	// Ctx is the Go context given to RenderContext (context.Background for Render).
	Ctx gocontext.Context
	// Context is the template context (Twig's needs_context). Callables must not modify it.
	Context *php.Array
	// Name is the filter, function or test name; Template and Line locate the call.
	Name     string
	Template string
	Line     int
}

// CallableFunc implements an application filter, function or test. A filter's or test's first argument is the
// value it applies to. An error is raised in the template as a PHP exception: Twig reports it as a RuntimeError
// "An exception has been thrown during the rendering of a template", which unwraps to the error returned.
type CallableFunc func(c *Call, args []any) (any, error)

// CallableOptions are the options of TwigFilter, TwigFunction and TwigTest that the Go API supports.
type CallableOptions struct {
	// Params names the parameters after the filtered or tested value, in order, for named arguments. Every
	// parameter is optional: an argument not given is nil, or absent when no later argument is given.
	Params []string
	// Variadic accepts any number of further arguments (is_variadic).
	Variadic bool
	// IsSafe lists the escaping strategies the result is safe for (is_safe), for example "html" or "all".
	IsSafe []string
	// PreEscape escapes the filtered value with this strategy first (pre_escape).
	PreEscape string
	// IsSafeFunc computes the strategies the result is safe for from the call's argument nodes, the filtered
	// value excluded (is_safe_callback). It replaces IsSafe when set.
	IsSafeFunc func(args []Arg) []string
}

type extCallables struct {
	filters, functions, tests map[string]*callable
}

func (env *Environment) ext() *extCallables {
	if env.extCallables == nil {
		env.extCallables = &extCallables{filters: map[string]*callable{}, functions: map[string]*callable{}, tests: map[string]*callable{}}
	}
	return env.extCallables
}

func newExtCallable(kind, name string, fn CallableFunc, o CallableOptions) *callable {
	implicit := 0
	if kind != "function" {
		implicit = 1
	}
	c := &callable{kind: kind, name: name, hasCallable: true, required: implicit, min: implicit, safe: o.IsSafe,
		preEscape: o.PreEscape, fn: fn, safeFunc: o.IsSafeFunc}
	for _, p := range o.Params {
		c.params = append(c.params, param{name: p, optional: true, hasDefault: true, def: nil})
	}
	if o.Variadic {
		c.params = append(c.params, param{name: "args", optional: true, variadic: true})
	}
	return c
}

// AddFilter is Environment::addFilter.
func (env *Environment) AddFilter(name string, fn CallableFunc, o CallableOptions) {
	env.ext().filters[name] = newExtCallable("filter", name, fn, o)
}

// AddFunction is Environment::addFunction.
func (env *Environment) AddFunction(name string, fn CallableFunc, o CallableOptions) {
	env.ext().functions[name] = newExtCallable("function", name, fn, o)
}

// AddTest is Environment::addTest. The result is converted to a boolean.
func (env *Environment) AddTest(name string, fn CallableFunc, o CallableOptions) {
	env.ext().tests[name] = newExtCallable("test", name, fn, o)
}

func (env *Environment) lookupCallable(kind, name string) *callable {
	if env.extCallables != nil {
		var m map[string]*callable
		switch kind {
		case "filter":
			m = env.extCallables.filters
		case "function":
			m = env.extCallables.functions
		default:
			m = env.extCallables.tests
		}
		if c := m[name]; c != nil {
			return c
		}
	}
	switch kind {
	case "filter":
		return filters[name]
	case "function":
		return functions[name]
	}
	return tests[name]
}

func (env *Environment) callableNames(kind string, core []string) []string {
	if env.extCallables == nil {
		return core
	}
	m := map[string]map[string]*callable{"filter": env.extCallables.filters, "function": env.extCallables.functions,
		"test": env.extCallables.tests}[kind]
	out := append([]string(nil), core...)
	var extra []string
	for n := range m {
		if !contains(core, n) {
			extra = append(extra, n)
		}
	}
	sort.Strings(extra)
	return append(out, extra...)
}

// callExt runs an application callable.
func (r *renderer) callExt(f *frame, c *callable, line int, args []any) any {
	ctx := r.ctx
	if ctx == nil {
		ctx = gocontext.Background()
	}
	call := &Call{Env: r.env, Ctx: ctx, Context: f.ctx, Name: c.name, Template: f.tpl.src.Name, Line: line}
	v, err := c.fn(call, args)
	if err != nil {
		var te *Error
		var pe *php.Error
		var re *php.RuntimeError
		switch {
		case errors.As(err, &te):
			panic(te)
		case errors.As(err, &pe):
			panic(pe)
		case errors.As(err, &re):
			panic(re)
		}
		panic(&php.Error{Class: "Exception", Msg: err.Error(), Cause: err})
	}
	return v
}

// ---- tags (TokenParserInterface) ---------------------------------------------------------------------------------

// TagParserFunc parses one application tag; tag is the tag name's token, already consumed. It returns the node to
// insert, or nil. Syntax errors are raised with TagParser.SyntaxError.
type TagParserFunc func(tp *TagParser, tag *Token) Node

// AddTag is Environment::addTokenParser.
func (env *Environment) AddTag(name string, parse TagParserFunc) {
	if env.tags == nil {
		env.tags = map[string]TagParserFunc{}
	}
	env.tags[name] = parse
}

// TagParser is the parser as a tag sees it: the token stream and the parts of Twig\Parser that token parsers use.
type TagParser struct{ p *Parser }

// Env returns the environment.
func (tp *TagParser) Env() *Environment { return tp.p.env }

// Current is TokenStream::getCurrent.
func (tp *TagParser) Current() *Token { return tp.p.stream.cur() }

// Next is TokenStream::next: it returns the current token and moves past it.
func (tp *TagParser) Next() *Token { return tp.p.stream.next() }

// Test is TokenStream::test.
func (tp *TagParser) Test(typ TokenType, values ...string) bool {
	return tp.p.stream.test(typ, values...)
}

// NextIf is TokenStream::nextIf: it consumes and returns the current token when it matches, nil otherwise.
func (tp *TagParser) NextIf(typ TokenType, values ...string) *Token {
	return tp.p.stream.nextIf(typ, values...)
}

// Expect is TokenStream::expect with a value ("" for any).
func (tp *TagParser) Expect(typ TokenType, value string) *Token {
	return tp.p.stream.expect(typ, value, "")
}

// Expression is ExpressionParser::parseExpression.
func (tp *TagParser) Expression() Expr { return tp.p.parseExpression(0) }

// Subparse is Parser::subparse: it parses template content until a block tag whose name is one of ends, and
// leaves the stream on that name (read it with Next). tag names the tag being parsed, for error messages.
func (tp *TagParser) Subparse(tag string, ends ...string) Node {
	return tp.p.subparse(end(tag, ends...), false)
}

// SyntaxError raises a Twig\Error\SyntaxError at line of the template being parsed.
func (tp *TagParser) SyntaxError(msg string, line int) {
	panic(newSyntaxError(msg, line, tp.p.stream.source))
}

// ---- node constructors -------------------------------------------------------------------------------------------

// NewTextNode returns a node printing data unchanged.
func NewTextNode(data string, line int) *TextNode { return &TextNode{pos{line}, data} }

// NewPrintNode returns a node printing x, as {{ x }} does (subject to auto-escaping when built by a tag).
func NewPrintNode(x Expr, line int) *PrintNode { return &PrintNode{pos{line}, x} }

// NewNodes returns a node running list in order.
func NewNodes(list []Node, line int) *Nodes { return &Nodes{pos{line}, list} }

// NewConstExpr returns a constant: nil, bool, int64, float64, string or *php.Array.
func NewConstExpr(v any, line int) *ConstExpr { return &ConstExpr{pos: pos{line}, Value: v} }

// NewNameExpr returns a variable reference.
func NewNameExpr(name string, line int) *NameExpr { return &NameExpr{pos: pos{line}, Name: name} }

// NewArrayExpr returns an array literal; a nil key appends.
func NewArrayExpr(elems []ArrayElem, line int) *ArrayExpr {
	return &ArrayExpr{pos: pos{line}, Elems: elems}
}

// NewFunctionExpr returns a call of the function name (an application or core function). It panics when the
// function does not exist.
func (env *Environment) NewFunctionExpr(name string, args []Arg, line int) *FunctionExpr {
	c := env.lookupCallable("function", name)
	if c == nil {
		panic(newSyntaxError(sprintf(`Unknown "%s" function.`, name), line, nil))
	}
	return &FunctionExpr{pos: pos{line}, Name: name, Args: args, def: c}
}

// NewFilterExpr returns x|name(args) (an application or core filter). It panics when the filter does not exist.
func (env *Environment) NewFilterExpr(x Expr, name string, args []Arg, line int) *FilterExpr {
	c := env.lookupCallable("filter", name)
	if c == nil {
		panic(newSyntaxError(sprintf(`Unknown "%s" filter.`, name), line, nil))
	}
	return &FilterExpr{pos: pos{line}, Node: x, Name: name, Args: args, def: c}
}

// ---- node visitors (NodeVisitorInterface) ------------------------------------------------------------------------

// NodeVisitor is Twig's NodeVisitorInterface. Enter and Leave receive each node of a parsed template in Twig's
// traversal order (the module, then its body, blocks and macros; children in source order) and return the node to
// keep in its place: a Node for a Node, an Expr for an Expr. *Module, *Block and *Macro are passed too, and their
// return values are ignored. Visitors run in ascending priority, each over the whole template, like Twig's
// NodeTraverser: below 0 before the escaper (priority 0), from 0 to 254 between the escaper and the optimizer
// (255), and from 255 after both. The same visitor value visits every template the environment parses.
type NodeVisitor interface {
	Enter(env *Environment, n any) any
	Leave(env *Environment, n any) any
	Priority() int
}

// AddNodeVisitor is Environment::addNodeVisitor.
func (env *Environment) AddNodeVisitor(v NodeVisitor) {
	env.visitors = append(env.visitors, v)
	sort.SliceStable(env.visitors, func(i, j int) bool { return env.visitors[i].Priority() < env.visitors[j].Priority() })
}

// runVisitors applies the visitors whose priority is in [from, to).
func (env *Environment) runVisitors(mod *Module, from, to int) {
	for _, v := range env.visitors {
		if p := v.Priority(); p >= from && p < to {
			(&traverser{env: env, v: v}).module(mod)
		}
	}
}

type traverser struct {
	env *Environment
	v   NodeVisitor
}

func (t *traverser) module(mod *Module) {
	t.v.Enter(t.env, mod)
	mod.Body = t.node(mod.Body)
	for _, name := range mod.order {
		b := mod.Blocks[name]
		t.v.Enter(t.env, b)
		b.Body = t.node(b.Body)
		t.v.Leave(t.env, b)
	}
	for _, name := range mod.macroSeq {
		m := mod.Macros[name]
		t.v.Enter(t.env, m)
		for i := range m.Defaults {
			m.Defaults[i] = t.expr(m.Defaults[i])
		}
		m.Body = t.node(m.Body)
		t.v.Leave(t.env, m)
	}
	t.v.Leave(t.env, mod)
}

func (t *traverser) node(n Node) Node {
	if n == nil {
		return nil
	}
	if r, ok := t.v.Enter(t.env, n).(Node); ok {
		n = r
	}
	switch n := n.(type) {
	case *Nodes:
		for i := range n.List {
			n.List[i] = t.node(n.List[i])
		}
	case *PrintNode:
		n.X = t.expr(n.X)
	case *IfNode:
		for i := range n.Tests {
			n.Tests[i] = t.expr(n.Tests[i])
			n.Bodies[i] = t.node(n.Bodies[i])
		}
		n.Else = t.node(n.Else)
	case *ForNode:
		n.Seq = t.expr(n.Seq)
		n.Body = t.node(n.Body)
		n.Else = t.node(n.Else)
	case *SetNode:
		for i := range n.Values {
			n.Values[i] = t.expr(n.Values[i])
		}
		n.Capture = t.node(n.Capture)
	case *IncludeNode:
		n.Template = t.expr(n.Template)
		n.Variables = t.expr(n.Variables)
	case *EmbedNode:
		n.Variables = t.expr(n.Variables)
	case *WithNode:
		n.Variables = t.expr(n.Variables)
		n.Body = t.node(n.Body)
	case *ImportNode:
		n.Template = t.expr(n.Template)
	case *AutoEscapeNode:
		n.Body = t.node(n.Body)
	case *DoNode:
		n.X = t.expr(n.X)
	case *DeprecatedNode:
		n.X = t.expr(n.X)
		n.Package = t.expr(n.Package)
		n.Version = t.expr(n.Version)
	}
	if r, ok := t.v.Leave(t.env, n).(Node); ok {
		return r
	}
	return n
}

func (t *traverser) args(args []Arg) {
	for i := range args {
		args[i].Value = t.expr(args[i].Value)
	}
}

func (t *traverser) expr(x Expr) Expr {
	if x == nil {
		return nil
	}
	if r, ok := t.v.Enter(t.env, x).(Expr); ok {
		x = r
	}
	switch n := x.(type) {
	case *FilterExpr:
		n.Node = t.expr(n.Node)
		t.args(n.Args)
	case *FunctionExpr:
		t.args(n.Args)
	case *TestExpr:
		n.Node = t.expr(n.Node)
		t.args(n.Args)
	case *UnaryExpr:
		n.X = t.expr(n.X)
	case *BinaryExpr:
		n.L = t.expr(n.L)
		n.R = t.expr(n.R)
	case *TernaryExpr:
		n.Cond = t.expr(n.Cond)
		n.Then = t.expr(n.Then)
		n.Else = t.expr(n.Else)
	case *GetAttrExpr:
		n.Node = t.expr(n.Node)
		n.Attr = t.expr(n.Attr)
		t.args(n.Args)
	case *ArrayExpr:
		for i := range n.Elems {
			n.Elems[i].Key = t.expr(n.Elems[i].Key)
			n.Elems[i].Value = t.expr(n.Elems[i].Value)
		}
	case *MacroRefExpr:
		n.NameExpr = t.expr(n.NameExpr)
		t.args(n.Args)
	case *ArrowExpr:
		n.Body = t.expr(n.Body)
	case *AssignExpr:
		n.Value = t.expr(n.Value)
	case *BlockRefExpr:
		n.Name = t.expr(n.Name)
		n.Template = t.expr(n.Template)
	case *spreadArgs:
		n.Expr = t.expr(n.Expr)
	}
	if r, ok := t.v.Leave(t.env, x).(Expr); ok {
		return r
	}
	return x
}

// ---- objects -----------------------------------------------------------------------------------------------------

// AttributeObject is implemented by application objects that templates can read: object.item, object.item(args)
// and object['item'] (CoreExtension::getAttribute). typ is "any", "array" or "method". It returns false when the
// object has no such item. The object must also implement php.Object (ClassName). To be printable it implements
// php.StringConverter; to be iterated by for, php.Traversable.
type AttributeObject = attributeObject

const (
	minInt = -int(^uint(0)>>1) - 1
	maxInt = int(^uint(0) >> 1)
)

func (env *Environment) tagNames() []string {
	out := append([]string(nil), tagNames...)
	var extra []string
	for n := range env.tags {
		if !contains(tagNames, n) {
			extra = append(extra, n)
		}
	}
	sort.Strings(extra)
	return append(out, extra...)
}

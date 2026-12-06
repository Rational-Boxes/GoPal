// This file is part of the Go port of Twig.
//
// (c) Fabien Potencier
//
// For the full copyright and license information, please view the LICENSE
// file that was distributed with this source code.

package twig_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig/php"
)

// env returns an environment with html auto-escaping over the given templates.
func env(t *testing.T, templates map[string]string) *twig.Environment {
	t.Helper()
	dir := t.TempDir()
	for name, src := range templates {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	l := twig.NewFilesystemLoader(dir)
	if err := l.AddPath(dir, "__main__"); err != nil {
		t.Fatal(err)
	}
	return twig.NewEnvironment(l, twig.Options{Autoescape: "html"})
}

func render(t *testing.T, e *twig.Environment, name string, ctx *php.Array) string {
	t.Helper()
	if ctx == nil {
		ctx = php.NewArray()
	}
	out, err := e.Render(name, ctx, "", false)
	if err != nil {
		t.Fatalf("render %s: %v", name, err)
	}
	return out
}

func expect(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestFilters(t *testing.T) {
	e := env(t, map[string]string{
		"f.twig": `{{ v|wrap }} {{ v|wrap(before: '[', after: ']') }} {{ v|wrap_safe('<b>', '</b>') }}`,
	})
	wrap := func(c *twig.Call, args []any) (any, error) {
		before, after := "<", ">"
		if len(args) > 1 && args[1] != nil {
			before = args[1].(string)
		}
		if len(args) > 2 && args[2] != nil {
			after = args[2].(string)
		}
		return before + args[0].(string) + after, nil
	}
	e.AddFilter("wrap", wrap, twig.CallableOptions{Params: []string{"before", "after"}})
	e.AddFilter("wrap_safe", wrap, twig.CallableOptions{Params: []string{"before", "after"}, IsSafe: []string{"html"}})
	// The unsafe filter's result is escaped; the safe one's is not.
	expect(t, render(t, e, "f.twig", php.NewMap("v", "x")), `&lt;x&gt; [x] <b>x</b>`)
}

func TestPreEscape(t *testing.T) {
	e := env(t, map[string]string{"p.twig": `{{ v|para }}`})
	e.AddFilter("para", func(c *twig.Call, args []any) (any, error) {
		return php.Markup{S: "<p>" + php.MustString(args[0]) + "</p>"}, nil
	}, twig.CallableOptions{IsSafe: []string{"html"}, PreEscape: "html"})
	expect(t, render(t, e, "p.twig", php.NewMap("v", "a&b")), `<p>a&amp;b</p>`)
}

// IsSafeFunc decides safety from the argument nodes (is_safe_callback): here the result is safe only when the
// argument is a constant.
func TestIsSafeFunc(t *testing.T) {
	e := env(t, map[string]string{"s.twig": `{{ wrap('<b>') }} {{ wrap(v) }} {{ v|wrapf('x') }} {{ v|wrapf(v) }}`})
	constOnly := func(args []twig.Arg) []string {
		for _, a := range args {
			if _, ok := a.Value.(*twig.ConstExpr); !ok {
				return nil
			}
		}
		return []string{"html"}
	}
	wrap := func(c *twig.Call, args []any) (any, error) {
		return "[" + php.MustString(args[len(args)-1]) + "]", nil
	}
	e.AddFunction("wrap", wrap, twig.CallableOptions{Params: []string{"s"}, IsSafeFunc: constOnly})
	e.AddFilter("wrapf", wrap, twig.CallableOptions{Params: []string{"s"}, IsSafeFunc: constOnly})
	expect(t, render(t, e, "s.twig", php.NewMap("v", "<i>")), `[<b>] [&lt;i&gt;] [x] [&lt;i&gt;]`)
}

// An application filter replaces a core one of the same name, auto-escaping included.
func TestOverrideCoreFilter(t *testing.T) {
	e := env(t, map[string]string{"o.twig": `{{ v }} {{ v|e }} {{ v|upper }}`})
	e.AddFilter("escape", func(c *twig.Call, args []any) (any, error) {
		return "escaped(" + php.MustString(args[0]) + ")", nil
	}, twig.CallableOptions{Params: []string{"strategy", "charset", "autoescape"}})
	e.AddFilter("e", func(c *twig.Call, args []any) (any, error) {
		return "e(" + php.MustString(args[0]) + ")", nil
	}, twig.CallableOptions{Params: []string{"strategy", "charset", "autoescape"}})
	expect(t, render(t, e, "o.twig", php.NewMap("v", "<x>")), `escaped(<x>) e(<x>) escaped(<X>)`)
}

func TestFunctionsAndTests(t *testing.T) {
	e := env(t, map[string]string{
		"f.twig": `{{ greet('Ann') }} {{ greet() }} {{ sum(1, 2, 3) }} {{ 4 is even_len ? 'y' : 'n' }} {{ 'ab' is even_len ? 'y' : 'n' }}`,
	})
	e.AddFunction("greet", func(c *twig.Call, args []any) (any, error) {
		name := "you"
		if len(args) > 0 {
			name = args[0].(string)
		}
		// Functions see the template context.
		who, _ := c.Context.Get("site")
		return "Hi " + name + " from " + php.MustString(who), nil
	}, twig.CallableOptions{Params: []string{"name"}})
	e.AddFunction("sum", func(c *twig.Call, args []any) (any, error) {
		var n int64
		for _, a := range args {
			n += php.ToInt(a)
		}
		return n, nil
	}, twig.CallableOptions{Variadic: true})
	e.AddTest("even_len", func(c *twig.Call, args []any) (any, error) {
		return len(php.MustString(args[0]))%2 == 0, nil
	}, twig.CallableOptions{})
	expect(t, render(t, e, "f.twig", php.NewMap("site", "S")), `Hi Ann from S Hi you from S 6 n y`)
}

func TestUnknownNamesSuggestApplicationCallables(t *testing.T) {
	e := env(t, map[string]string{"u.twig": `{{ v|wrapp }}`})
	e.AddFilter("wrap", func(c *twig.Call, args []any) (any, error) { return args[0], nil }, twig.CallableOptions{})
	_, err := e.Render("u.twig", php.NewArray(), "", false)
	if err == nil || !strings.Contains(err.Error(), `Did you mean "wrap"`) {
		t.Fatalf("got %v", err)
	}
}

// Errors from application callables become Twig runtime errors that unwrap to the original error.
func TestCallableError(t *testing.T) {
	boom := errors.New("boom")
	e := env(t, map[string]string{"e.twig": "line one\n{{ fail() }}"})
	e.AddFunction("fail", func(c *twig.Call, args []any) (any, error) { return nil, boom }, twig.CallableOptions{})
	_, err := e.Render("e.twig", php.NewArray(), "", false)
	if !errors.Is(err, boom) {
		t.Fatalf("got %v, want it to wrap boom", err)
	}
	expect(t, err.Error(), `An exception has been thrown during the rendering of a template ("boom") in "e.twig" at line 2.`)
}

// A tag built from existing nodes: {% greet expr %} and a tag with a body, {% twice %}…{% endtwice %}.
func TestTags(t *testing.T) {
	e := env(t, map[string]string{
		"t.twig": `{% greet who %}|{% twice %}<{{ n }}>{% endtwice %}`,
	})
	e.AddFunction("greet", func(c *twig.Call, args []any) (any, error) {
		return "hello " + php.MustString(args[0]), nil
	}, twig.CallableOptions{})
	e.AddTag("greet", func(tp *twig.TagParser, tag *twig.Token) twig.Node {
		x := tp.Expression()
		tp.Expect(twig.BlockEndType, "")
		return twig.NewPrintNode(tp.Env().NewFunctionExpr("greet", []twig.Arg{{Value: x}}, tag.Line), tag.Line)
	})
	e.AddTag("twice", func(tp *twig.TagParser, tag *twig.Token) twig.Node {
		tp.Expect(twig.BlockEndType, "")
		body := tp.Subparse("twice", "endtwice")
		tp.Next()
		tp.Expect(twig.BlockEndType, "")
		return twig.NewNodes([]twig.Node{body, body}, tag.Line)
	})
	// The printed function result is auto-escaped like any print.
	expect(t, render(t, e, "t.twig", php.NewMap("who", "<w>", "n", "&")), `hello &lt;w&gt;|<&amp;><&amp;>`)
}

func TestTagSyntaxError(t *testing.T) {
	e := env(t, map[string]string{"s.twig": "\n{% strict %}"})
	e.AddTag("strict", func(tp *twig.TagParser, tag *twig.Token) twig.Node {
		tp.SyntaxError("The strict tag takes an argument.", tag.Line)
		return nil
	})
	_, err := e.Render("s.twig", php.NewArray(), "", false)
	if err == nil {
		t.Fatal("no error")
	}
	expect(t, err.Error(), `The strict tag takes an argument in "s.twig" at line 2.`)
}

// wrapPrints wraps every print in mark(), recording the order in which it sees prints.
type wrapPrints struct {
	priority int
	seen     []string
}

func (v *wrapPrints) Priority() int                          { return v.priority }
func (v *wrapPrints) Enter(env *twig.Environment, n any) any { return n }
func (v *wrapPrints) Leave(env *twig.Environment, n any) any {
	if p, ok := n.(*twig.PrintNode); ok {
		if f, ok := p.X.(*twig.FilterExpr); ok {
			v.seen = append(v.seen, "filter:"+f.Name)
		} else {
			v.seen = append(v.seen, "other")
		}
		return twig.NewPrintNode(env.NewFunctionExpr("mark", []twig.Arg{{Value: p.X}}, p.Line()), p.Line())
	}
	return n
}

func TestNodeVisitorPriority(t *testing.T) {
	for _, tc := range []struct {
		priority int
		out      string
		seen     []string
	}{
		// Before the escaper: mark()'s result is then escaped.
		{-10, `[&lt;a&gt;]|[<b>]`, []string{"other", "filter:raw"}},
		// After the escaper: the visitor sees the escape filter it added, and mark()'s result is not escaped
		// again because mark is safe.
		{256, `[&lt;a&gt;]|[<b>]`, []string{"filter:escape", "filter:raw"}},
	} {
		e := env(t, map[string]string{"v.twig": `{{ a }}|{% block b %}{{ b|raw }}{% endblock %}`})
		e.AddFunction("mark", func(c *twig.Call, args []any) (any, error) {
			return php.Markup{S: "[" + php.MustString(args[0]) + "]"}, nil
		}, twig.CallableOptions{IsSafe: []string{"html"}})
		v := &wrapPrints{priority: tc.priority}
		e.AddNodeVisitor(v)
		got := render(t, e, "v.twig", php.NewMap("a", "<a>", "b", "<b>"))
		if tc.priority < 0 {
			// mark is safe for html, so its result is not escaped either: the escaper sees mark(a).
			tc.out = `[<a>]|[<b>]`
		}
		expect(t, got, tc.out)
		if strings.Join(v.seen, ",") != strings.Join(tc.seen, ",") {
			t.Errorf("priority %d: visitor saw %v, want %v", tc.priority, v.seen, tc.seen)
		}
	}
}

// point is an application object: attributes, a method with arguments, printing and iteration.
type point struct{ x, y int64 }

func (p *point) ClassName() string { return "Point" }
func (p *point) PHPString() (string, error) {
	return "(" + php.MustString(p.x) + ", " + php.MustString(p.y) + ")", nil
}
func (p *point) Iterate() *php.Array { return php.NewMap("x", p.x, "y", p.y) }
func (p *point) Attribute(item string, args []any, typ string, isDefinedTest bool) (any, bool) {
	switch strings.ToLower(item) {
	case "x", "getx":
		return p.x, true
	case "y":
		return p.y, true
	case "scale":
		if isDefinedTest {
			return true, true
		}
		return &point{p.x * php.ToInt(args[0]), p.y * php.ToInt(args[0])}, true
	}
	return nil, false
}

var _ twig.AttributeObject = (*point)(nil)

func TestObjects(t *testing.T) {
	e := env(t, map[string]string{
		"o.twig": `{{ p }} {{ p.x }}/{{ p.y }} {{ p.scale(3) }} {{ p.z is defined ? 'z' : 'no z' }}{% for k, v in p %} {{ k }}={{ v }}{% endfor %}`,
	})
	expect(t, render(t, e, "o.twig", php.NewMap("p", &point{1, 2})), `(1, 2) 1/2 (3, 6) no z x=1 y=2`)
}

// One environment renders from many goroutines: templates are compiled once, under a lock.
func TestConcurrentRendering(t *testing.T) {
	e := env(t, map[string]string{
		"base.twig":  `<{% block body %}{% endblock %}>`,
		"page.twig":  `{% extends "base.twig" %}{% block body %}{% include "part.twig" %}{% embed "box.twig" %}{% block inner %}{% import "m.twig" as m %}{{ m.em(n) }}{% endblock %}{% endembed %}{% endblock %}`,
		"box.twig":   `{% block inner %}{% endblock %}`,
		"m.twig":     `{% macro em(v) %}*{{ v }}*{% endmacro %}`,
		"part.twig":  `{% use "trait.twig" %}{{ block('t') }}`,
		"trait.twig": `{% block t %}t{% endblock %}`,
	})
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			out, err := e.Render("page.twig", php.NewMap("n", int64(i)), "", false)
			if err != nil || out != "<t*"+php.MustString(int64(i))+"*>" {
				t.Errorf("render %d: %q %v", i, out, err)
			}
		}(i)
	}
	wg.Wait()
}

type ctxKey struct{}

// Application callables receive RenderContext's Go context, in included templates too.
func TestRenderContext(t *testing.T) {
	e := env(t, map[string]string{"c.twig": `{{ who() }} {% include "i.twig" %}`, "i.twig": `{{ who() }}`})
	e.AddFunction("who", func(c *twig.Call, args []any) (any, error) {
		v, _ := c.Ctx.Value(ctxKey{}).(string)
		return "[" + v + "]", nil
	}, twig.CallableOptions{})
	out, err := e.RenderContext(context.WithValue(context.Background(), ctxKey{}, "req"), "c.twig", php.NewArray(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, out, `[req] [req]`)
	expect(t, render(t, e, "c.twig", nil), `[] []`)
}

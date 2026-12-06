package twig_test

import (
	"errors"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig/php"
)

func TestArrayAndChainLoaders(t *testing.T) {
	first := twig.NewArrayLoader(map[string]string{"a.twig": `A{{ include('b.twig') }}`})
	second := twig.NewArrayLoader(map[string]string{"a.twig": `shadowed`, "b.twig": `B{{ source('a.twig') }}`})
	env := twig.NewEnvironment(twig.NewChainLoader(first, second), twig.Options{Autoescape: "html"})
	out, err := env.Render("a.twig", php.NewArray(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	if want := "ABA{{ include('b.twig') }}"; out != want {
		t.Errorf("got %q, want %q", out, want)
	}

	// A changed template has a new cache key, so it is compiled again.
	first.SetTemplate("a.twig", `A2`)
	if out, _ = env.Render("a.twig", php.NewArray(), "", false); out != "A2" {
		t.Errorf("got %q after SetTemplate", out)
	}

	_, err = env.Render("missing.twig", php.NewArray(), "", false)
	var te *twig.Error
	if !errors.As(err, &te) || te.Error() != `Template "missing.twig" is not defined.` {
		t.Errorf("missing template: %v", err)
	}
}

func TestParse(t *testing.T) {
	env := twig.NewEnvironment(twig.NewArrayLoader(nil), twig.Options{Autoescape: "html"})
	mod, err := env.Parse(&twig.Source{Code: `{{ x }}{{ x|raw }}`, Name: "p"})
	if err != nil {
		t.Fatal(err)
	}
	list := mod.Body.(*twig.Nodes).List
	if _, ok := list[0].(*twig.PrintNode).X.(*twig.FilterExpr); !ok {
		t.Errorf("{{ x }} is not escaped: %#v", list[0])
	}
	if _, err := env.Parse(&twig.Source{Code: `{{ x `, Name: "bad"}); err == nil {
		t.Error("no syntax error")
	}
}

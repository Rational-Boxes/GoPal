// This file is part of the Go port of Twig.
//
// (c) Fabien Potencier
//
// For the full copyright and license information, please view the LICENSE
// file that was distributed with this source code.

package twig_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig/php"
)

// listPolicy allows the methods and properties listed (SecurityPolicy, as Twig's SecurityPolicy does for them).
type listPolicy struct {
	methods, properties map[string]bool
	seen                []string
}

func (p *listPolicy) CheckSecurity(tags, filters, functions, tests []string) error { return nil }

func (p *listPolicy) CheckMethodAllowed(obj any, method string) error {
	p.seen = append(p.seen, "method "+method)
	if p.methods[method] {
		return nil
	}
	return twig.NewSecurityError(twig.SecurityNotAllowedMethodErrorKind, `Calling "`+method+`" method on a "`+obj.(php.Object).ClassName()+`" object is not allowed.`)
}

func (p *listPolicy) CheckPropertyAllowed(obj any, property string) error {
	p.seen = append(p.seen, "property "+property)
	if p.properties[property] {
		return nil
	}
	return twig.NewSecurityError(twig.SecurityNotAllowedPropertyErrorKind, `Calling "`+property+`" property on a "`+obj.(php.Object).ClassName()+`" object is not allowed.`)
}

// resolvingPoint is a point that tells the sandbox which method object.item calls.
type resolvingPoint struct{ point }

func (p *resolvingPoint) ResolveMember(item, typ string) (string, bool, bool) {
	switch strings.ToLower(item) {
	case "x", "getx":
		return "getX", true, true
	case "y":
		return "y", false, true
	case "scale":
		return "scale", true, true
	}
	return "", false, false
}

func TestSandbox(t *testing.T) {
	cases := []struct {
		name, template string
		methods        []string
		properties     []string
		out, err       string
		seen           string
	}{
		{name: "allowed method by its declared name", template: `{{ p.x }}`, methods: []string{"getX"}, out: `1`, seen: "property x,method getX"},
		{name: "method not allowed", template: `{{ p.x }}`, properties: []string{"x"}, err: `Calling "getX" method on a "Point" object is not allowed in "t.twig" at line 1.`},
		{name: "defined test of a refused method", template: `{{ p.x is defined ? 'yes' : 'no' }}`, properties: []string{"x"}, out: `no`},
		{name: "property", template: `{{ p.y }}`, properties: []string{"y"}, out: `2`, seen: "property y"},
		{name: "property not allowed", template: `{{ p.y }}`, err: `Calling "y" property on a "Point" object is not allowed in "t.twig" at line 1.`},
		{name: "method call skips the property check", template: `{{ p.scale(2) }}`, methods: []string{"scale", "__toString"}, out: `(2, 4)`, seen: "method scale,method __toString"},
		{name: "object without MemberResolver: allowed property", template: `{{ p.scale(2).x }}`, methods: []string{"scale"}, properties: []string{"x"}, out: `2`, seen: "method scale,property x"},
		{name: "object without MemberResolver: item as method", template: `{{ p.scale(2).x }}`, methods: []string{"scale", "x"}, out: `2`, seen: "method scale,property x,method x"},
		{name: "printing needs __toString", template: `{{ p }}`, err: `Calling "__toString" method on a "Point" object is not allowed in "t.twig" at line 1.`},
		{name: "printing with __toString", template: `{{ p }}`, methods: []string{"__toString"}, out: `(1, 2)`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := env(t, map[string]string{"t.twig": tc.template})
			policy := &listPolicy{methods: map[string]bool{}, properties: map[string]bool{}}
			for _, m := range tc.methods {
				policy.methods[m] = true
			}
			for _, p := range tc.properties {
				policy.properties[p] = true
			}
			e.SetSandbox(policy)
			out, err := e.Render("t.twig", php.NewMap("p", &resolvingPoint{point{1, 2}}), "", false)
			if tc.err != "" {
				var te *twig.Error
				if !errors.As(err, &te) || !te.IsSecurityError() || te.Error() != tc.err {
					t.Fatalf("got error %v, want %s", err, tc.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			expect(t, out, tc.out)
			if tc.seen != "" {
				expect(t, strings.Join(policy.seen, ","), tc.seen)
			}
		})
	}
}

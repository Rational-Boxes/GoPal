package schema_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestResolveDynamicTypeNamePHP pins TypeResolver::resolveDynamicTypeName() results observed
// with Drupal 11.4.14 on PHP 8.4.28.
func TestResolveDynamicTypeNamePHP(t *testing.T) {
	cases := []struct {
		name string
		data *phparray.Array
		want string
	}{
		{"field.value.[field_type]", phparray.Of("field_type", "string"), "field.value.string"},
		{"a.[x.y].b.[z]", phparray.Of("x", phparray.Of("y", "deep"), "z", true), "a.deep.b.1"},
		{"a.[z]", phparray.Of("z", false), "a.0"},
		{"a.[n]", phparray.Of("n", int64(42)), "a.42"},
		{"a.[missing]", phparray.Of("n", int64(42)), "a.missing"},
		{"a.[x.missing]", phparray.Of("x", phparray.Of("y", int64(1))), "a.x.missing"},
		{"a.[0.x]", phparray.Of(int64(0), phparray.Of("x", "y")), "a.0.x"},
		{"a.[x..y]", phparray.Of("x", phparray.Of("y", int64(1))), "a.x..y"},
		{"a.[x][x]", phparray.Of("x", "same"), "a.samesame"},
		{"plain.name", phparray.New(), "plain.name"},
		{"a.[x", phparray.Of("x", "v"), "a.[x"},
	}
	for _, c := range cases {
		got, err := schema.ResolveDynamicTypeName(c.name, c.data)
		assert.NoError(t, err)
		assert.Equal(t, c.want, got, c.name)
	}
}

// element is a typed data element for the %parent, %key and %type walk.
type element struct {
	parent   schema.ExpressionData
	name     string
	value    any
	dataType string
}

func (e *element) Parent() schema.ExpressionData {
	if e.parent == nil {
		return nil
	}
	return e.parent
}
func (e *element) Name() string     { return e.name }
func (e *element) Value() any       { return e.value }
func (e *element) DataType() string { return e.dataType }

// TestResolveExpressionElement follows resolveExpression() through typed elements: %key is
// the element's own name, %parent.x reads the parent's value, %parent.%type the parent's
// type, and %parent.%key the grandparent's name.
func TestResolveExpressionElement(t *testing.T) {
	root := &element{name: "", value: phparray.Of("field_type", "text"), dataType: "config_object"}
	settings := &element{parent: root, name: "settings", value: phparray.Of("format", "basic"), dataType: "mapping"}
	leaf := &element{parent: settings, name: "format", value: "basic", dataType: "string"}

	for expr, want := range map[string]string{
		"%key":                         "format",
		"%type":                        "%type", // only valid after %parent; checked below
		"%parent.format":               "basic",
		"%parent.%type":                "mapping",
		"%parent.%key":                 "",
		"%parent.%parent.field_type":   "text",
		"%parent.%parent.%type":        "config_object",
		"%parent.%parent.%parent.name": "%parent.%parent.%parent.name",
	} {
		got, err := schema.ResolveExpression(expr, leaf)
		if expr == "%type" {
			assert.ErrorContains(t, err, "`%type` can only used when immediately preceded by `%parent` in `%type`")
			continue
		}
		assert.NoError(t, err)
		assert.Equal(t, want, got, expr)
	}
}

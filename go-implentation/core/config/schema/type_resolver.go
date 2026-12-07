// Package schema is Drupal\Core\Config\Schema: configuration schema, the typed data that
// describes configuration and casts it on save.
package schema

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
)

// ErrInvalidExpression wraps the LogicException TypeResolver throws for a malformed
// dynamic type expression; the message is Drupal's.
type ErrInvalidExpression struct{ Message string }

func (e *ErrInvalidExpression) Error() string { return e.Message }

// ExpressionData is the part of TypedDataInterface that dynamic type names read: the
// element's parent (an untyped nil at the root, not a typed nil pointer), its name in the
// parent, its value and its data type. A typeddata.TypedDataInterface passed to
// ResolveExpression or ResolveDynamicTypeName is read through it.
type ExpressionData interface {
	Parent() ExpressionData
	Name() string
	Value() any
	DataType() string
}

// typedExpressionData reads a typed data object as ExpressionData.
type typedExpressionData struct{ data typeddata.TypedDataInterface }

func (e typedExpressionData) Parent() ExpressionData {
	if p := e.data.Parent(); p != nil {
		return typedExpressionData{p}
	}
	return nil
}
func (e typedExpressionData) Name() string { return nameString(e.data.Name()) }
func (e typedExpressionData) Value() any   { return e.data.Value() }
func (e typedExpressionData) DataType() string {
	return e.data.DataDefinition().DataType()
}

// asExpressionData wraps typed data; other values are returned as they are.
func asExpressionData(v any) any {
	if td, ok := v.(typeddata.TypedDataInterface); ok {
		if _, isExpr := v.(ExpressionData); !isExpr {
			return typedExpressionData{td}
		}
	}
	return v
}

var dynamicPart = regexp.MustCompile(`\[(.*?)\]`)

// ResolveDynamicTypeName is TypeResolver::resolveDynamicTypeName(): every "[expression]" in
// name is replaced by ResolveExpression(expression, data). data is a *phparray.Array, an
// ExpressionData or typed data.
func ResolveDynamicTypeName(name string, data any) (string, error) {
	matches := dynamicPart.FindAllStringSubmatch(name, -1)
	if matches == nil {
		return name, nil
	}
	// PHP resolves every expression before replacing any (array_combine, then strtr).
	replace := map[string]string{}
	for _, m := range matches {
		v, err := ResolveExpression(m[1], data)
		if err != nil {
			return "", err
		}
		replace[m[0]] = v
	}
	return dynamicPart.ReplaceAllStringFunc(name, func(s string) string { return replace[s] }), nil
}

// ResolveExpression is TypeResolver::resolveExpression(): it follows a dotted path through
// data, where %parent, %key and %type step to the parent element, the element's key and its
// type. When the path cannot be followed the expression is returned unchanged.
func ResolveExpression(expression string, data any) (string, error) {
	data = asExpressionData(data)
	if el, ok := data.(ExpressionData); ok {
		var parent any // a nil Parent() stays nil, so isset() is FALSE as for PHP's NULL
		if p := el.Parent(); p != nil {
			parent = p
		}
		data = phparray.Of("%parent", parent, "%key", el.Name(), "%type", el.DataType())
	}
	parts := strings.Split(expression, ".")
	previous := ""
	for len(parts) > 0 {
		name := parts[0]
		parts = parts[1:]
		if name == "" || name == "0" { // while ($name = array_shift($parts)) stops on falsy
			break
		}
		if strings.HasPrefix(name, "%") && name != "%parent" && name != "%key" && name != "%type" {
			return "", &ErrInvalidExpression{"`" + expression + "` is not a valid dynamic type expression. Dynamic type expressions must contain at least `%parent`, `%key`, or `%type`.`"}
		}
		if name == "%type" && previous != "%parent" {
			return "", &ErrInvalidExpression{"`%type` can only used when immediately preceded by `%parent` in `" + expression + "`"}
		}
		previous = name
		arr, ok := data.(*phparray.Array)
		if !ok || arr.Value(name) == nil {
			return expression, nil
		}
		value := arr.Value(name)
		if len(parts) == 0 {
			return stringOf(value), nil
		}
		if name == "%parent" {
			parent, ok := asExpressionData(value).(ExpressionData)
			if !ok {
				return expression, nil
			}
			data = elementData(parent)
			continue
		}
		data = value
	}
	return expression, nil
}

// elementData is the array resolveExpression walks after stepping to a parent element: its
// value with %type and, when it has a parent itself, %parent and %key (the name of that
// grandparent, as in PHP) added.
func elementData(el ExpressionData) *phparray.Array {
	out, ok := el.Value().(*phparray.Array)
	if ok {
		out = out.Copy()
	} else {
		out = phparray.New() // PHP turns a NULL value into an array on assignment
	}
	out.Set("%type", el.DataType())
	if p := el.Parent(); p != nil {
		out.Set("%parent", p)
		out.Set("%key", p.Name())
	}
	return out
}

// stringOf is PHP's (string) cast after resolveExpression turns booleans into integers.
func stringOf(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case bool:
		if x {
			return "1"
		}
		return "0"
	case int64:
		return strconv.FormatInt(x, 10)
	case int:
		return strconv.Itoa(x)
	case float64:
		if x == float64(int64(x)) && x < 1e15 && x > -1e15 {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'G', -1, 64)
	case fmt.Stringer:
		return x.String()
	}
	return fmt.Sprint(v)
}

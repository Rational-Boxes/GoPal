package render

import (
	"fmt"
	"math"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// AccessResult is the part of AccessResultInterface render arrays use (#access).
type AccessResult interface {
	IsAllowed() bool
}

// IsProperty is Element::property(): whether key is a property ('#…') rather than a child.
func IsProperty(key any) bool {
	s, ok := key.(string)
	return ok && s != "" && s[0] == '#'
}

// Properties is Element::properties(): the property keys of element.
func Properties(element *phparray.Array) []any {
	var out []any
	for _, k := range element.Keys() {
		if IsProperty(k) {
			out = append(out, k)
		}
	}
	return out
}

// IsChild is Element::child(): whether key names a child.
func IsChild(key any) bool {
	s, ok := key.(string)
	return !ok || s == "" || s[0] != '#'
}

// Children is Element::children(): the keys of the children of elements, which must be arrays
// (or NULL, which is skipped). With sort, or when #sorted is FALSE, children are reordered in
// elements by #weight, keeping their order otherwise, and #sorted is set.
func Children(elements *phparray.Array, sortChildren bool) ([]any, error) {
	if v, ok := elements.Get("#sorted"); ok && v != nil {
		sortChildren = !phparray.ToBool(v)
	}
	count := float64(elements.Len())
	type weighted struct {
		key    any
		weight float64
	}
	var children []weighted
	sortable := false
	i := 0
	for key, value := range elements.All() {
		if IsChild(key) {
			switch v := value.(type) {
			case *phparray.Array:
				weight := 0.0
				if w, ok := v.Get("#weight"); ok && w != nil {
					weight = toFloat(w)
					sortable = true
				}
				children = append(children, weighted{key, math.Floor(weight*1000) + float64(i)/count})
			case nil:
			default:
				return nil, fmt.Errorf("%w: %q is an invalid render array key. Value should be an array but got a %s.", ErrInvalidArgument, fmt.Sprint(key), gettype(value))
			}
		}
		i++
	}
	if sortChildren && sortable {
		sort.SliceStable(children, func(a, b int) bool { return children[a].weight < children[b].weight })
		for _, c := range children {
			v := elements.Value(c.key)
			elements.Delete(c.key)
			elements.Set(c.key, v)
		}
		elements.Set("#sorted", true)
	}
	keys := make([]any, len(children))
	for n, c := range children {
		keys[n] = c.key
	}
	return keys, nil
}

// VisibleChildren is Element::getVisibleChildren().
func VisibleChildren(elements *phparray.Array) ([]any, error) {
	children, err := Children(elements, false)
	if err != nil {
		return nil, err
	}
	var out []any
	for _, key := range children {
		if IsVisibleElement(elements.Value(key)) {
			out = append(out, key)
		}
	}
	return out, nil
}

// IsVisibleElement is Element::isVisibleElement(): not a value, hidden or token element, and
// with no #access or one that allows access.
func IsVisibleElement(element any) bool {
	e, _ := element.(*phparray.Array)
	if e == nil {
		return true
	}
	switch phparray.ScalarString(e.Value("#type")) {
	case "value", "hidden", "token":
		if e.Value("#type") != nil {
			return false
		}
	}
	access, ok := e.Get("#access")
	if !ok || access == nil {
		return true
	}
	if a, ok := access.(AccessResult); ok {
		return a.IsAllowed()
	}
	return access == true
}

// SetAttributes is Element::setAttributes(): each property in mapping (property => attribute,
// or attribute alone for '#attribute') is copied into #attributes unless already set there.
func SetAttributes(element *phparray.Array, mapping *phparray.Array) {
	for property, attribute := range mapping.All() {
		name := phparray.ScalarString(attribute)
		if _, isInt := property.(int64); isInt {
			property = "#" + name
		}
		v, ok := element.Get(property)
		if !ok || v == nil {
			continue
		}
		attrs, _ := element.Value("#attributes").(*phparray.Array)
		if attrs == nil {
			attrs = phparray.New()
			element.Set("#attributes", attrs)
		}
		if cur, ok := attrs.Get(name); !ok || cur == nil {
			attrs.Set(name, v)
		}
	}
}

// IsEmpty is Element::isEmpty(): whether elements has nothing but #cache and #weight.
func IsEmpty(elements *phparray.Array) bool {
	for _, k := range elements.Keys() {
		if k != "#cache" && k != "#weight" {
			return false
		}
	}
	return true
}

// IsRenderArray is Element::isRenderArray(): a non-empty array whose children are render arrays.
func IsRenderArray(candidate any) bool {
	a, ok := candidate.(*phparray.Array)
	if !ok || a.Len() == 0 {
		return false
	}
	for k, v := range a.All() {
		if IsProperty(k) {
			continue
		}
		if !IsRenderArray(v) {
			return false
		}
	}
	return true
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case int64:
		return float64(x)
	case int:
		return float64(x)
	case float64:
		return x
	case bool:
		if x {
			return 1
		}
		return 0
	case string:
		var f float64
		fmt.Sscan(x, &f)
		return f
	}
	return 0
}

// gettype is PHP's gettype().
func gettype(v any) string {
	switch v.(type) {
	case bool:
		return "boolean"
	case int, int64:
		return "integer"
	case float64:
		return "double"
	case string:
		return "string"
	case *phparray.Array:
		return "array"
	case nil:
		return "NULL"
	}
	return "object"
}

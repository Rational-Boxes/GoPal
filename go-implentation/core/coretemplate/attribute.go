package coretemplate

import (
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig/php"
)

// Attribute is Drupal\Core\Template\Attribute: the HTML attributes of an element, printed by templates as
// {{ attributes }} or changed with attributes.addClass(…). Its values are AttributeArray, AttributeString and
// AttributeBoolean (or, as in PHP, an object that is not Stringable, stored unchanged, which fails to print).
//
// It is \ArrayAccess, \IteratorAggregate and MarkupInterface: Go code uses OffsetGet and friends, Iterate and
// String; templates reach the same methods through twig.AttributeObject.
type Attribute struct {
	storage *phparray.Array
}

// AttributeValue is AttributeValueBase: an attribute's name and value.
type AttributeValue interface {
	Name() any
	Value() any
	// Render is render(): ` name="value"` without the leading space, or "" for NULL.
	Render() string
	// String is __toString(): the escaped value.
	String() string
	withValue(name, value any) AttributeValue
}

// NewAttribute is new Attribute($attributes); attributes may be nil.
func NewAttribute(attributes *phparray.Array) *Attribute {
	a := &Attribute{storage: phparray.New()}
	for name, value := range attributes.All() {
		a.OffsetSet(name, value)
	}
	return a
}

// OffsetGet is offsetGet(): the value, or nil. Reading "class" when it is not set creates an empty class list.
func (a *Attribute) OffsetGet(name any) any {
	if v, ok := a.storage.Get(name); ok && v != nil {
		return v
	}
	if name == "class" {
		a.OffsetSet("class", phparray.New())
		v, _ := a.storage.Get("class")
		return v
	}
	return nil
}

// OffsetSet is offsetSet().
func (a *Attribute) OffsetSet(name, value any) {
	a.storage.Set(name, createAttributeValue(name, value))
}

// OffsetUnset is offsetUnset().
func (a *Attribute) OffsetUnset(name any) { a.storage.Delete(name) }

// OffsetExists is offsetExists() (isset).
func (a *Attribute) OffsetExists(name any) bool {
	v, ok := a.storage.Get(name)
	return ok && v != nil
}

// createAttributeValue is createAttributeValue().
func createAttributeValue(name, value any) any {
	if v, ok := value.(AttributeValue); ok {
		return v.withValue(name, v.Value())
	}
	if _, isArr := value.(*phparray.Array); name == "class" && !isArr {
		s, err := phpString(value)
		if err != nil {
			panic(err)
		}
		value = phparray.List(s)
	}
	switch v := value.(type) {
	case *phparray.Array:
		return &AttributeArray{name: name, value: v.Copy()}
	case bool:
		return &AttributeBoolean{name: name, value: v}
	}
	if isStringable(value) {
		s, err := phpString(value)
		if err != nil {
			panic(err)
		}
		return &AttributeString{name: name, value: render.PlainTextRenderFromHTML(s)}
	}
	if !isObject(value) {
		return &AttributeString{name: name, value: value}
	}
	return value
}

// toClassList is the (array) cast addClass() and removeClass() apply to each argument.
func toClassList(v any) *phparray.Array {
	switch x := v.(type) {
	case nil:
		return phparray.New()
	case *phparray.Array:
		return x
	}
	return phparray.List(v)
}

// arrayMerge is array_merge(): integer keys are renumbered, string keys are kept (later ones win).
func arrayMerge(arrays ...*phparray.Array) *phparray.Array {
	out := phparray.New()
	for _, a := range arrays {
		for k, v := range a.All() {
			if _, isInt := k.(int64); isInt {
				out.Append(v)
			} else {
				out.Set(k, v)
			}
		}
	}
	return out
}

// AddClass is addClass(): each argument is a class or a list of classes.
func (a *Attribute) AddClass(args ...any) *Attribute {
	if len(args) == 0 {
		return a
	}
	lists := make([]*phparray.Array, 0, len(args))
	for _, arg := range args {
		lists = append(lists, toClassList(arg))
	}
	classes := arrayMerge(lists...)
	if existing, ok := a.storage.Value("class").(*AttributeArray); ok {
		existing.ExchangeArray(arrayMerge(existing.value, classes))
	} else {
		a.OffsetSet("class", classes)
	}
	return a
}

// SetAttribute is setAttribute().
func (a *Attribute) SetAttribute(name, value any) *Attribute {
	a.OffsetSet(name, value)
	return a
}

// HasAttribute is hasAttribute() (array_key_exists).
func (a *Attribute) HasAttribute(name any) bool { return a.storage.Has(name) }

// RemoveAttribute is removeAttribute(): each argument is a name or a list of names.
func (a *Attribute) RemoveAttribute(args ...any) *Attribute {
	for _, arg := range args {
		if list, ok := arg.(*phparray.Array); ok {
			for _, v := range list.All() {
				a.storage.Delete(v)
			}
		} else {
			a.storage.Delete(arg)
		}
	}
	return a
}

// RemoveClass is removeClass().
func (a *Attribute) RemoveClass(args ...any) *Attribute {
	existing, ok := a.storage.Value("class").(*AttributeArray)
	if !ok {
		return a
	}
	lists := make([]*phparray.Array, 0, len(args))
	for _, arg := range args {
		lists = append(lists, toClassList(arg))
	}
	remove := arrayMerge(lists...)
	// array_values(array_diff($classes, $remove)): array_diff compares string representations.
	drop := map[string]bool{}
	for _, v := range remove.All() {
		drop[php.MustString(v)] = true
	}
	kept := phparray.New()
	for _, v := range existing.value.All() {
		if !drop[php.MustString(v)] {
			kept.Append(v)
		}
	}
	existing.ExchangeArray(kept)
	return a
}

// GetClass is getClass().
func (a *Attribute) GetClass() any { return a.OffsetGet("class") }

// HasClass is hasClass() (in_array with loose comparison).
func (a *Attribute) HasClass(class any) bool {
	existing, ok := a.storage.Value("class").(*AttributeArray)
	if !ok {
		return false
	}
	for _, v := range existing.value.All() {
		if phparray.LooseEqual(v, class) {
			return true
		}
	}
	return false
}

// PHPString is __toString(): each attribute that renders, with a leading space. A stored value that is not an
// AttributeValue is PHP's RuntimeException.
func (a *Attribute) PHPString() (string, error) {
	out := ""
	for _, v := range a.storage.All() {
		av, ok := v.(AttributeValue)
		if !ok {
			return "", php.Throw("RuntimeException", "Unexpected type for $value (%s).", php.TypeName(v))
		}
		if rendered := av.Render(); phparray.ToBool(rendered) {
			out += " " + rendered
		}
	}
	return out, nil
}

// String is __toString() for Go callers; an attribute that cannot be printed gives "".
func (a *Attribute) String() string {
	s, _ := a.PHPString()
	return s
}

// SafeMarkup marks Attribute as MarkupInterface.
func (a *Attribute) SafeMarkup() {}

// ClassName is the PHP class.
func (a *Attribute) ClassName() string { return `Drupal\Core\Template\Attribute` }

// ToArray is toArray(): each attribute's value.
func (a *Attribute) ToArray() *phparray.Array {
	out := phparray.New()
	for name, v := range a.storage.All() {
		if av, ok := v.(AttributeValue); ok {
			out.Set(name, av.Value())
		} else {
			out.Set(name, v)
		}
	}
	return out
}

// Clone is `clone $attribute` (__clone copies each value).
func (a *Attribute) Clone() *Attribute {
	c := &Attribute{storage: phparray.New()}
	for name, v := range a.storage.All() {
		if av, ok := v.(AttributeValue); ok {
			v = av.withValue(av.Name(), copyValue(av.Value()))
		}
		c.storage.Set(name, v)
	}
	return c
}

func copyValue(v any) any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Copy()
	}
	return v
}

// Iterate is getIterator(): the stored values by name.
func (a *Attribute) Iterate() *phparray.Array { return a.storage.Copy() }

// Storage is storage().
func (a *Attribute) Storage() *phparray.Array { return a.storage }

// Merge is merge(): the other attributes merged in deeply (classes appended).
func (a *Attribute) Merge(other *Attribute) *Attribute {
	merged := utility.MergeDeep(a.ToArray(), other.ToArray())
	for name, v := range merged.All() {
		a.storage.Set(name, createAttributeValue(name, v))
	}
	return a
}

// Equal is PHP's == between objects: the same class and equal properties.
func (a *Attribute) Equal(other any) bool {
	o, ok := other.(*Attribute)
	if !ok || a.storage.Len() != o.storage.Len() {
		return false
	}
	for name, v := range a.storage.All() {
		w, ok := o.storage.Get(name)
		if !ok || !valuesEqual(v, w) {
			return false
		}
	}
	return true
}

// Identical is PHP's === between objects: the same object.
func (a *Attribute) Identical(other any) bool { return other == any(a) }

func valuesEqual(v, w any) bool {
	if e, ok := v.(interface{ Equal(any) bool }); ok {
		return e.Equal(w)
	}
	return phparray.LooseEqual(v, w)
}

// Attribute is twig.AttributeObject: offsets first, then the public methods.
func (a *Attribute) Attribute(item string, args []any, typ string, isDefinedTest bool) (any, bool) {
	return twigAttribute(a, a.methods(), item, args, typ, isDefinedTest)
}

// ResolveMember is twig.MemberResolver, for the sandbox policy.
func (a *Attribute) ResolveMember(item, typ string) (name string, isMethod, ok bool) {
	return resolveMember(a, a.methods(), item, typ)
}

// AttributeClass is the PHP class name of Attribute.
const AttributeClass = `Drupal\Core\Template\Attribute`

// InstanceOf is $attribute instanceof $class: Attribute, its interfaces, and nothing else.
func (a *Attribute) InstanceOf(class string) bool {
	switch strings.ToLower(class) {
	case strings.ToLower(AttributeClass), "arrayaccess", "iteratoraggregate", "traversable", "drupal\\component\\render\\markupinterface", "jsonserializable", "stringable":
		return true
	}
	return false
}

func (a *Attribute) methods() methodCache {
	const class = "Attribute"
	return newMethodCache([]Method{
		{"offsetGet", func(args []any) any { requireArgs(class, "offsetGet", args, 1); return a.OffsetGet(args[0]) }},
		{"offsetSet", func(args []any) any {
			requireArgs(class, "offsetSet", args, 2)
			a.OffsetSet(args[0], args[1])
			return nil
		}},
		{"offsetUnset", func(args []any) any { requireArgs(class, "offsetUnset", args, 1); a.OffsetUnset(args[0]); return nil }},
		{"offsetExists", func(args []any) any { requireArgs(class, "offsetExists", args, 1); return a.OffsetExists(args[0]) }},
		{"addClass", func(args []any) any { return a.AddClass(args...) }},
		{"setAttribute", func(args []any) any {
			requireArgs(class, "setAttribute", args, 2)
			return a.SetAttribute(args[0], args[1])
		}},
		{"hasAttribute", func(args []any) any { requireArgs(class, "hasAttribute", args, 1); return a.HasAttribute(args[0]) }},
		{"removeAttribute", func(args []any) any { return a.RemoveAttribute(args...) }},
		{"removeClass", func(args []any) any { return a.RemoveClass(args...) }},
		{"getClass", func(args []any) any { return a.GetClass() }},
		{"hasClass", func(args []any) any { requireArgs(class, "hasClass", args, 1); return a.HasClass(args[0]) }},
		{"__toString", func(args []any) any {
			s, err := a.PHPString()
			if err != nil {
				panic(err)
			}
			return s
		}},
		{"toArray", func(args []any) any { return a.ToArray() }},
		{"getIterator", func(args []any) any { return a.Iterate() }},
		{"storage", func(args []any) any { return a.Storage() }},
		{"jsonSerialize", func(args []any) any { return a.String() }},
		{"merge", func(args []any) any {
			requireArgs(class, "merge", args, 1)
			o, ok := args[0].(*Attribute)
			if !ok {
				panic(php.Throw("TypeError", `Drupal\Core\Template\Attribute::merge(): Argument #1 ($collection) must be of type Drupal\Core\Template\Attribute, %s given`, php.TypeName(args[0])))
			}
			return a.Merge(o)
		}},
	})
}

// AttributeArray is Drupal\Core\Template\AttributeArray: a list value such as class. Empty lists do not render.
type AttributeArray struct {
	name  any
	value *phparray.Array
}

// NewAttributeArray is new AttributeArray($name, $value).
func NewAttributeArray(name any, value *phparray.Array) *AttributeArray {
	return &AttributeArray{name: name, value: value}
}

func (v *AttributeArray) Name() any  { return v.name }
func (v *AttributeArray) Value() any { return v.value }
func (v *AttributeArray) withValue(name, value any) AttributeValue {
	a, _ := value.(*phparray.Array)
	return &AttributeArray{name: name, value: a.Copy()}
}

// Render is render(), without RENDER_EMPTY_ATTRIBUTE: an empty list (or "0") does not render.
func (v *AttributeArray) Render() string {
	s := v.String()
	if !phparray.ToBool(s) {
		return ""
	}
	return utility.Escape(php.MustString(v.name)) + `="` + s + `"`
}

// String is __toString(): the distinct non-empty values, space-separated and escaped. Like PHP, it also drops the
// empty and duplicate values from the stored list.
func (v *AttributeArray) String() string {
	seen := map[string]bool{}
	kept := phparray.New()
	parts := ""
	for k, x := range v.value.All() {
		if !phparray.ToBool(x) {
			continue
		}
		s := php.MustString(x)
		if seen[s] {
			continue
		}
		seen[s] = true
		kept.Set(k, x)
		if kept.Len() > 1 {
			parts += " "
		}
		parts += s
	}
	v.value = kept
	return utility.Escape(parts)
}

// OffsetGet, OffsetSet, OffsetUnset and OffsetExists are \ArrayAccess.
func (v *AttributeArray) OffsetGet(offset any) any { return v.value.Value(offset) }

// OffsetSet with a nil offset appends.
func (v *AttributeArray) OffsetSet(offset, value any) {
	if offset == nil {
		v.value.Append(value)
		return
	}
	v.value.Set(offset, value)
}
func (v *AttributeArray) OffsetUnset(offset any) { v.value.Delete(offset) }
func (v *AttributeArray) OffsetExists(offset any) bool {
	x, ok := v.value.Get(offset)
	return ok && x != nil
}

// Append is $value[] = $x.
func (v *AttributeArray) Append(x any) { v.value.Append(x) }

// Iterate is getIterator().
func (v *AttributeArray) Iterate() *phparray.Array { return v.value.Copy() }

// ExchangeArray is exchangeArray(): it replaces the list and returns the old one.
func (v *AttributeArray) ExchangeArray(input *phparray.Array) *phparray.Array {
	old := v.value
	v.value = input
	return old
}

func (v *AttributeArray) ClassName() string          { return `Drupal\Core\Template\AttributeArray` }
func (v *AttributeArray) PHPString() (string, error) { return v.String(), nil }
func (v *AttributeArray) Equal(other any) bool {
	o, ok := other.(*AttributeArray)
	return ok && phparray.LooseEqual(v.name, o.name) && v.value.Equal(o.value)
}
func (v *AttributeArray) Identical(other any) bool { return other == any(v) }
func (v *AttributeArray) GoString() string {
	return fmt.Sprintf("AttributeArray(%v, %v)", v.name, v.value)
}
func (v *AttributeArray) Attribute(item string, args []any, typ string, isDefinedTest bool) (any, bool) {
	return twigAttribute(v, newMethodCache([]Method{
		{"value", func([]any) any { return v.value }},
		{"render", func([]any) any { return renderOrNull(v.Render()) }},
		{"exchangeArray", func(args []any) any {
			requireArgs("AttributeArray", "exchangeArray", args, 1)
			a, _ := args[0].(*phparray.Array)
			return v.ExchangeArray(a)
		}},
		{"getIterator", func([]any) any { return v.Iterate() }},
		{"__toString", func([]any) any { return v.String() }},
	}), item, args, typ, isDefinedTest)
}

// AttributeString is Drupal\Core\Template\AttributeString: a scalar value. An empty string still renders (name="").
type AttributeString struct {
	name  any
	value any
}

// NewAttributeString is new AttributeString($name, $value).
func NewAttributeString(name, value any) *AttributeString {
	return &AttributeString{name: name, value: value}
}

func (v *AttributeString) Name() any  { return v.name }
func (v *AttributeString) Value() any { return v.value }
func (v *AttributeString) withValue(name, value any) AttributeValue {
	return &AttributeString{name: name, value: value}
}

// Render is render() with RENDER_EMPTY_ATTRIBUTE: any non-NULL value renders.
func (v *AttributeString) Render() string {
	s := v.String()
	if v.value != nil || phparray.ToBool(s) {
		return utility.Escape(php.MustString(v.name)) + `="` + s + `"`
	}
	return ""
}

// String is __toString(): the escaped value.
func (v *AttributeString) String() string { return utility.Escape(php.MustString(v.value)) }

func (v *AttributeString) ClassName() string          { return `Drupal\Core\Template\AttributeString` }
func (v *AttributeString) PHPString() (string, error) { return v.String(), nil }
func (v *AttributeString) Equal(other any) bool {
	o, ok := other.(*AttributeString)
	if !ok {
		// assertEquals('kitten', $attribute['alt']) compares the object's string form.
		if s, isStr := other.(string); isStr {
			return v.String() == s
		}
		return false
	}
	return phparray.LooseEqual(v.name, o.name) && phparray.LooseEqual(v.value, o.value)
}
func (v *AttributeString) Identical(other any) bool { return other == any(v) }
func (v *AttributeString) Attribute(item string, args []any, typ string, isDefinedTest bool) (any, bool) {
	return twigAttribute(nil, newMethodCache([]Method{
		{"render", func([]any) any { return renderOrNull(v.Render()) }},
		{"value", func([]any) any { return v.value }},
		{"__toString", func([]any) any { return v.String() }},
	}), item, args, typ, isDefinedTest)
}

// AttributeBoolean is Drupal\Core\Template\AttributeBoolean: present (as its name) when true, absent when false.
type AttributeBoolean struct {
	name  any
	value bool
}

// NewAttributeBoolean is new AttributeBoolean($name, $value).
func NewAttributeBoolean(name any, value bool) *AttributeBoolean {
	return &AttributeBoolean{name: name, value: value}
}

func (v *AttributeBoolean) Name() any  { return v.name }
func (v *AttributeBoolean) Value() any { return v.value }
func (v *AttributeBoolean) withValue(name, value any) AttributeValue {
	b, _ := value.(bool)
	return &AttributeBoolean{name: name, value: b}
}

// Render is render(): the same as __toString().
func (v *AttributeBoolean) Render() string { return v.String() }

// String is __toString(): the escaped name, or "" when false.
func (v *AttributeBoolean) String() string {
	if !v.value {
		return ""
	}
	return utility.Escape(php.MustString(v.name))
}

func (v *AttributeBoolean) ClassName() string          { return `Drupal\Core\Template\AttributeBoolean` }
func (v *AttributeBoolean) PHPString() (string, error) { return v.String(), nil }
func (v *AttributeBoolean) Equal(other any) bool {
	o, ok := other.(*AttributeBoolean)
	return ok && phparray.LooseEqual(v.name, o.name) && v.value == o.value
}
func (v *AttributeBoolean) Identical(other any) bool { return other == any(v) }
func (v *AttributeBoolean) Attribute(item string, args []any, typ string, isDefinedTest bool) (any, bool) {
	return twigAttribute(nil, newMethodCache([]Method{
		{"render", func([]any) any { return v.String() }},
		{"value", func([]any) any { return v.value }},
		{"__toString", func([]any) any { return v.String() }},
	}), item, args, typ, isDefinedTest)
}

func renderOrNull(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// isStringable reports whether v is a PHP object with __toString (\Stringable).
func isStringable(v any) bool {
	switch v.(type) {
	case php.StringConverter, php.Markup, fmt.Stringer:
		return true
	}
	return false
}

// isObject reports whether v is a PHP object rather than a scalar, null or array.
func isObject(v any) bool {
	switch v.(type) {
	case nil, bool, int, int64, float64, string, *phparray.Array:
		return false
	}
	return true
}

// phpString is (string) $v for scalars and Stringable objects.
func phpString(v any) (string, error) {
	switch x := v.(type) {
	case php.StringConverter:
		return x.PHPString()
	case fmt.Stringer:
		if !isScalar(v) {
			return x.String(), nil
		}
	}
	return php.ToString(v)
}

func isScalar(v any) bool {
	switch v.(type) {
	case bool, int, int64, float64, string:
		return true
	}
	return false
}

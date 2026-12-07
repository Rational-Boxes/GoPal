package form

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// ValuesHost is the class FormStateValuesTrait is used in: its abstract &getValues(), and
// assignment to the array getValues() returns a reference to (setValues() assigns through
// that reference).
type ValuesHost interface {
	// Values is &getValues().
	Values() *phparray.Array
	// AssignValues assigns values to the variable Values() returns a reference to.
	AssignValues(values *phparray.Array)
}

// FormStateValuesTrait is Drupal\Core\Form\FormStateValuesTrait. Go has no traits: a type
// that uses it embeds the struct, made with NewFormStateValuesTrait(itself), so the methods
// call the host's Values(). Its setters return nothing; the host wraps them to return
// itself (PHP's `return $this`).
type FormStateValuesTrait struct {
	host ValuesHost
}

// NewFormStateValuesTrait is the trait used in host.
func NewFormStateValuesTrait(host ValuesHost) FormStateValuesTrait {
	return FormStateValuesTrait{host: host}
}

// keyParents is (array) $key: nil is no parents, an array its values, a scalar itself.
func keyParents(key any) []any {
	switch k := key.(type) {
	case nil:
		return nil
	case *phparray.Array:
		return k.Values()
	}
	return []any{key}
}

// getValue is NestedArray::getValue(): with no parents, the array itself.
func getValue(array *phparray.Array, parents []any) (any, bool) {
	if len(parents) == 0 {
		return array, true
	}
	return utility.GetValue(array, parents)
}

// Value is &getValue().
func (t FormStateValuesTrait) Value(key, def any) any {
	v, ok := getValue(t.host.Values(), keyParents(key))
	if !ok {
		return def
	}
	return v
}

// SetValues is setValues().
func (t FormStateValuesTrait) SetValues(values *phparray.Array) {
	t.host.AssignValues(values)
}

// SetValue is setValue(). With no parents NestedArray::setValue() replaces the array.
func (t FormStateValuesTrait) SetValue(key, value any) {
	parents := keyParents(key)
	if len(parents) == 0 {
		a, _ := value.(*phparray.Array)
		if a == nil {
			a = phparray.New()
		}
		t.host.AssignValues(a)
		return
	}
	_ = utility.SetValue(t.host.Values(), parents, value, true)
}

// UnsetValue is unsetValue().
func (t FormStateValuesTrait) UnsetValue(key any) {
	utility.UnsetValue(t.host.Values(), keyParents(key))
}

// HasValue is hasValue(): the key exists and its value is not NULL.
func (t FormStateValuesTrait) HasValue(key any) bool {
	v, ok := getValue(t.host.Values(), keyParents(key))
	return ok && v != nil
}

// IsValueEmpty is isValueEmpty().
func (t FormStateValuesTrait) IsValueEmpty(key any) bool {
	v, ok := getValue(t.host.Values(), keyParents(key))
	return !ok || !phparray.ToBool(v)
}

// SetValueForElement is setValueForElement(): setValue($element['#parents'], $value).
func (t FormStateValuesTrait) SetValueForElement(element *phparray.Array, value any) {
	t.SetValue(element.Value("#parents"), value)
}

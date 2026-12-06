package utility

import (
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// NestedArray is Drupal\Component\Utility\NestedArray: access to values deep inside nested
// PHP arrays (forms, render arrays). Nested arrays are *phparray.Array, so a value returned
// by GetValue that is itself an array is shared, like PHP's reference return.

// GetValue is NestedArray::getValue(): the value at the parents path and whether it exists.
func GetValue(array *phparray.Array, parents []any) (value any, keyExists bool) {
	var ref any = array
	for _, p := range parents {
		a, ok := ref.(*phparray.Array)
		if !ok || a == nil || !a.Has(p) {
			return nil, false
		}
		ref = a.Value(p)
	}
	return ref, true
}

// SetValue is NestedArray::setValue(): sets the value at the parents path, creating
// intermediate arrays. Without force, a non-array value on the path is an error ("Cannot
// create key "child" on non-array value.", PHP's \LogicException); with force it is replaced.
func SetValue(array *phparray.Array, parents []any, value any, force bool) error {
	if len(parents) == 0 {
		return fmt.Errorf("NestedArray::setValue() needs at least one parent key")
	}
	ref := array
	for i, p := range parents[:len(parents)-1] {
		next := ref.Value(p)
		child, ok := next.(*phparray.Array)
		if !ok {
			if next != nil && !force {
				return &nonArrayError{key: parents[i+1]}
			}
			child = phparray.New()
			ref.Set(p, child)
		}
		ref = child
	}
	ref.Set(parents[len(parents)-1], value)
	return nil
}

// nonArrayError is the LogicException setValue() throws.
type nonArrayError struct{ key any }

func (e *nonArrayError) Error() string {
	return `Cannot create key "` + fmt.Sprint(e.key) + `" on non-array value.`
}

// UnsetValue is NestedArray::unsetValue(); it reports whether the key existed.
func UnsetValue(array *phparray.Array, parents []any) (keyExisted bool) {
	if len(parents) == 0 {
		return false
	}
	ref, ok := GetValue(array, parents[:len(parents)-1])
	a, isArr := ref.(*phparray.Array)
	if !ok || !isArr || !a.Has(parents[len(parents)-1]) {
		return false
	}
	a.Delete(parents[len(parents)-1])
	return true
}

// KeyExists is NestedArray::keyExists().
func KeyExists(array *phparray.Array, parents []any) bool {
	_, ok := GetValue(array, parents)
	return ok
}

// MergeDeep is NestedArray::mergeDeep(): integer keys are renumbered (appended), string keys
// merged recursively, later values win.
func MergeDeep(arrays ...*phparray.Array) *phparray.Array { return MergeDeepArray(arrays, false) }

// MergeDeepArray is NestedArray::mergeDeepArray().
// Nested arrays in the result are copies, as PHP arrays are values.
func MergeDeepArray(arrays []*phparray.Array, preserveIntegerKeys bool) *phparray.Array {
	result := phparray.New()
	for _, array := range arrays {
		for k, v := range array.All() {
			if sub, ok := v.(*phparray.Array); ok {
				v = sub.Copy()
			}
			if _, isInt := k.(int64); isInt && !preserveIntegerKeys {
				result.Append(v)
				continue
			}
			existing, _ := result.Value(k).(*phparray.Array)
			if sub, ok := v.(*phparray.Array); ok && existing != nil {
				result.Set(k, MergeDeepArray([]*phparray.Array{existing, sub}, preserveIntegerKeys))
				continue
			}
			result.Set(k, v)
		}
	}
	return result
}

// Filter is NestedArray::filter(): recursively keeps the elements for which keep returns
// true; a nil keep is PHP's array_filter() default (truthy values). Nested arrays are
// tested first, then filtered themselves, as PHP's filter() does.
func Filter(array *phparray.Array, keep func(value any) bool) *phparray.Array {
	if keep == nil {
		keep = phparray.ToBool
	}
	out := phparray.New()
	for k, v := range array.All() {
		if !keep(v) {
			continue
		}
		if sub, ok := v.(*phparray.Array); ok {
			v = Filter(sub, keep)
		}
		out.Set(k, v)
	}
	return out
}

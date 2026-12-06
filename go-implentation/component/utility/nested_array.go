package utility

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// NestedArray is Drupal\Component\Utility\NestedArray: access to values deep inside nested
// PHP arrays (forms, render arrays). Nested arrays are *phparray.Array, so a value returned
// by GetValue that is itself an array is shared, like PHP's reference return.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// GetValue is NestedArray::getValue(): the value at the parents path and whether it exists.
func GetValue(array *phparray.Array, parents []any) (value any, keyExists bool) { return nil, false }

// SetValue is NestedArray::setValue(): sets the value at the parents path, creating
// intermediate arrays. Without force, a non-array value on the path is an error ("Cannot
// create key "child" on non-array value.", PHP's \LogicException); with force it is replaced.
func SetValue(array *phparray.Array, parents []any, value any, force bool) error { return nil }

// UnsetValue is NestedArray::unsetValue(); it reports whether the key existed.
func UnsetValue(array *phparray.Array, parents []any) (keyExisted bool) { return false }

// KeyExists is NestedArray::keyExists().
func KeyExists(array *phparray.Array, parents []any) bool { return false }

// MergeDeep is NestedArray::mergeDeep(): integer keys are renumbered (appended), string keys
// merged recursively, later values win.
func MergeDeep(arrays ...*phparray.Array) *phparray.Array { return nil }

// MergeDeepArray is NestedArray::mergeDeepArray().
func MergeDeepArray(arrays []*phparray.Array, preserveIntegerKeys bool) *phparray.Array {
	return nil
}

// Filter is NestedArray::filter(): recursively keeps the elements for which keep returns
// true; a nil keep is PHP's array_filter() default (truthy values). Nested arrays are
// filtered first, then tested themselves.
func Filter(array *phparray.Array, keep func(value any) bool) *phparray.Array { return nil }

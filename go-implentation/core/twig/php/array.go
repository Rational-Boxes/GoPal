// This file is part of the Go port of Twig.
//
// (c) Fabien Potencier
//
// For the full copyright and license information, please view the LICENSE
// file that was distributed with this source code.

package php

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Array is a PHP array: an ordered map whose keys are int64 or string. Arrays have value semantics in PHP; here
// they are pointers, so code that modifies an array it did not create must copy it first.
//
// Gopal fork: Array is Gopal's phparray.Array, so templates, render arrays, configuration and database rows share
// one PHP value model and no conversion happens at the template boundary. Each, First, Last and ShallowCopy are the
// methods the original Array had that phparray.Array does not.
type Array = phparray.Array

// NewArray returns an empty array.
func NewArray() *Array { return phparray.New() }

// NewList builds a list (keys 0..n-1) from values.
func NewList(values ...any) *Array {
	a := phparray.New()
	for _, v := range values {
		a.Append(Normalize(v))
	}
	return a
}

// NewMap builds an array from alternating key, value arguments.
func NewMap(kv ...any) *Array {
	a := NewArray()
	for i := 0; i+1 < len(kv); i += 2 {
		a.Set(kv[i], Normalize(kv[i+1]))
	}
	return a
}

// NormalizeKey converts a value to an array key as PHP does: decimal integer strings ("12", "-3", but not "012",
// "-0" or "1.5") become ints, bools become 0/1, floats truncate, null becomes "". A value that cannot be a key is
// returned unchanged.
func NormalizeKey(k any) any {
	if m, ok := k.(Markup); ok {
		k = m.S
	}
	if key, ok := phparray.NormalizeKey(k); ok {
		return key
	}
	return k
}

// Each calls f for each entry in order until f returns false.
func Each(a *Array, f func(k, v any) bool) {
	for k, v := range a.All() {
		if !f(k, v) {
			return
		}
	}
}

// ShallowCopy copies the entries of a, sharing nested arrays (the original fork's Array.Copy).
func ShallowCopy(a *Array) *Array {
	b := phparray.New()
	for k, v := range a.All() {
		b.Set(k, v)
	}
	return b
}

// First returns the first entry.
func First(a *Array) (key, value any, ok bool) {
	for k, v := range a.All() {
		return k, v, true
	}
	return nil, nil, false
}

// Last returns the last entry.
func Last(a *Array) (key, value any, ok bool) {
	for k, v := range a.All() {
		key, value, ok = k, v, true
	}
	return key, value, ok
}

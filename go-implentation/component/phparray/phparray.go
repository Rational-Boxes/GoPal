// Package phparray is PHP's array: an ordered map whose keys are int64 or string, with PHP's
// key normalisation and append rule. Gopal uses it wherever Drupal's behaviour depends on PHP
// array semantics: NestedArray, SortArray, render-array properties and configuration values
// (doc 01 §3 item 5, doc 06 §1).
//
// Semantics that differ from a Go map:
//   - insertion order is kept; setting an existing key keeps its position;
//   - keys are normalised as PHP does: "7" → 7, true → 1, nil → "", 1.9 → 1 ("07" and "-0"
//     stay strings);
//   - Append uses the next integer key: one more than the largest integer key ever used,
//     even a negative one (PHP >= 8.3), and deleting keys does not lower it; with no integer
//     key yet, 0.
//
// One deliberate difference: a PHP array is a value and is copied on assignment, while an
// *Array is shared. Use Copy (recursive) where PHP code relies on copy semantics.
package phparray

import (
	"fmt"
	"iter"
	"math"
	"strconv"
	"strings"
)

// Array is a PHP array. The zero value is an empty array ready to use.
type Array struct {
	entries []entry
	index   map[any]int // key → position in entries
	next    int64
	hasInt  bool // an integer key was ever set; until then Append uses 0
	deleted int
}

type entry struct {
	key  any
	val  any
	dead bool
}

// New returns an empty array.
func New() *Array { return &Array{} }

// Of builds an array from key/value pairs: Of("a", 1, "b", 2) is ['a' => 1, 'b' => 2].
// It panics on an odd number of arguments or an invalid key.
func Of(pairs ...any) *Array {
	if len(pairs)%2 != 0 {
		panic("phparray.Of: odd number of arguments")
	}
	a := New()
	for i := 0; i < len(pairs); i += 2 {
		a.Set(pairs[i], pairs[i+1])
	}
	return a
}

// List builds an array with keys 0..n-1.
func List(values ...any) *Array {
	a := New()
	for _, v := range values {
		a.Append(v)
	}
	return a
}

// NormalizeKey converts a key as PHP does. ok is false for keys PHP rejects (arrays, objects).
func NormalizeKey(k any) (key any, ok bool) {
	switch x := k.(type) {
	case int64:
		return x, true
	case int:
		return int64(x), true
	case int32:
		return int64(x), true
	case string:
		if n, isInt := decimalInt(x); isInt {
			return n, true
		}
		return x, true
	case bool:
		if x {
			return int64(1), true
		}
		return int64(0), true
	case nil:
		return "", true
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return int64(0), true
		}
		return int64(x), true
	}
	return nil, false
}

// decimalInt reports whether s is a canonical decimal integer ("12", "-3"; not "012", "-0",
// "+1", " 1"), which PHP stores as an integer key.
func decimalInt(s string) (int64, bool) {
	if s == "" || len(s) > 20 {
		return 0, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || strconv.FormatInt(n, 10) != s {
		return 0, false
	}
	return n, true
}

func mustKey(k any) any {
	key, ok := NormalizeKey(k)
	if !ok {
		panic(fmt.Sprintf("phparray: illegal offset type %T", k))
	}
	return key
}

// Len is count($array).
func (a *Array) Len() int {
	if a == nil {
		return 0
	}
	return len(a.entries) - a.deleted
}

// Get returns the value at key and whether the key exists (array_key_exists, so a nil value
// still exists).
func (a *Array) Get(key any) (any, bool) {
	if a == nil || a.index == nil {
		return nil, false
	}
	i, ok := a.index[mustKey(key)]
	if !ok {
		return nil, false
	}
	return a.entries[i].val, true
}

// Value returns the value at key, or nil.
func (a *Array) Value(key any) any {
	v, _ := a.Get(key)
	return v
}

// Has is array_key_exists().
func (a *Array) Has(key any) bool {
	_, ok := a.Get(key)
	return ok
}

// Set is $array[$key] = $value.
func (a *Array) Set(key, value any) {
	k := mustKey(key)
	if a.index == nil {
		a.index = map[any]int{}
	}
	if i, ok := a.index[k]; ok {
		a.entries[i].val = value
		return
	}
	a.index[k] = len(a.entries)
	a.entries = append(a.entries, entry{key: k, val: value})
	if n, isInt := k.(int64); isInt && (!a.hasInt || n >= a.next) {
		a.hasInt = true
		if n == math.MaxInt64 {
			a.next = n
		} else {
			a.next = n + 1
		}
	}
}

// Append is $array[] = $value. It returns the key used.
func (a *Array) Append(value any) int64 {
	k := a.next
	a.Set(k, value)
	return k
}

// NextIndex is the key the next Append will use.
func (a *Array) NextIndex() int64 { return a.next }

// Delete is unset($array[$key]). It reports whether the key existed.
func (a *Array) Delete(key any) bool {
	if a == nil || a.index == nil {
		return false
	}
	k := mustKey(key)
	i, ok := a.index[k]
	if !ok {
		return false
	}
	delete(a.index, k)
	a.entries[i] = entry{dead: true}
	a.deleted++
	if a.deleted > 16 && a.deleted*2 > len(a.entries) {
		a.compact()
	}
	return true
}

func (a *Array) compact() {
	live := a.entries[:0:0]
	for _, e := range a.entries {
		if !e.dead {
			a.index[e.key] = len(live)
			live = append(live, e)
		}
	}
	a.entries, a.deleted = live, 0
}

// All iterates over key/value pairs in order. The array may be modified during iteration;
// entries added during it are not visited.
func (a *Array) All() iter.Seq2[any, any] {
	return func(yield func(any, any) bool) {
		if a == nil {
			return
		}
		n := len(a.entries)
		for i := 0; i < n && i < len(a.entries); i++ {
			e := a.entries[i]
			if e.dead {
				continue
			}
			if !yield(e.key, e.val) {
				return
			}
		}
	}
}

// Keys is array_keys().
func (a *Array) Keys() []any {
	out := make([]any, 0, a.Len())
	for k := range a.All() {
		out = append(out, k)
	}
	return out
}

// Values is array_values() as a Go slice.
func (a *Array) Values() []any {
	out := make([]any, 0, a.Len())
	for _, v := range a.All() {
		out = append(out, v)
	}
	return out
}

// IsList is array_is_list(): keys are 0..n-1 in order.
func (a *Array) IsList() bool {
	i := int64(0)
	for k := range a.All() {
		if k != i {
			return false
		}
		i++
	}
	return true
}

// Copy returns a deep copy, nested arrays included (PHP's copy-on-assignment).
func (a *Array) Copy() *Array {
	if a == nil {
		return nil
	}
	out := &Array{}
	for k, v := range a.All() {
		if sub, ok := v.(*Array); ok {
			v = sub.Copy()
		}
		out.Set(k, v)
	}
	out.next, out.hasInt = a.next, a.hasInt
	return out
}

// Identical is PHP's === on arrays: the same key/value pairs in the same order, values
// identical (same type and value), recursively.
func (a *Array) Identical(other any) bool {
	b, ok := other.(*Array)
	if !ok || a.Len() != b.Len() {
		return false
	}
	bk, bv := b.Keys(), b.Values()
	i := 0
	for k, v := range a.All() {
		if k != bk[i] || !Identical(v, bv[i]) {
			return false
		}
		i++
	}
	return true
}

// Identical is PHP's === for values that may be arrays.
func Identical(x, y any) bool {
	if xa, ok := x.(*Array); ok {
		return xa.Identical(y)
	}
	if _, ok := y.(*Array); ok {
		return false
	}
	defer func() { recover() }() // uncomparable values are not identical
	return x == y
}

// String renders the array like PHP's var_export, for test failure messages.
func (a *Array) String() string {
	var b strings.Builder
	a.export(&b, "")
	return b.String()
}

func (a *Array) export(b *strings.Builder, indent string) {
	if a.Len() == 0 {
		b.WriteString("[]")
		return
	}
	b.WriteString("[\n")
	for k, v := range a.All() {
		b.WriteString(indent + "  ")
		writeScalar(b, k)
		b.WriteString(" => ")
		if sub, ok := v.(*Array); ok {
			sub.export(b, indent+"  ")
		} else {
			writeScalar(b, v)
		}
		b.WriteString(",\n")
	}
	b.WriteString(indent + "]")
}

func writeScalar(b *strings.Builder, v any) {
	switch x := v.(type) {
	case nil:
		b.WriteString("NULL")
	case string:
		b.WriteString("'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(x) + "'")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	default:
		fmt.Fprintf(b, "%v", x)
	}
}

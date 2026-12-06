// Package hook is Drupal\Core\Hook: hook implementation lists and their ordering
// operations, which the module handler applies when it combines several alter hooks.
package hook

import (
	"fmt"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ImplementationList is ImplementationList: a hook's listeners with the module of each, in
// order. Identifiers are the definitions the listeners were resolved from ("function" or
// "Class::method"); Go functions cannot be compared, the identifiers can.
type ImplementationList struct {
	Identifiers []string
	Listeners   []Listener
	Modules     []string
}

// Listener is a hook implementation as the module handler calls it. An alter listener
// receives (data, context1, context2), which it changes through pointers or reference
// types (a *phparray.Array).
type Listener func(args ...any) (any, error)

// ForModule is getForModule(): the module's listeners.
func (l *ImplementationList) ForModule(module string) []Listener {
	var out []Listener
	for i, m := range l.Modules {
		if m == module {
			out = append(out, l.Listeners[i])
		}
	}
	return out
}

// HasImplementations is hasImplementations().
func (l *ImplementationList) HasImplementations() bool { return len(l.Listeners) > 0 }

// HasImplementationsForModules is hasImplementationsForModules().
func (l *ImplementationList) HasImplementationsForModules(modules []string) bool {
	for _, m := range l.Modules {
		if slices.Contains(modules, m) {
			return true
		}
	}
	return false
}

// OrderOperation is OrderOperation: a rule that moves one implementation in a list of
// identifiers. moduleFinder is identifier => module, in list order.
type OrderOperation interface {
	Apply(identifiers []string, moduleFinder *OrderedMap) []string
	Identify() string
}

// OrderedMap is a string => string array in insertion order (PHP's $modules_by_identifier).
type OrderedMap struct {
	keys   []string
	values map[string]string
}

// NewOrderedMap returns an empty map.
func NewOrderedMap() *OrderedMap { return &OrderedMap{values: map[string]string{}} }

// Set is $m[$k] = $v.
func (m *OrderedMap) Set(k, v string) {
	if _, ok := m.values[k]; !ok {
		m.keys = append(m.keys, k)
	}
	m.values[k] = v
}

// Get is $m[$k] ?? "", ok.
func (m *OrderedMap) Get(k string) (string, bool) { v, ok := m.values[k]; return v, ok }

// Keys is array_keys($m).
func (m *OrderedMap) Keys() []string { return m.keys }

// FirstOrLast is FirstOrLast: the implementation goes first or last.
type FirstOrLast struct {
	Identifier string
	IsLast     bool
}

// Identify is identify().
func (o FirstOrLast) Identify() string { return o.Identifier }

// Apply is apply().
func (o FirstOrLast) Apply(ids []string, _ *OrderedMap) []string {
	i := slices.Index(ids, o.Identifier)
	if i < 0 {
		return ids
	}
	rest := slices.Delete(slices.Clone(ids), i, i+1)
	if o.IsLast {
		return append(rest, o.Identifier)
	}
	return append([]string{o.Identifier}, rest...)
}

// BeforeOrAfter is BeforeOrAfter: the implementation goes before or after those of other
// modules or other implementations, when it is not already.
type BeforeOrAfter struct {
	Identifier                string
	ModulesToOrderAgainst     []string
	IdentifiersToOrderAgainst []string
	IsAfter                   bool
}

// Identify is identify().
func (o BeforeOrAfter) Identify() string { return o.Identifier }

// Apply is apply().
func (o BeforeOrAfter) Apply(ids []string, moduleFinder *OrderedMap) []string {
	index := slices.Index(ids, o.Identifier)
	if index < 0 {
		return ids
	}
	against := slices.Clone(o.IdentifiersToOrderAgainst)
	if len(o.ModulesToOrderAgainst) > 0 {
		for _, id := range moduleFinder.Keys() { // array_keys(array_intersect($module_finder, …))
			if m, _ := moduleFinder.Get(id); slices.Contains(o.ModulesToOrderAgainst, m) {
				against = append(against, id)
			}
		}
	}
	var indices []int
	for i, id := range ids {
		if slices.Contains(against, id) {
			indices = append(indices, i)
		}
	}
	if len(indices) == 0 {
		return ids
	}
	out := slices.Clone(ids)
	if o.IsAfter {
		maxIndex := slices.Max(indices)
		if index >= maxIndex {
			return ids
		}
		out = slices.Insert(out, maxIndex+1, o.Identifier)
		return slices.Delete(out, index, index+1)
	}
	minIndex := slices.Min(indices)
	if index <= minIndex {
		return ids
	}
	out = slices.Delete(out, index, index+1)
	return slices.Insert(out, minIndex, o.Identifier)
}

// Unpack is OrderOperation::unpack(): [is_before_or_after, args], args keyed by the
// constructor's parameter names, as HookCollectorPass stores them.
func Unpack(packed *phparray.Array) (OrderOperation, error) {
	vals := packed.Values()
	if len(vals) != 2 {
		return nil, fmt.Errorf("hook: bad packed order operation")
	}
	args, _ := vals[1].(*phparray.Array)
	if args == nil {
		args = phparray.New()
	}
	str := func(k string) string { s, _ := args.Value(k).(string); return s }
	strs := func(k string) []string {
		var out []string
		if a, ok := args.Value(k).(*phparray.Array); ok {
			for _, v := range a.Values() {
				if s, ok := v.(string); ok {
					out = append(out, s)
				}
			}
		}
		return out
	}
	if phparray.ToBool(vals[0]) {
		return BeforeOrAfter{
			Identifier:                str("identifier"),
			ModulesToOrderAgainst:     strs("modulesToOrderAgainst"),
			IdentifiersToOrderAgainst: strs("identifiersToOrderAgainst"),
			IsAfter:                   phparray.ToBool(args.Value("isAfter")),
		}, nil
	}
	return FirstOrLast{Identifier: str("identifier"), IsLast: phparray.ToBool(args.Value("isLast"))}, nil
}

package query

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
)

// condition is one entry of ConditionBase::$conditions.
type condition struct {
	field    string
	group    *Condition
	value    any
	operator string
	langcode string
}

// Condition is Drupal\Core\Config\Entity\Query\Condition: a condition group evaluated in
// memory against configuration records.
type Condition struct {
	conjunction string
	conditions  []condition
}

// NewCondition is `new Condition($conjunction, $query)`.
func NewCondition(conjunction string) *Condition { return &Condition{conjunction: conjunction} }

// Conjunction is getConjunction().
func (c *Condition) Conjunction() string { return c.conjunction }

// Condition is condition() with a field; operator "" is NULL.
func (c *Condition) Condition(field string, value any, operator, langcode string) *Condition {
	c.conditions = append(c.conditions, condition{field: field, value: value, operator: operator, langcode: langcode})
	return c
}

// ConditionGroup is condition() with a condition group as the field.
func (c *Condition) ConditionGroup(g *Condition) *Condition {
	c.conditions = append(c.conditions, condition{group: g})
	return c
}

// Exists is exists().
func (c *Condition) Exists(field, langcode string) *Condition {
	return c.Condition(field, nil, "IS NOT NULL", langcode)
}

// NotExists is notExists().
func (c *Condition) NotExists(field, langcode string) *Condition {
	return c.Condition(field, nil, "IS NULL", langcode)
}

// Count is count().
func (c *Condition) Count() int { return len(c.conditions) }

func lower(v any) (any, error) {
	switch x := v.(type) {
	case *phparray.Array:
		return nil, fmt.Errorf("mb_strtolower(): Argument #1 ($string) must be of type string, array given")
	case bool:
		return x, nil
	}
	return strings.ToLower(phparray.ScalarString(v)), nil
}

// Compile is compile(): the records (name to data) the conditions match.
func (c *Condition) Compile(configs *phparray.Array) (*phparray.Array, error) {
	and := strings.ToUpper(c.conjunction) == "AND"
	var singles []condition
	var groups []*Condition
	for _, cond := range c.conditions {
		if cond.group != nil {
			groups = append(groups, cond.group)
			continue
		}
		if cond.operator == "" {
			if _, ok := cond.value.(*phparray.Array); ok {
				cond.operator = "IN"
			} else {
				cond.operator = "="
			}
		}
		if cond.operator != "IS NULL" && cond.operator != "IS NOT NULL" {
			if a, ok := cond.value.(*phparray.Array); ok {
				l := phparray.New()
				for k, v := range a.All() {
					lv, err := lower(v)
					if err != nil {
						return nil, err
					}
					l.Set(k, lv)
				}
				cond.value = l
			} else if _, isBool := cond.value.(bool); !isBool {
				cond.value, _ = lower(cond.value)
			}
		}
		singles = append(singles, cond)
	}
	ret := phparray.New()
	if len(singles) > 0 {
		for name, cfg := range configs.All() {
			data, _ := cfg.(*phparray.Array)
			if data == nil {
				data = phparray.New()
			}
			match := false
			for _, cond := range singles {
				m, err := matchArray(cond, data, strings.Split(cond.field, "."))
				if err != nil {
					return nil, err
				}
				match = m
				if and != match {
					break
				}
			}
			if match {
				ret.Set(name, cfg)
			}
		}
	} else if len(groups) == 0 || and {
		ret = configs.Copy()
	}
	for _, g := range groups {
		ge, err := g.Compile(configs)
		if err != nil {
			return nil, err
		}
		if and {
			out := phparray.New()
			for k, v := range ret.All() {
				if ge.Has(k) {
					out.Set(k, v)
				}
			}
			ret = out
		} else {
			for k, v := range ge.All() {
				if !ret.Has(k) {
					ret.Set(k, v)
				}
			}
		}
	}
	return ret, nil
}

// matchArray is matchArray().
func matchArray(cond condition, data *phparray.Array, needs []string) (bool, error) {
	parent, rest := needs[0], needs[1:]
	var candidates []any
	if parent == "*" {
		candidates = data.Keys()
	} else {
		candidates = []any{parent}
	}
	for _, key := range candidates {
		v := data.Value(key)
		if len(rest) > 0 {
			if a, ok := v.(*phparray.Array); ok {
				m, err := matchArray(cond, a, rest)
				if err != nil || m {
					return m, err
				}
			} else if cond.operator == "IS NULL" {
				return true, nil
			}
			continue
		}
		m, err := match(cond, v)
		if err != nil || m {
			return m, err
		}
	}
	return false, nil
}

// match is match().
func match(cond condition, value any) (bool, error) {
	if cond.operator == "IS NULL" || cond.operator == "IS NOT NULL" {
		return (cond.operator == "IS NOT NULL") == (value != nil), nil
	}
	if value == nil {
		return false, nil
	}
	value, err := lower(value)
	if err != nil {
		return false, err
	}
	cv := cond.value
	search := func() bool {
		if a, ok := cv.(*phparray.Array); ok {
			for _, e := range a.Values() {
				if phparray.LooseEqual(value, e) {
					return true
				}
			}
		}
		return false
	}
	str := func(v any) string { return phparray.ScalarString(v) }
	switch cond.operator {
	case "=":
		return phparray.LooseEqual(value, cv), nil
	case ">":
		return phparray.Compare(value, cv) > 0, nil
	case "<":
		return phparray.Compare(value, cv) < 0, nil
	case ">=":
		return phparray.Compare(value, cv) >= 0, nil
	case "<=":
		return phparray.Compare(value, cv) <= 0, nil
	case "<>":
		return !phparray.LooseEqual(value, cv), nil
	case "IN":
		return search(), nil
	case "NOT IN":
		return !search(), nil
	case "STARTS_WITH":
		return strings.HasPrefix(str(value), str(cv)), nil
	case "CONTAINS":
		return strings.Contains(str(value), str(cv)), nil
	case "ENDS_WITH":
		return strings.HasSuffix(str(value), str(cv)), nil
	}
	return false, coreentity.Errorf(ErrQuery, "Invalid condition operator.")
}

type sortSpec struct{ field, direction, langcode string }

// Query is Drupal\Core\Config\Entity\Query\Query (with the parts of QueryBase it uses).
// Pagers, query tags, metadata and alter hooks are not ported yet.
type Query struct {
	entityType      cfgentity.ConfigEntityTypeInterface
	condition       *Condition
	sorts           []sortSpec
	rangeStart      *int
	rangeLength     *int
	count           bool
	accessCheck     *bool
	configFactory   cfgentity.ConfigFactoryInterface
	keyValueFactory kv.Factory
}

var _ coreentity.QueryInterface = (*Query)(nil)

// NewQuery is `new Query($entity_type, $conjunction, $config_factory, $key_value_factory, $namespaces)`.
func NewQuery(entityType cfgentity.ConfigEntityTypeInterface, conjunction string, configFactory cfgentity.ConfigFactoryInterface, keyValueFactory kv.Factory) *Query {
	if conjunction == "" {
		conjunction = "AND"
	}
	return &Query{entityType: entityType, condition: NewCondition(conjunction), configFactory: configFactory, keyValueFactory: keyValueFactory}
}

// EntityTypeID is getEntityTypeId().
func (q *Query) EntityTypeID() string { return q.entityType.ID() }

// Condition is condition().
func (q *Query) Condition(field string, value any, operator, langcode string) coreentity.QueryInterface {
	q.condition.Condition(field, value, operator, langcode)
	return q
}

// ConditionGroup adds a condition group (condition() with a ConditionInterface field).
func (q *Query) ConditionGroup(g *Condition) *Query {
	q.condition.ConditionGroup(g)
	return q
}

// AndConditionGroup is andConditionGroup().
func (q *Query) AndConditionGroup() *Condition { return NewCondition("AND") }

// OrConditionGroup is orConditionGroup().
func (q *Query) OrConditionGroup() *Condition { return NewCondition("OR") }

// Exists is exists().
func (q *Query) Exists(field, langcode string) coreentity.QueryInterface {
	q.condition.Exists(field, langcode)
	return q
}

// NotExists is notExists().
func (q *Query) NotExists(field, langcode string) coreentity.QueryInterface {
	q.condition.NotExists(field, langcode)
	return q
}

// Range is range().
func (q *Query) Range(start, length *int) coreentity.QueryInterface {
	q.rangeStart, q.rangeLength = start, length
	return q
}

// Sort is sort(); direction "" is ASC.
func (q *Query) Sort(field, direction, langcode string) coreentity.QueryInterface {
	direction = strings.ToUpper(direction)
	if direction != "DESC" {
		direction = "ASC"
	}
	q.sorts = append(q.sorts, sortSpec{field, direction, langcode})
	return q
}

// Count is count().
func (q *Query) Count() coreentity.QueryInterface {
	q.count = true
	return q
}

// AccessCheck is accessCheck().
func (q *Query) AccessCheck(check bool) coreentity.QueryInterface {
	q.accessCheck = &check
	return q
}

// Execute is execute().
func (q *Query) Execute(ctx context.Context) (any, error) {
	configs, err := q.loadRecords(ctx)
	if err != nil {
		return nil, err
	}
	result, err := q.condition.Compile(configs)
	if err != nil {
		return nil, err
	}
	for _, s := range q.sorts {
		direction := 1
		if s.direction == "ASC" {
			direction = -1
		}
		props := strings.Split(s.field, ".")
		keys := result.Keys()
		cmp := func(a, b any) int {
			for _, p := range props {
				aa, _ := a.(*phparray.Array)
				ba, _ := b.(*phparray.Array)
				var av, bv any
				if aa != nil {
					av = aa.Value(p)
				}
				if ba != nil {
					bv = ba.Value(p)
				}
				if av != nil || bv != nil {
					a, b = av, bv
				}
			}
			if phparray.Compare(a, b) <= 0 {
				return direction
			}
			return -direction
		}
		sort.SliceStable(keys, func(i, j int) bool { return cmp(result.Value(keys[i]), result.Value(keys[j])) < 0 })
		sorted := phparray.New()
		for _, k := range keys {
			sorted.Set(k, result.Value(k))
		}
		result = sorted
	}
	if q.rangeStart != nil || q.rangeLength != nil {
		start := 0
		if q.rangeStart != nil {
			start = *q.rangeStart
		}
		sliced := phparray.New()
		i := 0
		for k, v := range result.All() {
			if i >= start && (q.rangeLength == nil || i < start+*q.rangeLength) {
				sliced.Set(k, v)
			}
			i++
		}
		result = sliced
	}
	if q.count {
		return int64(result.Len()), nil
	}
	out := phparray.New()
	for _, k := range result.Keys() {
		out.Set(k, phparray.ScalarString(k))
	}
	return out, nil
}

// loadRecords is loadRecords(): the records, narrowed by an ID or lookup key condition.
func (q *Query) loadRecords(ctx context.Context) (*phparray.Array, error) {
	cp, err := q.entityType.ConfigPrefix()
	if err != nil {
		return nil, err
	}
	prefix := cp + "."
	var names []string
	restricted := false
	var idCondition *condition
	idKey := q.entityType.Key("id")
	if strings.ToUpper(q.condition.conjunction) == "AND" {
		lookupKeys := q.entityType.LookupKeys()
		for i := range q.condition.conditions {
			cond := q.condition.conditions[i]
			if cond.group != nil {
				continue
			}
			op := cond.operator
			if op == "" {
				if _, ok := cond.value.(*phparray.Array); ok {
					op = "IN"
				} else {
					op = "="
				}
			}
			values := func() []any {
				if a, ok := cond.value.(*phparray.Array); ok {
					return a.Values()
				}
				if cond.value == nil {
					return []any{}
				}
				return []any{cond.value}
			}
			if op == "IN" || op == "=" {
				if cond.field == idKey {
					restricted = true
					for _, id := range values() {
						names = append(names, prefix+phparray.ScalarString(id))
					}
				} else if contains(lookupKeys, cond.field) {
					restricted = true
					var keys []string
					for _, v := range values() {
						keys = append(keys, cond.field+":"+phparray.ScalarString(v))
					}
					store := q.keyValueFactory.Get(ConfigLookupPrefix + q.entityType.ID())
					found, err := store.GetMultiple(ctx, keys)
					if err != nil {
						return nil, err
					}
					for _, k := range keys {
						if l, ok := found[k]; ok {
							names = append(names, stringList(l)...)
						}
					}
				}
			} else if idCondition == nil && cond.field == idKey {
				idCondition = &cond
			}
			if restricted {
				break
			}
		}
	}
	if !restricted {
		if names, err = q.configFactory.ListAll(ctx, prefix); err != nil {
			return nil, err
		}
	}
	if idCondition != nil && len(names) > 0 {
		value := phparray.ScalarString(idCondition.value)
		var keep func(string) bool
		switch idCondition.operator {
		case "<>":
			keep = func(id string) bool { return id != value }
		case "STARTS_WITH":
			keep = func(id string) bool { return strings.HasPrefix(id, value) }
		case "CONTAINS":
			keep = func(id string) bool { return strings.Contains(id, value) }
		case "ENDS_WITH":
			keep = func(id string) bool { return strings.HasSuffix(id, value) }
		}
		if keep != nil {
			var kept []string
			for _, n := range names {
				if keep(n[min(len(prefix), len(n)):]) {
					kept = append(kept, n)
				}
			}
			names = kept
		}
	}
	records := phparray.New()
	configs, err := q.configFactory.LoadMultiple(ctx, names)
	if err != nil {
		return nil, err
	}
	for _, c := range configs {
		n := c.Name()
		records.Set(n[min(len(prefix), len(n)):], c.Get(""))
	}
	return records, nil
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

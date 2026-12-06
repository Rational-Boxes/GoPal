package db

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ErrInvalidQuery is InvalidQueryException.
var ErrInvalidQuery = errors.New("invalid query")

type queryError struct {
	kind error
	msg  string
}

func (e *queryError) Error() string        { return e.msg }
func (e *queryError) Is(target error) bool { return target == e.kind }

func invalidQuery(format string, args ...any) error {
	return &queryError{ErrInvalidQuery, fmt.Sprintf(format, args...)}
}

// Placeholder is PlaceholderInterface: a query that numbers the placeholders of its
// conditions.
type Placeholder interface {
	// UniqueIdentifier is uniqueIdentifier(): it changes when a query is cloned, so cached
	// compilations are redone.
	UniqueIdentifier() string
	// NextPlaceholder is nextPlaceholder(): 0, 1, 2, …
	NextPlaceholder() int
}

// Operator is one entry of a condition operator map: how the operator is written and how
// its values are joined. The zero value of each field is PHP's default.
type Operator struct {
	// Operator is the SQL operator; "" means the condition's own operator.
	Operator                   string
	Prefix, Postfix, Delimiter string
	// NoValue is 'use_value' => FALSE: the operator takes no value (IS NULL).
	NoValue bool
}

// Escaper is the part of Connection a condition compiles with.
type Escaper interface {
	// EscapeField is escapeField().
	EscapeField(field string) string
	// MapConditionOperator is mapConditionOperator(): the driver's entry, or nil for the
	// generic one.
	MapConditionOperator(op string) *Operator
}

// Compilable is ConditionInterface as Condition compiles it: a condition group or a query
// whose SQL and arguments are known after Compile.
type Compilable interface {
	Compile(c Escaper, ph Placeholder) error
	// String is __toString(): "" until compiled.
	String() string
	// Arguments is arguments(): nil until compiled.
	Arguments() *phparray.Array
}

// SelectQuery marks a Compilable that is a SELECT (SelectInterface): it is wrapped in
// parentheses as a condition field or value.
type SelectQuery interface {
	Compilable
	IsSelect()
}

// conditionOperatorMap is Condition::$conditionOperatorMap.
var conditionOperatorMap = map[string]Operator{
	"BETWEEN":     {Delimiter: " AND "},
	"NOT BETWEEN": {Delimiter: " AND "},
	"IN":          {Delimiter: ", ", Prefix: "(", Postfix: ")"},
	"NOT IN":      {Delimiter: ", ", Prefix: "(", Postfix: ")"},
	"IS NULL":     {NoValue: true},
	"IS NOT NULL": {NoValue: true},
	"LIKE":        {Postfix: ` ESCAPE '\\'`},
	"NOT LIKE":    {Postfix: ` ESCAPE '\\'`},
	"EXISTS":      {},
	"NOT EXISTS":  {},
	"=":           {},
	"<":           {},
	">":           {},
	">=":          {},
	"<=":          {},
}

// ConditionItem is one entry of a condition group: a field (a string, or a Compilable
// group or subquery) compared with a value through an operator. Where() snippets have no
// operator (HasOperator false) and their arguments as the value.
type ConditionItem struct {
	Field       any
	Value       any
	Operator    string
	HasOperator bool
}

// Condition is Drupal\Core\Database\Query\Condition: an AND/OR group of conditions that
// compiles to SQL with :db_condition_placeholder_N placeholders. Its items are exported, as
// hook_query_alter() edits them.
type Condition struct {
	Conjunction string
	Items       []ConditionItem

	arguments     *phparray.Array
	changed       bool
	identifier    string
	hasIdentifier bool
	sql           string
}

var _ Compilable = (*Condition)(nil)

// NewCondition is `new Condition($conjunction)`.
func NewCondition(conjunction string) *Condition {
	return &Condition{Conjunction: conjunction, changed: true}
}

// Count is count(): the number of conditions.
func (c *Condition) Count() int { return len(c.Items) }

var scalarOnlyOperators = []string{"=", "<", ">", "<=", ">=", "IS NULL", "IS NOT NULL"}

// Condition is condition($field, $value, $operator): "" for operator is "=". A value list
// is []any or a PHP array (*phparray.Array, stored as the []any of its values); an empty
// list, or a list with an operator that takes one value, is ErrInvalidQuery.
func (c *Condition) Condition(field any, value any, operator string) (*Condition, error) {
	if operator == "" {
		operator = "="
	}
	if a, ok := value.(*phparray.Array); ok {
		value = a.Values()
		if value == nil {
			value = []any{}
		}
	}
	if list, ok := value.([]any); ok {
		if len(list) == 0 {
			return c, invalidQuery("Query condition '%s %s ()' cannot be empty.", fieldString(field), operator)
		}
		for _, op := range scalarOnlyOperators {
			if op != operator {
				continue
			}
			if len(list) > 1 {
				parts := make([]string, len(list))
				for i, v := range list {
					parts[i] = phpString(v)
				}
				return c, invalidQuery("Query condition '%s %s %s' must have an array compatible operator.", fieldString(field), operator, strings.Join(parts, ", "))
			}
			return c, invalidQuery("Calling Drupal\\Core\\Database\\Query\\Condition::condition() without an array compatible operator is not supported. See https://www.drupal.org/node/3350985")
		}
	}
	c.Items = append(c.Items, ConditionItem{Field: field, Value: value, Operator: operator, HasOperator: true})
	c.changed = true
	return c, nil
}

// Where is where($snippet, $args): raw SQL with its own placeholders.
func (c *Condition) Where(snippet string, args *phparray.Array) *Condition {
	if args == nil {
		args = phparray.New()
	}
	c.Items = append(c.Items, ConditionItem{Field: snippet, Value: args})
	c.changed = true
	return c
}

// IsNull is isNull().
func (c *Condition) IsNull(field any) *Condition {
	c.Condition(field, nil, "IS NULL") //nolint:errcheck // cannot fail without a list
	return c
}

// IsNotNull is isNotNull().
func (c *Condition) IsNotNull(field any) *Condition {
	c.Condition(field, nil, "IS NOT NULL") //nolint:errcheck
	return c
}

// Exists is exists().
func (c *Condition) Exists(q SelectQuery) *Condition {
	c.Condition("", q, "EXISTS") //nolint:errcheck
	return c
}

// NotExists is notExists().
func (c *Condition) NotExists(q SelectQuery) *Condition {
	c.Condition("", q, "NOT EXISTS") //nolint:errcheck
	return c
}

// AlwaysFalse is alwaysFalse().
func (c *Condition) AlwaysFalse() *Condition { return c.Where("1 = 0", nil) }

// Changed marks the group as changed, after its Items were edited directly (PHP's
// &conditions() hands out a reference; Go callers say so).
func (c *Condition) Changed() { c.changed = true }

// Arguments is arguments(): nil while the group has changed since it was compiled.
func (c *Condition) Arguments() *phparray.Array {
	if c.changed {
		return nil
	}
	return c.arguments
}

// Compiled is compiled().
func (c *Condition) Compiled() bool { return !c.changed }

// String is __toString(): "" until compiled.
func (c *Condition) String() string {
	if c.changed {
		return ""
	}
	return c.sql
}

// Compile is compile(): an operator with characters that could inject SQL is
// ErrInvalidQuery, and leaves the group unusable.
func (c *Condition) Compile(conn Escaper, ph Placeholder) error {
	if !c.changed && !(c.hasIdentifier && c.identifier != ph.UniqueIdentifier()) {
		return nil
	}
	c.identifier, c.hasIdentifier = ph.UniqueIdentifier(), true
	var fragments []string
	arguments := phparray.New()
	union := func(a *phparray.Array) {
		for _, k := range a.Keys() {
			if !arguments.Has(k) {
				arguments.Set(k, a.Value(k))
			}
		}
	}
	for _, item := range c.Items {
		var fieldFragment string
		ignoreOperator := false
		switch f := item.Field.(type) {
		case Compilable:
			if err := f.Compile(conn, ph); err != nil {
				return err
			}
			fieldFragment = f.String()
			if _, ok := f.(SelectQuery); ok {
				fieldFragment = "(" + fieldFragment + ")"
			}
			union(f.Arguments())
			ignoreOperator = item.HasOperator && item.Operator == "=" && item.Value == nil
		default:
			if !item.HasOperator {
				fieldFragment = "(" + fieldString(item.Field) + ")"
				if a, ok := item.Value.(*phparray.Array); ok {
					union(a)
				}
				ignoreOperator = true
			} else {
				fieldFragment = conn.EscapeField(fieldString(item.Field))
			}
		}
		var op Operator
		if ignoreOperator {
			op = Operator{NoValue: true}
		} else {
			if strings.Contains(strings.ToUpper(item.Operator), "UNION") || strings.ContainsAny(item.Operator, `[-'"();`) {
				c.changed = true
				c.arguments = phparray.New()
				c.sql = "( AND 1 = 0 )"
				return invalidQuery("Invalid characters in query operator: %s", item.Operator)
			}
			if m := conn.MapConditionOperator(item.Operator); m != nil {
				op = *m
			} else {
				op = genericOperator(item.Operator)
			}
			if op.Operator == "" {
				op.Operator = item.Operator
			}
		}
		valueFragment := ""
		if !op.NoValue {
			values, isList := item.Value.([]any)
			if !isList {
				if _, ok := item.Value.(SelectQuery); ok && (op.Operator == "IN" || op.Operator == "NOT IN") {
					op.Prefix, op.Postfix = "", ""
				}
				values = []any{item.Value}
			}
			parts := make([]string, 0, len(values))
			for _, v := range values {
				if q, ok := v.(SelectQuery); ok {
					if err := q.Compile(conn, ph); err != nil {
						return err
					}
					parts = append(parts, "("+q.String()+")")
					union(q.Arguments())
					continue
				}
				name := fmt.Sprintf(":db_condition_placeholder_%d", ph.NextPlaceholder())
				parts = append(parts, name)
				arguments.Set(name, v)
			}
			valueFragment = op.Prefix + strings.Join(parts, op.Delimiter) + op.Postfix
		}
		fragments = append(fragments, strings.TrimSpace(fieldFragment+" "+op.Operator+" "+valueFragment))
	}
	if len(fragments) > 1 {
		c.sql = "(" + strings.Join(fragments, ") "+c.Conjunction+" (") + ")"
	} else {
		c.sql = strings.Join(fragments, "")
	}
	c.arguments = arguments
	c.changed = false
	return nil
}

// genericOperator is Condition::mapConditionOperator(): the map's entry for the operator
// or, failing that, for its upper case (the operator is then upper-cased too).
func genericOperator(op string) Operator {
	if m, ok := conditionOperatorMap[op]; ok {
		if m.Operator == "" {
			m.Operator = op
		}
		return m
	}
	upper := strings.ToUpper(op)
	m := conditionOperatorMap[upper]
	if m.Operator == "" {
		m.Operator = upper
	}
	return m
}

// Clone is __clone(): a deep copy of nested groups and subqueries, to be compiled again.
func (c *Condition) Clone() *Condition {
	out := &Condition{Conjunction: c.Conjunction, changed: true, Items: make([]ConditionItem, len(c.Items))}
	for i, item := range c.Items {
		if g, ok := item.Field.(interface{ CloneCondition() Compilable }); ok {
			item.Field = g.CloneCondition()
		}
		if q, ok := item.Value.(interface{ CloneCondition() Compilable }); ok {
			item.Value = q.CloneCondition()
		}
		out.Items[i] = item
	}
	return out
}

// CloneCondition lets a parent group clone this one.
func (c *Condition) CloneCondition() Compilable { return c.Clone() }

// AndConditionGroup is andConditionGroup().
func (c *Condition) AndConditionGroup() *Condition { return NewCondition("AND") }

// OrConditionGroup is orConditionGroup().
func (c *Condition) OrConditionGroup() *Condition { return NewCondition("OR") }

func fieldString(f any) string {
	if s, ok := f.(string); ok {
		return s
	}
	if s, ok := f.(fmt.Stringer); ok {
		return s.String()
	}
	return phpString(f)
}

func phpString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		if x {
			return "1"
		}
		return ""
	case float64:
		return phparray.FloatString(x)
	}
	return fmt.Sprint(v)
}

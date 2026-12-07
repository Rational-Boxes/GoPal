package query

import (
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

type condition struct {
	// field is a field path (string), a *Condition or a *ConditionAggregate.
	field    any
	function string
	value    any
	operator string
	langcode string
}

// Condition is Drupal\Core\Entity\Query\Sql\Condition (and ConditionBase): a group of
// conditions joined by a conjunction.
type Condition struct {
	conjunction      string
	conditions       []condition
	query            *Query
	nestedInsideOr   bool
	tableIndexPrefix string
	sqlQuery         *db.Select
}

// Conjunction is getConjunction().
func (c *Condition) Conjunction() string { return c.conjunction }

// Count is count().
func (c *Condition) Count() int { return len(c.conditions) }

// Condition is condition(): operator "" is NULL (= or IN).
func (c *Condition) Condition(field string, value any, operator, langcode string) *Condition {
	c.conditions = append(c.conditions, condition{field: field, value: value, operator: operator, langcode: langcode})
	return c
}

// ConditionGroup adds a nested condition group.
func (c *Condition) ConditionGroup(g *Condition) *Condition {
	c.conditions = append(c.conditions, condition{field: g})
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

func (c *Condition) cloneFor(q *Query) *Condition {
	out := &Condition{conjunction: c.conjunction, query: q}
	for _, cond := range c.conditions {
		if g, ok := cond.field.(*Condition); ok {
			cond.field = g.cloneFor(q)
		}
		out.conditions = append(out.conditions, cond)
	}
	return out
}

// conditionContainer is what a condition compiles into: the select query or a database
// condition group.
type conditionContainer interface {
	condition(field, value any, operator string) error
	where(snippet string, args *phparray.Array)
	alwaysFalse()
	having(snippet string, args *phparray.Array)
	nextPlaceholder() int
}

type selectContainer struct{ q *db.Select }

func (s selectContainer) condition(field, value any, operator string) error {
	_, err := s.q.Condition(field, value, operator)
	return err
}
func (s selectContainer) where(snippet string, args *phparray.Array) { s.q.Where(snippet, args) }
func (s selectContainer) alwaysFalse()                               { s.q.AlwaysFalse() }
func (s selectContainer) having(snippet string, args *phparray.Array) {
	s.q.Having(snippet, args)
}
func (s selectContainer) nextPlaceholder() int { return s.q.NextPlaceholder() }

type groupContainer struct {
	c   *db.Condition
	sel *db.Select
}

func (g groupContainer) condition(field, value any, operator string) error {
	_, err := g.c.Condition(field, value, operator)
	return err
}
func (g groupContainer) where(snippet string, args *phparray.Array) { g.c.Where(snippet, args) }
func (g groupContainer) alwaysFalse()                               { g.c.AlwaysFalse() }
func (g groupContainer) having(snippet string, args *phparray.Array) {
	g.c.Where(snippet, args)
}
func (g groupContainer) nextPlaceholder() int { return g.sel.NextPlaceholder() }

// compile is compile().
func (c *Condition) compile(container conditionContainer, sqlQuery *db.Select) error {
	tables := c.query.Tables()
	for key, cond := range c.conditions {
		if g, ok := cond.field.(*Condition); ok {
			sqlCondition := db.NewCondition(g.conjunction)
			g.sqlQuery = sqlQuery
			if c.conjunction == "AND" {
				g.tableIndexPrefix = fmt.Sprintf("%s.%d", c.tableIndexPrefix, key)
			} else {
				g.tableIndexPrefix = c.tableIndexPrefix
			}
			g.nestedInsideOr = c.nestedInsideOr || strings.ToUpper(c.conjunction) == "OR"
			if err := g.compile(groupContainer{sqlCondition, sqlQuery}, sqlQuery); err != nil {
				return err
			}
			if err := container.condition(sqlCondition, nil, ""); err != nil {
				return err
			}
			continue
		}
		fieldName := cond.field.(string)
		typ := "INNER"
		if c.nestedInsideOr || strings.ToUpper(c.conjunction) == "OR" || cond.operator == "IS NULL" {
			typ = "LEFT"
		}
		if c.tableIndexPrefix != "" {
			typ += ":" + c.tableIndexPrefix
		}
		field, err := tables.AddField(fieldName, typ, cond.langcode)
		if err != nil {
			return err
		}
		if field == "" {
			// Tables::addField() returns 0 for a delta condition on a single-value field.
			if phparray.ToBool(cond.value) {
				container.alwaysFalse()
			}
			continue
		}
		if a, ok := cond.value.(*phparray.Array); ok {
			cond.value = phparray.List(a.Values()...)
		}
		tc := translated{field: field, value: cond.value, operator: cond.operator}
		TranslateCondition(&tc, sqlQuery, tables.IsFieldCaseSensitive(fieldName))
		if tc.where != "" {
			container.where(tc.where, tc.whereArgs)
		} else if err := container.condition(field, tc.value, tc.operator); err != nil {
			return err
		}
	}
	return nil
}

// translated is a condition being translated ($condition with 'real_field', 'where' and
// 'where_args').
type translated struct {
	field     string
	value     any
	operator  string
	where     string
	whereArgs *phparray.Array
}

// caseSensitivity is TRUE, FALSE or NULL (unknown) of Tables::isFieldCaseSensitive().
type caseSensitivity int

const (
	caseUnknown caseSensitivity = iota
	caseSensitive
	caseInsensitive
)

// TranslateCondition is the pgsql driver's Condition::translateCondition() with
// Sql\Condition::translateCondition(): case-insensitive conditions become LIKE (ILIKE on
// PostgreSQL) or LOWER() IN lists; STARTS_WITH, CONTAINS and ENDS_WITH become LIKE.
func TranslateCondition(c *translated, q *db.Select, cs caseSensitivity) {
	if a, ok := c.value.(*phparray.Array); ok {
		if cs == caseInsensitive && (c.operator == "IN" || c.operator == "NOT IN" || c.operator == "") {
			op := c.operator
			if op == "" {
				op = "IN"
			}
			where := "LOWER(" + q.EscapeField(c.field) + ") " + op + " ("
			args := phparray.New()
			prefix := strings.ReplaceAll(c.field, ".", "_")
			var parts []string
			for i, v := range a.Values() {
				id := fmt.Sprintf("%s%d", prefix, i)
				parts = append(parts, "LOWER(:"+id+")")
				args.Set(":"+id, v)
			}
			c.where = where + strings.Join(parts, ",") + ")"
			c.whereArgs = args
		}
		return
	}
	if c.operator == "" {
		c.operator = "="
	}
	switch c.operator {
	case "=":
		if cs == caseInsensitive {
			c.value = q.EscapeLike(phparray.ScalarString(c.value))
			c.operator = "LIKE"
		}
	case "<>":
		if cs == caseInsensitive {
			c.value = q.EscapeLike(phparray.ScalarString(c.value))
			c.operator = "NOT LIKE"
		}
	case "STARTS_WITH":
		c.operator = likeOperator(cs)
		c.value = q.EscapeLike(phparray.ScalarString(c.value)) + "%"
	case "CONTAINS":
		c.operator = likeOperator(cs)
		c.value = "%" + q.EscapeLike(phparray.ScalarString(c.value)) + "%"
	case "ENDS_WITH":
		c.operator = likeOperator(cs)
		c.value = "%" + q.EscapeLike(phparray.ScalarString(c.value))
	}
}

func likeOperator(cs caseSensitivity) string {
	if cs == caseSensitive {
		return "LIKE BINARY"
	}
	return "LIKE"
}

// ConditionAggregate is Drupal\Core\Entity\Query\Sql\ConditionAggregate: HAVING
// conditions on aggregate functions.
type ConditionAggregate struct {
	conjunction string
	conditions  []condition
	query       *Query
	sqlQuery    *db.Select
}

// Conjunction is getConjunction().
func (c *ConditionAggregate) Conjunction() string { return c.conjunction }

// Count is count().
func (c *ConditionAggregate) Count() int { return len(c.conditions) }

// Condition is condition().
func (c *ConditionAggregate) Condition(field, function string, value any, operator, langcode string) *ConditionAggregate {
	if operator == "" {
		operator = "="
	}
	c.conditions = append(c.conditions, condition{field: field, function: function, value: value, operator: operator, langcode: langcode})
	return c
}

// ConditionGroup adds a nested group.
func (c *ConditionAggregate) ConditionGroup(g *ConditionAggregate) *ConditionAggregate {
	c.conditions = append(c.conditions, condition{field: g})
	return c
}

// Exists is exists().
func (c *ConditionAggregate) Exists(field, function, langcode string) *ConditionAggregate {
	return c.Condition(field, function, nil, "IS NOT NULL", langcode)
}

// NotExists is notExists().
func (c *ConditionAggregate) NotExists(field, function, langcode string) *ConditionAggregate {
	return c.Condition(field, function, nil, "IS NULL", langcode)
}

func (c *ConditionAggregate) cloneFor(q *Query) *ConditionAggregate {
	out := &ConditionAggregate{conjunction: c.conjunction, query: q}
	for _, cond := range c.conditions {
		if g, ok := cond.field.(*ConditionAggregate); ok {
			cond.field = g.cloneFor(q)
		}
		out.conditions = append(out.conditions, cond)
	}
	return out
}

func (c *ConditionAggregate) compile(sqlQuery *db.Select) error {
	return c.compileInto(selectContainer{sqlQuery}, sqlQuery)
}

func (c *ConditionAggregate) compileInto(container conditionContainer, sqlQuery *db.Select) error {
	// Drupal creates a new Tables object here: the aggregate conditions get their own
	// joins.
	tables := newTables(c.query, sqlQuery)
	for _, cond := range c.conditions {
		if g, ok := cond.field.(*ConditionAggregate); ok {
			sqlCondition := db.NewCondition(g.conjunction)
			g.sqlQuery = sqlQuery
			if err := g.compileInto(groupContainer{sqlCondition, sqlQuery}, sqlQuery); err != nil {
				return err
			}
			if _, err := sqlQuery.Condition(sqlCondition, nil, ""); err != nil {
				return err
			}
			continue
		}
		fieldName := cond.field.(string)
		typ := "INNER"
		if strings.ToUpper(c.conjunction) == "OR" || cond.operator == "IS NULL" {
			typ = "LEFT"
		}
		field, err := tables.AddField(fieldName, typ, cond.langcode)
		if err != nil {
			return err
		}
		if a, ok := cond.value.(*phparray.Array); ok {
			cond.value = phparray.List(a.Values()...)
		}
		tc := translated{field: field, value: cond.value, operator: cond.operator}
		TranslateCondition(&tc, sqlQuery, tables.IsFieldCaseSensitive(fieldName))
		placeholder := fmt.Sprintf(":db_placeholder_%d", container.nextPlaceholder())
		escaped := "[" + strings.ReplaceAll(field, ".", "].[") + "]"
		op := tc.operator
		if dialect := sqlQuery.Dialect(); dialect != nil {
			if mapped := dialect.MapConditionOperator(op); mapped != nil && mapped.Operator != "" {
				op = mapped.Operator
			}
		}
		snippet := cond.function + "(" + escaped + ") " + op + " " + placeholder
		args := phparray.Of(placeholder, tc.value)
		if tc.value == nil && (op == "IS NULL" || op == "IS NOT NULL") {
			snippet = cond.function + "(" + escaped + ") " + op
			args = nil
		}
		container.having(snippet, args)
	}
	return nil
}

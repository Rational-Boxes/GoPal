package db_test

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// pgsqlEscaper is the pgsql driver's escapeField() (Connection's, with double quotes) and
// mapConditionOperator().
type pgsqlEscaper struct{}

func (pgsqlEscaper) EscapeField(field string) string {
	return `"` + strings.ReplaceAll(escapeFieldPattern.ReplaceAllString(field, ""), ".", `"."`) + `"`
}

func (pgsqlEscaper) MapConditionOperator(op string) *db.Operator {
	m := map[string]string{"LIKE": "ILIKE", "LIKE BINARY": "LIKE", "NOT LIKE": "NOT ILIKE", "REGEXP": "~*", "NOT REGEXP": "!~*"}
	if o, ok := m[op]; ok {
		return &db.Operator{Operator: o}
	}
	return nil
}

// jsonValue turns decoded JSON into the condition's values: arrays become []any.
func jsonArgs(v any) *phparray.Array {
	out := phparray.New()
	if m, ok := v.(map[string]any); ok {
		for k, x := range m {
			out.Set(k, x)
		}
	}
	return out
}

func buildCondition(c *db.Condition, ops []any) error {
	for _, raw := range ops {
		op := raw.([]any)
		switch op[0] {
		case "condition":
			if _, err := c.Condition(op[1], op[2], op[3].(string)); err != nil {
				return err
			}
		case "where":
			c.Where(op[1].(string), jsonArgs(op[2]))
		case "group":
			g := db.NewCondition(op[1].(string))
			if err := buildCondition(g, op[2].([]any)); err != nil {
				return err
			}
			if _, err := c.Condition(g, nil, ""); err != nil {
				return err
			}
		}
	}
	return nil
}

// plain turns a PHP array into what json_encode() makes of it.
func plain(v any) any {
	a, ok := v.(*phparray.Array)
	if !ok {
		if l, ok := v.([]any); ok {
			out := []any{}
			for _, x := range l {
				out = append(out, plain(x))
			}
			return out
		}
		return v
	}
	if a.Len() == 0 || a.IsList() {
		out := []any{}
		for _, x := range a.Values() {
			out = append(out, plain(x))
		}
		return out
	}
	out := map[string]any{}
	for _, k := range a.Keys() {
		out[k.(string)] = plain(a.Value(k))
	}
	return out
}

func viaJSON(v any) any {
	b, _ := json.Marshal(v)
	var x any
	_ = json.Unmarshal(b, &x)
	return x
}

// TestConditionPGSQLPHP replays testdata/condition_pgsql.json.
func TestConditionPGSQLPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/condition_pgsql.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases []struct {
			Ops    []any `json:"ops"`
			Result struct {
				SQL       *string `json:"sql"`
				Arguments any     `json:"arguments"`
				Count     int     `json:"count"`
				Error     string  `json:"error"`
			} `json:"result"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for i, c := range doc.Cases {
		cond := db.NewCondition("AND")
		err := buildCondition(cond, c.Ops)
		if err == nil {
			err = cond.Compile(pgsqlEscaper{}, &counterPlaceholder{})
		}
		if c.Result.Error != "" {
			if assert.ErrorIs(t, err, db.ErrInvalidQuery, i) {
				assert.Same(t, c.Result.Error, "InvalidQueryException: "+err.Error(), i)
			}
			continue
		}
		if !assert.NoError(t, err, i) {
			continue
		}
		assert.Same(t, *c.Result.SQL, cond.String(), i)
		assert.Same(t, c.Result.Count, cond.Count(), i)
		if got := viaJSON(plain(cond.Arguments())); !reflect.DeepEqual(c.Result.Arguments, got) {
			t.Errorf("case %d arguments: PHP %v, Go %v", i, c.Result.Arguments, got)
		}
	}
}

// postfixOnly maps LIKE to an entry without an operator, as a driver may.
type postfixOnly struct{ pgsqlEscaper }

func (postfixOnly) MapConditionOperator(op string) *db.Operator {
	if op == "LIKE" {
		return &db.Operator{Postfix: " X"}
	}
	return nil
}

// fixedPlaceholder numbers placeholders from start under a given identifier.
type fixedPlaceholder struct {
	id   string
	next int
}

func (f *fixedPlaceholder) UniqueIdentifier() string { return f.id }
func (f *fixedPlaceholder) NextPlaceholder() int     { n := f.next; f.next++; return n }

// TestConditionCompileBehaviour: a driver entry without an operator keeps the condition's
// operator, and a compiled group is compiled again only for another query.
func TestConditionCompileBehaviour(t *testing.T) {
	c := db.NewCondition("AND")
	_, _ = c.Condition("name", "x", "LIKE")
	assert.NoError(t, c.Compile(postfixOnly{}, &fixedPlaceholder{id: "q"}))
	assert.Same(t, `"name" LIKE :db_condition_placeholder_0 X`, c.String())

	c = db.NewCondition("AND")
	_, _ = c.Condition("a", 1, "")
	assert.NoError(t, c.Compile(pgsqlEscaper{}, &fixedPlaceholder{id: "q1"}))
	assert.Same(t, `"a" = :db_condition_placeholder_0`, c.String())
	assert.NoError(t, c.Compile(pgsqlEscaper{}, &fixedPlaceholder{id: "q1", next: 7}))
	assert.Same(t, `"a" = :db_condition_placeholder_0`, c.String(), "same query: kept")
	assert.NoError(t, c.Compile(pgsqlEscaper{}, &fixedPlaceholder{id: "q2", next: 7}))
	assert.Same(t, `"a" = :db_condition_placeholder_7`, c.String(), "cloned query: compiled again")
	_, _ = c.Condition("b", 2, "")
	assert.Same(t, "", c.String(), "changed: not compiled")
	assert.True(t, c.Arguments() == nil, "changed: no arguments")
}

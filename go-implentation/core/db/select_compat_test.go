package db_test

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// selectSpec is a query of testdata/select_pgsql.json: a table (a name, or a nested spec
// for a subquery), an alias and the operations applied to it.
type selectSpec struct {
	Table json.RawMessage `json:"table"`
	Alias *string         `json:"alias"`
	Ops   [][]any         `json:"ops"`
}

func str(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// specFrom turns a decoded JSON object back into a selectSpec.
func specFrom(v any) selectSpec {
	b, _ := json.Marshal(v)
	var s selectSpec
	_ = json.Unmarshal(b, &s)
	return s
}

// opValue is a condition value: {"sub": spec} is a subquery, a list is []any, whole
// numbers are ints.
func opValue(v any) any {
	switch x := v.(type) {
	case map[string]any:
		if s, ok := x["sub"]; ok {
			q, _ := buildSelect(specFrom(s))
			return q
		}
	case float64:
		if x == float64(int64(x)) {
			return int64(x)
		}
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = opValue(e)
		}
		return out
	}
	return v
}

func opArgs(v any) *phparray.Array {
	out := phparray.New()
	if m, ok := v.(map[string]any); ok {
		for k, x := range m {
			out.Set(k, opValue(x))
		}
	}
	return out
}

func buildSelect(spec selectSpec) (*db.Select, []string) {
	var table any
	var name string
	if json.Unmarshal(spec.Table, &name) == nil {
		table = name
	} else {
		var nested any
		_ = json.Unmarshal(spec.Table, &nested)
		table, _ = buildSelect(specFrom(nested))
	}
	alias := ""
	if spec.Alias != nil {
		alias = *spec.Alias
	}
	return applyOps(db.NewSelect(pgsql.Dialect{}, table, alias, nil), spec.Ops)
}

// applyOps applies a spec's operations to q: the query they end with (countQuery() and
// clone replace it) and the aliases the builder returned.
func applyOps(q *db.Select, ops [][]any) (*db.Select, []string) {
	var aliases []string
	for _, op := range ops {
		switch op[0] {
		case "fields":
			var fields []string
			for _, f := range op[2].([]any) {
				fields = append(fields, f.(string))
			}
			q.AddFields(op[1].(string), fields...)
		case "addField":
			if op[1] == nil {
				aliases = append(aliases, q.AddFieldNoTable(op[2].(string), str(op[3])))
			} else {
				aliases = append(aliases, q.AddField(op[1].(string), op[2].(string), str(op[3])))
			}
		case "addExpression":
			aliases = append(aliases, q.AddExpression(op[1].(string), str(op[2]), opArgs(op[3])))
		case "join":
			var cond any
			switch c := op[4].(type) {
			case string:
				cond = c
			case map[string]any:
				g := c["group"].([]any)
				group := db.NewCondition(g[0].(string))
				for _, raw := range g[1].([]any) {
					o := raw.([]any)
					if o[0] == "condition" {
						_, _ = group.Condition(o[1], opValue(o[2]), o[3].(string))
					} else {
						group.Where(o[1].(string), opArgs(o[2]))
					}
				}
				cond = group
			}
			aliases = append(aliases, q.AddJoin(op[1].(string), opValue(op[2]), str(op[3]), cond, opArgs(op[5])))
		case "condition":
			if _, err := q.Condition(op[1], opValue(op[2]), op[3].(string)); err != nil {
				panic(err)
			}
		case "where":
			q.Where(op[1].(string), opArgs(op[2]))
		case "isNull":
			q.IsNull(op[1])
		case "exists":
			sub, _ := buildSelect(specFrom(op[1]))
			q.Exists(sub)
		case "having":
			q.Having(op[1].(string), opArgs(op[2]))
		case "havingCondition":
			_, _ = q.HavingCondition(op[1], opValue(op[2]), op[3].(string))
		case "groupBy":
			q.GroupBy(op[1].(string))
		case "orderBy":
			q.OrderBy(op[1].(string), op[2].(string))
		case "orderRandom":
			q.OrderRandom()
		case "range":
			if op[1] == nil {
				q.ClearRange()
			} else {
				var length int64
				if op[2] != nil {
					length = int64(op[2].(float64))
				}
				q.SetRange(int64(op[1].(float64)), length)
			}
		case "distinct":
			q.Distinct(true)
		case "forUpdate":
			q.ForUpdate(true)
		case "comment":
			q.Comment(op[1].(string))
		case "addTag":
			q.AddTag(op[1].(string))
		case "union":
			sub, _ := buildSelect(specFrom(op[1]))
			q.AddUnion(sub, op[2].(string))
		case "count":
			q = q.CountQuery()
		case "clone":
			q = q.Clone()
		case "cloneModify":
			// Changes a clone and keeps the original.
			copySpec := selectSpec{Table: json.RawMessage(`"unused"`)}
			for _, o := range op[1].([]any) {
				copySpec.Ops = append(copySpec.Ops, o.([]any))
			}
			applyOps(q.Clone(), copySpec.Ops)
		default:
			panic("unknown op " + fmt.Sprint(op[0]))
		}
	}
	return q, aliases
}

// TestSelectPGSQLPHP replays testdata/select_pgsql.json.
func TestSelectPGSQLPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/select_pgsql.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases []struct {
			Query  selectSpec `json:"query"`
			Result struct {
				SQL       string   `json:"sql"`
				Arguments any      `json:"arguments"`
				Aliases   []string `json:"aliases"`
				Error     string   `json:"error"`
			} `json:"result"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for i, c := range doc.Cases {
		q, aliases := buildSelect(c.Query)
		sql, err := q.SQL()
		if c.Result.Error != "" {
			if assert.ErrorIs(t, err, db.ErrInvalidQuery, i) {
				assert.Same(t, c.Result.Error, "InvalidQueryException: "+err.Error(), i)
			}
			continue
		}
		if !assert.NoError(t, err, i) {
			continue
		}
		assert.Same(t, c.Result.SQL, sql, i)
		args, err := q.GetArguments(nil)
		assert.NoError(t, err, i)
		if got := viaJSON(plain(args)); !reflect.DeepEqual(c.Result.Arguments, got) {
			t.Errorf("case %d arguments: PHP %v, Go %v", i, c.Result.Arguments, got)
		}
		if aliases == nil {
			aliases = []string{}
		}
		assert.Same(t, fmt.Sprint(c.Result.Aliases), fmt.Sprint(aliases), i)
	}
}

// TestSelectBehaviour: what the PHP comparison cannot show.
func TestSelectBehaviour(t *testing.T) {
	// The alter hooks run once for a tagged query, with term_access implying
	// taxonomy_term_access, and for a tagged subquery when the SQL is built.
	var calls [][]string
	alter := func(hooks []string, q *db.Select) { calls = append(calls, hooks) }
	sub := db.NewSelect(pgsql.Dialect{}, "users", "u", nil)
	sub.AddTag("user_access")
	sub.Alter = alter
	q := db.NewSelect(pgsql.Dialect{}, sub, "", nil)
	_ = q.String()
	assert.Same(t, "[[query query_user_access]]", fmt.Sprint(calls))
	_ = q.String()
	assert.Same(t, 1, len(calls), "prepared once")

	calls = nil
	tagged := db.NewSelect(pgsql.Dialect{}, "taxonomy_term_data", "t", nil)
	tagged.Alter = alter
	tagged.AddTag("term_access")
	assert.True(t, tagged.PreExecute(nil))
	assert.Same(t, "[[query query_term_access query_taxonomy_term_access]]", fmt.Sprint(calls))

	// Without a driver Select, orderRandom() uses RAND() and keeps the alias raw.
	g := db.NewSelect(db.GenericDialect{}, "node", "n", nil)
	g.OrderRandom()
	assert.Same(t, "SELECT RAND() AS random_field\nFROM\n{node} n\nORDER BY random_field ASC", g.String())

	// A clone copies the condition groups.
	orig := db.NewSelect(pgsql.Dialect{}, "node", "n", nil)
	_, _ = orig.Condition("n.nid", 1, "")
	clone := orig.Clone()
	_, _ = clone.Condition("n.nid", 2, "")
	clone.HavingCondition("n.nid", 3, "")
	assert.Same(t, "SELECT \nFROM\n{node} \"n\"\nWHERE \"n\".\"nid\" = :db_condition_placeholder_0", orig.String())
}

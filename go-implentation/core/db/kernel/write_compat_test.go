package kernel_test

import (
	"context"
	"errors"
	"os"
	"regexp"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// writeErrorClasses names the Go errors by the short PHP exception class.
var writeErrorClasses = []struct {
	err   error
	class string
}{
	{db.ErrFieldsOverlap, "FieldsOverlapException"},
	{db.ErrNoFields, "NoFieldsException"},
	{db.ErrNoUniqueField, "NoUniqueFieldException"},
	{db.ErrInvalidMergeQuery, "InvalidMergeQueryException"},
	{db.ErrIntegrityConstraintViolation, "IntegrityConstraintViolationException"},
	{db.ErrDatabase, "DatabaseExceptionWrapper"},
}

func writeErrorClass(err error) string {
	for _, c := range writeErrorClasses {
		if errors.Is(err, c.err) {
			return c.class
		}
	}
	return "unknown"
}

// libpq adds "LINE n: …" and a caret under it to server errors; the Go client does not.
var lineExcerpt = regexp.MustCompile(`\nLINE \d+: [^\n]*\n *\^`)

// writeScenario replays the steps of one scenario as testdata/write_php.json's probe did.
type writeScenario struct {
	conn         *db.Connection
	ctx          context.Context
	transactions []*db.Transaction
}

func strs(v any) []string {
	a, _ := v.(*phparray.Array)
	if a == nil {
		return nil
	}
	var out []string
	for _, x := range a.Values() {
		out = append(out, phparray.ScalarString(x))
	}
	return out
}

func array(v any) *phparray.Array {
	a, _ := v.(*phparray.Array)
	return a
}

func (s *writeScenario) buildSelect(spec *phparray.Array) (*db.Select, error) {
	sel := s.conn.Select(phparray.ScalarString(spec.Value("table")), phparray.ScalarString(spec.Value("alias")), nil)
	alias := phparray.ScalarString(spec.Value("alias"))
	switch {
	case spec.Has("expression"):
		sel.AddExpression(phparray.ScalarString(spec.Value("expression")), "", array(spec.Value("args")))
	case spec.Has("fields"):
		sel.AddFields(alias, strs(spec.Value("fields"))...)
	default:
		sel.AddFields(alias)
	}
	for _, c := range array(spec.Value("conditions")).Values() {
		cond := array(c).Values()
		if _, err := sel.Condition(cond[0], cond[1], phparray.ScalarString(cond[2])); err != nil {
			return nil, err
		}
	}
	return sel, nil
}

func (s *writeScenario) conditions(c *db.Condition, step *phparray.Array) error {
	for _, item := range array(step.Value("conditions")).Values() {
		cond := array(item).Values()
		if _, err := c.Condition(cond[0], cond[1], phparray.ScalarString(cond[2])); err != nil {
			return err
		}
	}
	return nil
}

// expressions calls add for each [field, expression, arguments] of the step.
func (s *writeScenario) expressions(step *phparray.Array, add func(field string, expression any, args *phparray.Array)) error {
	for _, item := range array(step.Value("expressions")).Values() {
		e := array(item)
		expression := e.Value(int64(1))
		if spec := array(expression); spec != nil {
			sel, err := s.buildSelect(spec)
			if err != nil {
				return err
			}
			expression = sel
		}
		add(phparray.ScalarString(e.Value(int64(0))), expression, array(e.Value(int64(2))))
	}
	return nil
}

func (s *writeScenario) run(step *phparray.Array) (any, error) {
	ctx, conn := s.ctx, s.conn
	table := phparray.ScalarString(step.Value("table"))
	sql := phparray.ToBool(step.Value("sql"))
	switch step.Value("op") {
	case "insert":
		q := conn.Insert(table, nil)
		if step.Has("comment") {
			q.Comment(phparray.ScalarString(step.Value("comment")))
		}
		if step.Has("fields") {
			q.Fields(array(step.Value("fields")), nil)
		}
		for _, row := range array(step.Value("values")).Values() {
			q.Values(array(row))
		}
		if step.Has("defaults") {
			q.UseDefaults(strs(step.Value("defaults"))...)
		}
		if step.Has("from") {
			sel, err := s.buildSelect(array(step.Value("from")))
			if err != nil {
				return nil, err
			}
			q.From(sel)
		}
		if sql {
			return q.SQL(ctx)
		}
		return q.Execute(ctx)
	case "update":
		q := conn.Update(table, nil)
		if step.Has("fields") {
			q.Fields(array(step.Value("fields")))
		}
		if err := s.conditions(q.Condition, step); err != nil {
			return nil, err
		}
		if err := s.expressions(step, func(f string, e any, a *phparray.Array) { q.Expression(f, e, a) }); err != nil {
			return nil, err
		}
		if sql {
			str, err := q.SQL()
			if err != nil {
				return nil, err
			}
			args, err := q.Arguments()
			return []any{str, args}, err
		}
		return q.Execute(ctx)
	case "upsert":
		q := conn.Upsert(table, nil)
		if step.Has("key") {
			q.SetKey(strs(step.Value("key"))...)
		}
		if step.Has("fields") {
			q.Fields(array(step.Value("fields")), nil)
		}
		for _, row := range array(step.Value("values")).Values() {
			q.Values(array(row))
		}
		if step.Has("defaults") {
			q.UseDefaults(strs(step.Value("defaults"))...)
		}
		if sql {
			return q.SQL(ctx)
		}
		return q.Execute(ctx)
	case "merge":
		q := conn.Merge(table, nil)
		if step.Has("keys") {
			if _, err := q.Keys(array(step.Value("keys")), nil); err != nil {
				return nil, err
			}
		}
		if step.Has("fields") {
			q.Fields(array(step.Value("fields")), nil)
		}
		if step.Has("insertFields") {
			q.InsertFields(array(step.Value("insertFields")), nil)
		}
		if step.Has("updateFields") {
			q.UpdateFields(array(step.Value("updateFields")))
		}
		if err := s.expressions(step, func(f string, e any, a *phparray.Array) { q.Expression(f, e, a) }); err != nil {
			return nil, err
		}
		return q.Execute(ctx)
	case "delete":
		q := conn.Delete(table, nil)
		if err := s.conditions(q.Condition, step); err != nil {
			return nil, err
		}
		if sql {
			return q.SQL()
		}
		return q.Execute(ctx)
	case "truncate":
		q := conn.Truncate(table, nil)
		if sql {
			return q.SQL(ctx), nil
		}
		return q.Execute(ctx)
	case "start":
		_, tx, err := conn.StartTransaction(ctx, phparray.ScalarString(step.Value("name")))
		if err == nil {
			s.transactions = append(s.transactions, tx)
		}
		return nil, err
	case "commit", "rollback":
		tx := s.transactions[len(s.transactions)-1]
		s.transactions = s.transactions[:len(s.transactions)-1]
		var err error
		if step.Value("op") == "commit" {
			err = tx.CommitOrRelease()
		} else {
			err = tx.Rollback()
		}
		// The popped handle is a temporary: it is destructed at once.
		if cerr := tx.Close(); err == nil {
			err = cerr
		}
		return nil, err
	case "depth":
		return conn.TransactionManager(ctx).StackDepth(), nil
	case "rows":
		st, err := conn.Query(ctx, "SELECT * FROM {"+table+"} ORDER BY 1", nil, nil)
		if err != nil {
			return nil, err
		}
		mode := db.FetchAssociative
		return st.FetchAll(&mode, -1, nil)
	}
	panic("unknown step")
}

// TestWriteQueriesPHP replays testdata/write_php.json: Insert, Update, Upsert, Merge,
// Delete and Truncate run through Drupal's pgsql driver on the reference site (database
// drupal_test, prefix gopalwq_, every database_test table created afresh per scenario),
// with what each step returned or threw.
func TestWriteQueriesPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/write_php.json")
	if err != nil {
		t.Fatal(err)
	}
	v, err := phparray.DecodeJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	data := v.(*phparray.Array)
	scenarios, results := array(data.Value("scenarios")), array(data.Value("results"))
	tables := moduleSchema(t, "database_test")
	for _, name := range scenarios.Keys() {
		t.Run(phparray.ScalarString(name), func(t *testing.T) {
			opts := pgtest.Options(t)
			opts.Set("prefix", "gopalwq_")
			conn, err := pgsql.Open(context.Background(), opts)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(conn.Close)
			s := &writeScenario{conn: conn, ctx: conn.WithTransactionManager(context.Background())}
			for _, table := range tables.Keys() {
				if err := conn.Schema().CreateTable(s.ctx, phparray.ScalarString(table), array(tables.Value(table))); err != nil {
					t.Fatal(err)
				}
			}
			steps := array(scenarios.Value(name)).Values()
			want := array(results.Value(name)).Values()
			if !assert.Equal(t, len(want), len(steps), "results") {
				return
			}
			for i, step := range steps {
				got, err := s.run(array(step))
				w := array(want[i])
				label := testkit.PHPJSON(step)
				if w.Has("e") {
					if !assert.Error(t, err, "#", i, " ", label) {
						continue
					}
					assert.Equal(t, phparray.ScalarString(w.Value("e")), writeErrorClass(err), "#", i, " ", label, ": ", err)
					assert.Equal(t, lineExcerpt.ReplaceAllString(phparray.ScalarString(w.Value("m")), ""), err.Error(), "#", i, " ", label)
					continue
				}
				if !assert.NoError(t, err, "#", i, " ", label) {
					continue
				}
				assert.Equal(t, testkit.PHPJSON(w.Value("v")), testkit.PHPJSON(got), "#", i, " ", label)
			}
			for i := len(s.transactions) - 1; i >= 0; i-- {
				assert.NoError(t, s.transactions[i].Close())
			}
		})
	}
}

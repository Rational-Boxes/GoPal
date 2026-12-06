package pgsql_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// The database_test module's tables, and the table executeDDLStatement() creates.
var (
	txTestSpec = phparray.Of(
		"fields", phparray.Of(
			"id", phparray.Of("type", "serial", "unsigned", true, "not null", true),
			"name", phparray.Of("type", "varchar_ascii", "length", int64(255), "not null", true, "default", "", "binary", true),
			"age", phparray.Of("type", "int", "unsigned", true, "not null", true, "default", int64(0)),
			"job", phparray.Of("type", "varchar", "length", int64(255), "not null", true, "default", "Undefined"),
		),
		"primary key", phparray.List("id"),
		"unique keys", phparray.Of("name", phparray.List("name")),
		"indexes", phparray.Of("ages", phparray.List("age")),
	)
	txPeopleSpec = phparray.Of(
		"fields", phparray.Of(
			"name", phparray.Of("type", "varchar", "length", int64(255), "not null", true, "default", ""),
			"age", phparray.Of("type", "int", "unsigned", true, "not null", true, "default", int64(0)),
			"job", phparray.Of("type", "varchar_ascii", "length", int64(255), "not null", true, "default", ""),
		),
		"primary key", phparray.List("job"),
		"unique keys", phparray.Of("name", phparray.List("name")),
		"indexes", phparray.Of("ages", phparray.List("age")),
	)
	txDDLSpec = phparray.Of(
		"fields", phparray.Of("id", phparray.Of("type", "serial", "unsigned", true, "not null", true)),
		"primary key", phparray.List("id"),
	)
)

// txErrorClasses names the Go errors by the short PHP exception class.
var txErrorClasses = []struct {
	err   error
	class string
}{
	{db.ErrTransactionOutOfOrder, "TransactionOutOfOrderException"},
	{db.ErrTransactionNameNonUnique, "TransactionNameNonUniqueException"},
	{db.ErrTransactionCommitFailed, "TransactionCommitFailedException"},
	{db.ErrNoActiveTransaction, "LogicException"},
	{db.ErrIntegrityConstraintViolation, "IntegrityConstraintViolationException"},
	{db.ErrSchemaObjectExists, "SchemaObjectExistsException"},
	{db.ErrSchemaObjectDoesNotExist, "SchemaObjectDoesNotExistException"},
	{db.ErrDatabase, "DatabaseExceptionWrapper"},
}

func txErrorClass(err error) string {
	for _, c := range txErrorClasses {
		if errors.Is(err, c.err) {
			return c.class
		}
	}
	return "unknown: " + err.Error()
}

var transactionStates = map[db.TransactionState]string{
	db.TransactionActive: "Active", db.TransactionRolledBack: "RolledBack",
	db.TransactionRollbackFailed: "RollbackFailed", db.TransactionCommitted: "Committed",
	db.TransactionCommitFailed: "CommitFailed", db.TransactionVoided: "Voided",
}

// txScenario replays one scenario on its own connection, as the PHP probe does.
type txScenario struct {
	conn     *db.Connection
	schema   *pgsql.Schema
	ctx      context.Context
	vars     map[string]*db.Transaction
	order    []string
	action   any
	warnings []string
}

func (s *txScenario) insert(ctx context.Context, name string) error {
	// Insert queries are not ported yet: pgsql's Insert statement, written out.
	_, err := s.conn.Query(ctx, `INSERT INTO {test} ("name") VALUES (:db_insert_placeholder_0) RETURNING id`, phparray.Of(":db_insert_placeholder_0", name), nil)
	return err
}

func (s *txScenario) fetchField(sql string, args *phparray.Array) (any, error) {
	st, err := s.conn.Query(s.ctx, sql, args, nil)
	if err != nil {
		return nil, err
	}
	v, ok, err := st.FetchField(0)
	if !ok {
		return false, err
	}
	return v, err
}

func (s *txScenario) run(op []any) (any, error) {
	ctx := s.ctx
	str := func(i int) string { return phparray.ScalarString(op[i]) }
	m := s.conn.TransactionManager(ctx)
	switch op[0] {
	case "start":
		_, t, err := s.conn.StartTransaction(ctx, str(2))
		if err != nil {
			return nil, err
		}
		if _, ok := s.vars[str(1)]; !ok {
			s.order = append(s.order, str(1))
		} else if old := s.vars[str(1)]; old != nil {
			// PHP's assignment destructs the handle it replaces.
			defer func() { _ = old.Close() }()
		}
		s.vars[str(1)] = t
		return t.Name(), nil
	case "commit":
		return nil, s.vars[str(1)].CommitOrRelease()
	case "rollback":
		return nil, s.vars[str(1)].Rollback()
	case "unset":
		t, ok := s.vars[str(1)]
		if !ok {
			return nil, nil
		}
		delete(s.vars, str(1))
		return nil, t.Close()
	case "insert":
		return nil, s.insert(ctx, str(1))
	case "present":
		v, err := s.fetchField("SELECT 1 FROM {test} WHERE [name] = :name", phparray.Of(":name", str(1)))
		return phparray.ToBool(v), err
	case "query":
		args, _ := op[2].(*phparray.Array)
		return s.fetchField(str(1), args)
	case "in":
		return s.conn.InTransaction(ctx), nil
	case "depth":
		return m.StackDepth(), nil
	case "state":
		return transactionStates[m.State()], nil
	case "dump":
		return m.DumpStackItemsAsString(), nil
	case "ddl":
		return nil, s.schema.CreateTable(ctx, str(1), txDDLSpec)
	case "dropTable":
		return s.schema.DropTable(ctx, str(1))
	case "exists":
		return s.schema.TableExists(ctx, str(1), true)
	case "installTest":
		return nil, s.schema.CreateTable(ctx, "test", txTestSpec)
	case "truncate":
		sql := "TRUNCATE {test} "
		if s.conn.InTransaction(ctx) {
			sql = "DELETE FROM {test}"
		}
		s.action = nil
		_, err := s.conn.Query(ctx, sql, nil, nil)
		return nil, err
	case "callback":
		return nil, m.AddPostTransactionCallback(func(ctx context.Context, success bool) {
			action := "rtcRollback"
			if success {
				action = "rtcCommit"
			}
			s.action = action
			if err := s.insert(ctx, action); err != nil {
				panic(err)
			}
		})
	case "action":
		return s.action, nil
	case "commitAll":
		return nil, m.CommitAll(ctx)
	}
	panic("unknown op")
}

var transactionID = regexp.MustCompile(`[0-9a-f]{24}`)

// TestTransactionPHP replays testdata/transaction_php.json: the scenarios of Drupal's
// DriverSpecificTransactionTestBase, and a few more, run through Drupal's pgsql
// transaction manager on the reference site (database drupal_test, prefix gopaltx_).
func TestTransactionPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/transaction_php.json")
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Scenarios map[string]json.RawMessage
		Results   map[string][]map[string]any
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	for name, rawOps := range data.Scenarios {
		t.Run(name, func(t *testing.T) {
			v, err := decode(json.NewDecoder(strings.NewReader(string(rawOps))))
			if err != nil {
				t.Fatal(err)
			}
			opts := pgtest.Options(t)
			opts.Set("prefix", "gopaltx_")
			conn, err := pgsql.Open(context.Background(), opts)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(conn.Close)
			s := &txScenario{conn: conn, schema: conn.Schema().(*pgsql.Schema), vars: map[string]*db.Transaction{}}
			s.ctx = conn.WithTransactionManager(context.Background())
			s.conn.TransactionManager(s.ctx).Warn = func(msg string) { s.warnings = append(s.warnings, msg) }
			for _, spec := range []struct {
				name string
				spec *phparray.Array
			}{{"test", txTestSpec}, {"test_people", txPeopleSpec}} {
				if err := s.schema.CreateTable(s.ctx, spec.name, spec.spec); err != nil {
					t.Fatal(err)
				}
			}
			var log []map[string]any
			for _, o := range v.(*phparray.Array).Values() {
				op := o.(*phparray.Array).Values()
				s.warnings = nil
				result, err := s.run(op)
				entry := map[string]any{}
				if err != nil {
					entry["e"] = txErrorClass(err)
					entry["m"] = err.Error()
				} else {
					entry["v"] = result
				}
				if len(s.warnings) > 0 {
					entry["w"] = s.warnings
				}
				log = append(log, entry)
			}
			for i := len(s.order) - 1; i >= 0; i-- {
				if tr, ok := s.vars[s.order[i]]; ok {
					delete(s.vars, s.order[i])
					assert.NoError(t, tr.Close(), "end: unset ", s.order[i])
				}
			}
			log = append(log, map[string]any{"v": s.conn.TransactionManager(s.ctx).StackDepth()})
			// Number the transaction ids in order of appearance, as the probe did.
			encoded, _ := json.Marshal(log)
			ids := map[string]string{}
			normalized := transactionID.ReplaceAllStringFunc(string(encoded), func(id string) string {
				if _, ok := ids[id]; !ok {
					ids[id] = "#" + phparray.ScalarString(int64(len(ids)+1))
				}
				return ids[id]
			})
			var got []map[string]any
			if err := json.Unmarshal([]byte(normalized), &got); err != nil {
				t.Fatal(err)
			}
			want := data.Results[name]
			if !assert.Equal(t, len(want), len(got), "entries") {
				return
			}
			for i, w := range want {
				g := got[i]
				label := phpJSON(w["op"])
				if m, ok := w["m"].(string); ok {
					// pgsql's Insert binds its values itself: PHP prints no arguments.
					wm := lineExcerpt.ReplaceAllString(m, "")
					gm, _ := g["m"].(string)
					if strings.Contains(gm, "RETURNING id; Array") {
						wm, gm = strings.SplitN(wm, "; Array", 2)[0], strings.SplitN(gm, "; Array", 2)[0]
					}
					assert.Equal(t, w["e"], g["e"], "#", i, " ", label)
					assert.Equal(t, wm, gm, "#", i, " ", label)
				} else {
					assert.Equal(t, phpJSON(nil), phpJSON(g["e"]), "#", i, " exception ", label, " ", g["m"])
					assert.Equal(t, phpJSON(w["v"]), phpJSON(g["v"]), "#", i, " ", label)
				}
				assert.Equal(t, phpJSON(w["w"]), phpJSON(g["w"]), "#", i, " warnings ", label)
			}
		})
	}
}

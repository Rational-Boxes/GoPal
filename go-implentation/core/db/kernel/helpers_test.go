package kernel_test

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// arr is a PHP array literal: key, value, key, value, …
func arr(kv ...any) *phparray.Array { return phparray.Of(kv...) }

// list is a PHP list literal.
func list(v ...any) *phparray.Array { return phparray.List(v...) }

// currentT is the running test, set by KernelTestBase_setUp: must fails it.
var currentT *testing.T

// must returns v, and fails the running test on err, as an uncaught PHP exception would.
func must[T any](v T, err error) T {
	if err != nil {
		if currentT == nil {
			panic(err)
		}
		currentT.Helper()
		currentT.Fatal(err)
	}
	return v
}

// query is $this->connection->query($sql, $args).
func query(t *testing.T, sql string, args *phparray.Array) *db.Statement {
	t.Helper()
	return must(connection.Query(ctx, sql, args, nil))
}

// fetchField is query($sql, $args)->fetchField(): FALSE when there is no row.
func fetchField(t *testing.T, sql string, args *phparray.Array) any {
	t.Helper()
	v, ok, err := query(t, sql, args).FetchField(0)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		return false
	}
	return v
}

// moduleSchema is $module_handler->invoke($module, 'schema'), dumped from the reference
// site to testdata/<module>_schema.json.
func moduleSchema(t *testing.T, module string) *phparray.Array {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + module + "_schema.json")
	if err != nil {
		t.Fatal(err)
	}
	v, err := phparray.DecodeJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	return v.(*phparray.Array)
}

// installSchema is KernelTestBase::installSchema($module, $tables).
func installSchema(t *testing.T, module string, tables ...string) {
	t.Helper()
	spec := moduleSchema(t, module)
	for _, table := range tables {
		s, _ := spec.Value(table).(*phparray.Array)
		if s == nil || s.Len() == 0 {
			t.Fatalf("%s module does not define a schema for table '%s'.", module, table)
		}
		if err := connection.Schema().CreateTable(ctx, table, s); err != nil {
			t.Fatal(err)
		}
	}
}

// countRows is select($table)->countQuery()->execute()->fetchField().
func countRows(t *testing.T, table string) any {
	t.Helper()
	v, _, err := must(connection.Select(table, "", nil).CountQuery().Execute(ctx)).FetchField(0)
	return must(v, err)
}

// fetchRow is query($sql, $args)->fetch() (FETCH_OBJ): the row's columns by name, nil
// when there is no row.
func fetchRow(t *testing.T, sql string, args *phparray.Array) *phparray.Array {
	t.Helper()
	row, ok, err := query(t, sql, args).Fetch(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		return nil
	}
	return row.(*phparray.Array)
}

// fetchAssoc is query($sql, $args)->fetchAssoc(): nil when there is no row.
func fetchAssoc(t *testing.T, sql string, args *phparray.Array) *phparray.Array {
	t.Helper()
	row, _, err := query(t, sql, args).FetchAssoc()
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// assertEquals is assertEquals() for PHP values: PHP's ==.
func assertEquals(t *testing.T, want, got any, msg ...any) bool {
	t.Helper()
	if !phparray.LooseEqual(want, got) {
		t.Errorf("assertEquals failed %v\n want: %#v\n  got: %#v", msg, want, got)
		return false
	}
	return true
}

// prop is $record->$name for an Object row (nil when the row has no such column).
func prop(record any, name string) any {
	row, _ := record.(*phparray.Array)
	if row == nil {
		return nil
	}
	return row.Value(name)
}

// execute is $query->execute() for a Select.
func execute(t *testing.T, q interface {
	Execute(context.Context) (*db.Statement, error)
}) *db.Statement {
	t.Helper()
	st, err := q.Execute(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st == nil {
		t.Fatal("execute() returned NULL")
	}
	return st
}

// rows is foreach ($statement as $record): the rows fetched.
func rows(t *testing.T, st *db.Statement) []any {
	t.Helper()
	var out []any
	if err := st.Each(func(_ int, row any) bool { out = append(out, row); return true }); err != nil {
		t.Fatal(err)
	}
	return out
}

// fetchAll is $statement->fetchAll() in the statement's fetch mode.
func fetchAll(t *testing.T, st *db.Statement) []any {
	t.Helper()
	return must(st.FetchAll(nil, -1, nil))
}

// fetchCol is $statement->fetchCol().
func fetchCol(t *testing.T, st *db.Statement) []any {
	t.Helper()
	return must(st.FetchCol(0))
}

// fetchFieldOf is $statement->fetchField(): FALSE when there is no row.
func fetchFieldOf(t *testing.T, st *db.Statement) any {
	t.Helper()
	v, ok, err := st.FetchField(0)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		return false
	}
	return v
}

// fetchObject is $statement->fetchObject(): FALSE when there is no row.
func fetchObject(t *testing.T, st *db.Statement) any {
	t.Helper()
	v, ok, err := st.FetchObject(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		return false
	}
	return v
}

// fetch is $statement->fetch(): FALSE when there is no row.
func fetch(t *testing.T, st *db.Statement) any {
	t.Helper()
	v, ok, err := st.Fetch(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		return false
	}
	return v
}

// isObject is assertIsObject() for a fetched row: Object rows are ordered arrays, as Go
// has no stdClass.
func isObject(record any) bool {
	_, ok := record.(*phparray.Array)
	return ok
}

// assertEqualsCanonicalizing is assertEqualsCanonicalizing(): the lists are compared
// sorted.
func assertEqualsCanonicalizing(t *testing.T, want, got []any, msg ...any) bool {
	t.Helper()
	w, g := slices.Clone(want), slices.Clone(got)
	slices.SortFunc(w, phparray.Compare)
	slices.SortFunc(g, phparray.Compare)
	return assertEquals(t, phparray.List(w...), phparray.List(g...), msg...)
}

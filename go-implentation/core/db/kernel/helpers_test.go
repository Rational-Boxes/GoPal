package kernel_test

import (
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// arr is a PHP array literal: key, value, key, value, …
func arr(kv ...any) *phparray.Array { return phparray.Of(kv...) }

// list is a PHP list literal.
func list(v ...any) *phparray.Array { return phparray.List(v...) }

// must returns v, and fails the test by panicking on err, as an uncaught PHP exception
// would.
func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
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

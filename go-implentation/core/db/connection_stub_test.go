package db_test

import (
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// stubNamespace is the namespace of Drupal's test StubConnection.
const stubNamespace = `Drupal\Tests\Core\Database\Stub`

// stubDriver is the driver half of StubConnection: no identifier quotes unless given.
type stubDriver struct{ db.GenericDialect }

func (d stubDriver) Quotes() db.Identifiers { return d.Identifiers }
func (stubDriver) Name() string             { return "stub" }
func (stubDriver) DatabaseType() string     { return "stub" }
func (stubDriver) Namespace() string        { return stubNamespace }

// newStubConnection is `new StubConnection($mock_pdo, $options)`.
func newStubConnection(options *phparray.Array) *db.Connection {
	return db.NewConnection(stubDriver{}, options)
}

// registerStubDriverClasses registers the classes PHP's autoloader finds in the test's
// driver namespaces: the stub's own and the core_fake fixture drivers.
func registerStubDriverClasses(t *testing.T) {
	fake := `Drupal\core_fake\Driver\Database\CoreFakeWithAllCustomClasses`
	db.RegisterDriverClass(stubNamespace, "Select", "StubCondition", "StubConnection", "StubPDO", "StubSchema", "StubUpsert", `Driver\Schema`)
	db.RegisterDriverClass(`Drupal\core_fake\Driver\Database\CoreFake`, "Connection", `Install\Tasks`)
	db.RegisterDriverClass(fake, "Condition", "Connection", "Delete", "ExceptionHandler", "Insert", `Install\Tasks`, "Merge",
		"PagerSelectExtender", "Schema", "SearchQuery", "Select", "TableSortExtender", "Transaction", "Truncate",
		"Update", "Upsert", "ViewsSearchQuery")
	t.Cleanup(func() {
		db.UnregisterDriverClasses(stubNamespace)
		db.UnregisterDriverClasses(`Drupal\core_fake\Driver\Database\CoreFake`)
		db.UnregisterDriverClasses(fake)
	})
}

// pdoConstants are the PDO fetch constants the providers name.
var pdoConstants = map[string]int{
	"FETCH_DEFAULT": db.PDOFetchDefault, "FETCH_LAZY": db.PDOFetchLazy, "FETCH_ASSOC": db.PDOFetchAssoc,
	"FETCH_NUM": db.PDOFetchNum, "FETCH_BOTH": db.PDOFetchBoth, "FETCH_OBJ": db.PDOFetchObj,
	"FETCH_BOUND": db.PDOFetchBound, "FETCH_COLUMN": db.PDOFetchColumn, "FETCH_CLASS": db.PDOFetchClass,
	"FETCH_INTO": db.PDOFetchInto, "FETCH_FUNC": db.PDOFetchFunc, "FETCH_NAMED": db.PDOFetchNamed,
	"FETCH_KEY_PAIR": db.PDOFetchKeyPair, "FETCH_CLASSTYPE": db.PDOFetchClassType,
	"FETCH_PROPS_LATE": db.PDOFetchPropsLate,
}

// pdoMode evaluates a provider's "\PDO::FETCH_A | \PDO::FETCH_B".
func pdoMode(t *testing.T, a testkit.Args, i int) int {
	src := a.Get(i, nil).(testkit.PHP).Source
	mode := 0
	for _, part := range strings.Split(src, "|") {
		v, ok := pdoConstants[strings.TrimPrefix(strings.TrimSpace(part), `\PDO::`)]
		if !ok {
			t.Fatalf("unknown PDO constant in %q", src)
		}
		mode |= v
	}
	return mode
}

// fetchAs is a provider's "FetchAs::Case".
func fetchAs(t *testing.T, a testkit.Args, i int) db.FetchAs {
	cases := map[string]db.FetchAs{
		"Object": db.FetchObject, "ClassObject": db.FetchClassObject, "Associative": db.FetchAssociative,
		"List": db.FetchList, "Column": db.FetchColumn,
	}
	m, ok := cases[strings.TrimPrefix(a.Get(i, nil).(testkit.PHP).Source, "FetchAs::")]
	if !ok {
		t.Fatalf("unknown FetchAs case %v", a.Get(i, nil))
	}
	return m
}

// frame is a debug_backtrace() entry of a provider.
func frame(m testkit.Map) db.Frame {
	var f db.Frame
	for _, p := range m {
		switch p.Key {
		case "file":
			f.File = testkit.ToStr(p.Value)
		case "line":
			f.Line = int(testkit.ToInt(p.Value))
		case "function":
			f.Function = testkit.ToStr(p.Value)
		case "class":
			f.Class = testkit.ToStr(p.Value)
		case "type":
			f.Type = testkit.ToStr(p.Value)
		case "args":
			f.Args = []any{}
			for _, v := range testkit.ToList(p.Value) {
				f.Args = append(f.Args, v)
			}
		}
	}
	return f
}

// stubDriverSchema stands for Drupal\Tests\Core\Database\Stub\Driver\Schema, which
// StubConnection::schema() makes.
type stubDriverSchema struct {
	db.Schema
	conn *db.Connection
}

// NewSchema is StubConnection::schema()'s `new Schema()`.
func (stubDriver) NewSchema(c *db.Connection) db.Schema { return &stubDriverSchema{conn: c} }

package db

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// Driver is what a database driver gives a Connection: the abstract methods of PHP's
// Connection that do not run SQL. The driver packages (core/db/dialect/pgsql) provide it.
type Driver interface {
	Dialect
	// Quotes is $identifierQuotes.
	Quotes() Identifiers
	// Name is driver(): "pgsql", "mysql", "sqlite".
	Name() string
	// DatabaseType is databaseType().
	DatabaseType() string
	// Namespace is the driver's namespace, the default of the "namespace" connection
	// option (PHP takes it from the Connection subclass).
	Namespace() string
}

// Connection is Drupal\Core\Database\Connection: one connection to a database, its
// options, table prefix and the statement events it fires. The client (PHP's PDO) is
// attached by the driver that opens the connection.
type Connection struct {
	Events

	driver  Driver
	quotes  Identifiers
	options *phparray.Array
	prefix  string
	// tablePrefix is what {table} placeholders are prefixed with: the prefix, after the
	// driver's schema (pgsql's "schema" option).
	tablePrefix string

	target, key       string
	hasTarget, hasKey bool

	client Client
	schema Schema
	pinned map[PinnedClient]struct{}

	mu            sync.Mutex
	driverClasses map[string]string
	logger        *Log
	// QueryAlterer runs hook_query_alter() for the tagged Select queries of this
	// connection (the module handler's alter()); nil runs none.
	QueryAlterer QueryAlterer
	// PagerManager is the pager.manager service PagerSelectExtender uses; nil until the
	// kernel provides one.
	PagerManager PagerManager
}

// NewConnection is `new Connection($connection, $connection_options)` without the client:
// the prefix option is set ("" when missing) and an empty namespace option becomes the
// driver's namespace.
func NewConnection(d Driver, options *phparray.Array) *Connection {
	if options == nil {
		options = phparray.New()
	} else {
		options = options.Copy()
	}
	prefix := options.Value("prefix")
	if prefix == nil {
		prefix = ""
	}
	options.Set("prefix", prefix)
	c := &Connection{driver: d, quotes: d.Quotes(), driverClasses: map[string]string{}, options: options}
	c.SetPrefix(phpString(prefix))
	if !phparray.ToBool(options.Value("namespace")) {
		options.Set("namespace", d.Namespace())
	}
	return c
}

// Driver is the connection's driver.
func (c *Connection) Driver() Driver { return c.driver }

// Dialect is the connection's dialect, for the query builders.
func (c *Connection) Dialect() Dialect { return c.driver }

// ConnectionOptions is getConnectionOptions(). The array is the connection's own: do not
// change it.
func (c *Connection) ConnectionOptions() *phparray.Array { return c.options }

// Prefix is getPrefix().
func (c *Connection) Prefix() string { return c.prefix }

// SetPrefix is setPrefix(). PHP keeps it protected; the drivers and the test kernel set it
// once when the connection is opened.
func (c *Connection) SetPrefix(prefix string) {
	c.prefix, c.tablePrefix = prefix, prefix
	if s, ok := c.driver.(SchemaDriver); ok {
		if schema := s.SchemaName(c.options); schema != "" {
			c.tablePrefix = schema + "." + prefix
		}
	}
}

// SchemaDriver is implemented by drivers whose tables live in a schema the connection
// options name (pgsql's "schema"; "" or "public" for none).
type SchemaDriver interface {
	SchemaName(options *phparray.Array) string
	// FullQualifiedTableName is getFullQualifiedTableName().
	FullQualifiedTableName(options *phparray.Array, prefix, table string) string
}

// PrefixTables is prefixTables().
func (c *Connection) PrefixTables(sql string) string {
	return c.quotes.PrefixTables(c.tablePrefix, sql)
}

// QuoteIdentifiers is quoteIdentifiers().
func (c *Connection) QuoteIdentifiers(sql string) string { return c.quotes.QuoteIdentifiers(sql) }

// FullQualifiedTableName is getFullQualifiedTableName(): database.prefixtable.
func (c *Connection) FullQualifiedTableName(table string) string {
	if s, ok := c.driver.(SchemaDriver); ok {
		return s.FullQualifiedTableName(c.options, c.prefix, table)
	}
	return phpString(c.options.Value("database")) + "." + c.prefix + table
}

// PreprocessStatement is preprocessStatement().
func (c *Connection) PreprocessStatement(query string, opts StatementOptions) (string, error) {
	return c.quotes.PreprocessStatement(c.tablePrefix, query, opts)
}

// SetTarget is setTarget(): only the first call counts.
func (c *Connection) SetTarget(target string) {
	if !c.hasTarget {
		c.target, c.hasTarget = target, true
	}
}

// Target is getTarget().
func (c *Connection) Target() string { return c.target }

// SetKey is setKey(): only the first call counts.
func (c *Connection) SetKey(key string) {
	if !c.hasKey {
		c.key, c.hasKey = key, true
	}
}

// Key is getKey().
func (c *Connection) Key() string { return c.key }

// EscapeDatabase is escapeDatabase().
func (c *Connection) EscapeDatabase(database string) string { return c.quotes.EscapeDatabase(database) }

// EscapeTable is escapeTable().
func (c *Connection) EscapeTable(table string) string { return c.driver.EscapeTable(table) }

// EscapeField is escapeField().
func (c *Connection) EscapeField(field string) string { return c.driver.EscapeField(field) }

// EscapeAlias is escapeAlias().
func (c *Connection) EscapeAlias(alias string) string { return c.driver.EscapeAlias(alias) }

// Select is select().
func (c *Connection) Select(table any, alias string, options *phparray.Array) *Select {
	q := NewSelect(c.driver, table, alias, options)
	q.conn = c
	q.Alter = c.QueryAlterer
	return q
}

// Condition is condition().
func (c *Connection) Condition(conjunction string) *Condition { return NewCondition(conjunction) }

// Provider is getProvider(): the module of a "Drupal\module\..." namespace, else "core".
func (c *Connection) Provider() string {
	parts := strings.SplitN(phpString(c.options.Value("namespace")), `\`, 3)
	if len(parts) > 1 && parts[0] == "Drupal" && strings.ToLower(parts[1]) == parts[1] {
		return parts[1]
	}
	return "core"
}

// ExpandArguments is expandArguments(): each ":name[]" argument holding an array becomes
// ":name__0, :name__1, …" in the query, and its values are appended to the arguments
// under those names. It reports whether anything changed. args is changed in place.
func ExpandArguments(query *string, args *phparray.Array) (bool, error) {
	modified := false
	for _, k := range args.Keys() {
		key := phpString(k)
		data := args.Value(k)
		list, isArray := data.(*phparray.Array)
		bracket := strings.HasSuffix(key, "[]")
		switch {
		case bracket && !isArray:
			return false, invalidArgument("Placeholders with a trailing [] can only be expanded with an array of values.")
		case !bracket:
			if isArray {
				return false, invalidArgument("Placeholders must have a trailing [] if they are to be expanded with an array of values.")
			}
			continue
		}
		name := strings.ReplaceAll(key, "[]", "__")
		newKeys := phparray.New()
		for i, v := range list.Values() {
			newKeys.Set(fmt.Sprintf("%s%d", name, i), v)
		}
		names := make([]string, 0, newKeys.Len())
		for _, nk := range newKeys.Keys() {
			names = append(names, phpString(nk))
		}
		*query = strings.ReplaceAll(*query, key, strings.Join(names, ", "))
		args.Delete(k)
		for _, nk := range newKeys.Keys() {
			if !args.Has(nk) {
				args.Set(nk, newKeys.Value(nk))
			}
		}
		modified = true
	}
	return modified, nil
}

// driverClassNames are the getDriverClass() names PHP refuses: the operations are
// returned by the connection's own methods instead.
var driverClassNames = map[string]bool{
	`Install\Tasks`: true, "ExceptionHandler": true, "Select": true, "Insert": true,
	"Merge": true, "Upsert": true, "Update": true, "Delete": true, "Truncate": true,
	"Schema": true, "Condition": true, "Transaction": true,
}

var (
	driverClassMu sync.RWMutex
	// driverClassRegistry is namespace => class names a driver overrides (PHP's
	// class_exists("$namespace\\$class") through the autoloader).
	driverClassRegistry = map[string]map[string]bool{}
)

// RegisterDriverClass records that the driver at namespace provides its own class (a
// PagerSelectExtender, TableSortExtender or SearchQuery), which DriverClass then returns.
func RegisterDriverClass(namespace string, classes ...string) {
	driverClassMu.Lock()
	defer driverClassMu.Unlock()
	m := driverClassRegistry[namespace]
	if m == nil {
		m = map[string]bool{}
		driverClassRegistry[namespace] = m
	}
	for _, class := range classes {
		m[class] = true
	}
}

// UnregisterDriverClasses forgets every class of the driver at namespace.
func UnregisterDriverClasses(namespace string) {
	driverClassMu.Lock()
	delete(driverClassRegistry, namespace)
	driverClassMu.Unlock()
}

// DriverClass is getDriverClass(): "namespace\class" when the driver registered that
// class, otherwise class itself. The operation names (Select, Schema, …) are refused.
func (c *Connection) DriverClass(class string) (string, error) {
	if driverClassNames[class] {
		return "", invalidQuery("Calling Drupal\\Core\\Database\\Connection::getDriverClass() for '%s' is not supported. Use standard autoloading in the methods that return database operations. See https://www.drupal.org/node/3217534", class)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.driverClasses[class]; ok && v != "" {
		return v, nil
	}
	namespace := phpString(c.options.Value("namespace"))
	driverClassMu.RLock()
	exists := driverClassRegistry[namespace][class]
	driverClassMu.RUnlock()
	v := class
	if exists {
		v = namespace + `\` + class
	}
	c.driverClasses[class] = v
	return v, nil
}

// JSONTester is implemented by drivers whose JSON support is tested with their own query
// (pgsql's JSON_TYPEOF()).
type JSONTester interface {
	JSONTestQuery() string
}

// HasJSON is hasJson(): whether the database runs the driver's JSON test query.
func (c *Connection) HasJSON(ctx context.Context) bool {
	query := `SELECT JSON_TYPE('1')`
	if j, ok := c.driver.(JSONTester); ok {
		query = j.JSONTestQuery()
	}
	_, err := c.Query(ctx, query, nil, nil)
	return err == nil
}

// CheckPrefix is setPrefix()'s assertion on the connection options: the prefix must be a
// string (a per-table prefix array is no longer supported). It returns ErrAssertion.
func CheckPrefix(options *phparray.Array) error {
	switch options.Value("prefix").(type) {
	case nil, string:
		return nil
	}
	return transactionErr(ErrAssertion, "The '$prefix' argument to Drupal\\Core\\Database\\Connection::setPrefix() must be a string")
}

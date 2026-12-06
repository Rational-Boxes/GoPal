package db

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// The schema exceptions.
var (
	// ErrSchema is SchemaException.
	ErrSchema = errors.New("schema")
	// ErrSchemaObjectExists is SchemaObjectExistsException (also an ErrSchema).
	ErrSchemaObjectExists = errors.New("schema object exists")
	// ErrSchemaObjectDoesNotExist is SchemaObjectDoesNotExistException (also an ErrSchema).
	ErrSchemaObjectDoesNotExist = errors.New("schema object does not exist")
)

type schemaError struct {
	kind error
	msg  string
}

func (e *schemaError) Error() string { return e.msg }
func (e *schemaError) Is(target error) bool {
	return target == e.kind || target == ErrSchema
}

// SchemaError makes a schema exception of kind (ErrSchema, ErrSchemaObjectExists or
// ErrSchemaObjectDoesNotExist).
func SchemaError(kind error, format string, args ...any) error {
	return &schemaError{kind, fmt.Sprintf(format, args...)}
}

// Schema is Drupal\Core\Database\Schema: the database's tables, fields and keys,
// described by hook_schema() arrays (a table's "fields", "primary key", "unique keys",
// "indexes" and "description"; a field's "type", "size", "not null", "default", …).
type Schema interface {
	TableExists(ctx context.Context, table string, addPrefix bool) (bool, error)
	// FindTables is findTables(): the unprefixed names matching a LIKE-style expression,
	// keyed by themselves.
	FindTables(ctx context.Context, expression string) (*phparray.Array, error)
	FieldExists(ctx context.Context, table, field string) (bool, error)
	IndexExists(ctx context.Context, table, name string) (bool, error)
	FieldTypeMap() map[string]string

	CreateTable(ctx context.Context, name string, table *phparray.Array) error
	RenameTable(ctx context.Context, table, newName string) error
	DropTable(ctx context.Context, table string) (bool, error)
	AddField(ctx context.Context, table, field string, spec, newKeys *phparray.Array) error
	DropField(ctx context.Context, table, field string) (bool, error)
	ChangeField(ctx context.Context, table, field, fieldNew string, spec, newKeys *phparray.Array) error
	AddPrimaryKey(ctx context.Context, table string, fields *phparray.Array) error
	DropPrimaryKey(ctx context.Context, table string) (bool, error)
	AddUniqueKey(ctx context.Context, table, name string, fields *phparray.Array) error
	DropUniqueKey(ctx context.Context, table, name string) (bool, error)
	AddIndex(ctx context.Context, table, name string, fields, spec *phparray.Array) error
	DropIndex(ctx context.Context, table, name string) (bool, error)

	// PrefixNonTable is prefixNonTable(): the prefixed table name and the other parts
	// joined by "_".
	PrefixNonTable(table string, parts ...string) string
}

// SchemaProvider is implemented by drivers: schema() for a connection.
type SchemaProvider interface {
	NewSchema(c *Connection) Schema
}

// Schema is schema(): abstract in Drupal, each driver's Connection makes its own Schema
// class once; here the driver's SchemaProvider. nil when the driver has none.
func (c *Connection) Schema() Schema {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.schema == nil {
		if p, ok := c.driver.(SchemaProvider); ok {
			c.schema = p.NewSchema(c)
		}
	}
	return c.schema
}

// Quoter is implemented by drivers: the client's quote() of a string literal.
type Quoter interface {
	Quote(s string) string
}

// Quote is quote(): s as a string literal.
func (c *Connection) Quote(s string) string {
	if q, ok := c.driver.(Quoter); ok {
		return q.Quote(s)
	}
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// PrefixInfo is getPrefixInfo(): the schema and table of a table name, the connection's
// prefix added first when addPrefix; "schema.table" names their schema.
func PrefixInfo(defaultSchema, prefix, table string, addPrefix bool) (schema, name string) {
	if addPrefix {
		table = prefix + table
	}
	if i := strings.IndexByte(table, '.'); i >= 0 {
		return table[:i], table[i+1:]
	}
	return defaultSchema, table
}

// FieldNames is fieldNames(): the names in a key's field list, where a field may be
// [name, length].
func FieldNames(fields *phparray.Array) []string {
	out := []string{}
	for _, f := range fields.Values() {
		if a, ok := f.(*phparray.Array); ok {
			out = append(out, phparray.ScalarString(a.Value(int64(0))))
		} else {
			out = append(out, phparray.ScalarString(f))
		}
	}
	return out
}

// PrepareComment is prepareComment(): ";" becomes "." and the comment is quoted.
func (c *Connection) PrepareComment(comment string) string {
	return c.Quote(strings.ReplaceAll(comment, ";", "."))
}

// EscapeDefaultValue is escapeDefaultValue(): NULL, a quoted string, or the value as is.
func (c *Connection) EscapeDefaultValue(v any) string {
	switch x := v.(type) {
	case nil:
		return "NULL"
	case string:
		return c.Quote(x)
	}
	return phparray.ScalarString(v)
}

// EnsureNotNullPrimaryKey is ensureNotNullPrimaryKey(): every primary key field the specs
// define must have "not null" TRUE.
func EnsureNotNullPrimaryKey(primaryKey []any, fields *phparray.Array) error {
	seen := map[string]bool{}
	for _, k := range primaryKey {
		name := phparray.ScalarString(k)
		if seen[name] {
			continue
		}
		spec, ok := fields.Value(name).(*phparray.Array)
		if !fields.Has(name) {
			continue
		}
		seen[name] = true
		if !ok || spec.Value("not null") != true {
			return SchemaError(ErrSchema, "The '%s' field specification does not define 'not null' as TRUE.", name)
		}
	}
	return nil
}

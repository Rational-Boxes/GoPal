package pgsql

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// Schema is the pgsql driver's Schema.
type Schema struct {
	conn          *db.Connection
	defaultSchema string

	mu                  sync.Mutex
	tableInformation    map[string]*TableInformation
	maxIdentifierLength int
	tempNamespaceName   string
}

var _ db.Schema = (*Schema)(nil)

// NewSchema is `new Schema($connection)`: the default schema is the "schema" option or
// "public".
func (Dialect) NewSchema(c *db.Connection) db.Schema {
	s := &Schema{conn: c, defaultSchema: "public", tableInformation: map[string]*TableInformation{}}
	if v, ok := c.ConnectionOptions().Get("schema"); ok && v != nil {
		s.defaultSchema = phparray.ScalarString(v)
	}
	return s
}

// Quote is PDO::quote() for pgsql.
func (Dialect) Quote(s string) string { return quoteLiteral(s) }

// TableInformation is queryTableInformation()'s result: the bytea fields and the
// sequences of serial fields.
type TableInformation struct {
	BlobFields   map[string]bool
	Sequences    []string
	SerialFields []string
}

func (s *Schema) prefixInfo(table string, addPrefix bool) (string, string) {
	return db.PrefixInfo(s.defaultSchema, s.conn.Prefix(), table, addPrefix)
}

// PrefixNonTable is prefixNonTable().
func (s *Schema) PrefixNonTable(table string, parts ...string) string {
	_, name := s.prefixInfo(table, true)
	return strings.Join(append([]string{name}, parts...), "_")
}

func (s *Schema) query(ctx context.Context, sql string, args *phparray.Array) (*db.Statement, error) {
	return s.conn.Query(ctx, sql, args, nil)
}

// field is fetchField() as PHP's truthiness of the value.
func (s *Schema) exists(ctx context.Context, sql string, args *phparray.Array) (bool, error) {
	st, err := s.query(ctx, sql, args)
	if err != nil {
		return false, err
	}
	v, ok, err := st.FetchField(0)
	return ok && phparray.ToBool(v), err
}

// executeDdl is executeDdlStatement().
func (s *Schema) executeDdl(ctx context.Context, sql string) error {
	return s.conn.ExecuteDDLStatement(ctx, sql, nil, nil)
}

// implicitCommit runs query in a "mimic_implicit_commit" savepoint when ctx is in a
// transaction, as queryTableInformation() and queryFieldInformation() do.
func (s *Schema) implicitCommit(ctx context.Context, query func(ctx context.Context) (*db.Statement, error)) (*db.Statement, error) {
	if !s.conn.InTransaction(ctx) {
		return query(ctx)
	}
	ctx, savepoint, err := s.conn.StartTransaction(ctx, "mimic_implicit_commit")
	if err != nil {
		return nil, err
	}
	st, err := query(ctx)
	if err != nil {
		if rerr := savepoint.Rollback(); rerr != nil {
			return nil, rerr
		}
		_ = savepoint.Close()
		return nil, err
	}
	if err := savepoint.CommitOrRelease(); err != nil {
		return nil, err
	}
	return st, savepoint.Close()
}

// hashBase64 is hashBase64(): base64 of the SHA-256 with "+" and "/" as "_" and no "=".
func hashBase64(data string) string {
	sum := sha256.Sum256([]byte(data))
	h := base64.StdEncoding.EncodeToString(sum[:])
	return strings.NewReplacer("+", "_", "/", "_", "=", "").Replace(h)
}

// EnsureIdentifiersLength is ensureIdentifiersLength(): "table__column__tag", or a
// hashed, quoted "drupal_…_tag" when that is longer than max_identifier_length.
func (s *Schema) EnsureIdentifiersLength(ctx context.Context, table, column, tag, separator string) (string, error) {
	_, name := s.prefixInfo(table, true)
	identifier := strings.Join([]string{name, column, tag}, separator)
	s.mu.Lock()
	max := s.maxIdentifierLength
	s.mu.Unlock()
	if max == 0 {
		st, err := s.query(ctx, "SHOW max_identifier_length", nil)
		if err != nil {
			return "", err
		}
		v, _, err := st.FetchField(0)
		if err != nil {
			return "", err
		}
		max, _ = strconv.Atoi(phparray.ScalarString(v))
		s.mu.Lock()
		s.maxIdentifierLength = max
		s.mu.Unlock()
	}
	if len(identifier) > max {
		return `"drupal_` + hashBase64(identifier) + "_" + tag + `"`, nil
	}
	return identifier, nil
}

func (s *Schema) ident(ctx context.Context, table, column, tag string) (string, error) {
	return s.EnsureIdentifiersLength(ctx, table, column, tag, "__")
}

var nextvalSequence = regexp.MustCompile(`nextval\('([^']+)'`)

// QueryTableInformation is queryTableInformation(): cached per table until the table
// changes.
func (s *Schema) QueryTableInformation(ctx context.Context, table string) (*TableInformation, error) {
	prefixed := s.conn.Prefix() + table
	var key, quotedKey string
	if strings.Contains(table, "db_temporary_") {
		ns, err := s.tempNamespace(ctx)
		if err != nil {
			return nil, err
		}
		key = ns + "." + prefixed
		quotedKey = key
	} else {
		key = s.defaultSchema + "." + prefixed
		quotedKey = `"` + s.defaultSchema + `"."` + prefixed + `"`
	}
	s.mu.Lock()
	info, ok := s.tableInformation[key]
	s.mu.Unlock()
	if ok {
		return info, nil
	}
	info = &TableInformation{BlobFields: map[string]bool{}}
	st, err := s.implicitCommit(ctx, func(ctx context.Context) (*db.Statement, error) {
		return s.query(ctx, `SELECT pg_attribute.attname AS column_name, format_type(pg_attribute.atttypid, pg_attribute.atttypmod) AS data_type, pg_get_expr(pg_attrdef.adbin, pg_attribute.attrelid) AS column_default
FROM pg_attribute
LEFT JOIN pg_attrdef ON pg_attrdef.adrelid = pg_attribute.attrelid AND pg_attrdef.adnum = pg_attribute.attnum
WHERE pg_attribute.attnum > 0
AND NOT pg_attribute.attisdropped
AND pg_attribute.attrelid = :key::regclass
AND (format_type(pg_attribute.atttypid, pg_attribute.atttypmod) = 'bytea'
OR pg_get_expr(pg_attrdef.adbin, pg_attribute.attrelid) LIKE 'nextval%')`, phparray.Of(":key", quotedKey))
	})
	if err != nil {
		return nil, err
	}
	rows, err := st.FetchAll(nil, -1, nil)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		col := r.(*phparray.Array)
		name := phparray.ScalarString(col.Value("column_name"))
		if phparray.ScalarString(col.Value("data_type")) == "bytea" {
			info.BlobFields[name] = true
		} else if m := nextvalSequence.FindStringSubmatch(phparray.ScalarString(col.Value("column_default"))); m != nil {
			info.Sequences = append(info.Sequences, m[1])
			info.SerialFields = append(info.SerialFields, name)
		}
	}
	s.mu.Lock()
	s.tableInformation[key] = info
	s.mu.Unlock()
	return info, nil
}

func (s *Schema) tempNamespace(ctx context.Context) (string, error) {
	s.mu.Lock()
	ns := s.tempNamespaceName
	s.mu.Unlock()
	if ns != "" {
		return ns, nil
	}
	st, err := s.query(ctx, "SELECT nspname FROM pg_namespace WHERE oid = pg_my_temp_schema()", nil)
	if err != nil {
		return "", err
	}
	v, _, err := st.FetchField(0)
	ns = phparray.ScalarString(v)
	s.mu.Lock()
	s.tempNamespaceName = ns
	s.mu.Unlock()
	return ns, err
}

// resetTableInformation is resetTableInformation().
func (s *Schema) resetTableInformation(table string) {
	s.mu.Lock()
	delete(s.tableInformation, s.defaultSchema+"."+s.conn.Prefix()+table)
	s.mu.Unlock()
}

// QueryFieldInformation is queryFieldInformation(): the names of the constraints of a
// type ("c" checks by default) on a field.
func (s *Schema) QueryFieldInformation(ctx context.Context, table, field, constraintType string) ([]string, error) {
	if constraintType == "" {
		constraintType = "c"
	}
	schema, name := s.prefixInfo(table, true)
	st, err := s.implicitCommit(ctx, func(ctx context.Context) (*db.Statement, error) {
		return s.query(ctx, "SELECT conname FROM pg_class cl INNER JOIN pg_constraint co ON co.conrelid = cl.oid INNER JOIN pg_attribute attr ON attr.attrelid = cl.oid AND attr.attnum = ANY (co.conkey) INNER JOIN pg_namespace ns ON cl.relnamespace = ns.oid WHERE co.contype = :constraint_type AND ns.nspname = :schema AND cl.relname = :table AND attr.attname = :column",
			phparray.Of(":constraint_type", constraintType, ":schema", schema, ":table", name, ":column", field))
	})
	if err != nil {
		return nil, err
	}
	col, err := st.FetchCol(0)
	out := make([]string, len(col))
	for i, v := range col {
		out[i] = phparray.ScalarString(v)
	}
	return out, err
}

// isset is PHP's isset($a[$k]).
func isset(a *phparray.Array, k string) bool {
	if a == nil {
		return false
	}
	v, ok := a.Get(k)
	return ok && v != nil
}

// empty is PHP's empty($a[$k]).
func empty(a *phparray.Array, k string) bool { return a == nil || !phparray.ToBool(a.Value(k)) }

func arrayOf(v any) *phparray.Array {
	a, _ := v.(*phparray.Array)
	return a
}

// createTableSQL is createTableSql().
func (s *Schema) createTableSQL(ctx context.Context, name string, table *phparray.Array) ([]string, error) {
	fields := arrayOf(table.Value("fields"))
	var sqlFields []string
	for _, k := range fields.Keys() {
		f, err := s.processField(arrayOf(fields.Value(k)))
		if err != nil {
			return nil, err
		}
		sqlFields = append(sqlFields, s.createFieldSQL(phparray.ScalarString(k), f))
	}
	var sqlKeys []string
	if pk, ok := table.Value("primary key").(*phparray.Array); ok && pk.Len() > 0 {
		if err := db.EnsureNotNullPrimaryKey(pk.Values(), fields); err != nil {
			return nil, err
		}
		id, err := s.ident(ctx, name, "", "pkey")
		if err != nil {
			return nil, err
		}
		sqlKeys = append(sqlKeys, "CONSTRAINT "+id+" PRIMARY KEY ("+createPrimaryKeySQL(pk)+")")
	}
	if uk, ok := table.Value("unique keys").(*phparray.Array); ok {
		for _, k := range uk.Keys() {
			id, err := s.ident(ctx, name, phparray.ScalarString(k), "key")
			if err != nil {
				return nil, err
			}
			sqlKeys = append(sqlKeys, "CONSTRAINT "+id+" UNIQUE ("+createPrimaryKeySQL(arrayOf(uk.Value(k)))+")")
		}
	}
	sql := "CREATE TABLE {" + name + "} (\n\t" + strings.Join(sqlFields, ",\n\t")
	if len(sqlKeys) > 0 {
		sql += ",\n\t"
	}
	sql += strings.Join(sqlKeys, ",\n\t") + "\n)"
	statements := []string{sql}
	if idx, ok := table.Value("indexes").(*phparray.Array); ok {
		for _, k := range idx.Keys() {
			st, err := s.createIndexSQL(ctx, name, phparray.ScalarString(k), arrayOf(idx.Value(k)))
			if err != nil {
				return nil, err
			}
			statements = append(statements, st)
		}
	}
	if !empty(table, "description") {
		statements = append(statements, "COMMENT ON TABLE {"+name+"} IS "+s.conn.PrepareComment(phparray.ScalarString(table.Value("description"))))
	}
	for _, k := range fields.Keys() {
		f := arrayOf(fields.Value(k))
		if !empty(f, "description") {
			statements = append(statements, "COMMENT ON COLUMN {"+name+"}."+phparray.ScalarString(k)+" IS "+s.conn.PrepareComment(phparray.ScalarString(f.Value("description"))))
		}
	}
	return statements, nil
}

// createFieldSQL is createFieldSql() for a processed spec.
func (s *Schema) createFieldSQL(name string, spec *phparray.Array) string {
	pgType := phparray.ScalarString(spec.Value("pgsql_type"))
	sql := `"` + name + `" ` + pgType
	if isset(spec, "type") && phparray.ScalarString(spec.Value("type")) == "serial" {
		spec.Delete("not null")
	}
	if (pgType == "varchar" || pgType == "character") && isset(spec, "length") {
		sql += "(" + phparray.ScalarString(spec.Value("length")) + ")"
	} else if isset(spec, "precision") && isset(spec, "scale") {
		sql += "(" + phparray.ScalarString(spec.Value("precision")) + ", " + phparray.ScalarString(spec.Value("scale")) + ")"
	}
	if !empty(spec, "unsigned") {
		sql += ` CHECK ("` + name + `" >= 0)`
	}
	if isset(spec, "not null") {
		if phparray.ToBool(spec.Value("not null")) {
			sql += " NOT NULL"
		} else {
			sql += " NULL"
		}
	}
	if spec.Has("default") {
		sql += " default " + s.conn.EscapeDefaultValue(spec.Value("default"))
	}
	return sql
}

// processField is processField(): a copy of the spec with its size defaulted and its
// pgsql_type set (an unsigned smallint or int is widened).
func (s *Schema) processField(field *phparray.Array) (*phparray.Array, error) {
	if field == nil {
		field = phparray.New()
	}
	field = field.Copy()
	if !isset(field, "size") {
		field.Set("size", "normal")
	}
	m := s.FieldTypeMap()
	if isset(field, "pgsql_type") {
		field.Set("pgsql_type", strings.ToLower(phparray.ScalarString(field.Value("pgsql_type"))))
	} else {
		key := phparray.ScalarString(field.Value("type")) + ":" + phparray.ScalarString(field.Value("size"))
		t, ok := m[key]
		if !ok {
			// PHP reads a missing map entry as NULL (with a warning).
			field.Set("pgsql_type", "")
		} else {
			field.Set("pgsql_type", t)
		}
	}
	if !empty(field, "unsigned") {
		switch field.Value("pgsql_type") {
		case "smallint":
			field.Set("pgsql_type", m["int:medium"])
		case "int":
			field.Set("pgsql_type", m["int:big"])
		}
	}
	if isset(field, "type") && phparray.ScalarString(field.Value("type")) == "serial" {
		field.Delete("not null")
	}
	return field, nil
}

var fieldTypeMap = map[string]string{
	"varchar_ascii:normal": "varchar",
	"varchar:normal":       "varchar",
	"char:normal":          "character",
	"text:tiny":            "text",
	"text:small":           "text",
	"text:medium":          "text",
	"text:big":             "text",
	"text:normal":          "text",
	"int:tiny":             "smallint",
	"int:small":            "smallint",
	"int:medium":           "int",
	"int:big":              "bigint",
	"int:normal":           "int",
	"float:tiny":           "real",
	"float:small":          "real",
	"float:medium":         "real",
	"float:big":            "double precision",
	"float:normal":         "real",
	"numeric:normal":       "numeric",
	"blob:big":             "bytea",
	"blob:normal":          "bytea",
	"serial:tiny":          "serial",
	"serial:small":         "serial",
	"serial:medium":        "serial",
	"serial:big":           "bigserial",
	"serial:normal":        "serial",
}

// FieldTypeMap is getFieldTypeMap(): "type:size" => the PostgreSQL type.
func (s *Schema) FieldTypeMap() map[string]string { return fieldTypeMap }

// createKeySQL is _createKeySql(): [name, length] fields index a prefix of the column.
func createKeySQL(fields *phparray.Array) string {
	var out []string
	for _, f := range fields.Values() {
		if a, ok := f.(*phparray.Array); ok {
			v := a.Values()
			out = append(out, "substr("+phparray.ScalarString(v[0])+", 1, "+phparray.ScalarString(v[1])+")")
		} else {
			out = append(out, `"`+phparray.ScalarString(f)+`"`)
		}
	}
	return strings.Join(out, ", ")
}

// createPrimaryKeySQL is createPrimaryKeySql(): a key's quoted field names.
func createPrimaryKeySQL(fields *phparray.Array) string {
	var out []string
	for _, f := range fields.Values() {
		if a, ok := f.(*phparray.Array); ok {
			out = append(out, `"`+phparray.ScalarString(a.Values()[0])+`"`)
		} else {
			out = append(out, `"`+phparray.ScalarString(f)+`"`)
		}
	}
	return strings.Join(out, ", ")
}

// TableExists is tableExists().
func (s *Schema) TableExists(ctx context.Context, table string, addPrefix bool) (bool, error) {
	schema, name := s.prefixInfo(table, addPrefix)
	return s.exists(ctx, "SELECT 1 FROM pg_tables WHERE schemaname = :schema AND tablename = :table", phparray.Of(":schema", schema, ":table", name))
}

// likeToRegexp is findTables()'s pattern: preg_quote() of the expression, then "%" as
// ".*?" and "_" as ".", anchored and case-insensitive.
func likeToRegexp(expression string) *regexp.Regexp {
	q := regexp.QuoteMeta(expression)
	q = strings.NewReplacer("%", ".*?", "_", ".").Replace(q)
	return regexp.MustCompile("(?is)^" + q + "$")
}

// FindTables is findTables().
func (s *Schema) FindTables(ctx context.Context, expression string) (*phparray.Array, error) {
	prefix := s.conn.Prefix()
	st, err := s.query(ctx, "SELECT tablename FROM pg_tables WHERE schemaname = :schema", phparray.Of(":schema", s.defaultSchema))
	if err != nil {
		return nil, err
	}
	names, err := st.FetchCol(0)
	if err != nil {
		return nil, err
	}
	re := likeToRegexp(expression)
	out := phparray.New()
	for _, v := range names {
		name := phparray.ScalarString(v)
		if prefix != "" && !strings.HasPrefix(name, prefix) {
			continue
		}
		unprefixed := name[min(len(prefix), len(name)):]
		if phparray.ToBool(unprefixed) && re.MatchString(unprefixed) {
			out.Set(unprefixed, unprefixed)
		}
	}
	return out, nil
}

// RenameTable is renameTable(): the table, its indexes and its serial sequences.
func (s *Schema) RenameTable(ctx context.Context, table, newName string) error {
	if ok, err := s.TableExists(ctx, table, true); err != nil {
		return err
	} else if !ok {
		return db.SchemaError(db.ErrSchemaObjectDoesNotExist, "Cannot rename '%s' to '%s': table '%s' doesn't exist.", table, newName, table)
	}
	if ok, err := s.TableExists(ctx, newName, true); err != nil {
		return err
	} else if ok {
		return db.SchemaError(db.ErrSchemaObjectExists, "Cannot rename '%s' to '%s': table '%s' already exists.", table, newName, newName)
	}
	tableName := s.conn.Prefix() + table
	st, err := s.query(ctx, "SELECT indexname FROM pg_indexes WHERE schemaname = :schema AND tablename = :table", phparray.Of(":schema", s.defaultSchema, ":table", tableName))
	if err != nil {
		return err
	}
	indexes, err := st.FetchCol(0)
	if err != nil {
		return err
	}
	for _, v := range indexes {
		indexName := phparray.ScalarString(v)
		indexType := indexName[strings.LastIndex(indexName, "_")+1:]
		var re *regexp.Regexp
		if strings.HasPrefix(indexName, "drupal_") {
			re = regexp.MustCompile("^drupal_(.*)_" + regexp.QuoteMeta(indexType))
		} else {
			re = regexp.MustCompile("^" + regexp.QuoteMeta(tableName) + "__(.*)__" + regexp.QuoteMeta(indexType))
		}
		baseName := ""
		if m := re.FindStringSubmatch(indexName); m != nil {
			baseName = m[1]
		}
		target, err := s.ident(ctx, newName, baseName, indexType)
		if err != nil {
			return err
		}
		if ok, err := s.TableExists(ctx, target, false); err != nil {
			return err
		} else if !ok {
			if err := s.executeDdl(ctx, `ALTER INDEX "`+s.defaultSchema+`"."`+indexName+`" RENAME TO `+target); err != nil {
				return err
			}
		}
	}
	_, newTable := s.prefixInfo(newName, true)
	info, err := s.QueryTableInformation(ctx, table)
	if err != nil {
		return err
	}
	for _, field := range info.SerialFields {
		st, err := s.query(ctx, "SELECT pg_get_serial_sequence('"+s.defaultSchema+"."+tableName+"', '"+field+"')", nil)
		if err != nil {
			return err
		}
		old, _, err := st.FetchField(0)
		if err != nil {
			return err
		}
		seq, err := s.EnsureIdentifiersLength(ctx, newName, field, "seq", "_")
		if err != nil {
			return err
		}
		if err := s.executeDdl(ctx, "ALTER SEQUENCE "+phparray.ScalarString(old)+" RENAME TO "+seq); err != nil {
			return err
		}
	}
	if err := s.executeDdl(ctx, "ALTER TABLE {"+table+"} RENAME TO "+newTable); err != nil {
		return err
	}
	s.resetTableInformation(table)
	return nil
}

// DropTable is dropTable(): false when there is no such table.
func (s *Schema) DropTable(ctx context.Context, table string) (bool, error) {
	if ok, err := s.TableExists(ctx, table, true); err != nil || !ok {
		return false, err
	}
	if err := s.executeDdl(ctx, "DROP TABLE {"+table+"}"); err != nil {
		return false, err
	}
	s.resetTableInformation(table)
	return true, nil
}

func containsStrict(list *phparray.Array, s string) bool {
	if list == nil {
		return false
	}
	for _, v := range list.Values() {
		if x, ok := v.(string); ok && x == s {
			return true
		}
	}
	return false
}

// AddField is addField(). A NOT NULL field without a default is added nullable, filled
// from "initial" or "initial_from_field", then made NOT NULL.
func (s *Schema) AddField(ctx context.Context, table, field string, spec, newKeys *phparray.Array) error {
	if spec == nil {
		spec = phparray.New()
	}
	spec = spec.Copy()
	if ok, err := s.TableExists(ctx, table, true); err != nil {
		return err
	} else if !ok {
		return db.SchemaError(db.ErrSchemaObjectDoesNotExist, "Cannot add field '%s.%s': table doesn't exist.", table, field)
	}
	if ok, err := s.FieldExists(ctx, table, field); err != nil {
		return err
	} else if ok {
		return db.SchemaError(db.ErrSchemaObjectExists, "Cannot add field '%s.%s': field already exists.", table, field)
	}
	var pk *phparray.Array
	if newKeys != nil {
		pk = arrayOf(newKeys.Value("primary key"))
	}
	isPrimaryKey := pk != nil && containsStrict(pk, field)
	if isPrimaryKey {
		if err := db.EnsureNotNullPrimaryKey(pk.Values(), phparray.Of(field, spec)); err != nil {
			return err
		}
	}
	fixNull := false
	if !empty(spec, "not null") && !isset(spec, "default") && !isPrimaryKey {
		fixNull = true
		spec.Set("not null", false)
	}
	processed, err := s.processField(spec)
	if err != nil {
		return err
	}
	if err := s.executeDdl(ctx, "ALTER TABLE {"+table+"} ADD COLUMN "+s.createFieldSQL(field, processed)); err != nil {
		return err
	}
	// $this->connection->update($table)->expression()/fields()->execute(), until the
	// Update query is ported.
	if isset(spec, "initial_from_field") {
		expression := phparray.ScalarString(spec.Value("initial_from_field"))
		args := phparray.New()
		if isset(spec, "initial") {
			expression = "COALESCE(" + expression + ", :default_initial_value)"
			args.Set(":default_initial_value", spec.Value("initial"))
		}
		if _, err := s.query(ctx, "UPDATE {"+table+"} SET "+s.conn.EscapeField(field)+"="+expression, args); err != nil {
			return err
		}
	} else if isset(spec, "initial") {
		if _, err := s.query(ctx, "UPDATE {"+table+"} SET "+s.conn.EscapeField(field)+"=:db_update_placeholder_0", phparray.Of(":db_update_placeholder_0", spec.Value("initial"))); err != nil {
			return err
		}
	}
	if fixNull {
		if err := s.executeDdl(ctx, "ALTER TABLE {"+table+"} ALTER "+field+" SET NOT NULL"); err != nil {
			return err
		}
	}
	if newKeys != nil {
		if isset(newKeys, "primary key") {
			if ok, err := s.ConstraintExists(ctx, table, "pkey"); err != nil {
				return err
			} else if ok {
				if _, err := s.DropPrimaryKey(ctx, table); err != nil {
					return err
				}
			}
		}
		if err := s.createKeys(ctx, table, newKeys); err != nil {
			return err
		}
	}
	if !empty(spec, "description") {
		if err := s.executeDdl(ctx, "COMMENT ON COLUMN {"+table+"}."+field+" IS "+s.conn.PrepareComment(phparray.ScalarString(spec.Value("description")))); err != nil {
			return err
		}
	}
	s.resetTableInformation(table)
	return nil
}

// DropField is dropField(): false when there is no such field.
func (s *Schema) DropField(ctx context.Context, table, field string) (bool, error) {
	if ok, err := s.FieldExists(ctx, table, field); err != nil || !ok {
		return false, err
	}
	if err := s.executeDdl(ctx, "ALTER TABLE {"+table+`} DROP COLUMN "`+field+`"`); err != nil {
		return false, err
	}
	s.resetTableInformation(table)
	return true, nil
}

// FieldExists is fieldExists().
func (s *Schema) FieldExists(ctx context.Context, table, field string) (bool, error) {
	schema, name := s.prefixInfo(table, true)
	return s.exists(ctx, "SELECT 1 FROM pg_attribute WHERE attrelid = :key::regclass AND attname = :column AND NOT attisdropped AND attnum > 0",
		phparray.Of(":key", schema+"."+name, ":column", field))
}

// IndexExists is indexExists().
func (s *Schema) IndexExists(ctx context.Context, table, name string) (bool, error) {
	index, err := s.ident(ctx, table, name, "idx")
	if err != nil {
		return false, err
	}
	return s.exists(ctx, "SELECT 1 FROM pg_indexes WHERE schemaname = :schema AND tablename = :table AND indexname = :index",
		phparray.Of(":schema", s.defaultSchema, ":table", s.conn.Prefix()+table, ":index", strings.ReplaceAll(index, `"`, "")))
}

// ConstraintExists is constraintExists(): name is "pkey" or "name__suffix".
func (s *Schema) ConstraintExists(ctx context.Context, table, name string) (bool, error) {
	suffix := name
	if name == "pkey" {
		name = ""
	} else {
		pos := strings.LastIndex(name, "__")
		// PHP's substr() with strrpos() FALSE (0) when there is no "__".
		if pos < 0 {
			pos = 0
		}
		suffix = name[min(pos+2, len(name)):]
		name = name[:pos]
	}
	constraint, err := s.ident(ctx, table, name, suffix)
	if err != nil {
		return false, err
	}
	constraint = strings.ReplaceAll(constraint, `"`, "")
	return s.exists(ctx, "SELECT 1 FROM pg_constraint WHERE conname = '"+constraint+"'", nil)
}

// AddPrimaryKey is addPrimaryKey().
func (s *Schema) AddPrimaryKey(ctx context.Context, table string, fields *phparray.Array) error {
	if ok, err := s.TableExists(ctx, table, true); err != nil {
		return err
	} else if !ok {
		return db.SchemaError(db.ErrSchemaObjectDoesNotExist, "Cannot add primary key to table '%s': table doesn't exist.", table)
	}
	if ok, err := s.ConstraintExists(ctx, table, "pkey"); err != nil {
		return err
	} else if ok {
		return db.SchemaError(db.ErrSchemaObjectExists, "Cannot add primary key to table '%s': primary key already exists.", table)
	}
	id, err := s.ident(ctx, table, "", "pkey")
	if err != nil {
		return err
	}
	if err := s.executeDdl(ctx, "ALTER TABLE {"+table+"} ADD CONSTRAINT "+id+" PRIMARY KEY ("+createPrimaryKeySQL(fields)+")"); err != nil {
		return err
	}
	s.resetTableInformation(table)
	return nil
}

// DropPrimaryKey is dropPrimaryKey(): false when there is none.
func (s *Schema) DropPrimaryKey(ctx context.Context, table string) (bool, error) {
	if ok, err := s.ConstraintExists(ctx, table, "pkey"); err != nil || !ok {
		return false, err
	}
	id, err := s.ident(ctx, table, "", "pkey")
	if err != nil {
		return false, err
	}
	if err := s.executeDdl(ctx, "ALTER TABLE {"+table+"} DROP CONSTRAINT "+id); err != nil {
		return false, err
	}
	s.resetTableInformation(table)
	return true, nil
}

// FindPrimaryKeyColumns is findPrimaryKeyColumns(): position => column, or nil (PHP's
// FALSE) when there is no such table.
func (s *Schema) FindPrimaryKeyColumns(ctx context.Context, table string) (*phparray.Array, error) {
	if ok, err := s.TableExists(ctx, table, true); err != nil || !ok {
		return nil, err
	}
	st, err := s.query(ctx, "SELECT array_position(i.indkey, a.attnum) AS position, a.attname FROM pg_index i JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey) WHERE i.indrelid = '{"+table+"}'::regclass AND i.indisprimary ORDER BY position", nil)
	if err != nil {
		return nil, err
	}
	return st.FetchAllKeyed(0, 1)
}

// AddUniqueKey is addUniqueKey().
func (s *Schema) AddUniqueKey(ctx context.Context, table, name string, fields *phparray.Array) error {
	if ok, err := s.TableExists(ctx, table, true); err != nil {
		return err
	} else if !ok {
		return db.SchemaError(db.ErrSchemaObjectDoesNotExist, "Cannot add unique key '%s' to table '%s': table doesn't exist.", name, table)
	}
	if ok, err := s.ConstraintExists(ctx, table, name+"__key"); err != nil {
		return err
	} else if ok {
		return db.SchemaError(db.ErrSchemaObjectExists, "Cannot add unique key '%s' to table '%s': unique key already exists.", name, table)
	}
	id, err := s.ident(ctx, table, name, "key")
	if err != nil {
		return err
	}
	if err := s.executeDdl(ctx, "ALTER TABLE {"+table+"} ADD CONSTRAINT "+id+" UNIQUE ("+createPrimaryKeySQL(fields)+")"); err != nil {
		return err
	}
	s.resetTableInformation(table)
	return nil
}

// DropUniqueKey is dropUniqueKey(): false when there is none.
func (s *Schema) DropUniqueKey(ctx context.Context, table, name string) (bool, error) {
	if ok, err := s.ConstraintExists(ctx, table, name+"__key"); err != nil || !ok {
		return false, err
	}
	id, err := s.ident(ctx, table, name, "key")
	if err != nil {
		return false, err
	}
	if err := s.executeDdl(ctx, "ALTER TABLE {"+table+"} DROP CONSTRAINT "+id); err != nil {
		return false, err
	}
	s.resetTableInformation(table)
	return true, nil
}

// AddIndex is addIndex().
func (s *Schema) AddIndex(ctx context.Context, table, name string, fields, spec *phparray.Array) error {
	if ok, err := s.TableExists(ctx, table, true); err != nil {
		return err
	} else if !ok {
		return db.SchemaError(db.ErrSchemaObjectDoesNotExist, "Cannot add index '%s' to table '%s': table doesn't exist.", name, table)
	}
	if ok, err := s.IndexExists(ctx, table, name); err != nil {
		return err
	} else if ok {
		return db.SchemaError(db.ErrSchemaObjectExists, "Cannot add index '%s' to table '%s': index already exists.", name, table)
	}
	sql, err := s.createIndexSQL(ctx, table, name, fields)
	if err != nil {
		return err
	}
	if err := s.executeDdl(ctx, sql); err != nil {
		return err
	}
	s.resetTableInformation(table)
	return nil
}

// DropIndex is dropIndex(): false when there is none.
func (s *Schema) DropIndex(ctx context.Context, table, name string) (bool, error) {
	if ok, err := s.IndexExists(ctx, table, name); err != nil || !ok {
		return false, err
	}
	id, err := s.ident(ctx, table, name, "idx")
	if err != nil {
		return false, err
	}
	if err := s.executeDdl(ctx, "DROP INDEX "+s.defaultSchema+"."+id); err != nil {
		return false, err
	}
	s.resetTableInformation(table)
	return true, nil
}

// IntrospectIndexSchema is introspectIndexSchema(): the table's "primary key", "unique
// keys" and "indexes", read back from PostgreSQL (keys by their full index names).
func (s *Schema) IntrospectIndexSchema(ctx context.Context, table string) (*phparray.Array, error) {
	if ok, err := s.TableExists(ctx, table, true); err != nil {
		return nil, err
	} else if !ok {
		return nil, db.SchemaError(db.ErrSchemaObjectDoesNotExist, "The table %s doesn't exist.", table)
	}
	primary, unique, indexes := phparray.New(), phparray.New(), phparray.New()
	fullName := strings.ReplaceAll(s.conn.PrefixTables("{"+table+"}"), `"`, "")
	st, err := s.query(ctx, "SELECT i.relname AS index_name, a.attname AS column_name FROM pg_class t, pg_class i, pg_index ix, pg_attribute a WHERE t.oid = ix.indrelid AND i.oid = ix.indexrelid AND a.attrelid = t.oid AND a.attnum = ANY(ix.indkey) AND t.relkind = 'r' AND t.relname = :table_name ORDER BY index_name ASC, column_name ASC",
		phparray.Of(":table_name", fullName))
	if err != nil {
		return nil, err
	}
	rows, err := st.FetchAll(nil, -1, nil)
	if err != nil {
		return nil, err
	}
	add := func(group *phparray.Array, index, column string) {
		l, ok := group.Value(index).(*phparray.Array)
		if !ok {
			l = phparray.New()
			group.Set(index, l)
		}
		l.Append(column)
	}
	for _, r := range rows {
		row := r.(*phparray.Array)
		index := phparray.ScalarString(row.Value("index_name"))
		column := phparray.ScalarString(row.Value("column_name"))
		switch {
		case strings.HasSuffix(index, "_pkey"):
			primary.Append(column)
		case strings.HasSuffix(index, "_key"):
			add(unique, index, column)
		case strings.HasSuffix(index, "_idx"):
			add(indexes, index, column)
		}
	}
	return phparray.Of("primary key", primary, "unique keys", unique, "indexes", indexes), nil
}

// ChangeField is changeField().
func (s *Schema) ChangeField(ctx context.Context, table, field, fieldNew string, spec, newKeys *phparray.Array) error {
	if ok, err := s.FieldExists(ctx, table, field); err != nil {
		return err
	} else if !ok {
		return db.SchemaError(db.ErrSchemaObjectDoesNotExist, "Cannot change the definition of field '%s.%s': field doesn't exist.", table, field)
	}
	if field != fieldNew {
		if ok, err := s.FieldExists(ctx, table, fieldNew); err != nil {
			return err
		} else if ok {
			return db.SchemaError(db.ErrSchemaObjectExists, "Cannot rename field '%s.%s' to '%s': target field already exists.", table, field, fieldNew)
		}
	}
	if newKeys != nil && containsStrict(arrayOf(newKeys.Value("primary key")), fieldNew) {
		pk := arrayOf(newKeys.Value("primary key"))
		if err := db.EnsureNotNullPrimaryKey(pk.Values(), phparray.Of(fieldNew, spec)); err != nil {
			return err
		}
	}
	spec, err := s.processField(spec)
	if err != nil {
		return err
	}
	pgType := phparray.ScalarString(spec.Value("pgsql_type"))
	fieldDef := pgType
	switch pgType {
	case "serial":
		fieldDef = "int"
	case "bigserial":
		fieldDef = "bigint"
	}
	if (pgType == "varchar" || pgType == "character" || pgType == "text") && isset(spec, "length") {
		fieldDef += "(" + phparray.ScalarString(spec.Value("length")) + ")"
	} else if isset(spec, "precision") && isset(spec, "scale") {
		fieldDef += "(" + phparray.ScalarString(spec.Value("precision")) + ", " + phparray.ScalarString(spec.Value("scale")) + ")"
	}
	checks, err := s.QueryFieldInformation(ctx, table, field, "c")
	if err != nil {
		return err
	}
	seq, err := s.sequenceName(ctx, table, field)
	if err != nil {
		return err
	}
	ddl := func(sql string) error { return s.executeDdl(ctx, sql) }
	if seq != "" {
		if err := ddl("DROP SEQUENCE IF EXISTS " + seq + " CASCADE"); err != nil {
			return err
		}
	}
	for _, check := range checks {
		if err := ddl("ALTER TABLE {" + table + "} DROP CONSTRAINT [" + check + "]"); err != nil {
			return err
		}
	}
	if err := ddl("ALTER TABLE {" + table + "} ALTER COLUMN [" + field + "] DROP DEFAULT"); err != nil {
		return err
	}
	info, err := s.QueryTableInformation(ctx, table)
	if err != nil {
		return err
	}
	isBytea := info.BlobFields[field]
	if pgType != "bytea" {
		if isBytea {
			err = ddl("ALTER TABLE {" + table + "} ALTER [" + field + "] TYPE " + fieldDef + " USING convert_from([" + field + "], 'UTF8')")
		} else {
			err = ddl("ALTER TABLE {" + table + "} ALTER [" + field + "] TYPE " + fieldDef + " USING [" + field + "]::" + fieldDef)
		}
	} else if !isBytea {
		// PHP's statement ends in ";", which preprocessStatement() trims.
		err = ddl("ALTER TABLE {" + table + "} ALTER [" + field + "] TYPE " + fieldDef + ` USING decode(replace("` + field + `", E'\\', E'\\\\'), 'escape');`)
	}
	if err != nil {
		return err
	}
	if isset(spec, "not null") {
		action := "DROP NOT NULL"
		if phparray.ToBool(spec.Value("not null")) {
			action = "SET NOT NULL"
		}
		if err := ddl("ALTER TABLE {" + table + "} ALTER [" + field + "] " + action); err != nil {
			return err
		}
	}
	if pgType == "serial" || pgType == "bigserial" {
		seq := s.MakeSequenceName(table, fieldNew)
		if err := ddl("CREATE SEQUENCE " + seq + " OWNED BY {" + table + "}.[" + fieldNew + "]"); err != nil {
			return err
		}
		if _, err := s.query(ctx, "SELECT setval('"+seq+"', MAX(["+field+"])) FROM {"+table+"}", nil); err != nil {
			return err
		}
		if err := ddl("ALTER TABLE {" + table + "} ALTER [" + field + "] SET DEFAULT nextval(" + s.conn.Quote(seq) + ")"); err != nil {
			return err
		}
	}
	if field != fieldNew {
		if err := ddl("ALTER TABLE {" + table + "} RENAME [" + field + "] TO [" + fieldNew + "]"); err != nil {
			return err
		}
	}
	if !empty(spec, "unsigned") {
		if err := ddl("ALTER TABLE {" + table + "} ADD CHECK ([" + fieldNew + "] >= 0)"); err != nil {
			return err
		}
	}
	if isset(spec, "default") {
		if err := ddl("ALTER TABLE {" + table + "} ALTER COLUMN [" + fieldNew + "] SET DEFAULT " + s.conn.EscapeDefaultValue(spec.Value("default"))); err != nil {
			return err
		}
	}
	if !empty(spec, "description") {
		if err := ddl("COMMENT ON COLUMN {" + table + "}.[" + fieldNew + "] IS " + s.conn.PrepareComment(phparray.ScalarString(spec.Value("description")))); err != nil {
			return err
		}
	}
	if newKeys != nil {
		if err := s.createKeys(ctx, table, newKeys); err != nil {
			return err
		}
	}
	s.resetTableInformation(table)
	return nil
}

// createIndexSQL is _createIndexSql().
func (s *Schema) createIndexSQL(ctx context.Context, table, name string, fields *phparray.Array) (string, error) {
	id, err := s.ident(ctx, table, name, "idx")
	if err != nil {
		return "", err
	}
	return "CREATE INDEX " + id + " ON {" + table + "} (" + createKeySQL(fields) + ")", nil
}

// createKeys is _createKeys().
func (s *Schema) createKeys(ctx context.Context, table string, newKeys *phparray.Array) error {
	if isset(newKeys, "primary key") {
		if err := s.AddPrimaryKey(ctx, table, arrayOf(newKeys.Value("primary key"))); err != nil {
			return err
		}
	}
	if uk := arrayOf(newKeys.Value("unique keys")); isset(newKeys, "unique keys") && uk != nil {
		for _, k := range uk.Keys() {
			if err := s.AddUniqueKey(ctx, table, phparray.ScalarString(k), arrayOf(uk.Value(k))); err != nil {
				return err
			}
		}
	}
	if idx := arrayOf(newKeys.Value("indexes")); isset(newKeys, "indexes") && idx != nil {
		for _, k := range idx.Keys() {
			if err := s.AddIndex(ctx, table, phparray.ScalarString(k), arrayOf(idx.Value(k)), newKeys); err != nil {
				return err
			}
		}
	}
	return nil
}

// Comment is getComment(): the table's comment, or the column's; ok is false (PHP's
// FALSE) when there is none.
func (s *Schema) Comment(ctx context.Context, table, column string) (string, bool, error) {
	_, name := s.prefixInfo(table, true)
	var st *db.Statement
	var err error
	if column != "" {
		st, err = s.query(ctx, "SELECT col_description(oid, attnum) FROM pg_class, pg_attribute WHERE attrelid = oid AND relname = ? AND attname = ?", phparray.List(name, column))
	} else {
		st, err = s.query(ctx, "SELECT obj_description(oid, ?) FROM pg_class WHERE relname = ?", phparray.List("pg_class", name))
	}
	if err != nil {
		return "", false, err
	}
	v, ok, err := st.FetchField(0)
	if !ok || v == nil {
		return "", false, err
	}
	return phparray.ScalarString(v), true, err
}

// ExtensionExists is extensionExists().
func (s *Schema) ExtensionExists(ctx context.Context, name string) (bool, error) {
	return s.exists(ctx, "SELECT installed_version FROM pg_available_extensions WHERE name = :name", phparray.Of(":name", name))
}

// sequenceName is getSequenceName(): "" when the field has none.
func (s *Schema) sequenceName(ctx context.Context, table, column string) (string, error) {
	st, err := s.query(ctx, "SELECT pg_get_serial_sequence(:table, :column)", phparray.Of(":table", s.defaultSchema+"."+s.conn.Prefix()+table, ":column", column))
	if err != nil {
		return "", err
	}
	v, _, err := st.FetchField(0)
	return phparray.ScalarString(v), err
}

// MakeSequenceName is Connection::makeSequenceName(): the unquoted, prefixed
// "{table}_field_seq".
func (s *Schema) MakeSequenceName(table, field string) string {
	name := s.conn.PrefixTables("{" + table + "}_" + field + "_seq")
	return strings.ReplaceAll(name, `"`, "")
}

// CreateTable is createTable(): ErrSchemaObjectExists when the table exists.
func (s *Schema) CreateTable(ctx context.Context, name string, table *phparray.Array) error {
	if ok, err := s.TableExists(ctx, name, true); err != nil {
		return err
	} else if ok {
		return db.SchemaError(db.ErrSchemaObjectExists, "Table '%s' already exists.", name)
	}
	statements, err := s.createTableSQL(ctx, name, table)
	if err != nil {
		return err
	}
	for _, st := range statements {
		if err := s.executeDdl(ctx, st); err != nil {
			return err
		}
	}
	return nil
}

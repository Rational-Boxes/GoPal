package db

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// The write queries' exceptions. Each is also an ErrInvalidArgument, as they extend
// \InvalidArgumentException.
var (
	// ErrFieldsOverlap is FieldsOverlapException.
	ErrFieldsOverlap = errors.New("fields overlap")
	// ErrNoFields is NoFieldsException.
	ErrNoFields = errors.New("no fields")
	// ErrNoUniqueField is NoUniqueFieldException.
	ErrNoUniqueField = errors.New("no unique field")
	// ErrInvalidMergeQuery is InvalidMergeQueryException.
	ErrInvalidMergeQuery = errors.New("invalid merge query")
	// ErrBadMethodCall is \BadMethodCallException.
	ErrBadMethodCall = errors.New("bad method call")
)

type argumentError struct {
	kind error
	msg  string
}

func (e *argumentError) Error() string { return e.msg }
func (e *argumentError) Is(target error) bool {
	return target == e.kind || target == ErrInvalidArgument
}

func argumentErr(kind error, msg string) error { return &argumentError{kind, msg} }

// kindError is an exception of one class: its message is PHP's getMessage().
type kindError struct {
	kind error
	msg  string
}

func (e *kindError) Error() string        { return e.msg }
func (e *kindError) Is(target error) bool { return target == e.kind }

// LOB is a value bound as PDO::PARAM_LOB, as the pgsql queries bind blob fields.
type LOB string

// queryBase is Query: what every query object has.
type queryBase struct {
	conn            *Connection
	options         *phparray.Array
	uniqueID        string
	nextPlaceholder int
	// Comments are $comments.
	Comments []string
}

func newQueryBase(c *Connection, options *phparray.Array) queryBase {
	if options == nil {
		options = phparray.New()
	}
	return queryBase{conn: c, options: options, uniqueID: newUniqueIdentifier()}
}

// UniqueIdentifier is uniqueIdentifier().
func (q *queryBase) UniqueIdentifier() string { return q.uniqueID }

// NextPlaceholder is nextPlaceholder().
func (q *queryBase) NextPlaceholder() int {
	n := q.nextPlaceholder
	q.nextPlaceholder++
	return n
}

// Connection is getConnection().
func (q *queryBase) Connection() *Connection { return q.conn }

// Options is $queryOptions.
func (q *queryBase) Options() *phparray.Array { return q.options }

func (q *queryBase) queryOptions() QueryOptions { return queryOptionsOf(q.options) }

// QueryOptions is $queryOptions as prepareStatement() takes them.
func (q *queryBase) QueryOptions() QueryOptions { return q.queryOptions() }

func queryOptionsOf(options *phparray.Array) QueryOptions {
	var o QueryOptions
	if options != nil {
		o.AllowDelimiterInQuery = phparray.ToBool(options.Value("allow_delimiter_in_query"))
		o.AllowSquareBrackets = phparray.ToBool(options.Value("allow_square_brackets"))
	}
	return o
}

// The driver hooks of the write queries: PHP drivers subclass the queries, Go drivers
// implement these. Without them the generic Drupal query is used.
type (
	// InsertDriver replaces Insert's __toString() and execute().
	InsertDriver interface {
		InsertString(ctx context.Context, q *Insert) (string, error)
		ExecuteInsert(ctx context.Context, q *Insert) (any, error)
	}
	// UpdateDriver replaces Update's execute().
	UpdateDriver interface {
		ExecuteUpdate(ctx context.Context, q *Update) (int64, error)
	}
	// UpsertDriver is the driver's Upsert: its __toString() and execute().
	UpsertDriver interface {
		UpsertString(ctx context.Context, q *Upsert) (string, error)
		ExecuteUpsert(ctx context.Context, q *Upsert) (any, error)
	}
	// ImplicitCommitDriver is implemented by drivers that, like pgsql, run Delete and
	// Truncate in a "mimic_implicit_commit" savepoint inside a transaction.
	ImplicitCommitDriver interface {
		ImplicitCommitWrites() bool
	}
)

// StartImplicitCommit starts the "mimic_implicit_commit" savepoint the pgsql queries use
// in a transaction; t is nil outside one.
func (c *Connection) StartImplicitCommit(ctx context.Context) (context.Context, *Transaction, error) {
	if !c.InTransaction(ctx) {
		return ctx, nil, nil
	}
	return c.StartTransaction(ctx, "mimic_implicit_commit")
}

// isNumeric is is_numeric() for an array key (nil for none).
func isNumeric(k any) bool { return phparray.IsNumeric(k) }

// firstKey is key($array) on a fresh array: its first key, nil when empty.
func firstKey(a *phparray.Array) any {
	if a == nil || a.Len() == 0 {
		return nil
	}
	return a.Keys()[0]
}

func stringList(a *phparray.Array) []string {
	if a == nil {
		return nil
	}
	out := make([]string, 0, a.Len())
	for _, v := range a.Values() {
		out = append(out, phparray.ScalarString(v))
	}
	return out
}

// insertTrait is InsertTrait.
type insertTrait struct {
	// Table is $table.
	Table string
	// InsertFields, DefaultFields and InsertValues are $insertFields, $defaultFields and
	// $insertValues (each row as PHP gave it).
	InsertFields  []string
	DefaultFields []string
	InsertValues  []*phparray.Array
}

// fields is fields($fields, $values).
func (t *insertTrait) fields(fields, values *phparray.Array) {
	if len(t.InsertFields) > 0 {
		return
	}
	if values == nil || values.Len() == 0 {
		if !isNumeric(firstKey(fields)) {
			values = phparray.List(fields.Values()...)
			fields = phparray.List(fields.Keys()...)
		}
	}
	t.InsertFields = stringList(fields)
	if values != nil && values.Len() > 0 {
		t.InsertValues = append(t.InsertValues, values)
	}
}

// values is values($values).
func (t *insertTrait) values(values *phparray.Array) {
	if isNumeric(firstKey(values)) {
		t.InsertValues = append(t.InsertValues, values)
		return
	}
	if len(t.InsertFields) > 0 {
		row := phparray.New()
		for _, k := range t.InsertFields {
			row.Append(values.Value(k))
		}
		t.InsertValues = append(t.InsertValues, row)
	}
}

// InsertPlaceholderFragment is getInsertPlaceholderFragment(): "(…)" for each row, with
// "default" for each default field and :db_insert_placeholder_N for each value.
func InsertPlaceholderFragment(rows []*phparray.Array, defaultFields []string) []string {
	var out []string
	if len(rows) > 0 {
		max := 0
		for _, row := range rows {
			var ph []string
			for range defaultFields {
				ph = append(ph, "default")
			}
			next := max + row.Len()
			for i := max; i < next; i++ {
				ph = append(ph, fmt.Sprintf(":db_insert_placeholder_%d", i))
			}
			max = next
			out = append(out, "("+strings.Join(ph, ", ")+")")
		}
		return out
	}
	ph := make([]string, len(defaultFields))
	for i := range ph {
		ph[i] = "default"
	}
	return []string{"(" + strings.Join(ph, ", ") + ")"}
}

// Count is count(): the rows to insert.
func (t *insertTrait) Count() int { return len(t.InsertValues) }

func intersects(a, b []string) bool {
	set := map[string]bool{}
	for _, x := range a {
		set[x] = true
	}
	for _, x := range b {
		if set[x] {
			return true
		}
	}
	return false
}

// Insert is Drupal\Core\Database\Query\Insert.
type Insert struct {
	queryBase
	insertTrait
	// FromQuery is $fromQuery.
	FromQuery *Select
}

// Insert is insert($table, $options).
func (c *Connection) Insert(table string, options *phparray.Array) *Insert {
	return &Insert{queryBase: newQueryBase(c, options), insertTrait: insertTrait{Table: table}}
}

// Fields is fields($fields, $values): field => value pairs, or field names (with values).
func (q *Insert) Fields(fields, values *phparray.Array) *Insert {
	q.fields(fields, values)
	return q
}

// Values is values($values): a row by position, or by field name.
func (q *Insert) Values(values *phparray.Array) *Insert {
	q.values(values)
	return q
}

// UseDefaults is useDefaults($fields).
func (q *Insert) UseDefaults(fields ...string) *Insert {
	q.DefaultFields = fields
	return q
}

// From is from($query).
func (q *Insert) From(query *Select) *Insert {
	q.FromQuery = query
	return q
}

// Comment is comment().
func (q *Insert) Comment(comment string) *Insert {
	q.Comments = append(q.Comments, comment)
	return q
}

// PreExecute is preExecute(): false when there is nothing to insert.
func (q *Insert) PreExecute() (bool, error) {
	if intersects(q.InsertFields, q.DefaultFields) {
		return false, argumentErr(ErrFieldsOverlap, "You may not specify the same field to have a value and a schema-default value.")
	}
	if q.FromQuery != nil {
		names := phparray.New()
		for _, f := range q.FromQuery.Fields {
			names.Append(f.Alias)
		}
		for _, e := range q.FromQuery.Expressions {
			names.Append(e.Key)
		}
		q.fields(names, nil)
	} else if len(q.InsertFields)+len(q.DefaultFields) == 0 {
		return false, argumentErr(ErrNoFields, "There are no fields available to insert with.")
	}
	if len(q.InsertValues) == 0 && len(q.InsertFields) > 0 && q.FromQuery == nil {
		return false, nil
	}
	return true, nil
}

// String is __toString() of the generic Insert.
func (q *Insert) String() string {
	fields := append(append([]string{}, q.DefaultFields...), q.InsertFields...)
	comments := MakeComment(q.Comments)
	if q.FromQuery != nil {
		return comments + "INSERT INTO {" + q.Table + "} (" + strings.Join(fields, ", ") + ") " + q.FromQuery.String()
	}
	var ph []string
	for range q.DefaultFields {
		ph = append(ph, "default")
	}
	for len(ph) < len(q.InsertFields) {
		ph = append(ph, "?")
	}
	return comments + "INSERT INTO {" + q.Table + "} (" + strings.Join(fields, ", ") + ") VALUES (" + strings.Join(ph, ", ") + ")"
}

// SQL is the query the driver runs: its __toString().
func (q *Insert) SQL(ctx context.Context) (string, error) {
	if d, ok := q.conn.driver.(InsertDriver); ok {
		return d.InsertString(ctx, q)
	}
	return q.String(), nil
}

// Execute is execute(): the driver's last insert id, or nil (PHP's NULL).
func (q *Insert) Execute(ctx context.Context) (any, error) {
	if d, ok := q.conn.driver.(InsertDriver); ok {
		return d.ExecuteInsert(ctx, q)
	}
	return nil, invalidQuery("The database driver has no Insert implementation.")
}

// Update is Drupal\Core\Database\Query\Update.
type Update struct {
	queryBase
	// Table is $table; Condition is $condition.
	Table     string
	Condition *Condition
	// FieldValues is $fields; ExpressionFields is $expressionFields.
	FieldValues      *phparray.Array
	ExpressionFields []UpdateExpression
}

// UpdateExpression is an entry of $expressionFields: SQL, or a subquery (*Select).
type UpdateExpression struct {
	Field      string
	Expression any
	Arguments  *phparray.Array
}

// Update is update($table, $options).
func (c *Connection) Update(table string, options *phparray.Array) *Update {
	return &Update{queryBase: newQueryBase(c, options), Table: table, Condition: NewCondition("AND"), FieldValues: phparray.New()}
}

// Fields is fields($fields): field => value.
func (q *Update) Fields(fields *phparray.Array) *Update {
	if fields == nil {
		fields = phparray.New()
	}
	q.FieldValues = fields
	return q
}

// Expression is expression($field, $expression, $arguments): expression is SQL or a
// *Select.
func (q *Update) Expression(field string, expression any, arguments *phparray.Array) *Update {
	for i, e := range q.ExpressionFields {
		if e.Field == field {
			q.ExpressionFields[i] = UpdateExpression{field, expression, arguments}
			return q
		}
	}
	q.ExpressionFields = append(q.ExpressionFields, UpdateExpression{field, expression, arguments})
	return q
}

// AddCondition is condition($field, $value, $operator).
func (q *Update) AddCondition(field, value any, operator string) (*Update, error) {
	_, err := q.Condition.Condition(field, value, operator)
	return q, err
}

// Comment is comment().
func (q *Update) Comment(comment string) *Update {
	q.Comments = append(q.Comments, comment)
	return q
}

// remainingFields is $fields without the expression fields.
func (q *Update) remainingFields() *phparray.Array {
	fields := q.FieldValues.Copy()
	for _, e := range q.ExpressionFields {
		fields.Delete(e.Field)
	}
	return fields
}

// QueryArguments is getQueryArguments(): the field placeholders and the expressions'
// arguments.
func (q *Update) QueryArguments() (args, updateValues *phparray.Array, err error) {
	updateValues = phparray.New()
	for _, e := range q.ExpressionFields {
		if e.Arguments != nil && e.Arguments.Len() > 0 {
			addMissing(updateValues, e.Arguments)
		}
		if s, ok := e.Expression.(*Select); ok {
			if err := s.Compile(q.conn.driver, q); err != nil {
				return nil, nil, err
			}
			addMissing(updateValues, s.Arguments())
		}
	}
	args = phparray.New()
	for i, v := range q.remainingFields().Values() {
		args.Set(fmt.Sprintf(":db_update_placeholder_%d", i), v)
	}
	return args, updateValues, nil
}

// addMissing is $a += $b.
func addMissing(a, b *phparray.Array) {
	if b == nil {
		return
	}
	for _, k := range b.Keys() {
		if !a.Has(k) {
			a.Set(k, b.Value(k))
		}
	}
}

// SQL is __toString().
func (q *Update) SQL() (string, error) {
	var parts []string
	for _, e := range q.ExpressionFields {
		expr := phparray.ScalarString(e.Expression)
		if s, ok := e.Expression.(*Select); ok {
			if err := s.Compile(q.conn.driver, q); err != nil {
				return "", err
			}
			expr = " (" + s.String() + ")"
		}
		parts = append(parts, q.conn.EscapeField(e.Field)+"="+expr)
	}
	args, _, err := q.QueryArguments()
	if err != nil {
		return "", err
	}
	placeholders := args.Keys()
	for i, f := range q.remainingFields().Keys() {
		parts = append(parts, q.conn.EscapeField(phparray.ScalarString(f))+"="+phparray.ScalarString(placeholders[i]))
	}
	sql := MakeComment(q.Comments) + "UPDATE {" + q.conn.EscapeTable(q.Table) + "} SET " + strings.Join(parts, ", ")
	if q.Condition.Count() > 0 {
		if err := q.Condition.Compile(q.conn.driver, q); err != nil {
			return "", err
		}
		sql += "\nWHERE " + q.Condition.String()
	}
	return sql, nil
}

// Arguments is arguments().
func (q *Update) Arguments() (*phparray.Array, error) {
	args, _, err := q.QueryArguments()
	if err != nil {
		return nil, err
	}
	out := q.Condition.Arguments().Copy()
	addMissing(out, args)
	return out, nil
}

// Execute is execute(): the number of rows changed.
func (q *Update) Execute(ctx context.Context) (int64, error) {
	if d, ok := q.conn.driver.(UpdateDriver); ok {
		return d.ExecuteUpdate(ctx, q)
	}
	args, values, err := q.QueryArguments()
	if err != nil {
		return 0, err
	}
	addMissing(values, args)
	if q.Condition.Count() > 0 {
		if err := q.Condition.Compile(q.conn.driver, q); err != nil {
			return 0, err
		}
		for _, k := range q.Condition.Arguments().Keys() {
			values.Set(k, q.Condition.Arguments().Value(k))
		}
	}
	sql, err := q.SQL()
	if err != nil {
		return 0, err
	}
	return q.conn.executeRowCount(ctx, sql, q.queryOptions(), values, values)
}

// executeRowCount prepares sql with row counting, runs it with args and returns the row
// count; errors are reported with shown as the arguments.
func (c *Connection) executeRowCount(ctx context.Context, sql string, opts QueryOptions, args, shown *phparray.Array) (int64, error) {
	st, err := c.PrepareStatement(ctx, sql, opts, true)
	if err != nil {
		return 0, err
	}
	if err := st.Execute(ctx, args); err != nil {
		return 0, handleExecutionException(err, st.QueryString(), shown)
	}
	n, err := st.RowCount()
	return int64(n), err
}

// ExecuteStatement runs a prepared write statement for a driver hook: errors are reported
// with shown as the arguments, as PHP's handleExecutionException($e, $stmt, $shown).
func (c *Connection) ExecuteStatement(ctx context.Context, st *Statement, args, shown *phparray.Array) error {
	if err := st.Execute(ctx, args); err != nil {
		return handleExecutionException(err, st.QueryString(), shown)
	}
	return nil
}

// Delete is Drupal\Core\Database\Query\Delete.
type Delete struct {
	queryBase
	Table     string
	Condition *Condition
}

// Delete is delete($table, $options).
func (c *Connection) Delete(table string, options *phparray.Array) *Delete {
	return &Delete{queryBase: newQueryBase(c, options), Table: table, Condition: NewCondition("AND")}
}

// AddCondition is condition($field, $value, $operator).
func (q *Delete) AddCondition(field, value any, operator string) (*Delete, error) {
	_, err := q.Condition.Condition(field, value, operator)
	return q, err
}

// Comment is comment().
func (q *Delete) Comment(comment string) *Delete {
	q.Comments = append(q.Comments, comment)
	return q
}

// SQL is __toString().
func (q *Delete) SQL() (string, error) {
	sql := MakeComment(q.Comments) + "DELETE FROM {" + q.conn.EscapeTable(q.Table) + "} "
	if q.Condition.Count() > 0 {
		if err := q.Condition.Compile(q.conn.driver, q); err != nil {
			return "", err
		}
		sql += "\nWHERE " + q.Condition.String()
	}
	return sql, nil
}

// Execute is execute(): the number of rows deleted.
func (q *Delete) Execute(ctx context.Context) (int64, error) {
	return q.conn.implicitCommit(ctx, func(ctx context.Context) (int64, error) {
		values := phparray.New()
		if q.Condition.Count() > 0 {
			if err := q.Condition.Compile(q.conn.driver, q); err != nil {
				return 0, err
			}
			values = q.Condition.Arguments()
		}
		sql, err := q.SQL()
		if err != nil {
			return 0, err
		}
		return q.conn.executeRowCount(ctx, sql, q.queryOptions(), values, values)
	})
}

// implicitCommit runs fn in a "mimic_implicit_commit" savepoint when the driver wants one
// (ImplicitCommitDriver) and ctx is in a transaction.
func (c *Connection) implicitCommit(ctx context.Context, fn func(ctx context.Context) (int64, error)) (int64, error) {
	if d, ok := c.driver.(ImplicitCommitDriver); !ok || !d.ImplicitCommitWrites() {
		return fn(ctx)
	}
	ctx, savepoint, err := c.StartImplicitCommit(ctx)
	if err != nil {
		return 0, err
	}
	n, err := fn(ctx)
	if savepoint == nil {
		return n, err
	}
	if err != nil {
		if rerr := savepoint.Rollback(); rerr != nil {
			return 0, rerr
		}
		_ = savepoint.Close()
		return 0, err
	}
	if err := savepoint.CommitOrRelease(); err != nil {
		return 0, err
	}
	return n, savepoint.Close()
}

// Truncate is Drupal\Core\Database\Query\Truncate.
type Truncate struct {
	queryBase
	Table string
}

// Truncate is truncate($table, $options).
func (c *Connection) Truncate(table string, options *phparray.Array) *Truncate {
	return &Truncate{queryBase: newQueryBase(c, options), Table: table}
}

// SQL is __toString(): DELETE inside a transaction, as TRUNCATE would commit it on some
// databases.
func (q *Truncate) SQL(ctx context.Context) string {
	if q.conn.InTransaction(ctx) {
		return MakeComment(q.Comments) + "DELETE FROM {" + q.conn.EscapeTable(q.Table) + "}"
	}
	return MakeComment(q.Comments) + "TRUNCATE {" + q.conn.EscapeTable(q.Table) + "} "
}

// Execute is execute().
func (q *Truncate) Execute(ctx context.Context) (int64, error) {
	return q.conn.implicitCommit(ctx, func(ctx context.Context) (int64, error) {
		return q.conn.executeRowCount(ctx, q.SQL(ctx), q.queryOptions(), phparray.New(), phparray.New())
	})
}

// Upsert is Drupal\Core\Database\Query\Upsert.
type Upsert struct {
	queryBase
	insertTrait
	// Key is $key.
	Key []string
}

// Upsert is upsert($table, $options).
func (c *Connection) Upsert(table string, options *phparray.Array) *Upsert {
	return &Upsert{queryBase: newQueryBase(c, options), insertTrait: insertTrait{Table: table}}
}

// SetKey is key($field): the unique field or fields.
func (q *Upsert) SetKey(fields ...string) *Upsert {
	q.Key = fields
	return q
}

// Fields is fields($fields, $values).
func (q *Upsert) Fields(fields, values *phparray.Array) *Upsert {
	q.fields(fields, values)
	return q
}

// Values is values($values).
func (q *Upsert) Values(values *phparray.Array) *Upsert {
	q.values(values)
	return q
}

// UseDefaults is useDefaults($fields).
func (q *Upsert) UseDefaults(fields ...string) *Upsert {
	q.DefaultFields = fields
	return q
}

// PreExecute is preExecute().
func (q *Upsert) PreExecute() (bool, error) {
	if len(q.Key) == 0 {
		return false, argumentErr(ErrNoUniqueField, "There is no unique field specified.")
	}
	if intersects(q.InsertFields, q.DefaultFields) {
		return false, argumentErr(ErrFieldsOverlap, "You may not specify the same field to have a value and a schema-default value.")
	}
	if len(q.InsertFields)+len(q.DefaultFields) == 0 {
		return false, argumentErr(ErrNoFields, "There are no fields available to insert with.")
	}
	return len(q.InsertValues) > 0 || len(q.InsertFields) > 0, nil
}

// SQL is the driver's __toString().
func (q *Upsert) SQL(ctx context.Context) (string, error) {
	if d, ok := q.conn.driver.(UpsertDriver); ok {
		return d.UpsertString(ctx, q)
	}
	return "", invalidQuery("The database driver has no Upsert implementation.")
}

// Execute is execute(): the affected rows, or nil (PHP's NULL) with nothing to do.
func (q *Upsert) Execute(ctx context.Context) (any, error) {
	if d, ok := q.conn.driver.(UpsertDriver); ok {
		return d.ExecuteUpsert(ctx, q)
	}
	return nil, invalidQuery("The database driver has no Upsert implementation.")
}

// Merge statuses: execute() returns which query ran.
const (
	MergeStatusInsert = int64(1)
	MergeStatusUpdate = int64(2)
)

// Merge is Drupal\Core\Database\Query\Merge.
type Merge struct {
	queryBase
	Table, ConditionTable string
	Condition             *Condition
	// InsertFieldValues and UpdateFieldValues are $insertFields and $updateFields
	// (field => value); DefaultFields is $defaultFields.
	InsertFieldValues *phparray.Array
	UpdateFieldValues *phparray.Array
	DefaultFields     []string
	ExpressionFields  []UpdateExpression
	NeedsUpdate       bool
}

// Merge is merge($table, $options).
func (c *Connection) Merge(table string, options *phparray.Array) *Merge {
	return &Merge{queryBase: newQueryBase(c, options), Table: table, ConditionTable: table,
		Condition: NewCondition("AND"), InsertFieldValues: phparray.New(), UpdateFieldValues: phparray.New()}
}

func combine(fields, values *phparray.Array) *phparray.Array {
	if values == nil || values.Len() == 0 {
		if fields == nil {
			return phparray.New()
		}
		return fields
	}
	out := phparray.New()
	vs := values.Values()
	for i, k := range fields.Values() {
		if i < len(vs) {
			out.Set(k, vs[i])
		}
	}
	return out
}

// UpdateFields is updateFields($fields).
func (q *Merge) UpdateFields(fields *phparray.Array) *Merge {
	q.UpdateFieldValues = fields
	q.NeedsUpdate = true
	return q
}

// Expression is expression($field, $expression, $arguments).
func (q *Merge) Expression(field string, expression any, arguments *phparray.Array) *Merge {
	replaced := false
	for i, e := range q.ExpressionFields {
		if e.Field == field {
			q.ExpressionFields[i] = UpdateExpression{field, expression, arguments}
			replaced = true
		}
	}
	if !replaced {
		q.ExpressionFields = append(q.ExpressionFields, UpdateExpression{field, expression, arguments})
	}
	q.NeedsUpdate = true
	return q
}

// InsertFields is insertFields($fields, $values).
func (q *Merge) InsertFields(fields, values *phparray.Array) *Merge {
	q.InsertFieldValues = combine(fields, values)
	return q
}

// UseDefaults is useDefaults($fields).
func (q *Merge) UseDefaults(fields ...string) *Merge {
	q.DefaultFields = fields
	return q
}

// Fields is fields($fields, $values): both inserted and updated.
func (q *Merge) Fields(fields, values *phparray.Array) *Merge {
	f := combine(fields, values)
	for _, k := range f.Keys() {
		q.InsertFieldValues.Set(k, f.Value(k))
		q.UpdateFieldValues.Set(k, f.Value(k))
	}
	q.NeedsUpdate = true
	return q
}

// Keys is keys($fields, $values): inserted, and the merge's conditions.
func (q *Merge) Keys(fields, values *phparray.Array) (*Merge, error) {
	f := combine(fields, values)
	for _, k := range f.Keys() {
		q.InsertFieldValues.Set(k, f.Value(k))
		if _, err := q.Condition.Condition(phparray.ScalarString(k), f.Value(k), "="); err != nil {
			return q, err
		}
	}
	return q, nil
}

// Key is key($field, $value).
func (q *Merge) Key(field string, value any) (*Merge, error) {
	return q.Keys(phparray.Of(field, value), nil)
}

// AddCondition is condition($field, $value, $operator).
func (q *Merge) AddCondition(field, value any, operator string) (*Merge, error) {
	_, err := q.Condition.Condition(field, value, operator)
	return q, err
}

// SQL is __toString(), which a merge does not have.
func (q *Merge) SQL() (string, error) {
	return "", &kindError{ErrBadMethodCall, "The merge query can not be converted to a string"}
}

// Execute is execute(): MergeStatusInsert, MergeStatusUpdate, or nil (PHP's NULL).
func (q *Merge) Execute(ctx context.Context) (any, error) {
	if q.Condition.Count() == 0 {
		return nil, argumentErr(ErrInvalidMergeQuery, "Invalid merge query: no conditions")
	}
	sel := q.conn.Select(q.ConditionTable, "", nil)
	if _, err := sel.Condition(q.Condition, nil, "="); err != nil {
		return nil, err
	}
	sel.AddExpression("1", "", nil)
	exists := func() (bool, error) {
		st, err := sel.Execute(ctx)
		if err != nil {
			return false, err
		}
		v, ok, err := st.FetchField(0)
		return ok && phparray.ToBool(v), err
	}
	found, err := exists()
	if err != nil {
		return nil, err
	}
	if !found {
		insert := q.conn.Insert(q.Table, nil).Fields(q.InsertFieldValues, nil)
		if len(q.DefaultFields) > 0 {
			insert.UseDefaults(q.DefaultFields...)
		}
		_, err := insert.Execute(ctx)
		if err == nil {
			return MergeStatusInsert, nil
		}
		if !errors.Is(err, ErrIntegrityConstraintViolation) {
			return nil, err
		}
		found, ferr := exists()
		if ferr != nil {
			return nil, ferr
		}
		if !found {
			return nil, err
		}
	}
	if !q.NeedsUpdate {
		return nil, nil
	}
	update := q.conn.Update(q.Table, nil).Fields(q.UpdateFieldValues)
	if _, err := update.AddCondition(q.Condition, nil, "="); err != nil {
		return nil, err
	}
	for _, e := range q.ExpressionFields {
		update.Expression(e.Field, e.Expression, e.Arguments)
	}
	if _, err := update.Execute(ctx); err != nil {
		return nil, err
	}
	return MergeStatusUpdate, nil
}

// Where is where($snippet, $args).
func (q *Update) Where(snippet string, args *phparray.Array) *Update {
	q.Condition.Where(snippet, args)
	return q
}

// Where is where($snippet, $args).
func (q *Delete) Where(snippet string, args *phparray.Array) *Delete {
	q.Condition.Where(snippet, args)
	return q
}

// Where is where($snippet, $args).
func (q *Merge) Where(snippet string, args *phparray.Array) *Merge {
	q.Condition.Where(snippet, args)
	return q
}

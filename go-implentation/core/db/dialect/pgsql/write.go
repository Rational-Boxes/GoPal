package pgsql

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// This file is the pgsql driver's Insert, Update, Upsert, Delete and Truncate. They bind
// their values with bindParam() and run execute(NULL), so query()'s boolean filter does not
// apply (FALSE is sent as ''), blob fields are sent as PDO::PARAM_LOB, and errors are
// reported without their arguments.

var (
	_ db.InsertDriver         = Dialect{}
	_ db.UpdateDriver         = Dialect{}
	_ db.UpsertDriver         = Dialect{}
	_ db.ImplicitCommitDriver = Dialect{}
)

// ImplicitCommitWrites is true: Delete and Truncate run in a "mimic_implicit_commit"
// savepoint inside a transaction.
func (Dialect) ImplicitCommitWrites() bool { return true }

func schemaOf(c *db.Connection) *Schema { return c.Schema().(*Schema) }

// bindValue is a value as bindParam() binds it: a blob field's non-NULL value as a LOB.
func bindValue(info *TableInformation, field string, v any) any {
	if info.BlobFields[field] && v != nil {
		return db.LOB(phparray.ScalarString(v))
	}
	return v
}

// InsertString is Insert::__toString().
func (Dialect) InsertString(ctx context.Context, q *db.Insert) (string, error) {
	c := q.Connection()
	fields := escapeFields(c, append(append([]string{}, q.DefaultFields...), q.InsertFields...))
	query := db.MakeComment(q.Comments)
	if q.FromQuery != nil {
		list := " "
		if len(fields) > 0 {
			list = " (" + strings.Join(fields, ", ") + ") "
		}
		query += "INSERT INTO {" + q.Table + "}" + list + q.FromQuery.String()
	} else {
		query += "INSERT INTO {" + q.Table + "} (" + strings.Join(fields, ", ") + ") VALUES "
		query += strings.Join(db.InsertPlaceholderFragment(q.InsertValues, q.DefaultFields), ", ")
	}
	info, err := schemaOf(c).QueryTableInformation(ctx, q.Table)
	if err != nil {
		if errors.Is(err, db.ErrDatabase) {
			return query, nil
		}
		return "", err
	}
	if len(info.SerialFields) > 0 {
		query += " RETURNING " + info.SerialFields[0]
	}
	return query, nil
}

func escapeFields(c *db.Connection, fields []string) []string {
	out := make([]string, len(fields))
	for i, f := range fields {
		out[i] = c.EscapeField(f)
	}
	return out
}

// bindRows binds each row's values to :db_insert_placeholder_N and moves the serial
// fields' sequences past any explicit serial value, as Insert and Upsert do.
func bindRows(ctx context.Context, c *db.Connection, table string, info *TableInformation, fields []string, rows []*phparray.Array, positional bool) (*phparray.Array, error) {
	args := phparray.New()
	n := 0
	for _, row := range rows {
		if positional {
			row = phparray.List(row.Values()...)
		}
		for i, f := range fields {
			args.Set(fmt.Sprintf(":db_insert_placeholder_%d", n), bindValue(info, f, row.Value(int64(i))))
			n++
		}
		for i, serial := range info.SerialFields {
			key := -1
			for j, f := range fields {
				if f == serial {
					key = j
					break
				}
			}
			if key < 0 {
				continue
			}
			value := row.Value(int64(key))
			if !phparray.ToBool(value) {
				value = int64(1)
			}
			sql := "SELECT setval('" + info.Sequences[i] + "', GREATEST(MAX(" + serial + "), :serial_value)) FROM {" + table + "}"
			if _, err := c.Query(ctx, sql, phparray.Of(":serial_value", phparray.ToInt(value)), nil); err != nil {
				return nil, err
			}
		}
	}
	return args, nil
}

// executeInSavepoint runs fn in a "mimic_implicit_commit" savepoint when ctx is in a
// transaction; fn's error is reported for the statement with no arguments, as
// handleExecutionException($e, $stmt, []) does.
func executeInSavepoint(ctx context.Context, c *db.Connection, st *db.Statement, fn func(ctx context.Context) error) error {
	ctx, savepoint, err := c.StartImplicitCommit(ctx)
	if err != nil {
		return err
	}
	if savepoint != nil {
		defer savepoint.Close() //nolint:errcheck // __destruct after commit or rollback
	}
	err = fn(ctx)
	if err == nil && savepoint != nil {
		err = savepoint.CommitOrRelease()
	}
	if err != nil {
		if savepoint != nil {
			if rerr := savepoint.Rollback(); rerr != nil {
				return rerr
			}
		}
		return c.HandleExecutionException(err, st.QueryString(), phparray.New())
	}
	return nil
}

// ExecuteInsert is Insert::execute(): the first serial value the statement returns
// (FALSE when it returns no row), or nil (PHP's NULL).
func (Dialect) ExecuteInsert(ctx context.Context, q *db.Insert) (any, error) {
	ok, err := q.PreExecute()
	if err != nil || !ok {
		return nil, err
	}
	c := q.Connection()
	sql, err := q.SQL(ctx)
	if err != nil {
		return nil, err
	}
	st, err := c.PrepareStatement(ctx, sql, q.QueryOptions(), false)
	if err != nil {
		return nil, err
	}
	info, err := schemaOf(c).QueryTableInformation(ctx, q.Table)
	if err != nil {
		return nil, err
	}
	args, err := bindRows(ctx, c, q.Table, info, q.InsertFields, q.InsertValues, false)
	if err != nil {
		return nil, err
	}
	if q.FromQuery != nil {
		from, err := q.FromQuery.GetArguments(q.FromQuery)
		if err != nil {
			return nil, err
		}
		for _, k := range from.Keys() {
			args.Set(k, from.Value(k))
		}
	}
	var lastInsertID any
	err = executeInSavepoint(ctx, c, st, func(ctx context.Context) error {
		if err := st.ExecuteBound(ctx, args); err != nil {
			return err
		}
		if len(info.SerialFields) > 0 {
			v, ok, err := st.FetchField(0)
			if err != nil {
				return err
			}
			lastInsertID = v
			if !ok {
				lastInsertID = false
			}
		}
		if q.FromQuery != nil && len(info.SerialFields) > 0 {
			from := map[string]bool{}
			for _, f := range q.FromQuery.Fields {
				from[f.Alias] = true
			}
			for i, serial := range info.SerialFields {
				if len(q.FromQuery.Fields) == 0 || from[serial] {
					sql := "SELECT setval('" + info.Sequences[i] + "', MAX(" + serial + ")) FROM {" + q.Table + "}"
					if _, err := c.Query(ctx, sql, nil, nil); err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	q.InsertValues = nil
	return lastInsertID, nil
}

// ExecuteUpdate is Update::execute().
func (d Dialect) ExecuteUpdate(ctx context.Context, q *db.Update) (int64, error) {
	c := q.Connection()
	sql, err := q.SQL()
	if err != nil {
		return 0, err
	}
	st, err := c.PrepareStatement(ctx, sql, q.QueryOptions(), true)
	if err != nil {
		return 0, err
	}
	info, err := schemaOf(c).QueryTableInformation(ctx, q.Table)
	if err != nil {
		return 0, err
	}
	args := phparray.New()
	fields := q.FieldValues.Copy()
	for _, e := range q.ExpressionFields {
		if e.Arguments != nil {
			for _, k := range e.Arguments.Keys() {
				args.Set(k, e.Arguments.Value(k))
			}
		}
		if s, ok := e.Expression.(*db.Select); ok {
			if err := s.Compile(d, q); err != nil {
				return 0, err
			}
			for _, k := range s.Arguments().Keys() {
				args.Set(k, s.Arguments().Value(k))
			}
		}
		fields.Delete(e.Field)
	}
	for i, k := range fields.Keys() {
		field := phparray.ScalarString(k)
		args.Set(fmt.Sprintf(":db_update_placeholder_%d", i), bindValue(info, field, fields.Value(k)))
	}
	if q.Condition.Count() > 0 {
		if err := q.Condition.Compile(d, q); err != nil {
			return 0, err
		}
		for _, k := range q.Condition.Arguments().Keys() {
			args.Set(k, q.Condition.Arguments().Value(k))
		}
	}
	var n int64
	err = executeInSavepoint(ctx, c, st, func(ctx context.Context) error {
		if err := st.ExecuteBound(ctx, args); err != nil {
			return err
		}
		n, err = st.RowCount()
		return err
	})
	return n, err
}

// UpsertString is Upsert::__toString(): INSERT … ON CONFLICT (key) DO UPDATE SET each
// non-key field from EXCLUDED, or DO NOTHING.
func (Dialect) UpsertString(_ context.Context, q *db.Upsert) (string, error) {
	c := q.Connection()
	all := append(append([]string{}, q.DefaultFields...), q.InsertFields...)
	// array_combine() keeps the last of duplicate names at the first one's position.
	var names []string
	seen := map[string]bool{}
	for _, f := range all {
		if !seen[f] {
			seen[f] = true
			names = append(names, f)
		}
	}
	query := db.MakeComment(q.Comments) + "INSERT INTO {" + q.Table + "} (" + strings.Join(escapeFields(c, names), ", ") + ") VALUES "
	query += strings.Join(db.InsertPlaceholderFragment(q.InsertValues, q.DefaultFields), ", ")
	isKey := map[string]bool{}
	for _, k := range q.Key {
		isKey[k] = true
	}
	var update []string
	for _, f := range names {
		if !isKey[f] {
			e := c.EscapeField(f)
			update = append(update, e+" = EXCLUDED."+e)
		}
	}
	query += " ON CONFLICT (" + strings.Join(escapeFields(c, q.Key), ", ") + ") DO "
	if len(update) > 0 {
		return query + "UPDATE SET " + strings.Join(update, ", "), nil
	}
	return query + "NOTHING", nil
}

// ExecuteUpsert is Upsert::execute(): the affected rows, or nil (PHP's NULL).
func (d Dialect) ExecuteUpsert(ctx context.Context, q *db.Upsert) (any, error) {
	ok, err := q.PreExecute()
	if err != nil || !ok {
		return nil, err
	}
	c := q.Connection()
	sql, err := d.UpsertString(ctx, q)
	if err != nil {
		return nil, err
	}
	st, err := c.PrepareStatement(ctx, sql, q.QueryOptions(), true)
	if err != nil {
		return nil, err
	}
	info, err := schemaOf(c).QueryTableInformation(ctx, q.Table)
	if err != nil {
		return nil, err
	}
	args, err := bindRows(ctx, c, q.Table, info, q.InsertFields, q.InsertValues, true)
	if err != nil {
		return nil, err
	}
	q.InsertValues = nil
	var n int64
	err = executeInSavepoint(ctx, c, st, func(ctx context.Context) error {
		if err := st.ExecuteBound(ctx, args); err != nil {
			return err
		}
		n, err = st.RowCount()
		return err
	})
	if err != nil {
		return nil, err
	}
	return n, nil
}

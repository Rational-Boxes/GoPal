package config

import (
	"context"
	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// DatabaseStorage is Drupal\Core\Config\DatabaseStorage: configuration objects as PHP
// serialized arrays in a table with Drupal's schema (collection, name, data). It is the
// config.storage of a site (table "config"), and the storage of the export and import
// transformers (config_export, config_import) and of the snapshot (config_snapshot).
//
// Reads from a table that does not exist yet give nothing (as PHP catches the exception
// and checks tableExists()); the first write creates the table.
type DatabaseStorage struct {
	conn       *db.Connection
	table      string
	options    *phparray.Array
	collection string
}

var _ Storage = (*DatabaseStorage)(nil)

// NewDatabaseStorage is `new DatabaseStorage($connection, $table, $options, $collection)`.
func NewDatabaseStorage(conn *db.Connection, table string, options *phparray.Array, collection string) *DatabaseStorage {
	return &DatabaseStorage{conn: conn, table: table, options: options, collection: collection}
}

// Table is the storage's table name (without prefix).
func (s *DatabaseStorage) Table() string { return s.table }

func (s *DatabaseStorage) queryOptions() *db.QueryOptions {
	return nil
}

// orMissingTable is the catch block of the read methods: the error stands if the table
// exists, and is swallowed when there is no table yet.
func (s *DatabaseStorage) orMissingTable(ctx context.Context, err error) error {
	exists, terr := s.conn.Schema().TableExists(ctx, s.table, true)
	if terr != nil {
		return errors.Join(err, terr)
	}
	if exists {
		return err
	}
	return nil
}

// Exists is exists().
func (s *DatabaseStorage) Exists(ctx context.Context, name string) (bool, error) {
	st, err := s.conn.QueryRange(ctx, "SELECT 1 FROM {"+s.conn.EscapeTable(s.table)+"} WHERE [collection] = :collection AND [name] = :name", 0, 1,
		phparray.Of(":collection", s.collection, ":name", name), s.queryOptions())
	if err == nil {
		var v any
		v, _, err = st.FetchField(0)
		if err == nil {
			return phparray.ToBool(v), nil
		}
	}
	return false, s.orMissingTable(ctx, err)
}

// Read is read(): nil (PHP's FALSE) when the object is missing or its data is not an array.
func (s *DatabaseStorage) Read(ctx context.Context, name string) (*phparray.Array, error) {
	st, err := s.conn.Query(ctx, "SELECT [data] FROM {"+s.conn.EscapeTable(s.table)+"} WHERE [collection] = :collection AND [name] = :name",
		phparray.Of(":collection", s.collection, ":name", name), s.queryOptions())
	if err == nil {
		raw, ok, ferr := st.FetchField(0)
		if ferr == nil {
			if !ok {
				return nil, nil
			}
			return s.Decode(phparray.ScalarString(raw)), nil
		}
		err = ferr
	}
	return nil, s.orMissingTable(ctx, err)
}

// ReadMultiple is readMultiple(): name => data in the database's order. Undecodable rows
// keep a nil value, as PHP keeps FALSE.
func (s *DatabaseStorage) ReadMultiple(ctx context.Context, names []string) (*phparray.Array, error) {
	out := phparray.New()
	if len(names) == 0 {
		return out, nil
	}
	list := phparray.New()
	for _, n := range names {
		list.Append(n)
	}
	st, err := s.conn.Query(ctx, "SELECT [name], [data] FROM {"+s.conn.EscapeTable(s.table)+"} WHERE [collection] = :collection AND [name] IN ( :names[] )",
		phparray.Of(":collection", s.collection, ":names[]", list), s.queryOptions())
	if err == nil {
		var rows *phparray.Array
		rows, err = st.FetchAllKeyed(0, 1)
		if err == nil {
			for k, v := range rows.All() {
				out.Set(phpKeyString(k), s.Decode(phparray.ScalarString(v)))
			}
			return out, nil
		}
	}
	return out, s.orMissingTable(ctx, err)
}

// Write is write(): a failing write creates the table and tries again.
func (s *DatabaseStorage) Write(ctx context.Context, name string, data *phparray.Array) (bool, error) {
	if data == nil {
		data = phparray.New()
	}
	encoded, err := s.Encode(data)
	if err != nil {
		return false, errorf(ErrStorage, "%s", err.Error())
	}
	ok, err := s.doWrite(ctx, name, encoded)
	if err == nil {
		return ok, nil
	}
	// If there was an exception, try to create the table.
	if s.ensureTableExists(ctx) {
		return s.doWrite(ctx, name, encoded)
	}
	// Some other failure that we can not recover from.
	return false, &storageError{msg: err.Error(), cause: err}
}

// storageError is a StorageException with its previous exception.
type storageError struct {
	msg   string
	cause error
}

func (e *storageError) Error() string        { return e.msg }
func (e *storageError) Is(target error) bool { return target == ErrStorage }
func (e *storageError) Unwrap() error        { return e.cause }

func (s *DatabaseStorage) doWrite(ctx context.Context, name, data string) (bool, error) {
	n, err := s.conn.Upsert(s.table, s.options).SetKey("collection", "name").
		Fields(phparray.Of("collection", s.collection, "name", name, "data", data), nil).
		Execute(ctx)
	if err != nil {
		return false, err
	}
	return phparray.ToBool(n), nil
}

// ensureTableExists is ensureTableExists(): true when the table was created or another
// process created it first.
func (s *DatabaseStorage) ensureTableExists(ctx context.Context) bool {
	err := s.conn.Schema().CreateTable(ctx, s.table, DatabaseStorageSchema())
	if err == nil {
		return true
	}
	// If another process has already created the config table, attempting to recreate it
	// fails (a DatabaseException); that is fine.
	return errors.Is(err, db.ErrSchemaObjectExists) || errors.Is(err, db.ErrSchema) || errors.Is(err, db.ErrDatabase)
}

// EnsureTableExists creates the table when it is missing (what Drupal's installer gets
// from the first write).
func (s *DatabaseStorage) EnsureTableExists(ctx context.Context) error {
	exists, err := s.conn.Schema().TableExists(ctx, s.table, true)
	if err != nil || exists {
		return err
	}
	return s.conn.Schema().CreateTable(ctx, s.table, DatabaseStorageSchema())
}

// DatabaseStorageSchema is DatabaseStorage::schemaDefinition().
func DatabaseStorageSchema() *phparray.Array {
	return phparray.Of(
		"description", "The base table for configuration data.",
		"fields", phparray.Of(
			"collection", phparray.Of(
				"description", "Primary Key: Config object collection.",
				"type", "varchar_ascii", "length", int64(255), "not null", true, "default", "",
			),
			"name", phparray.Of(
				"description", "Primary Key: Config object name.",
				"type", "varchar_ascii", "length", int64(255), "not null", true, "default", "",
			),
			"data", phparray.Of(
				"description", "A serialized configuration object data.",
				"type", "blob", "not null", false, "size", "big",
			),
		),
		"primary key", phparray.List("collection", "name"),
	)
}

// Delete is delete(). Unlike the reads, a missing table is an error.
func (s *DatabaseStorage) Delete(ctx context.Context, name string) (bool, error) {
	q := s.conn.Delete(s.table, s.options)
	if _, err := q.AddCondition("collection", s.collection, "="); err != nil {
		return false, err
	}
	if _, err := q.AddCondition("name", name, "="); err != nil {
		return false, err
	}
	n, err := q.Execute(ctx)
	return n > 0, err
}

// Rename is rename().
func (s *DatabaseStorage) Rename(ctx context.Context, name, newName string) (bool, error) {
	q := s.conn.Update(s.table, s.options).Fields(phparray.Of("name", newName))
	if _, err := q.AddCondition("name", name, "="); err != nil {
		return false, err
	}
	if _, err := q.AddCondition("collection", s.collection, "="); err != nil {
		return false, err
	}
	n, err := q.Execute(ctx)
	return n > 0, err
}

// Encode is encode(): PHP's serialize().
func (s *DatabaseStorage) Encode(data *phparray.Array) (string, error) {
	return serialization.PHPSerialize(data)
}

// Decode is decode(): unserialize(), nil unless the result is an array.
func (s *DatabaseStorage) Decode(raw string) *phparray.Array {
	v, err := serialization.PHPUnserialize(raw)
	if err != nil {
		return nil
	}
	a, _ := v.(*phparray.Array)
	return a
}

// ListAll is listAll(): ordered by name. The prefix is used in a LIKE pattern without
// escaping, as in PHP ("_" and "%" in it are wildcards), and PostgreSQL's LIKE is
// case-insensitive (ILIKE).
func (s *DatabaseStorage) ListAll(ctx context.Context, prefix string) ([]string, error) {
	q := s.conn.Select(s.table, "", s.options)
	q.AddFields(s.table, "name")
	_, err := q.Condition("collection", s.collection, "=")
	if err == nil {
		_, err = q.Condition("name", prefix+"%", "LIKE")
	}
	if err == nil {
		q.OrderBy("collection", "ASC").OrderBy("name", "ASC")
		var st *db.Statement
		st, err = q.Execute(ctx)
		if err == nil {
			var col []any
			col, err = st.FetchCol(0)
			if err == nil {
				names := make([]string, 0, len(col))
				for _, v := range col {
					names = append(names, phparray.ScalarString(v))
				}
				return names, nil
			}
		}
	}
	return []string{}, s.orMissingTable(ctx, err)
}

// DeleteAll is deleteAll().
func (s *DatabaseStorage) DeleteAll(ctx context.Context, prefix string) (bool, error) {
	q := s.conn.Delete(s.table, s.options)
	_, err := q.AddCondition("name", prefix+"%", "LIKE")
	if err == nil {
		_, err = q.AddCondition("collection", s.collection, "=")
	}
	if err == nil {
		var n int64
		n, err = q.Execute(ctx)
		if err == nil {
			return n > 0, nil
		}
	}
	return false, s.orMissingTable(ctx, err)
}

// CreateCollection is createCollection().
func (s *DatabaseStorage) CreateCollection(collection string) Storage {
	return NewDatabaseStorage(s.conn, s.table, s.options, collection)
}

// CollectionName is getCollectionName().
func (s *DatabaseStorage) CollectionName() string { return s.collection }

// AllCollectionNames is getAllCollectionNames().
func (s *DatabaseStorage) AllCollectionNames(ctx context.Context) ([]string, error) {
	st, err := s.conn.Query(ctx, "SELECT DISTINCT [collection] FROM {"+s.conn.EscapeTable(s.table)+"} WHERE [collection] <> :collection ORDER by [collection]",
		phparray.Of(":collection", DefaultCollection), nil)
	if err == nil {
		var col []any
		col, err = st.FetchCol(0)
		if err == nil {
			names := make([]string, 0, len(col))
			for _, v := range col {
				names = append(names, phparray.ScalarString(v))
			}
			return names, nil
		}
	}
	return []string{}, s.orMissingTable(ctx, err)
}

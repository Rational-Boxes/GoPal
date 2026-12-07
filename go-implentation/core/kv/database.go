package kv

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// DatabaseTable is the table of DatabaseStorage.
const DatabaseTable = "key_value"

// DatabaseSchema is DatabaseStorage::schemaDefinition().
func DatabaseSchema() *phparray.Array {
	return phparray.Of(
		"description", "Generic key-value storage table. See the state system for an example.",
		"fields", phparray.Of(
			"collection", phparray.Of("description", "A named collection of key and value pairs.", "type", "varchar_ascii", "length", int64(128), "not null", true, "default", ""),
			"name", phparray.Of("description", "The key of the key-value pair. As KEY is a SQL reserved keyword, name was chosen instead.", "type", "varchar_ascii", "length", int64(128), "not null", true, "default", ""),
			"value", phparray.Of("description", "The value.", "type", "blob", "not null", true, "size", "big"),
		),
		"primary key", phparray.List("collection", "name"),
	)
}

// DatabaseStore is Drupal\Core\KeyValueStore\DatabaseStorage: one collection of the
// key_value table. Values are encoded with serialization.ValueEncode (decision 3: JSON,
// not PHP serialize()). The table is created on the first write when it is missing.
type DatabaseStore struct {
	conn       *db.Connection
	collection string
	table      string
}

var _ Store = (*DatabaseStore)(nil)

// NewDatabaseStore is `new DatabaseStorage($collection, $serializer, $connection)`.
func NewDatabaseStore(conn *db.Connection, collection string) *DatabaseStore {
	return &DatabaseStore{conn: conn, collection: collection, table: DatabaseTable}
}

// DatabaseFactory is KeyValueDatabaseFactory.
type DatabaseFactory struct{ Conn *db.Connection }

// Get is get($collection).
func (f DatabaseFactory) Get(collection string) Store { return NewDatabaseStore(f.Conn, collection) }

// CollectionName is getCollectionName().
func (s *DatabaseStore) CollectionName() string { return s.collection }

func (s *DatabaseStore) ensureTable(ctx context.Context) error {
	exists, err := s.conn.Schema().TableExists(ctx, s.table, true)
	if err != nil || exists {
		return err
	}
	return s.conn.Schema().CreateTable(ctx, s.table, DatabaseSchema())
}

func (s *DatabaseStore) tableExists(ctx context.Context) (bool, error) {
	return s.conn.Schema().TableExists(ctx, s.table, true)
}

// Has is has().
func (s *DatabaseStore) Has(ctx context.Context, key string) (bool, error) {
	m, err := s.GetMultiple(ctx, []string{key})
	if err != nil {
		return false, err
	}
	_, ok := m[key]
	return ok, nil
}

// Get is get().
func (s *DatabaseStore) Get(ctx context.Context, key string) (any, error) {
	m, err := s.GetMultiple(ctx, []string{key})
	if err != nil {
		return nil, err
	}
	return m[key], nil
}

func (s *DatabaseStore) fetch(ctx context.Context, keys []string, all bool) (map[string]any, error) {
	out := map[string]any{}
	if ok, err := s.tableExists(ctx); err != nil || !ok {
		return out, err
	}
	q := s.conn.Select(s.table, "kv", nil).AddFields("kv", "name", "value")
	if _, err := q.Condition("collection", s.collection, "="); err != nil {
		return nil, err
	}
	if !all {
		list := make([]any, len(keys))
		for i, k := range keys {
			list[i] = k
		}
		if _, err := q.Condition("name", phparray.List(list...), "IN"); err != nil {
			return nil, err
		}
	}
	st, err := q.Execute(ctx)
	if err != nil {
		return nil, err
	}
	mode := db.FetchAssociative
	rows, err := st.FetchAllAssoc("name", &mode)
	if err != nil {
		return nil, err
	}
	for name, row := range rows.All() {
		var raw string
		if r, ok := row.(*phparray.Array); ok {
			raw = phparray.ScalarString(r.Value("value"))
		}
		v, err := serialization.ValueDecode([]byte(raw))
		if err != nil {
			return nil, err
		}
		out[phparray.ScalarString(name)] = v
	}
	return out, nil
}

// GetMultiple is getMultiple().
func (s *DatabaseStore) GetMultiple(ctx context.Context, keys []string) (map[string]any, error) {
	if len(keys) == 0 {
		return map[string]any{}, nil
	}
	return s.fetch(ctx, keys, false)
}

// GetAll is getAll().
func (s *DatabaseStore) GetAll(ctx context.Context) (map[string]any, error) {
	return s.fetch(ctx, nil, true)
}

// Set is set().
func (s *DatabaseStore) Set(ctx context.Context, key string, value any) error {
	if err := s.ensureTable(ctx); err != nil {
		return err
	}
	encoded, err := serialization.ValueEncode(value)
	if err != nil {
		return err
	}
	m, err := s.conn.Merge(s.table, nil).Keys(phparray.List("name", "collection"), phparray.List(key, s.collection))
	if err != nil {
		return err
	}
	_, err = m.Fields(phparray.List("value"), phparray.List(string(encoded))).Execute(ctx)
	return err
}

// SetIfNotExists is setIfNotExists().
func (s *DatabaseStore) SetIfNotExists(ctx context.Context, key string, value any) (bool, error) {
	ok, err := s.Has(ctx, key)
	if err != nil || ok {
		return false, err
	}
	return true, s.Set(ctx, key, value)
}

// SetMultiple is setMultiple().
func (s *DatabaseStore) SetMultiple(ctx context.Context, data map[string]any) error {
	for k, v := range data {
		if err := s.Set(ctx, k, v); err != nil {
			return err
		}
	}
	return nil
}

// Rename is rename().
func (s *DatabaseStore) Rename(ctx context.Context, key, newKey string) error {
	if ok, err := s.tableExists(ctx); err != nil || !ok {
		return err
	}
	if _, err := s.conn.Query(ctx, "UPDATE {"+s.table+"} SET name = :new WHERE collection = :collection AND name = :key",
		phparray.Of(":new", newKey, ":collection", s.collection, ":key", key), nil); err != nil {
		return err
	}
	return nil
}

// Delete is delete().
func (s *DatabaseStore) Delete(ctx context.Context, key string) error {
	return s.DeleteMultiple(ctx, []string{key})
}

// DeleteMultiple is deleteMultiple().
func (s *DatabaseStore) DeleteMultiple(ctx context.Context, keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	if ok, err := s.tableExists(ctx); err != nil || !ok {
		return err
	}
	list := make([]any, len(keys))
	for i, k := range keys {
		list[i] = k
	}
	d, err := s.conn.Delete(s.table, nil).AddCondition("collection", s.collection, "=")
	if err != nil {
		return err
	}
	if _, err := d.AddCondition("name", phparray.List(list...), "IN"); err != nil {
		return err
	}
	_, err = d.Execute(ctx)
	return err
}

// DeleteAll is deleteAll().
func (s *DatabaseStore) DeleteAll(ctx context.Context) error {
	if ok, err := s.tableExists(ctx); err != nil || !ok {
		return err
	}
	d, err := s.conn.Delete(s.table, nil).AddCondition("collection", s.collection, "=")
	if err != nil {
		return err
	}
	_, err = d.Execute(ctx)
	return err
}

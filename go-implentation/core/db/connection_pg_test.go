package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

func mustQuery(t *testing.T, conn *db.Connection, sql string, args *phparray.Array) *db.Statement {
	t.Helper()
	s, err := conn.Query(context.Background(), sql, args, nil)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// people creates {test_people} with three rows.
func people(t *testing.T, conn *db.Connection) {
	t.Helper()
	mustQuery(t, conn, "CREATE TABLE {test_people} (id SERIAL PRIMARY KEY, name VARCHAR(64) NOT NULL UNIQUE, age INT, job VARCHAR(64))", nil)
	for _, p := range [][]any{{"John", 25, "Singer"}, {"George", 27, "Singer"}, {"Ringo", 28, "Drummer"}} {
		mustQuery(t, conn, "INSERT INTO {test_people} (name, age, job) VALUES (:name, :age, :job)",
			phparray.Of(":name", p[0], ":age", p[1], ":job", p[2]))
	}
}

// TestConnectionPostgreSQL runs Connection against a throwaway PostgreSQL database.
func TestConnectionPostgreSQL(t *testing.T) {
	ctx := context.Background()
	conn := pgtest.Open(t)
	people(t, conn)

	t.Run("select builder with expanded IN", func(t *testing.T) {
		q := conn.Select("test_people", "p", nil)
		q.AddFields("p", "name", "age")
		if _, err := q.Condition("p.name", phparray.List("John", "Ringo"), "IN"); err != nil {
			t.Fatal(err)
		}
		q.OrderBy("p.age", "DESC")
		s, err := q.Execute(ctx)
		if !assert.NoError(t, err) {
			return
		}
		rows, err := s.FetchAllKeyed(0, 1)
		assert.NoError(t, err)
		assert.True(t, phparray.Of("Ringo", "28", "John", "25").Identical(rows), rows)
	})
	t.Run("count query", func(t *testing.T) {
		q := conn.Select("test_people", "p", nil)
		q.AddFields("p", "id")
		if _, err := q.Condition("job", "Singer", "="); err != nil {
			t.Fatal(err)
		}
		s, err := q.CountQuery().Execute(ctx)
		if !assert.NoError(t, err) {
			return
		}
		v, ok, err := s.FetchField(0)
		assert.NoError(t, err)
		assert.True(t, ok)
		assert.Same(t, "2", v)
	})
	t.Run("array placeholder", func(t *testing.T) {
		s := mustQuery(t, conn, "SELECT name FROM {test_people} WHERE age IN (:ages[]) ORDER BY name", phparray.Of(":ages[]", phparray.List(25, 28)))
		col, err := s.FetchCol(0)
		assert.NoError(t, err)
		assert.Equal(t, []any{"John", "Ringo"}, col)
	})
	t.Run("fetch modes", func(t *testing.T) {
		q := "SELECT name, age FROM {test_people} ORDER BY age"
		s := mustQuery(t, conn, q, nil)
		list := db.FetchList
		row, ok, err := s.Fetch(&list)
		assert.True(t, ok && err == nil)
		assert.Equal(t, []any{"John", "25"}, row.([]any))
		assoc, ok, _ := s.FetchAssoc()
		assert.True(t, ok)
		assert.True(t, phparray.Of("name", "George", "age", "27").Identical(assoc))
		assert.Equal(t, 1, s.Key())
		obj, ok, _ := s.FetchObject(func(r *phparray.Array, _ []any) any { return "person " + r.Value("name").(string) }, nil)
		assert.True(t, ok)
		assert.Equal(t, any("person Ringo"), obj)
		_, ok, _ = s.Fetch(nil)
		assert.False(t, ok)

		all, err := mustQuery(t, conn, q, nil).FetchAllAssoc("name", nil)
		assert.NoError(t, err)
		assert.Equal(t, []any{"John", "George", "Ringo"}, all.Keys())

		s = mustQuery(t, conn, q, nil)
		s.SetFetchMode(db.FetchColumn, 1, nil)
		ages, err := s.FetchAll(nil, -1, nil)
		assert.NoError(t, err)
		assert.Equal(t, []any{"25", "27", "28"}, ages)

		// pdo_pgsql's PdoResult reads each row by position: a column the row does not
		// have is NULL (PHP warns), not an empty result.
		missing, err := mustQuery(t, conn, q, nil).FetchAllKeyed(0, 5)
		assert.NoError(t, err)
		assert.True(t, phparray.Of("John", nil, "George", nil, "Ringo", nil).Identical(missing), missing)
	})
	t.Run("row count", func(t *testing.T) {
		s, err := conn.PrepareStatement(ctx, "UPDATE {test_people} SET job = 'Musician' WHERE job = :job", db.QueryOptions{}, true)
		if !assert.NoError(t, err) {
			return
		}
		assert.NoError(t, s.Execute(ctx, phparray.Of(":job", "Singer")))
		n, err := s.RowCount()
		assert.NoError(t, err)
		assert.Equal(t, int64(2), n)
		_, err = mustQuery(t, conn, "SELECT 1", nil).RowCount()
		assert.ErrorIs(t, err, db.ErrRowCount)
	})
	t.Run("query range", func(t *testing.T) {
		s, err := conn.QueryRange(ctx, "SELECT name FROM {test_people} ORDER BY age", 1, 1, nil, nil)
		if !assert.NoError(t, err) {
			return
		}
		col, _ := s.FetchCol(0)
		assert.Equal(t, []any{"George"}, col)
	})
	t.Run("integrity constraint violation", func(t *testing.T) {
		_, err := conn.Query(ctx, "INSERT INTO {test_people} (name) VALUES (:name)", phparray.Of(":name", "John"), nil)
		assert.ErrorIs(t, err, db.ErrIntegrityConstraintViolation)
		var de *db.DatabaseError
		if assert.True(t, asDatabaseError(err, &de)) {
			assert.Equal(t, "23505", de.Code)
		}
		_, err = conn.Query(ctx, "SELECT nope FROM {test_people}", nil, nil)
		assert.ErrorIs(t, err, db.ErrDatabase)
		assert.False(t, isIntegrity(err))
	})
	t.Run("delimiter refused", func(t *testing.T) {
		_, err := conn.Query(ctx, "SELECT 1; SELECT 2", nil, nil)
		assert.ErrorIs(t, err, db.ErrInvalidArgument)
	})
}

// TestConnectionPrefixAndSchema opens connections with a table prefix and a schema.
func TestConnectionPrefixAndSchema(t *testing.T) {
	ctx := context.Background()
	opts := pgtest.Options(t)
	base, err := pgsql.Open(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Close()
	mustQuery(t, base, "CREATE SCHEMA other", nil)

	prefixed := opts.Copy()
	prefixed.Set("prefix", "p_")
	pc, err := pgsql.Open(ctx, prefixed)
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	people(t, pc)
	s := mustQuery(t, base, "SELECT count(*) FROM p_test_people", nil)
	n, _, _ := s.FetchField(0)
	assert.Same(t, "3", n)

	schema := opts.Copy()
	schema.Set("schema", "oth-er")
	sc, err := pgsql.Open(ctx, schema)
	if err != nil {
		t.Fatal(err)
	}
	defer sc.Close()
	assert.Same(t, "other", sc.ConnectionOptions().Value("schema"))
	people(t, sc)
	s = mustQuery(t, base, "SELECT count(*) FROM other.test_people", nil)
	n, _, _ = s.FetchField(0)
	assert.Same(t, "3", n)
	assert.Equal(t, opts.Value("database").(string)+".other.test_people", sc.FullQualifiedTableName("test_people"))
	assert.Equal(t, opts.Value("database").(string)+".public.p_x", pc.FullQualifiedTableName("x"))

	missing := opts.Copy()
	missing.Set("database", "no_such_database")
	_, err = pgsql.Open(ctx, missing)
	assert.ErrorIs(t, err, db.ErrDatabaseNotFound)
}

func asDatabaseError(err error, target **db.DatabaseError) bool { return errors.As(err, target) }

func isIntegrity(err error) bool { return errors.Is(err, db.ErrIntegrityConstraintViolation) }

package pgsql_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// fetchMethods are the statement calls of fetch_duplicate_columns.php, by name.
var fetchMethods = map[string]func(s *db.Statement) (any, error){
	"fetch":             func(s *db.Statement) (any, error) { return fetchMode(s, nil) },
	"fetch Associative": func(s *db.Statement) (any, error) { return fetchMode(s, ptr(db.FetchAssociative)) },
	"fetch List":        func(s *db.Statement) (any, error) { return fetchMode(s, ptr(db.FetchList)) },
	"fetch Object":      func(s *db.Statement) (any, error) { return fetchMode(s, ptr(db.FetchObject)) },
	"fetch PDO::FETCH_NUM": func(s *db.Statement) (any, error) {
		m, err := db.PDOToFetchAs(db.PDOFetchNum)
		if err != nil {
			return nil, err
		}
		return fetchMode(s, &m)
	},
	"setFetchMode Column 1, fetch": func(s *db.Statement) (any, error) {
		s.SetFetchMode(db.FetchColumn, 1, nil)
		return fetchMode(s, nil)
	},
	"setFetchMode Column 2, fetch": func(s *db.Statement) (any, error) {
		s.SetFetchMode(db.FetchColumn, 2, nil)
		return fetchMode(s, nil)
	},
	"fetchObject": func(s *db.Statement) (any, error) {
		v, _, err := s.FetchObject(nil, nil)
		return v, err
	},
	// stdClass: the properties are the row (Go has no stdClass).
	"fetchObject stdClass": func(s *db.Statement) (any, error) {
		v, _, err := s.FetchObject(func(row *phparray.Array, _ []any) any { return row }, nil)
		return v, err
	},
	"fetchAssoc": func(s *db.Statement) (any, error) {
		v, _, err := s.FetchAssoc()
		return v, err
	},
	"fetchField 0": func(s *db.Statement) (any, error) { return fetchField(s, 0) },
	"fetchField 1": func(s *db.Statement) (any, error) { return fetchField(s, 1) },
	"fetchField 2": func(s *db.Statement) (any, error) { return fetchField(s, 2) },
	"fetchField 3": func(s *db.Statement) (any, error) { return fetchField(s, 3) },
	"fetchCol 0":   func(s *db.Statement) (any, error) { return s.FetchCol(0) },
	"fetchCol 1":   func(s *db.Statement) (any, error) { return s.FetchCol(1) },
	"fetchCol 2":   func(s *db.Statement) (any, error) { return s.FetchCol(2) },
	"fetchCol 3":   func(s *db.Statement) (any, error) { return s.FetchCol(3) },
	"fetchAll":     func(s *db.Statement) (any, error) { return s.FetchAll(nil, -1, nil) },
	"fetchAll Associative": func(s *db.Statement) (any, error) {
		return s.FetchAll(ptr(db.FetchAssociative), -1, nil)
	},
	"fetchAll List":     func(s *db.Statement) (any, error) { return s.FetchAll(ptr(db.FetchList), -1, nil) },
	"fetchAll Column 2": func(s *db.Statement) (any, error) { return s.FetchAll(ptr(db.FetchColumn), 2, nil) },
	"fetchAll PDO::FETCH_NUM": func(s *db.Statement) (any, error) {
		m, err := db.PDOToFetchAs(db.PDOFetchNum)
		if err != nil {
			return nil, err
		}
		return s.FetchAll(&m, -1, nil)
	},
	"fetchAllAssoc x": func(s *db.Statement) (any, error) { return s.FetchAllAssoc("x", nil) },
	"fetchAllAssoc x Associative": func(s *db.Statement) (any, error) {
		return s.FetchAllAssoc("x", ptr(db.FetchAssociative))
	},
	"fetchAllAssoc x List": func(s *db.Statement) (any, error) { return s.FetchAllAssoc("x", ptr(db.FetchList)) },
	"setFetchMode Column 1, fetchAllAssoc x Column": func(s *db.Statement) (any, error) {
		s.SetFetchMode(db.FetchColumn, 1, nil)
		return s.FetchAllAssoc("x", ptr(db.FetchColumn))
	},
	"setFetchMode Column 2, fetchAllAssoc x Column": func(s *db.Statement) (any, error) {
		s.SetFetchMode(db.FetchColumn, 2, nil)
		return s.FetchAllAssoc("x", ptr(db.FetchColumn))
	},
	"fetchAllAssoc encode": func(s *db.Statement) (any, error) {
		return s.FetchAllAssoc("encode", ptr(db.FetchAssociative))
	},
	"fetchAllKeyed 0 1": func(s *db.Statement) (any, error) { return s.FetchAllKeyed(0, 1) },
	"fetchAllKeyed 1 0": func(s *db.Statement) (any, error) { return s.FetchAllKeyed(1, 0) },
	"fetchAllKeyed 0 2": func(s *db.Statement) (any, error) { return s.FetchAllKeyed(0, 2) },
	"fetchAllKeyed 2 0": func(s *db.Statement) (any, error) { return s.FetchAllKeyed(2, 0) },
	"foreach": func(s *db.Statement) (any, error) {
		rows := phparray.New()
		err := s.Each(func(key int, row any) bool {
			rows.Set(key, row)
			return true
		})
		return rows, err
	},
}

func ptr(m db.FetchAs) *db.FetchAs { return &m }

func fetchMode(s *db.Statement, m *db.FetchAs) (any, error) {
	v, _, err := s.Fetch(m)
	return v, err
}

func fetchField(s *db.Statement, i int) (any, error) {
	v, _, err := s.FetchField(i)
	return v, err
}

// phpFetchValue is a recorded value: {"array": pairs} and {"object": class, "props": pairs}
// both become a PHP array (Gopal's objects are *phparray.Array).
func phpFetchValue(v any) any {
	a, ok := v.(*phparray.Array)
	if !ok {
		return v
	}
	pairs, ok := a.Value("array").(*phparray.Array)
	if !ok {
		pairs = a.Value("props").(*phparray.Array)
	}
	out := phparray.New()
	for _, p := range pairs.Values() {
		kv := p.(*phparray.Array).Values()
		out.Set(kv[0], phpFetchValue(kv[1]))
	}
	return out
}

// goFetchValue is a fetched value as PHP holds it: lists ([]any) become PHP lists.
func goFetchValue(v any) any {
	switch x := v.(type) {
	case []any:
		out := phparray.New()
		for _, e := range x {
			out.Append(goFetchValue(e))
		}
		return out
	case *phparray.Array:
		out := phparray.New()
		for k, e := range x.All() {
			out.Set(k, goFetchValue(e))
		}
		return out
	}
	return v
}

// TestFetchDuplicateColumnsPHP replays testdata/fetch_duplicate_columns_php.json
// (scripts/reference-fixtures/fetch_duplicate_columns.php): results whose columns share a
// name, fetched in every mode through Drupal's pgsql statement on the reference site. Keyed
// rows keep the last value under the shared name; List and Column rows (FETCH_NUM,
// fetchField, fetchCol, fetchAllKeyed) keep every column by position.
func TestFetchDuplicateColumnsPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/fetch_duplicate_columns_php.json")
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	v, err := decode(dec)
	if err != nil {
		t.Fatal(err)
	}
	conn := pgtest.Open(t)
	ctx := context.Background()
	for _, c := range v.(*phparray.Array).Values() {
		c := c.(*phparray.Array)
		query, method := c.Value("query").(string), c.Value("method").(string)
		t.Run(query+"/"+method, func(t *testing.T) {
			call, ok := fetchMethods[method]
			if !assert.True(t, ok, "no Go call for ", method) {
				return
			}
			s, err := conn.Query(ctx, query, nil, nil)
			if !assert.NoError(t, err) {
				return
			}
			got, err := call(s)
			want := c.Value("result")
			if w, ok := want.(*phparray.Array); ok && w.Has("error") {
				assert.Equal(t, "ValueError", w.Value("error").(string))
				if assert.True(t, errors.Is(err, db.ErrInvalidColumn), err) {
					assert.Equal(t, w.Value("message").(string), err.Error())
				}
				return
			}
			if !assert.NoError(t, err) {
				return
			}
			wantV, gotV := phpFetchValue(want), goFetchValue(got)
			if wa, ok := wantV.(*phparray.Array); ok {
				assert.True(t, wa.Identical(gotV), "\nwant: ", wantV, "\n got: ", gotV)
				return
			}
			assert.Same(t, wantV, gotV)
		})
	}
}

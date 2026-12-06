package db_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// orderedJSON decodes JSON as PHP's json_decode($json, TRUE) does: objects and arrays
// become *phparray.Array in document order, integral numbers int64.
func orderedJSON(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	return decodeOrdered(dec)
}

func decodeOrdered(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch x := tok.(type) {
	case json.Delim:
		out := phparray.New()
		for dec.More() {
			if x == '{' {
				k, err := dec.Token()
				if err != nil {
					return nil, err
				}
				v, err := decodeOrdered(dec)
				if err != nil {
					return nil, err
				}
				out.Set(k.(string), v)
				continue
			}
			v, err := decodeOrdered(dec)
			if err != nil {
				return nil, err
			}
			out.Append(v)
		}
		_, err := dec.Token() // the closing delimiter
		return out, err
	case json.Number:
		if n, err := x.Int64(); err == nil {
			return n, nil
		}
		f, _ := x.Float64()
		return f, nil
	}
	return tok, nil
}

// pairs is a [[key, value], …] list as an array.
func pairs(v any) *phparray.Array {
	out := phparray.New()
	for _, p := range v.(*phparray.Array).Values() {
		kv := p.(*phparray.Array).Values()
		out.Set(kv[0], kv[1])
	}
	return out
}

// TestExpandArgumentsPHP replays testdata/expand_arguments.json: expandArguments() and
// getProvider() of the reference site's pgsql connection.
func TestExpandArgumentsPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/expand_arguments.json")
	if err != nil {
		t.Fatal(err)
	}
	v, err := orderedJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	doc := v.(*phparray.Array)
	conn := db.NewConnection(pgsql.Dialect{}, nil)
	assert.Equal(t, doc.Value("provider").(string), conn.Provider())

	for i, c := range doc.Value("cases").(*phparray.Array).Values() {
		c := c.(*phparray.Array)
		in := c.Value("input").(*phparray.Array)
		want := c.Value("want").(*phparray.Array)
		query := in.Value("query").(string)
		args := pairs(in.Value("args"))
		modified, err := db.ExpandArguments(&query, args)
		if msg, ok := want.Get("error"); ok {
			assert.ErrorIs(t, err, db.ErrInvalidArgument, i)
			if err != nil {
				assert.Equal(t, msg.(string), "InvalidArgumentException: "+err.Error(), i)
			}
			continue
		}
		assert.NoError(t, err, i)
		assert.Equal(t, want.Value("query").(string), query, i)
		assert.Equal(t, want.Value("modified").(bool), modified, i)
		assert.True(t, pairs(want.Value("args")).Identical(args), i, args)
	}
}

// TestConnectionBehaviour covers what the PHP tests reach only through a kernel.
func TestConnectionBehaviour(t *testing.T) {
	t.Run("provider", func(t *testing.T) {
		for ns, want := range map[string]string{
			`Drupal\mysql\Driver\Database\mysql`: "mysql",
			`Drupal\Core\Database\Driver\pgsql`:  "core",
			`Drupal\MyDriver\Driver`:             "core",
			`Other\pgsql\Driver`:                 "core",
			`Drupal`:                             "core",
		} {
			conn := newStubConnection(phparray.Of("namespace", ns))
			assert.Equal(t, want, conn.Provider(), ns)
		}
	})
	t.Run("target and key are set once", func(t *testing.T) {
		conn := newStubConnection(nil)
		conn.SetTarget("replica")
		conn.SetTarget("default")
		conn.SetKey("default")
		conn.SetKey("other")
		assert.Equal(t, "replica", conn.Target())
		assert.Equal(t, "default", conn.Key())
	})
	t.Run("options", func(t *testing.T) {
		opts := phparray.Of("database", "drupal", "prefix", "p_")
		conn := db.NewConnection(pgsql.Dialect{}, opts)
		assert.Equal(t, "drupal.public.p_node", conn.FullQualifiedTableName("node"))
		assert.Equal(t, "drupal.p_node", newStubConnection(opts).FullQualifiedTableName("node"))
		assert.Equal(t, `"p_node" n`, conn.PrefixTables("{node} n"))
		assert.Equal(t, `Drupal\pgsql\Driver\Database\pgsql`, conn.ConnectionOptions().Value("namespace").(string))
		assert.False(t, opts.Has("namespace"), "the caller's options are not changed")
		assert.Same(t, "", db.NewConnection(pgsql.Dialect{}, nil).ConnectionOptions().Value("prefix"))
		empty := newStubConnection(phparray.Of("namespace", ""))
		assert.Same(t, stubNamespace, empty.ConnectionOptions().Value("namespace"), "empty() namespaces are replaced")
	})
	t.Run("driver classes are remembered", func(t *testing.T) {
		db.RegisterDriverClass(stubNamespace, "PagerSelectExtender")
		t.Cleanup(func() { db.UnregisterDriverClasses(stubNamespace) })
		conn := newStubConnection(nil)
		got, _ := conn.DriverClass("PagerSelectExtender")
		assert.Equal(t, stubNamespace+`\PagerSelectExtender`, got)
		db.UnregisterDriverClasses(stubNamespace)
		got, _ = conn.DriverClass("PagerSelectExtender")
		assert.Equal(t, stubNamespace+`\PagerSelectExtender`, got)
		got, _ = conn.DriverClass("Other")
		assert.Equal(t, "Other", got)
	})
	t.Run("PHP arrays are value lists", func(t *testing.T) {
		c := db.NewCondition("AND")
		_, err := c.Condition("f", phparray.New(), "IN")
		assert.ErrorIs(t, err, db.ErrInvalidQuery)
		_, err = c.Condition("f", phparray.List(1, 2), "=")
		assert.ErrorIs(t, err, db.ErrInvalidQuery)
		_, err = c.Condition("f", phparray.Of("k", 1, "j", 2), "IN")
		assert.NoError(t, err)
		assert.Equal(t, []any{1, 2}, c.Items[0].Value.([]any))
	})
	t.Run("unknown fetch mode", func(t *testing.T) {
		_, err := db.PDOToFetchAs(99)
		assert.ErrorIs(t, err, db.ErrFetchMode)
		assert.ErrorContains(t, err, "Fetch mode 99 is not supported. Use supported modes only.")
	})
	t.Run("backtrace without database frames keeps the last", func(t *testing.T) {
		stack := []db.Frame{{File: "a", Class: "X"}, {File: "b", Class: "Y", Function: "f"}}
		assert.Equal(t, stack[1:], db.RemoveDatabaseEntriesFromDebugBacktrace(stack, "Z"))
		assert.Len(t, 0, db.RemoveDatabaseEntriesFromDebugBacktrace(nil, "Z"))
		_, ok := db.CallerFromBacktrace([]db.Frame{{Function: "f"}})
		assert.False(t, ok)
		got, ok := db.CallerFromBacktrace([]db.Frame{{File: "a", Line: 3}})
		assert.True(t, ok)
		assert.Equal(t, db.Frame{File: "a", Line: 3, Args: []any{}}, got)
	})
}

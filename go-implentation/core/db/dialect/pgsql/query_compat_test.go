package pgsql_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// decode reads JSON as json_decode($json, TRUE): ordered arrays, int64 for integers.
func decode(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch x := tok.(type) {
	case json.Delim:
		out := phparray.New()
		for dec.More() {
			if x == '{' {
				k, _ := dec.Token()
				v, err := decode(dec)
				if err != nil {
					return nil, err
				}
				out.Set(k.(string), v)
				continue
			}
			v, err := decode(dec)
			if err != nil {
				return nil, err
			}
			out.Append(v)
		}
		_, err := dec.Token()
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

// errorKinds maps the PHP exception classes to the Go errors.
var errorKinds = map[string]error{
	`Drupal\Core\Database\DatabaseExceptionWrapper`:              db.ErrDatabase,
	`Drupal\Core\Database\IntegrityConstraintViolationException`: db.ErrIntegrityConstraintViolation,
	"InvalidArgumentException":                                   db.ErrInvalidArgument,
}

// serverVersionMessages are cases whose server message changed in PostgreSQL 15 (the
// reference runs 16); only the error kind is compared below that.
var serverVersionMessages = map[string]bool{"dollar digit tag": true}

// lineExcerpt is libpq's "LINE n: …" excerpt and caret, which Go does not reproduce.
var lineExcerpt = regexp.MustCompile(`\nLINE \d+: [^\n]*\n *\^`)

// TestQueryPHP replays testdata/query_php.json: queries run through Drupal's pgsql
// connection (PDO with emulated prepares and stringified fetches) on the reference site,
// against a fresh database here.
func TestQueryPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/query_php.json")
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
	// The reference site's key_value table and one of its rows, for the unique violation.
	for _, sql := range []string{
		`CREATE TABLE {key_value} (collection VARCHAR(128) NOT NULL DEFAULT '', name VARCHAR(128) NOT NULL DEFAULT '', value BYTEA NOT NULL, CONSTRAINT key_value____pkey PRIMARY KEY (collection, name))`,
		`INSERT INTO {key_value} (collection, name, value) VALUES ('state', 'twig_extension_hash_prefix', 'x')`,
	} {
		if _, err := conn.Query(ctx, sql, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range v.(*phparray.Array).Values() {
		c := c.(*phparray.Array)
		name := c.Value("name").(string)
		t.Run(name, func(t *testing.T) {
			args := phparray.New()
			for _, p := range c.Value("args").(*phparray.Array).Values() {
				kv := p.(*phparray.Array).Values()
				args.Set(kv[0], kv[1])
			}
			var opts db.QueryOptions
			if o, ok := c.Value("options").(*phparray.Array); ok {
				opts.AllowDelimiterInQuery = phparray.ToBool(o.Value("allow_delimiter_in_query"))
				opts.AllowSquareBrackets = phparray.ToBool(o.Value("allow_square_brackets"))
			}
			s, err := conn.Query(ctx, c.Value("query").(string), args, &opts)
			if class, ok := c.Get("error"); ok {
				kind := errorKinds[class.(string)]
				if !assert.ErrorIs(t, err, kind, class) {
					return
				}
				if serverVersionMessages[name] && serverVersion(t, conn) < 150000 {
					return
				}
				want := lineExcerpt.ReplaceAllString(c.Value("message").(string), "")
				assert.Equal(t, want, err.Error())
				return
			}
			if !assert.NoError(t, err) {
				return
			}
			rows, err := s.FetchAll(nil, -1, nil)
			assert.NoError(t, err)
			wantRows := c.Value("rows").(*phparray.Array).Values()
			if !assert.Equal(t, len(wantRows), len(rows)) {
				return
			}
			for i, wr := range wantRows {
				want := phparray.New()
				for _, p := range wr.(*phparray.Array).Values() {
					kv := p.(*phparray.Array).Values()
					val := kv[1]
					if h, ok := val.(*phparray.Array); ok {
						b, _ := hex.DecodeString(h.Value("hex").(string))
						val = string(b)
					}
					want.Set(kv[0], val)
				}
				got := rows[i].(*phparray.Array)
				assert.True(t, want.Identical(got), i, "\nwant: ", want, "\n got: ", got)
			}
		})
	}
}

// serverVersion is server_version_num.
func serverVersion(t *testing.T, conn *db.Connection) int64 {
	s, err := conn.Query(context.Background(), "SHOW server_version_num", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	v, _, _ := s.FetchField(0)
	n, _ := strconv.ParseInt(v.(string), 10, 64)
	return n
}

package db_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db/dialect/pgsql"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TestEscapingPGSQLPHP replays testdata/escaping_pgsql.json.
func TestEscapingPGSQLPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/escaping_pgsql.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Input struct {
			Names    []string            `json:"names"`
			Comments [][]string          `json:"comments"`
			Likes    []string            `json:"likes"`
			Prefixes []string            `json:"prefixes"`
			Stmts    [][]json.RawMessage `json:"stmts"`
		} `json:"input"`
		Output struct {
			Names    [][]string `json:"names"`
			Comments [][]string `json:"comments"`
			Likes    []string   `json:"likes"`
			Prefixes [][]string `json:"prefixes"`
			Stmts    []struct {
				SQL   string `json:"sql"`
				Error string `json:"error"`
			} `json:"stmts"`
		} `json:"output"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	d := pgsql.Dialect{}
	q := db.Identifiers{Start: `"`, End: `"`}
	for i, n := range doc.Input.Names {
		got := []string{d.EscapeField(n), d.EscapeAlias(n), d.EscapeTable(n), d.EscapeDatabase(n), d.QuoteIdentifiers(n)}
		assert.Same(t, strings.Join(doc.Output.Names[i], "|"), strings.Join(got, "|"), n)
	}
	for i, list := range doc.Input.Comments {
		assert.Same(t, doc.Output.Comments[i][0], db.MakeComment(list), list)
		assert.Same(t, doc.Output.Comments[i][1], db.FilterComment(strings.Join(list, "|")), list)
	}
	for i, s := range doc.Input.Likes {
		assert.Same(t, doc.Output.Likes[i], db.EscapeLike(s), s)
	}
	for i, p := range doc.Input.Prefixes {
		assert.Same(t, doc.Output.Prefixes[i][1], q.PrefixTables(p, "SELECT {a}, {b.c} FROM {t} x}"), p)
	}
	for i, s := range doc.Input.Stmts {
		var query string
		var options map[string]bool
		_ = json.Unmarshal(s[0], &query)
		_ = json.Unmarshal(s[1], &options)
		got, err := q.PreprocessStatement("", query, db.StatementOptions{
			AllowDelimiterInQuery: options["allow_delimiter_in_query"],
			AllowSquareBrackets:   options["allow_square_brackets"],
		})
		want := doc.Output.Stmts[i]
		if want.Error != "" {
			if assert.ErrorIs(t, err, db.ErrInvalidArgument, query) {
				assert.Same(t, want.Error, "InvalidArgumentException: "+err.Error())
			}
			continue
		}
		assert.NoError(t, err, query)
		assert.Same(t, want.SQL, got, query)
	}
}

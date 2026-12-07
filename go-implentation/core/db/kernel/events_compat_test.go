package kernel_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// eventsPHP is testdata/events_php.json: the statement events and query log of Drupal's
// pgsql driver for the operations replayed by TestEventsCompat.
type eventsPHP struct {
	Prefix string `json:"prefix"`
	Result struct {
		Events []map[string]any `json:"events"`
		Log    []map[string]any `json:"log"`
	} `json:"result"`
}

// libpqLine is libpq's "LINE n:" excerpt of an error position, which Go does not
// reproduce.
var libpqLine = regexp.MustCompile(`\nLINE \d+: [^\n]*\n *\^`)

// thrownClass is the PHP class of a database exception.
func thrownClass(err error) string {
	switch {
	case errors.Is(err, db.ErrIntegrityConstraintViolation):
		return `Drupal\Core\Database\IntegrityConstraintViolationException`
	case errors.Is(err, db.ErrDatabase):
		return `Drupal\Core\Database\DatabaseExceptionWrapper`
	}
	return err.Error()
}

// TestEventsCompat replays the operations of the reference site's probe (see the JSON's
// source) and compares the statement events and the query log with PHP's. Table prefixes
// are replaced by {prefix} and the keys "probe" and "default" are the same connection.
// Arguments compare with PHP's ==, as PDO turns the bound values of query() into strings
// in place, which the events' arrays show.
func TestEventsCompat(t *testing.T) {
	raw, err := os.ReadFile("testdata/events_php.json")
	if err != nil {
		t.Fatal(err)
	}
	var want eventsPHP
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	KernelTestBase_setUp(t)
	must(0, connection.Schema().CreateTable(ctx, "test", arr(
		"fields", arr(
			"id", arr("type", "serial", "not null", true),
			"name", arr("type", "varchar", "length", int64(255), "not null", true, "default", ""),
			"age", arr("type", "int", "not null", false),
		),
		"primary key", list("id"),
		"unique keys", arr("name", list("name")),
	)))

	var events []map[string]any
	record := func(_ context.Context, e any) error {
		entry := map[string]any{}
		var start *db.StatementExecutionStartEvent
		var end *db.StatementExecutionEndEvent
		switch e := e.(type) {
		case *db.StatementExecutionStartEvent:
			entry["event"], start = "StatementExecutionStartEvent", e
		case *db.StatementExecutionEndEvent:
			entry["event"], end = "StatementExecutionEndEvent", e
		case *db.StatementExecutionFailureEvent:
			entry["event"], end = "StatementExecutionFailureEvent", &e.StatementExecutionEndEvent
			entry["exception_class"] = e.ExceptionClass
			entry["exception_code"] = e.ExceptionCode
			entry["exception_message"] = e.ExceptionMessage
		}
		if start != nil {
			entry["key"], entry["target"], entry["query"], entry["args"] = start.Key, start.Target, start.QueryString, start.Args
		} else {
			entry["key"], entry["target"], entry["query"], entry["args"] = end.Key, end.Target, end.QueryString, end.Args
		}
		events = append(events, entry)
		return nil
	}
	for _, name := range db.AllStatementEvents() {
		dispatcher.listen(name, record)
	}
	thrown := func(err error) {
		if err != nil {
			events = append(events, map[string]any{"thrown": thrownClass(err)})
		}
	}

	// Scenario "events".
	must(0, connection.EnableEvents(db.AllStatementEvents()...))
	must(connection.Query(ctx, "SELECT 1 AS one", nil, nil))
	_, err = connection.Query(ctx, "bananas on the palm tree", nil, nil)
	thrown(err)
	must(connection.Query(ctx, "SELECT :a AS a, :b AS b", arr(":a", int64(1), ":b", true), nil))
	must(connection.Insert("test", nil).Fields(arr("name", "John", "age", int64(25)), nil).Execute(ctx))
	_, err = connection.Insert("test", nil).Fields(arr("name", "John", "age", int64(26)), nil).Execute(ctx)
	thrown(err)
	q := connection.Select("test", "t", nil).AddFields("t", "name")
	must(q.Condition("age", int64(25), ""))
	must(must(q.Execute(ctx)).FetchAll(nil, -1, nil))
	must(0, connection.DisableEvents(db.AllStatementEvents()...))
	must(connection.Query(ctx, "SELECT 2", nil, nil))

	if assert.Len(t, len(want.Result.Events), events, "events") {
		for i, w := range want.Result.Events {
			compareEvent(t, want.Prefix, w, events[i])
		}
	}

	// Scenario "log".
	must(database.StartLog("probe_log", "default"))
	must(must(connection.Query(ctx, "SELECT [name] FROM {test} WHERE [age] > :age", arr(":age", int64(20)), nil)).FetchCol(0))
	txCtx, transaction := must2(connection.StartTransaction(ctx, ""))
	must(connection.Insert("test", nil).Fields(arr("name", "Paul", "age", int64(26)), nil).Execute(txCtx))
	update := connection.Update("test", nil).Fields(arr("age", int64(27)))
	must(update.AddCondition("name", "Paul", ""))
	must(update.Execute(txCtx))
	must(0, transaction.Close())
	_, err = connection.Query(ctx, "SELECT [nope] FROM {test}", nil, nil)
	assert.ErrorIs(t, err, db.ErrDatabase)
	log := database.GetLog("probe_log", "default")
	if assert.Len(t, len(want.Result.Log), log, "log") {
		for i, w := range want.Result.Log {
			got := log[i]
			// The caller differs by nature: PHP's is the probe script, Go's this test.
			compareEvent(t, want.Prefix, map[string]any{"query": w["query"], "args": w["args"], "target": w["target"]},
				map[string]any{"query": got.Query, "args": got.Args, "target": got.Target})
		}
	}
	// adapt: PHP's getLog() of an ended logging key warns "Undefined array key" and returns
	// NULL; Go returns an empty list.
	assert.Len(t, 0, database.GetLog("probe_log", "default"))
}

// must2 is must for two results.
func must2[A, B any](a A, b B, err error) (A, B) {
	must(0, err)
	return a, b
}

func compareEvent(t *testing.T, prefix string, want, got map[string]any) {
	t.Helper()
	for k, w := range want {
		g := got[k]
		w, g = unprefix(w, prefix), unprefix(g, kernelTestPrefix)
		switch k {
		case "key":
			if w == "probe" {
				w = "default"
			}
		case "exception_message":
			w = libpqLine.ReplaceAllString(w.(string), "")
		}
		if !phparray.LooseEqual(w, g) {
			t.Errorf("%s: %s\n want: %#v\n  got: %#v", want["query"], k, w, g)
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("%s: unexpected %s %#v", want["query"], k, got[k])
		}
	}
}

// unprefix replaces the table prefix by {prefix} in a string or the values of an array; a
// decoded JSON array or object becomes a PHP array.
func unprefix(v any, prefix string) any {
	switch v := testkitArray(v).(type) {
	case string:
		return strings.ReplaceAll(v, prefix, "{prefix}")
	case *phparray.Array:
		out := phparray.New()
		for k, x := range v.All() {
			out.Set(k, unprefix(x, prefix))
		}
		return out
	default:
		return v
	}
}

// testkitArray is a decoded JSON value as a PHP array ([] and {} are both arrays).
func testkitArray(v any) any {
	switch v := v.(type) {
	case []any:
		return phparray.List(v...)
	case map[string]any:
		a := phparray.New()
		for k, x := range v {
			a.Set(k, x)
		}
		return a
	}
	return v
}

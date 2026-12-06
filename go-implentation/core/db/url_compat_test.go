package db_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// jsonOptions turns decoded JSON options into a PHP array: whole numbers are ints.
func jsonOptions(m map[string]any, order []string) *phparray.Array {
	out := phparray.New()
	for _, k := range order {
		v := m[k]
		if f, ok := v.(float64); ok && f == float64(int64(f)) {
			v = int64(f)
		}
		out.Set(k, v)
	}
	return out
}

// orderedKeys reads the keys of a JSON object in document order.
func orderedKeys(raw json.RawMessage) []string {
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	_, _ = dec.Token()
	var keys []string
	for dec.More() {
		k, _ := dec.Token()
		keys = append(keys, k.(string))
		var skip json.RawMessage
		_ = dec.Decode(&skip)
	}
	return keys
}

// TestURLConversionPHP replays testdata/url_conversion.json.
func TestURLConversionPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/url_conversion.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		URLs []struct {
			URL    string `json:"url"`
			Result struct {
				Info  json.RawMessage `json:"info"`
				Error string          `json:"error"`
			} `json:"result"`
		} `json:"urls"`
		Options []struct {
			Options json.RawMessage `json:"options"`
			Result  struct {
				URL   string `json:"url"`
				Error string `json:"error"`
			} `json:"result"`
		} `json:"options"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, c := range doc.URLs {
		info, err := db.ConvertDbURLToConnectionInfo(c.URL)
		if c.Result.Error != "" {
			kind, msg, _ := strings.Cut(c.Result.Error, ": ")
			want := map[string]error{"InvalidArgumentException": db.ErrInvalidArgument, "UnknownExtensionException": db.ErrUnknownDriver}[kind]
			if assert.ErrorIs(t, err, want, c.URL) {
				assert.Same(t, msg, err.Error(), c.URL)
			}
			continue
		}
		if !assert.NoError(t, err, c.URL) {
			continue
		}
		var m map[string]any
		_ = json.Unmarshal(c.Result.Info, &m)
		assert.Same(t, jsonOptions(m, orderedKeys(c.Result.Info)), info, c.URL)
	}
	for _, c := range doc.Options {
		var m map[string]any
		_ = json.Unmarshal(c.Options, &m)
		url, err := db.ConnectionInfoAsURL(jsonOptions(m, orderedKeys(c.Options)))
		if c.Result.Error != "" {
			if assert.ErrorIs(t, err, db.ErrInvalidArgument, string(c.Options)) {
				assert.Same(t, strings.TrimPrefix(c.Result.Error, "InvalidArgumentException: "), err.Error())
			}
			continue
		}
		if assert.NoError(t, err, string(c.Options)) {
			assert.Same(t, c.Result.URL, url, string(c.Options))
		}
	}
}

// TestDatabaseDriverList: get() takes a namespace, not a name.
func TestDatabaseDriverList(t *testing.T) {
	d, err := db.GetDatabaseDriver(`Drupal\pgsql\Driver\Database\pgsql`)
	if assert.NoError(t, err) {
		assert.Same(t, `Drupal\pgsql\Driver\Database\pgsql`, d.Namespace())
		assert.Same(t, "pgsql", d.Module)
	}
	_, err = db.GetDatabaseDriver("pgsql")
	if assert.ErrorIs(t, err, db.ErrDriverName) {
		assert.Same(t, `Passing a database driver name 'pgsql' to Drupal\Core\Extension\DatabaseDriverList::get() is not supported. Pass a database driver namespace instead. See https://www.drupal.org/node/3258175`, err.Error())
	}
	_, err = db.GetDatabaseDriver(`Drupal\mysql\Driver\Database\pgsql`)
	assert.ErrorIs(t, err, db.ErrUnknownDriver)
}

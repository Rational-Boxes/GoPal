package utility

import (
	"encoding/json"
	"os"
	"testing"
)

// TestPHPURLCorpus replays testdata/php_url_corpus.json: parse_url() and
// filter_var(FILTER_VALIDATE_URL) as PHP 8.4.28 answers them.
func TestPHPURLCorpus(t *testing.T) {
	raw, err := os.ReadFile("testdata/php_url_corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases []struct {
			URL   string          `json:"url"`
			Parse json.RawMessage `json:"parse"`
			Valid bool            `json:"valid"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, c := range doc.Cases {
		if got := ValidateURLPHP(c.URL); got != c.Valid {
			t.Errorf("ValidateURLPHP(%q) = %v; PHP gives %v", c.URL, got, c.Valid)
		}
		u, ok := ParseURLPHP(c.URL)
		var got any = false
		if ok {
			m := map[string]any{}
			add := func(has bool, k string, v any) {
				if has {
					m[k] = v
				}
			}
			add(u.HasScheme, "scheme", u.Scheme)
			add(u.HasHost, "host", u.Host)
			add(u.HasPort, "port", float64(u.Port))
			add(u.HasUser, "user", u.User)
			add(u.HasPass, "pass", u.Pass)
			add(u.HasPath, "path", u.Path)
			add(u.HasQuery, "query", u.Query)
			add(u.HasFragment, "fragment", u.Fragment)
			got = m
		}
		var want any
		_ = json.Unmarshal(c.Parse, &want)
		g, _ := json.Marshal(got)
		w, _ := json.Marshal(want)
		if string(g) != string(w) {
			t.Errorf("ParseURLPHP(%q) = %s; PHP gives %s", c.URL, g, w)
		}
	}
}

package utility_test

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// TestPHPHTMLCorpus replays testdata/php_html_corpus.json: results PHP gave for Html::escape,
// Html::decodeEntities, strip_tags and the UrlHelper protocol filters on tricky input
// (invalid UTF-8, entities at the edges of what HTML 4.01 allows, comments, PHP and XML
// processing instructions, quoted ">" in tags).
func TestPHPHTMLCorpus(t *testing.T) {
	raw, err := os.ReadFile("testdata/php_html_corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases []map[string]string `json:"cases"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	unhex := func(s string) string {
		b, err := hex.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	funcs := map[string]func(string) string{
		"escape":              utility.Escape,
		"decode":              utility.DecodeEntities,
		"strip_tags":          utility.StripTags,
		"strip_protocols":     func(s string) string { return utility.StripDangerousProtocols(s, nil) },
		"filter_bad_protocol": func(s string) string { return utility.FilterBadProtocol(s, nil) },
	}
	for _, c := range doc.Cases {
		in := unhex(c["in"])
		for name, fn := range funcs {
			if got, want := fn(in), unhex(c[name]); got != want {
				t.Errorf("%s(%q) = %q, PHP gives %q", name, in, got, want)
			}
		}
	}
}

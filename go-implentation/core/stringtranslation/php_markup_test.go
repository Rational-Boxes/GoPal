package stringtranslation_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// number decodes a JSON number as PHP's json_decode() does: int64 when it is an integer
// that fits, float64 otherwise.
func number(n json.Number) any {
	if i, err := n.Int64(); err == nil {
		return i
	}
	f, _ := n.Float64()
	return f
}

// TestMarkupPHP replays testdata/php_markup.json: ByteSize() on 430 sizes and plural forms
// chosen from translated strings.
func TestMarkupPHP(t *testing.T) {
	raw, err := os.ReadFile("testdata/php_markup.json")
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	var doc struct {
		Sizes  [][3]any `json:"sizes"`
		Plural []struct {
			Count      any               `json:"count"`
			Translated string            `json:"translated"`
			Args       map[string]string `json:"args"`
			Result     string            `json:"result"`
		} `json:"plural"`
	}
	if err := dec.Decode(&doc); err != nil {
		t.Fatal(err)
	}
	for _, c := range doc.Sizes {
		size, _ := c[0].(json.Number).Float64()
		m := stringtranslation.ByteSize(size, "", nil)
		var untranslated string
		switch x := m.(type) {
		case *stringtranslation.TranslatableMarkup:
			untranslated = x.UntranslatedString()
		case *stringtranslation.PluralTranslatableMarkup:
			untranslated = x.UntranslatedString()
		}
		assert.Same(t, c[1], untranslated, c[0])
		assert.Same(t, c[2], m.String(), c[0])
	}
	for _, p := range doc.Plural {
		count := p.Count
		if n, ok := count.(json.Number); ok {
			count = number(n)
		}
		args := render.Args{}
		for k, v := range p.Args {
			args[k] = v
		}
		got := stringtranslation.PluralFromTranslatedString(count, p.Translated, args, nil).String()
		assert.Same(t, p.Result, got, count, p.Translated)
	}
}

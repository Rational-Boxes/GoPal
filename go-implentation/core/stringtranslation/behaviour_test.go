package stringtranslation_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// formulaTranslation is a translation service with a locale plural formula that always
// picks the given index.
type formulaTranslation struct {
	stringtranslation.Translation
	index, plurals int
	seen           *[]any
}

func (f formulaTranslation) TranslateString(_ context.Context, m *stringtranslation.TranslatableMarkup) (string, error) {
	return m.UntranslatedString(), nil
}

func (f formulaTranslation) PluralIndex(count, langcode any) int {
	*f.seen = append(*f.seen, count, langcode)
	return f.index
}

func (f formulaTranslation) NumberOfPlurals(any) int { return f.plurals }

// recordingTranslator answers for the strings it knows and records every question.
type recordingTranslator struct {
	name   string
	known  map[string]string
	err    error
	asked  *[]string
	resets *[]string
}

func (r recordingTranslator) StringTranslation(_ context.Context, langcode, s, sourceContext string) (string, bool, error) {
	*r.asked = append(*r.asked, r.name+":"+langcode+":"+sourceContext+":"+s)
	if r.err != nil {
		return "", false, r.err
	}
	v, ok := r.known[s]
	return v, ok, nil
}

func (r recordingTranslator) Reset() { *r.resets = append(*r.resets, r.name) }

func TestPluralFormula(t *testing.T) {
	var seen []any
	forms := "one @count\x03two @count\x03three @count"
	cases := []struct {
		count any
		index int
		want  string
	}{
		{int64(5), 0, "one 5"},
		{int64(5), 2, "three 5"},
		{int64(5), 1, "two 5"},
		{int64(5), 7, "two 5"},
		{int64(5), -1, "two 5"},
		{int64(1), 2, "one 1"},
	}
	for _, c := range cases {
		seen = nil
		tr := formulaTranslation{index: c.index, seen: &seen}
		m := stringtranslation.NewPluralTranslatableMarkup(c.count, "x", "y", nil, stringtranslation.Options{"langcode": "sl"}, translateTo{tr, forms})
		assert.Same(t, c.want, m.String(), c.count, c.index)
		assert.Equal(t, []any{c.count, "sl"}, seen, "formula asked with count and langcode")
	}
	trait := stringtranslation.StringTranslationTrait{}
	assert.Same(t, 2, trait.NumberOfPlurals(nil))
	trait.SetStringTranslation(formulaTranslation{plurals: 4, seen: &seen})
	assert.Same(t, 4, trait.NumberOfPlurals("sl"))
}

// translateTo is a formula translation that translates every string to the given forms.
type translateTo struct {
	formulaTranslation
	forms string
}

func (t translateTo) TranslateString(context.Context, *stringtranslation.TranslatableMarkup) (string, error) {
	return t.forms, nil
}

func TestTranslationManagerBehaviour(t *testing.T) {
	ctx := context.Background()
	var asked, resets []string
	m := stringtranslation.NewTranslationManager("en")
	m.AddTranslator(recordingTranslator{name: "low", known: map[string]string{"cat": "chat (low)", "dog": "chien"}, asked: &asked, resets: &resets}, -5)
	m.AddTranslator(recordingTranslator{name: "high", known: map[string]string{"cat": "chat"}, asked: &asked, resets: &resets}, 10)
	m.AddTranslator(recordingTranslator{name: "mid1", asked: &asked, resets: &resets}, 0)
	m.AddTranslator(recordingTranslator{name: "mid2", asked: &asked, resets: &resets}, 0)

	got, err := m.Translate("cat", nil, nil).Render(ctx)
	assert.NoError(t, err)
	assert.Same(t, "chat", got)
	assert.Equal(t, []string{"high:en::cat"}, asked)

	asked = nil
	got, _ = m.Translate("dog", nil, stringtranslation.Options{"langcode": "fr", "context": "pets"}).Render(ctx)
	assert.Same(t, "chien", got)
	assert.Equal(t, []string{"high:fr:pets:dog", "mid1:fr:pets:dog", "mid2:fr:pets:dog", "low:fr:pets:dog"}, asked)

	asked = nil
	got, _ = m.Translate("bird @x", render.Args{"@x": "<b>"}, stringtranslation.Options{"langcode": nil}).Render(ctx)
	assert.Same(t, "bird &lt;b&gt;", got, "untranslated, placeholders still replaced")
	assert.Equal(t, "high:en::bird @x", asked[0], "nil langcode is the default")

	m.SetDefaultLangcode("de")
	asked = nil
	_, _ = m.Translate("x", nil, nil).Render(ctx)
	assert.Equal(t, "high:de::x", asked[0])

	m.Reset()
	assert.Equal(t, []string{"high", "mid1", "mid2", "low"}, resets)

	// A translator added later is sorted in.
	asked = nil
	m.AddTranslator(recordingTranslator{name: "top", known: map[string]string{"cat": "CHAT"}, asked: &asked, resets: &resets}, 99)
	got, _ = m.Translate("cat", nil, nil).Render(ctx)
	assert.Same(t, "CHAT", got)

	// A translator's error stops the search.
	failing := stringtranslation.NewTranslationManager("en")
	failing.AddTranslator(recordingTranslator{name: "db", err: errors.New("down"), asked: &asked, resets: &resets}, 0)
	_, err = failing.Translate("cat", nil, nil).Render(ctx)
	assert.True(t, err != nil && err.Error() == "down", "error returned")

	// Rendering is cached: the translators are asked once.
	asked = nil
	tm := m.Translate("cat", nil, nil)
	_, _ = tm.Render(ctx)
	_, _ = tm.Render(ctx)
	assert.Same(t, 1, len(asked))

	// Options and arguments are kept.
	opt := m.Translate("a", render.Args{"@a": 1}, stringtranslation.Options{"context": "c"})
	assert.Equal[any](t, "c", opt.Option("context"))
	assert.Equal[any](t, "", opt.Option("langcode"))
	assert.Equal[any](t, "", m.Translate("a", nil, stringtranslation.Options{"langcode": nil}).Option("langcode"), "nil reads as ''")
	assert.Equal(t, render.Args{"@a": 1}, opt.Arguments())
	plural := m.FormatPlural(int64(3), "1 cat", "@count cats", nil, nil)
	assert.Same(t, "3 cats", plural.String())
	assert.Same(t, 6, plural.Count())
}

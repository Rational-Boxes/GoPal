package stringtranslation

import (
	"context"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
)

// Translator is Translator\TranslatorInterface: one source of translations.
type Translator interface {
	// StringTranslation is getStringTranslation(): ok is false where PHP returns FALSE.
	StringTranslation(ctx context.Context, langcode, s, context string) (translation string, ok bool, err error)
	// Reset is reset(): forget cached translations.
	Reset()
}

// TranslationManager is TranslationManager: the string_translation service, which asks its
// translators in priority order (highest first; equal priorities in the order added).
type TranslationManager struct {
	translators     map[int][]Translator
	sorted          []Translator
	defaultLangcode string
}

var (
	_ Translation = (*TranslationManager)(nil)
	_ Translator  = (*TranslationManager)(nil)
)

// NewTranslationManager is TranslationManager::__construct(): defaultLangcode is the
// default language's id.
func NewTranslationManager(defaultLangcode string) *TranslationManager {
	return &TranslationManager{translators: map[int][]Translator{}, defaultLangcode: defaultLangcode}
}

// AddTranslator is addTranslator().
func (t *TranslationManager) AddTranslator(tr Translator, priority int) *TranslationManager {
	t.translators[priority] = append(t.translators[priority], tr)
	t.sorted = nil
	return t
}

// sortTranslators is sortTranslators(): krsort() then array_merge().
func (t *TranslationManager) sortTranslators() []Translator {
	priorities := make([]int, 0, len(t.translators))
	for p := range t.translators {
		priorities = append(priorities, p)
	}
	slices.Sort(priorities)
	slices.Reverse(priorities)
	out := []Translator{}
	for _, p := range priorities {
		out = append(out, t.translators[p]...)
	}
	return out
}

// StringTranslation is getStringTranslation(): the first translator's translation.
func (t *TranslationManager) StringTranslation(ctx context.Context, langcode, s, context string) (string, bool, error) {
	if t.sorted == nil {
		t.sorted = t.sortTranslators()
	}
	for _, tr := range t.sorted {
		translation, ok, err := tr.StringTranslation(ctx, langcode, s, context)
		if err != nil {
			return "", false, err
		}
		if ok {
			return translation, true, nil
		}
	}
	return "", false, nil
}

// Translate is translate().
func (t *TranslationManager) Translate(s string, args render.Args, opts Options) *TranslatableMarkup {
	return NewTranslatableMarkup(s, args, opts, t)
}

// TranslateString is translateString().
func (t *TranslationManager) TranslateString(ctx context.Context, m *TranslatableMarkup) (string, error) {
	return t.doTranslate(ctx, m.UntranslatedString(), m.Options())
}

// doTranslate is doTranslate(): langcode and context default to the default language and
// "" (a nil langcode counts as absent).
func (t *TranslationManager) doTranslate(ctx context.Context, s string, opts Options) (string, error) {
	langcode, sourceContext := t.defaultLangcode, ""
	if v, ok := opts["langcode"]; ok && v != nil {
		langcode = stringOption(v)
	}
	if v, ok := opts["context"]; ok {
		sourceContext = stringOption(v)
	}
	translation, ok, err := t.StringTranslation(ctx, langcode, s, sourceContext)
	if err != nil {
		return "", err
	}
	if !ok {
		return s, nil
	}
	return translation, nil
}

func stringOption(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return render.NewFormattableMarkup("@v", render.Args{"@v": v}).String()
}

// FormatPlural is formatPlural().
func (t *TranslationManager) FormatPlural(count any, singular, plural string, args render.Args, opts Options) *PluralTranslatableMarkup {
	return NewPluralTranslatableMarkup(count, singular, plural, args, opts, t)
}

// SetDefaultLangcode is setDefaultLangcode().
func (t *TranslationManager) SetDefaultLangcode(langcode string) { t.defaultLangcode = langcode }

// Reset is reset(): every translator is reset.
func (t *TranslationManager) Reset() {
	if t.sorted == nil {
		t.sorted = t.sortTranslators()
	}
	for _, tr := range t.sorted {
		tr.Reset()
	}
}

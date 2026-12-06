package stringtranslation

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/gettext"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
)

// Options are translation options: "langcode" (nil or absent for the current language)
// and "context" (the source string's context), and any others a caller adds.
type Options map[string]any

// Translation is TranslationInterface, the string_translation service.
type Translation interface {
	// Translate is translate(): t() through the service.
	Translate(s string, args render.Args, opts Options) *TranslatableMarkup
	// TranslateString is translateString(): the markup's translation, before placeholders.
	TranslateString(ctx context.Context, m *TranslatableMarkup) (string, error)
	// FormatPlural is formatPlural().
	FormatPlural(count any, singular, plural string, args render.Args, opts Options) *PluralTranslatableMarkup
}

// PluralFormula is the locale module's plural formula (locale_get_plural() and the
// locale.plural.formula service). A Translation that implements it chooses plural forms
// for PluralTranslatableMarkup and the number of plurals for the trait; without it PHP's
// fallbacks apply (index -1, two plurals).
type PluralFormula interface {
	PluralIndex(count any, langcode any) int
	NumberOfPlurals(langcode any) int
}

// TranslatableMarkup is Drupal\Core\StringTranslation\TranslatableMarkup. PHP checks at run
// time that the source is a string; in Go the type does. A nil Translation renders the
// source string (PHP would ask the container for string_translation; Gopal has no global
// container).
type TranslatableMarkup struct {
	str         string
	args        render.Args
	options     Options
	translation Translation

	translated    string
	hasTranslated bool
}

var _ render.Markup = (*TranslatableMarkup)(nil)

// NewTranslatableMarkup is `new TranslatableMarkup($string, $arguments, $options,
// $string_translation)`.
func NewTranslatableMarkup(s string, args render.Args, opts Options, t Translation) *TranslatableMarkup {
	return &TranslatableMarkup{str: s, args: args, options: opts, translation: t}
}

// UntranslatedString is getUntranslatedString().
func (m *TranslatableMarkup) UntranslatedString() string { return m.str }

// Option is getOption(): the option, or "" when it is absent or nil (PHP's ?? ”).
func (m *TranslatableMarkup) Option(name string) any {
	if v, ok := m.options[name]; ok && v != nil {
		return v
	}
	return ""
}

// Options is getOptions().
func (m *TranslatableMarkup) Options() Options { return m.options }

// Arguments is getArguments().
func (m *TranslatableMarkup) Arguments() render.Args { return m.args }

// StringTranslation is getStringTranslation(); nil when none was given.
func (m *TranslatableMarkup) StringTranslation() Translation { return m.translation }

func translate(ctx context.Context, t Translation, m *TranslatableMarkup) (string, error) {
	if t == nil {
		return m.str, nil
	}
	return t.TranslateString(ctx, m)
}

// Render is render(): the translation with its placeholders replaced. A placeholder
// warning is returned with the string, as render.FormattableMarkup.Format does.
func (m *TranslatableMarkup) Render(ctx context.Context) (string, error) {
	if !m.hasTranslated {
		s, err := translate(ctx, m.translation, m)
		if err != nil {
			return "", err
		}
		m.translated, m.hasTranslated = s, true
	}
	if len(m.args) > 0 {
		return render.PlaceholderFormat(m.translated, m.args, nil)
	}
	return m.translated, nil
}

// String is __toString(). PHP lets an exception from render() escape the cast; a Go
// Stringer cannot fail, so a translation error renders as "" (call Render to see it).
func (m *TranslatableMarkup) String() string {
	s, err := m.Render(context.Background())
	if err != nil && !isPlaceholderWarning(err) {
		return ""
	}
	return s
}

// PHPString is __toString() for templates (core/twig): PHP only warns about a bad placeholder, so no error.
func (m *TranslatableMarkup) PHPString() (string, error) { return m.String(), nil }

// isPlaceholderWarning reports whether err is only render's E_USER_WARNING for a bad
// placeholder, which PHP's cast does not turn into a failure.
func isPlaceholderWarning(err error) bool {
	for _, e := range unwrapAll(err) {
		if !strings.HasPrefix(e.Error(), "Placeholders must begin with") {
			return false
		}
	}
	return true
}

func unwrapAll(err error) []error {
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		return j.Unwrap()
	}
	return []error{err}
}

// SafeMarkup marks TranslatableMarkup as Markup.
func (m *TranslatableMarkup) SafeMarkup() {}

// Count is count(): mb_strlen() of the rendered string.
func (m *TranslatableMarkup) Count() int { return utf8.RuneCountInString(m.String()) }

// MarshalJSON is jsonSerialize(): the rendered string.
func (m *TranslatableMarkup) MarshalJSON() ([]byte, error) { return marshalString(m.String()) }

// PluralTranslatableMarkup is PluralTranslatableMarkup: the singular and plural forms joined
// by gettext.Delimiter, rendered for a count.
type PluralTranslatableMarkup struct {
	TranslatableMarkup
	count            any
	translatedString string
}

var _ render.Markup = (*PluralTranslatableMarkup)(nil)

// NewPluralTranslatableMarkup is `new PluralTranslatableMarkup($count, $singular, $plural,
// $args, $options, $string_translation)`. count is an int, int64 or float64.
func NewPluralTranslatableMarkup(count any, singular, plural string, args render.Args, opts Options, t Translation) *PluralTranslatableMarkup {
	return &PluralTranslatableMarkup{
		TranslatableMarkup: TranslatableMarkup{str: singular + gettext.Delimiter + plural, args: args, options: opts, translation: t},
		count:              count,
	}
}

// PluralFromTranslatedString is createFromTranslatedString(): already translated forms.
func PluralFromTranslatedString(count any, translated string, args render.Args, opts Options) *PluralTranslatableMarkup {
	p := NewPluralTranslatableMarkup(count, "", "", args, opts, nil)
	p.translatedString = translated
	return p
}

// ItemCount is the item count (PHP's protected $count; Count is Countable's count()).
func (p *PluralTranslatableMarkup) ItemCount() any { return p.count }

// Render is render().
func (p *PluralTranslatableMarkup) Render(ctx context.Context) (string, error) {
	if p.translatedString == "" || p.translatedString == "0" { // !$this->translatedString
		s, err := translate(ctx, p.translation, &p.TranslatableMarkup)
		if err != nil {
			return "", err
		}
		p.translatedString = s
	}
	if p.translatedString == "" {
		return "", nil
	}
	args := render.Args{}
	for k, v := range p.args {
		args[k] = v
	}
	args["@count"] = p.count
	forms := strings.Split(p.translatedString, gettext.Delimiter)
	index := p.pluralIndex()
	var form string
	if phparray.LooseEqual(p.count, int64(1)) || index == 0 || len(forms) == 1 {
		form = forms[0]
	} else if index >= 0 && index < len(forms) {
		form = forms[index]
	} else {
		form = forms[1]
	}
	return render.PlaceholderFormat(form, args, nil)
}

// pluralIndex is getPluralIndex().
func (p *PluralTranslatableMarkup) pluralIndex() int {
	if f, ok := p.translation.(PluralFormula); ok {
		return f.PluralIndex(p.count, p.Option("langcode"))
	}
	return -1
}

// String is __toString().
func (p *PluralTranslatableMarkup) String() string {
	s, err := p.Render(context.Background())
	if err != nil && !isPlaceholderWarning(err) {
		return ""
	}
	return s
}

// PHPString is __toString() for templates (core/twig): PHP only warns about a bad placeholder, so no error.
func (p *PluralTranslatableMarkup) PHPString() (string, error) { return p.String(), nil }

// Count is count(): mb_strlen() of the rendered string.
func (p *PluralTranslatableMarkup) Count() int { return utf8.RuneCountInString(p.String()) }

// MarshalJSON is jsonSerialize().
func (p *PluralTranslatableMarkup) MarshalJSON() ([]byte, error) { return marshalString(p.String()) }

func marshalString(s string) ([]byte, error) { return json.Marshal(s) }

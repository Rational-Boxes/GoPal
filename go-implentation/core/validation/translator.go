package validation

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// TranslatorInterface is Drupal\Core\Validation\TranslatorInterface. The message is a
// string or a *stringtranslation.TranslatableMarkup; the result is what the violation
// keeps as its message.
type TranslatorInterface interface {
	Trans(id any, parameters *phparray.Array, domain, locale string) any
}

// PluralTranslator is the transChoice() method ConstraintViolationBuilder calls when a
// plural is set. DrupalTranslator implements it.
type PluralTranslator interface {
	TransChoice(id any, number int, parameters *phparray.Array, domain, locale string) (any, error)
}

// LanguageIDer is what DrupalTranslator::getLocale() reads from the language manager.
type LanguageIDer interface {
	CurrentLanguageID() string
}

// DrupalTranslator is Drupal\Core\Validation\DrupalTranslator: messages become
// TranslatableMarkup with Symfony's "{{ name }}" placeholders turned into "%name".
// Translation is the string_translation service the markup is translated with (PHP takes
// it from the container; nil renders source strings), LanguageManager the language manager
// getLocale() falls back to.
type DrupalTranslator struct {
	Translation     stringtranslation.Translation
	LanguageManager LanguageIDer
	locale          string
}

var (
	_ TranslatorInterface = (*DrupalTranslator)(nil)
	_ PluralTranslator    = (*DrupalTranslator)(nil)
)

// Trans is trans().
func (t *DrupalTranslator) Trans(id any, parameters *phparray.Array, domain, locale string) any {
	if m, ok := id.(*stringtranslation.TranslatableMarkup); ok {
		return m
	}
	return stringtranslation.NewTranslatableMarkup(MessageString(id), t.processParameters(parameters), t.options(locale), t.Translation)
}

// TransChoice is transChoice(): "singular|plural" messages are formatted as plurals.
func (t *DrupalTranslator) TransChoice(id any, number int, parameters *phparray.Array, domain, locale string) (any, error) {
	s := MessageString(id)
	ids := strings.Split(s, "|")
	if len(ids) < 2 {
		return nil, Errorf(ErrInvalidArgument, `The message "%s" cannot be pluralized, because it is missing a plural (e.g. "There is one apple|There are @count apples").`, s)
	}
	args, opts := t.processParameters(parameters), t.options(locale)
	if t.Translation != nil {
		return t.Translation.FormatPlural(number, ids[0], ids[1], args, opts), nil
	}
	return stringtranslation.NewPluralTranslatableMarkup(number, ids[0], ids[1], args, opts, nil), nil
}

// SetLocale is setLocale().
func (t *DrupalTranslator) SetLocale(locale string) { t.locale = locale }

// Locale is getLocale().
func (t *DrupalTranslator) Locale() string {
	if t.locale != "" {
		return t.locale
	}
	if t.LanguageManager != nil {
		return t.LanguageManager.CurrentLanguageID()
	}
	return ""
}

// processParameters is processParameters(): markup becomes its string, objects are
// dropped, and "{{ name }}" keys become "%name".
func (t *DrupalTranslator) processParameters(parameters *phparray.Array) render.Args {
	out := render.Args{}
	if parameters == nil {
		return out
	}
	for k, v := range parameters.All() {
		key := phparray.ScalarString(k)
		if m, ok := v.(render.Markup); ok {
			v = m.String()
		}
		switch v.(type) {
		case nil, bool, int, int64, float64, string, *phparray.Array:
		default:
			// TranslatableMarkup does not work with objects being passed as replacement
			// strings.
			continue
		}
		if strings.HasPrefix(key, "{{ ") && len(key) >= 6 && strings.LastIndex(key, " }}") == len(key)-3 {
			key = "%" + key[3:len(key)-3]
		}
		out[key] = v
	}
	return out
}

// options is getOptions(): the langcode option.
func (t *DrupalTranslator) options(locale string) stringtranslation.Options {
	if locale == "" {
		locale = t.locale
	}
	if locale == "" {
		return stringtranslation.Options{"langcode": nil}
	}
	return stringtranslation.Options{"langcode": locale}
}

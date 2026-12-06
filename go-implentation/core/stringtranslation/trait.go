package stringtranslation

import "github.com/Rational-Boxes/GoPal/go-implentation/component/render"

// StringTranslationTrait is StringTranslationTrait: embed it to get T and FormatPlural.
// Its Translation is what PHP injects as $this->stringTranslation (nil: source strings).
type StringTranslationTrait struct {
	Translation Translation
}

// T is t().
func (s *StringTranslationTrait) T(str string, args render.Args, opts Options) *TranslatableMarkup {
	return NewTranslatableMarkup(str, args, opts, s.Translation)
}

// FormatPlural is formatPlural().
func (s *StringTranslationTrait) FormatPlural(count any, singular, plural string, args render.Args, opts Options) *PluralTranslatableMarkup {
	return NewPluralTranslatableMarkup(count, singular, plural, args, opts, s.Translation)
}

// NumberOfPlurals is getNumberOfPlurals(): the locale formula's, or 2.
func (s *StringTranslationTrait) NumberOfPlurals(langcode any) int {
	if f, ok := s.Translation.(PluralFormula); ok {
		return f.NumberOfPlurals(langcode)
	}
	return 2
}

// SetStringTranslation is setStringTranslation().
func (s *StringTranslationTrait) SetStringTranslation(t Translation) { s.Translation = t }

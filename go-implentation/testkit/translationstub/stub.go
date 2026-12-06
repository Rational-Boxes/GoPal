// Package translationstub is UnitTestCase::getStringTranslationStub(): a string
// translation service that returns every source string untranslated.
package translationstub

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// Stub is the mocked TranslationInterface.
type Stub struct{}

var _ stringtranslation.Translation = Stub{}

// New is getStringTranslationStub().
func New() Stub { return Stub{} }

// Translate returns markup bound to the stub.
func (s Stub) Translate(str string, args render.Args, opts stringtranslation.Options) *stringtranslation.TranslatableMarkup {
	return stringtranslation.NewTranslatableMarkup(str, args, opts, s)
}

// TranslateString returns the untranslated string.
func (Stub) TranslateString(_ context.Context, m *stringtranslation.TranslatableMarkup) (string, error) {
	return m.UntranslatedString(), nil
}

// FormatPlural returns plural markup bound to the stub.
func (s Stub) FormatPlural(count any, singular, plural string, args render.Args, opts stringtranslation.Options) *stringtranslation.PluralTranslatableMarkup {
	return stringtranslation.NewPluralTranslatableMarkup(count, singular, plural, args, opts, s)
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/StringTranslation/StringTranslationTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package stringtranslation_test

import (
	"testing"

	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// prophesizedTranslation is the prophecy TranslationInterface: translate() and
// formatPlural() must not be called; translateString() returns the source string.
type prophesizedTranslation struct{ t *testing.T }

func (p prophesizedTranslation) Translate(string, render.Args, stringtranslation.Options) *stringtranslation.TranslatableMarkup {
	p.t.Error("translate() should not be called")
	return nil
}

func (p prophesizedTranslation) TranslateString(_ context.Context, m *stringtranslation.TranslatableMarkup) (string, error) {
	return m.UntranslatedString(), nil
}

func (p prophesizedTranslation) FormatPlural(any, string, string, render.Args, stringtranslation.Options) *stringtranslation.PluralTranslatableMarkup {
	p.t.Error("formatPlural() should not be called")
	return nil
}

// traitTestObject is the anonymous class using StringTranslationTrait.
var traitTestObject struct {
	stringtranslation.StringTranslationTrait
}

// StringTranslationTraitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Prepare a mock translation service to pass to the trait.
//	  $translation = $this->prophesize(TranslationInterface::class);
//	  $translation->translate(Argument::cetera())->shouldNotBeCalled();
//	  $translation->formatPlural(Argument::cetera())->shouldNotBeCalled();
//	  $translation->translateString(Argument::cetera())->will(function ($args) {
//	    return $args[0]->getUntranslatedString();
//	  });
//
//	  // Set up the object under test.
//	  $this->testObject = new class() {
//
//	    use StringTranslationTrait;
//
//	  };
//	  $this->testObject->setStringTranslation($translation->reveal());
//	}
func StringTranslationTraitTest_setUp(t *testing.T) {
	traitTestObject.StringTranslationTrait = stringtranslation.StringTranslationTrait{}
	traitTestObject.SetStringTranslation(prophesizedTranslation{t})
}

// StringTranslationTraitTest_testT ports:
//
//	public function testT(): void {
//	  $invokableT = new \ReflectionMethod($this->testObject, 't');
//	  $result = $invokableT->invoke($this->testObject, 'something');
//	  $this->assertInstanceOf(TranslatableMarkup::class, $result);
//	  $this->assertEquals('something', $result);
//	}
func StringTranslationTraitTest_testT(t *testing.T) {
	result := traitTestObject.T("something", nil, nil)
	assert.Equal(t, "something", result.String())
}

// StringTranslationTraitTest_testFormatPlural ports:
//
//	public function testFormatPlural(): void {
//	  $invokableFormatPlural = new \ReflectionMethod($this->testObject, 'formatPlural');
//	  $result = $invokableFormatPlural->invoke($this->testObject, 1, 'apple', 'apples');
//	  $this->assertInstanceOf(PluralTranslatableMarkup::class, $result);
//	  $this->assertEquals('apple', $result);
//	  $result = $invokableFormatPlural->invoke($this->testObject, 2, 'apple', 'apples');
//	  $this->assertInstanceOf(PluralTranslatableMarkup::class, $result);
//	  $this->assertEquals('apples', $result);
//	}
func StringTranslationTraitTest_testFormatPlural(t *testing.T) {
	result := traitTestObject.FormatPlural(int64(1), "apple", "apples", nil, nil)
	assert.Equal(t, "apple", result.String())
	result = traitTestObject.FormatPlural(int64(2), "apple", "apples", nil, nil)
	assert.Equal(t, "apples", result.String())
}

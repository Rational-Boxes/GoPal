// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/StringTranslation/TranslatableMarkupTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package stringtranslation_test

import (
	"testing"

	"context"
	"errors"
	"reflect"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// failingTranslation stands in for the mocked render(): translating throws.
type failingTranslation struct{ stringtranslation.Translation }

func (failingTranslation) TranslateString(context.Context, *stringtranslation.TranslatableMarkup) (string, error) {
	return "", errors.New("Yes you may.")
}

// TranslatableMarkupTest_testToString ports:
//
//	public function testToString(): void {
//	  $string = 'May I have an exception?';
//	  $exception = new \Exception('Yes you may.');
//	  $text = $this->getMockBuilder(TranslatableMarkup::class)
//	    ->setConstructorArgs([$string, [], []])
//	    ->onlyMethods(['render'])
//	    ->getMock();
//	  $text
//	    ->expects($this->once())
//	    ->method('render')
//	    ->willThrowException($exception);
//
//	  $this->expectException(\Exception::class);
//	  $this->expectExceptionMessage($exception->getMessage());
//	  (string) $text;
//	}
func TranslatableMarkupTest_testToString(t *testing.T) {
	// adapt: render() cannot be mocked; a translation service that fails makes render()
	// fail. PHP's cast lets the exception through; Go's String() cannot, so Render() carries it.
	text := stringtranslation.NewTranslatableMarkup("May I have an exception?", nil, nil, failingTranslation{})
	_, err := text.Render(context.Background())
	if assert.True(t, err != nil, "an error") {
		assert.Equal(t, "Yes you may.", err.Error())
	}
	assert.Equal(t, "", text.String())
}

// TranslatableMarkupTest_testIsStringAssertion ports:
//
//	public function testIsStringAssertion(): void {
//	  $translation = $this->getStringTranslationStub();
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('$string ("foo") must be a string.');
//	  // phpcs:ignore Drupal.Semantics.FunctionT.NotLiteralString
//	  new TranslatableMarkup(new TranslatableMarkup('foo', [], [], $translation));
//	}
func TranslatableMarkupTest_testIsStringAssertion(t *testing.T) {
	// replace: PHP rejects a non-string at run time; Go's constructor only accepts a string.
	fn := reflect.TypeOf(stringtranslation.NewTranslatableMarkup)
	assert.Equal(t, reflect.String, fn.In(0).Kind())
}

// TranslatableMarkupTest_testIsStringAssertionWithFormattableMarkup ports:
//
//	public function testIsStringAssertionWithFormattableMarkup(): void {
//	  $formattable_string = new FormattableMarkup('@bar', ['@bar' => 'foo']);
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('$string ("foo") must be a string.');
//	  // phpcs:ignore Drupal.Semantics.FunctionT.NotLiteralString
//	  new TranslatableMarkup($formattable_string);
//	}
func TranslatableMarkupTest_testIsStringAssertionWithFormattableMarkup(t *testing.T) {
	// replace: as testIsStringAssertion, a FormattableMarkup is not a string.
	fn := reflect.TypeOf(stringtranslation.NewTranslatableMarkup)
	assert.Equal(t, reflect.String, fn.In(0).Kind())
}

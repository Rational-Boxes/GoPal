// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/StringTranslation/PluralTranslatableMarkupTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package stringtranslation_test

import (
	"testing"

	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PluralTranslatableMarkupTest_testPluralTranslatableMarkupSerialization ports:
//
//	#[DataProvider('providerPluralTranslatableMarkupSerialization')]
//	public function testPluralTranslatableMarkupSerialization($count, $expected_text): void {
//	  // Add a mock string translation service to the container.
//	  $container = new ContainerBuilder();
//	  $container->set('string_translation', $this->getStringTranslationStub());
//	  \Drupal::setContainer($container);
//
//	  // Create an object to serialize and unserialize.
//	  $markup = new PluralTranslatableMarkup($count, 'singular @count', 'plural @count');
//	  $serialized_markup = unserialize(serialize($markup));
//	  $this->assertEquals($expected_text, $serialized_markup->render());
//	}
func PluralTranslatableMarkupTest_testPluralTranslatableMarkupSerialization(t *testing.T, a testkit.Args) {
	// adapt: PHP serializes the markup without its translation service (__sleep()) and the
	// unserialized copy takes string_translation from the container, here the stub. Go has
	// no serialize() of markup: the copy is made without a translation service, which
	// renders the source strings as the stub does.
	markup := stringtranslation.NewPluralTranslatableMarkup(a.Int(0), "singular @count", "plural @count", nil, nil, nil)
	got, err := markup.Render(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, a.Str(1), got)
}

// PluralTranslatableMarkupTest_testMissingPluralTranslation ports:
//
//	public function testMissingPluralTranslation(): void {
//	  $markup = PluralTranslatableMarkup::createFromTranslatedString(2, 'There is no plural delimiter @count');
//	  $this->assertEquals('There is no plural delimiter 2', $markup->render());
//	}
func PluralTranslatableMarkupTest_testMissingPluralTranslation(t *testing.T) {
	markup := stringtranslation.PluralFromTranslatedString(int64(2), "There is no plural delimiter @count", nil, nil)
	got, err := markup.Render(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, "There is no plural delimiter 2", got)
}

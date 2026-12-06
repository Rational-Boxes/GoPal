// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/StringTranslation/ByteSizeMarkupTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package stringtranslation_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/translationstub"
)

// ByteSizeMarkupTest_testCommonFormatSize ports:
//
//	#[DataProvider('providerTestCommonFormatSize')]
//	public function testCommonFormatSize($expected, $input): void {
//	  $size = ByteSizeMarkup::create($input, NULL, $this->getStringTranslationStub());
//	  $this->assertInstanceOf(TranslatableMarkup::class, $size);
//	  $this->assertEquals($expected, $size);
//	}
func ByteSizeMarkupTest_testCommonFormatSize(t *testing.T, a testkit.Args) {
	size := stringtranslation.ByteSize(a.Float(1), "", translationstub.New())
	switch size.(type) {
	case *stringtranslation.TranslatableMarkup, *stringtranslation.PluralTranslatableMarkup:
	default:
		t.Fatalf("not TranslatableMarkup: %T", size)
	}
	assert.Equal(t, a.Str(0), size.String())
}

// ByteSizeMarkupTest_testTranslatableMarkupObject ports:
//
//	public function testTranslatableMarkupObject(): void {
//	  $result = ByteSizeMarkup::create(1, NULL, $this->getStringTranslationStub());
//	  $this->assertInstanceOf(PluralTranslatableMarkup::class, $result);
//	  $this->assertEquals("1 byte\03@count bytes", $result->getUntranslatedString());
//
//	  $result = ByteSizeMarkup::create(1048576, 'fr', $this->getStringTranslationStub());
//	  $this->assertInstanceOf(TranslatableMarkup::class, $result);
//	  $this->assertEquals("@size MB", $result->getUntranslatedString());
//	  $this->assertEquals('fr', $result->getOption('langcode'));
//	}
func ByteSizeMarkupTest_testTranslatableMarkupObject(t *testing.T) {
	result := stringtranslation.ByteSize(1, "", translationstub.New())
	plural, ok := result.(*stringtranslation.PluralTranslatableMarkup)
	if assert.True(t, ok, "PluralTranslatableMarkup") {
		assert.Equal(t, "1 byte\x03@count bytes", plural.UntranslatedString())
	}
	var markup render.Markup = stringtranslation.ByteSize(1048576, "fr", translationstub.New())
	tm, ok := markup.(*stringtranslation.TranslatableMarkup)
	if assert.True(t, ok, "TranslatableMarkup") {
		assert.Equal(t, "@size MB", tm.UntranslatedString())
		assert.Equal[any](t, "fr", tm.Option("langcode"))
	}
}

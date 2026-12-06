// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Gettext/PoItemTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package gettext_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/gettext"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PoItemTest_testFormat ports:
//
//	#[DataProvider('providerStrings')]
//	public function testFormat($source, $context, $translation, $expected): void {
//	  $item = new PoItem();
//
//	  $item->setSource($source);
//
//	  if (is_array($source)) {
//	    $item->setPlural(TRUE);
//	  }
//	  if (!empty($context)) {
//	    $item->setContext($context);
//	  }
//	  if (!empty($translation)) {
//	    $item->setTranslation($translation);
//	  }
//
//	  $this->assertEquals($expected, (string) $item);
//	}
func PoItemTest_testFormat(t *testing.T, a testkit.Args) {
	// adapt: PHP's string-or-array source and translation are []string.
	source, expected := a.Get(0, nil), a.Str(3)
	item := &gettext.PoItem{}
	if l, ok := source.(testkit.List); ok {
		item.Source = testkit.ToStrings(l)
		item.Plural = true
	} else {
		item.Source = []string{testkit.ToStr(source)}
	}
	if context := a.Str(1); context != "" {
		item.Context = context
	}
	if translation := a.Get(2, nil); translation != nil && testkit.ToBool(translation) {
		if l, ok := translation.(testkit.List); ok {
			item.Translation = testkit.ToStrings(l)
		} else {
			item.Translation = []string{testkit.ToStr(translation)}
		}
	}
	assert.Equal(t, expected, item.String())
}

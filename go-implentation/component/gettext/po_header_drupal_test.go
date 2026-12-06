// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Gettext/PoHeaderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package gettext_test

import (
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/gettext"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PoHeaderTest_testPluralsFormula ports:
//
//	#[DataProvider('providerTestPluralsFormula')]
//	public function testPluralsFormula($plural, $expected): void {
//	  $p = new PoHeader();
//	  [, $new_plural] = $p->parsePluralForms($plural);
//	  foreach ($expected as $number => $plural_form) {
//	    $result = $new_plural[$number] ?? $new_plural['default'];
//	    $this->assertEquals($result, $plural_form, 'Difference found at ' . $number . ': ' . $plural_form . ' versus ' . $result);
//	  }
//	}
func PoHeaderTest_testPluralsFormula(t *testing.T, a testkit.Args) {
	plural := a.Str(0)
	p := &gettext.PoHeader{}
	newPlural, err := p.ParsePluralForms(plural)
	assert.NoError(t, err)
	for _, e := range a.Map(1) {
		number, pluralForm := e.Key, testkit.ToInt(e.Value)
		result := newPlural.Default
		if n, ok := number.(int64); ok {
			if form, has := newPlural.Forms[n]; has {
				result = form
			}
		}
		assert.Equal(t, result, pluralForm, fmt.Sprintf("Difference found at %v: %d versus %d", number, pluralForm, result))
	}
}

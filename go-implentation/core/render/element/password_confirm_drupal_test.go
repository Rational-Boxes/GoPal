// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Element/PasswordConfirmTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package element_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// PasswordConfirmTest_testValueCallback ports:
//
//	#[DataProvider('providerTestValueCallback')]
//	public function testValueCallback($expected, $element, $input): void {
//	  $form_state = $this->prophesize(FormStateInterface::class)->reveal();
//	  $this->assertSame($expected, PasswordConfirm::valueCallback($element, $input, $form_state));
//	}
func PasswordConfirmTest_testValueCallback(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

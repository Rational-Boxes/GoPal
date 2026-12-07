// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Element/PasswordTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package element_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render/element"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PasswordTest_testValueCallback ports:
//
//	#[DataProvider('providerTestValueCallback')]
//	public function testValueCallback($expected, $input): void {
//	  $element = [];
//	  $form_state = $this->prophesize(FormStateInterface::class)->reveal();
//	  $this->assertSame($expected, Password::valueCallback($element, $input, $form_state));
//	}
func PasswordTest_testValueCallback(t *testing.T, a testkit.Args) {
	el := phparray.New()
	// adapt: the prophesized FormStateInterface is a new form state, which the callback
	// does not use.
	got, err := element.PasswordValueCallback(context.Background(), el, testkit.Array(a.Get(1, nil)), form.NewState())
	assert.NoError(t, err)
	assert.Same(t, testkit.Array(a.Get(0, nil)), got)
}

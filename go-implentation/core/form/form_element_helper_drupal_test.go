// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormElementHelperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FormElementHelperTest_testGetElementByName ports:
//
//	#[DataProvider('getElementByNameProvider')]
//	public function testGetElementByName($name, $form, $expected): void {
//	  $this->assertSame($expected, FormElementHelper::getElementByName($name, $form));
//	}
func FormElementHelperTest_testGetElementByName(t *testing.T, a testkit.Args) {
	name, f, expected := a.Str(0), testkit.ToArray(a.Get(1, nil)), testkit.ToArray(a.Get(2, nil))
	assert.Same(t, expected, form.GetElementByName(name, f))
}

// FormElementHelperTest_testGetElementTitle ports:
//
//	#[DataProvider('getElementTitleProvider')]
//	public function testGetElementTitle($name, $form, $expected): void {
//	  $element = FormElementHelper::getElementByName($name, $form);
//	  $this->assertSame($expected, FormElementHelper::getElementTitle($element));
//	}
func FormElementHelperTest_testGetElementTitle(t *testing.T, a testkit.Args) {
	name, f, expected := a.Str(0), testkit.ToArray(a.Get(1, nil)), a.Get(2, nil)
	element := form.GetElementByName(name, f)
	assert.Same(t, expected, form.GetElementTitle(element))
}

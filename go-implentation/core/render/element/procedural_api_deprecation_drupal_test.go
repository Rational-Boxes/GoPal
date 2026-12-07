// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Element/ProceduralApiDeprecationTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package element_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render/element"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ProceduralApiDeprecationTest_setUp ports:
//
//	public function setUp(): void {
//	  parent::setUp();
//	  include_once $this->root . '/core/includes/common.inc';
//	}
func ProceduralApiDeprecationTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: hide() and show() are element.Hide and element.Show; there is no common.inc to
	// include.
}

// ProceduralApiDeprecationTest_testHideDeprecation ports:
//
//	public function testHideDeprecation(): void {
//	  $element = [];
//	  $this->expectUserDeprecationMessage("The global hide() function is deprecated in drupal:11.4.0 and is removed from drupal:13.0.0. To hide form elements, use ['#access'] = FALSE. For render elements, use ['#printed'] = TRUE. See https://www.drupal.org/node/3261271");
//	  $this->assertEquals(['#printed' => TRUE], hide($element));
//	}
func ProceduralApiDeprecationTest_testHideDeprecation(t *testing.T) {
	el := phparray.New()
	// adapt: Go has no deprecation notices; Hide is marked Deprecated in its doc comment.
	assert.Equal[any](t, phparray.Of("#printed", true), element.Hide(el))
}

// ProceduralApiDeprecationTest_testShowDeprecation ports:
//
//	public function testShowDeprecation(): void {
//	  $element = [];
//	  $this->expectUserDeprecationMessage("The global show() function is deprecated in drupal:11.4.0 and is removed from drupal:13.0.0. To show form elements, use ['#access'] = TRUE. For render elements, use ['#printed'] = FALSE. See https://www.drupal.org/node/3261271");
//	  $this->assertEquals(['#printed' => FALSE], show($element));
//	}
func ProceduralApiDeprecationTest_testShowDeprecation(t *testing.T) {
	el := phparray.New()
	// adapt: Go has no deprecation notices; Show is marked Deprecated in its doc comment.
	assert.Equal[any](t, phparray.Of("#printed", false), element.Show(el))
}

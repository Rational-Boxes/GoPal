// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Element/TableSelectTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package element_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// TableSelectTest_testProcessTableselectWithLinkTitle ports:
//
//	public function testProcessTableselectWithLinkTitle(): void {
//	  $element = [];
//	  $form_state = new FormState();
//	  $complete_form = [];
//
//	  $element_object = new Tableselect([], 'table_select', []);
//	  $info = $element_object->getInfo();
//	  $element += $info;
//
//	  $element['#value'] = 0;
//
//	  $element['#options'][] = [
//	    'title' => new Link('my-text', Url::fromRoute('<front>')),
//	  ];
//
//	  $element['#attributes'] = [];
//
//	  Tableselect::processTableselect($element, $form_state, $complete_form);
//
//	  $this->assertEquals('', $element[0]['#title']);
//	}
func TableSelectTest_testProcessTableselectWithLinkTitle(t *testing.T) {
	testkit.TODO(t)
}

// TableSelectTest_testProcessTableselectWithStringTitle ports:
//
//	public function testProcessTableselectWithStringTitle(): void {
//	  $element = [];
//	  $form_state = new FormState();
//	  $complete_form = [];
//
//	  $element_object = new Tableselect([], 'table_select', []);
//	  $info = $element_object->getInfo();
//	  $element += $info;
//
//	  $element['#value'] = 0;
//
//	  $element['#options'][] = [
//	    'title' => ['data' => ['#title' => 'Static title']],
//	  ];
//
//	  $element['#attributes'] = [];
//
//	  Tableselect::processTableselect($element, $form_state, $complete_form);
//
//	  $this->assertEquals(new TranslatableMarkup('Update @title', ['@title' => 'Static title']), $element[0]['#title']);
//	}
func TableSelectTest_testProcessTableselectWithStringTitle(t *testing.T) {
	testkit.TODO(t)
}

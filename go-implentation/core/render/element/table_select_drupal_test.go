// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Element/TableSelectTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package element_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render/element"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// link stands in for Drupal\Core\Link, which is not ported: an object, not an array.
type link struct {
	text string
	url  *routing.URL
}

// childTitle is $element[0]['#title'].
func childTitle(el *phparray.Array) any {
	child, _ := el.Value(int64(0)).(*phparray.Array)
	if child == nil {
		return "(no child 0)"
	}
	return child.Value("#title")
}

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
	el := phparray.New()
	formState := form.NewState()
	completeForm := phparray.New()

	info := element.TableselectInfo()
	for k, v := range info.All() {
		if !el.Has(k) {
			el.Set(k, v)
		}
	}

	el.Set("#value", int64(0))

	options, _ := el.Value("#options").(*phparray.Array)
	// adapt: new Link('my-text', Url::fromRoute('<front>')) is a stand-in object.
	options.Append(phparray.Of(
		"title", &link{text: "my-text", url: routing.FromRoute("<front>", nil, nil)},
	))

	el.Set("#attributes", phparray.New())

	el, err := element.ProcessTableselect(context.Background(), el, formState, completeForm)
	if !assert.NoError(t, err) {
		return
	}

	// assertEquals('', ...).
	assert.Equal[any](t, "", childTitle(el))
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
	el := phparray.New()
	formState := form.NewState()
	completeForm := phparray.New()

	info := element.TableselectInfo()
	for k, v := range info.All() {
		if !el.Has(k) {
			el.Set(k, v)
		}
	}

	el.Set("#value", int64(0))

	options, _ := el.Value("#options").(*phparray.Array)
	options.Append(phparray.Of(
		"title", phparray.Of("data", phparray.Of("#title", "Static title")),
	))

	el.Set("#attributes", phparray.New())

	el, err := element.ProcessTableselect(context.Background(), el, formState, completeForm)
	if !assert.NoError(t, err) {
		return
	}

	expected := stringtranslation.NewTranslatableMarkup("Update @title", crender.Args{"@title": "Static title"}, nil, nil)
	assert.Equal[any](t, expected, childTitle(el))
}

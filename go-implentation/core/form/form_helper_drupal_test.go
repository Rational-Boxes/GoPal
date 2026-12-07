// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormHelperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FormHelperTest_testRewriteStatesSelector ports:
//
//	public function testRewriteStatesSelector(): void {
//
//	  // Simple selectors.
//	  $value = ['value' => 'medium'];
//	  $form['foo']['#states'] = [
//	    'visible' => [
//	      'select[name="fields[foo-id][settings_edit_form][settings][image_style]"]' => $value,
//	    ],
//	  ];
//	  FormHelper::rewriteStatesSelector($form, 'fields[foo-id][settings_edit_form]', 'options');
//	  $expected_selector = 'select[name="options[settings][image_style]"]';
//	  $this->assertSame($form['foo']['#states']['visible'][$expected_selector], $value, 'The #states selector was not properly rewritten.');
//
//	  // Complex selectors.
//	  $form = [];
//	  $form['bar']['#states'] = [
//	    'visible' => [
//	      [
//	        ':input[name="menu[type]"]' => ['value' => 'normal'],
//	      ],
//	      [
//	        ':input[name="menu[type]"]' => ['value' => 'tab'],
//	      ],
//	      ':input[name="menu[type]"]' => ['value' => 'default tab'],
//	    ],
//	    // Example from https://www.drupal.org/node/1464758
//	    'disabled' => [
//	      '[name="menu[options][dependee_1]"]' => ['value' => 'ON'],
//	      [
//	        ['[name="menu[options][dependee_2]"]' => ['value' => 'ON']],
//	        ['[name="menu[options][dependee_3]"]' => ['value' => 'ON']],
//	      ],
//	      [
//	        ['[name="menu[options][dependee_4]"]' => ['value' => 'ON']],
//	        'xor',
//	        ['[name="menu[options][dependee_5]"]' => ['value' => 'ON']],
//	      ],
//	    ],
//	  ];
//	  $expected['bar']['#states'] = [
//	    'visible' => [
//	      [
//	        ':input[name="options[type]"]' => ['value' => 'normal'],
//	      ],
//	      [
//	        ':input[name="options[type]"]' => ['value' => 'tab'],
//	      ],
//	      ':input[name="options[type]"]' => ['value' => 'default tab'],
//	    ],
//	    'disabled' => [
//	      '[name="options[options][dependee_1]"]' => ['value' => 'ON'],
//	      [
//	        ['[name="options[options][dependee_2]"]' => ['value' => 'ON']],
//	        ['[name="options[options][dependee_3]"]' => ['value' => 'ON']],
//	      ],
//	      [
//	        ['[name="options[options][dependee_4]"]' => ['value' => 'ON']],
//	        'xor',
//	        ['[name="options[options][dependee_5]"]' => ['value' => 'ON']],
//	      ],
//	    ],
//	  ];
//	  FormHelper::rewriteStatesSelector($form, 'menu', 'options');
//	  $this->assertSame($expected, $form, 'The #states selectors were properly rewritten.');
//	}
func FormHelperTest_testRewriteStatesSelector(t *testing.T) {
	// Simple selectors.
	value := phparray.Of("value", "medium")
	f := phparray.Of("foo", phparray.Of("#states", phparray.Of(
		"visible", phparray.Of(
			`select[name="fields[foo-id][settings_edit_form][settings][image_style]"]`, value,
		),
	)))
	form.RewriteStatesSelector(f, "fields[foo-id][settings_edit_form]", "options")
	expectedSelector := `select[name="options[settings][image_style]"]`
	visible := f.Value("foo").(*phparray.Array).Value("#states").(*phparray.Array).Value("visible").(*phparray.Array)
	assert.Same(t, visible.Value(expectedSelector), value, "The #states selector was not properly rewritten.")

	// Complex selectors.
	f = testkit.Parse("bar", testkit.Map{{Key: "#states", Value: testkit.Map{
		{Key: "visible", Value: testkit.Map{
			{Key: int64(0), Value: testkit.Map{
				{Key: `:input[name="menu[type]"]`, Value: testkit.Map{{Key: "value", Value: "normal"}}},
			}},
			{Key: int64(1), Value: testkit.Map{
				{Key: `:input[name="menu[type]"]`, Value: testkit.Map{{Key: "value", Value: "tab"}}},
			}},
			{Key: `:input[name="menu[type]"]`, Value: testkit.Map{{Key: "value", Value: "default tab"}}},
		}},
		// Example from https://www.drupal.org/node/1464758
		{Key: "disabled", Value: testkit.Map{
			{Key: `[name="menu[options][dependee_1]"]`, Value: testkit.Map{{Key: "value", Value: "ON"}}},
			{Key: int64(0), Value: testkit.List{
				testkit.Map{{Key: `[name="menu[options][dependee_2]"]`, Value: testkit.Map{{Key: "value", Value: "ON"}}}},
				testkit.Map{{Key: `[name="menu[options][dependee_3]"]`, Value: testkit.Map{{Key: "value", Value: "ON"}}}},
			}},
			{Key: int64(1), Value: testkit.List{
				testkit.Map{{Key: `[name="menu[options][dependee_4]"]`, Value: testkit.Map{{Key: "value", Value: "ON"}}}},
				"xor",
				testkit.Map{{Key: `[name="menu[options][dependee_5]"]`, Value: testkit.Map{{Key: "value", Value: "ON"}}}},
			}},
		}},
	}}})
	expected := testkit.Parse("bar", testkit.Map{{Key: "#states", Value: testkit.Map{
		{Key: "visible", Value: testkit.Map{
			{Key: int64(0), Value: testkit.Map{
				{Key: `:input[name="options[type]"]`, Value: testkit.Map{{Key: "value", Value: "normal"}}},
			}},
			{Key: int64(1), Value: testkit.Map{
				{Key: `:input[name="options[type]"]`, Value: testkit.Map{{Key: "value", Value: "tab"}}},
			}},
			{Key: `:input[name="options[type]"]`, Value: testkit.Map{{Key: "value", Value: "default tab"}}},
		}},
		{Key: "disabled", Value: testkit.Map{
			{Key: `[name="options[options][dependee_1]"]`, Value: testkit.Map{{Key: "value", Value: "ON"}}},
			{Key: int64(0), Value: testkit.List{
				testkit.Map{{Key: `[name="options[options][dependee_2]"]`, Value: testkit.Map{{Key: "value", Value: "ON"}}}},
				testkit.Map{{Key: `[name="options[options][dependee_3]"]`, Value: testkit.Map{{Key: "value", Value: "ON"}}}},
			}},
			{Key: int64(1), Value: testkit.List{
				testkit.Map{{Key: `[name="options[options][dependee_4]"]`, Value: testkit.Map{{Key: "value", Value: "ON"}}}},
				"xor",
				testkit.Map{{Key: `[name="options[options][dependee_5]"]`, Value: testkit.Map{{Key: "value", Value: "ON"}}}},
			}},
		}},
	}}})
	form.RewriteStatesSelector(f, "menu", "options")
	assert.Same(t, expected, f, "The #states selectors were properly rewritten.")
}

// FormHelperTest_testProcessStates ports:
//
//	#[DataProvider('providerElements')]
//	public function testProcessStates($elements, $key): void {
//	  $json = Json::encode($elements['#states']);
//	  FormHelper::processStates($elements);
//	  $this->assertEquals(['core/drupal.states'], $elements['#attached']['library']);
//	  $this->assertEquals($json, $elements[$key]['data-drupal-states']);
//	}
func FormHelperTest_testProcessStates(t *testing.T, a testkit.Args) {
	elements, key := testkit.ToArray(a.Get(0, nil)), a.Str(1)
	json, err := serialization.JSONEncode(elements.Value("#states"))
	assert.NoError(t, err)
	assert.NoError(t, form.ProcessStates(elements))
	attached, _ := elements.Value("#attached").(*phparray.Array)
	if assert.True(t, attached != nil) {
		assert.Equal[any](t, phparray.List("core/drupal.states"), attached.Value("library"))
	}
	attributes, _ := elements.Value(key).(*phparray.Array)
	if assert.True(t, attributes != nil) {
		assert.Equal[any](t, json, attributes.Value("data-drupal-states"))
	}
}

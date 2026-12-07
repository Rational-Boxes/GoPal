// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormStateValuesTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// formStateValuesTraitStub is FormStateValuesTraitStub: a class that uses the trait.
type formStateValuesTraitStub struct {
	form.FormStateValuesTrait
	// values is the submitted form values.
	values *phparray.Array
}

func newFormStateValuesTraitStub() *formStateValuesTraitStub {
	s := &formStateValuesTraitStub{values: phparray.New()}
	s.FormStateValuesTrait = form.NewFormStateValuesTrait(s)
	return s
}

// Values is &getValues().
func (s *formStateValuesTraitStub) Values() *phparray.Array { return s.values }

// AssignValues assigns to $this->values.
func (s *formStateValuesTraitStub) AssignValues(values *phparray.Array) { s.values = values }

// formStateValuesTraitStubWith is (new FormStateValuesTraitStub())->setValues($values).
func formStateValuesTraitStubWith(values *phparray.Array) *formStateValuesTraitStub {
	s := newFormStateValuesTraitStub()
	s.SetValues(values)
	return s
}

// FormStateValuesTraitTest_testSetValueForElement ports:
//
//	public function testSetValueForElement(): void {
//	  $element = [
//	    '#parents' => [
//	      'foo',
//	      'bar',
//	    ],
//	  ];
//	  $value = $this->randomMachineName();
//
//	  $form_state = new FormStateValuesTraitStub();
//	  $form_state->setValueForElement($element, $value);
//	  $expected = [
//	    'foo' => [
//	      'bar' => $value,
//	    ],
//	  ];
//	  $this->assertSame($expected, $form_state->getValues());
//	}
func FormStateValuesTraitTest_testSetValueForElement(t *testing.T) {
	element := phparray.Of(
		"#parents", phparray.List(
			"foo",
			"bar",
		),
	)
	value := testkit.RandomMachineName(t, 8)

	formState := newFormStateValuesTraitStub()
	formState.SetValueForElement(element, value)
	expected := phparray.Of(
		"foo", phparray.Of(
			"bar", value,
		),
	)
	assert.Same(t, expected, formState.Values())
}

// FormStateValuesTraitTest_testGetValue ports:
//
//	#[DataProvider('providerGetValue')]
//	public function testGetValue($key, $expected, $default = NULL): void {
//	  $form_state = (new FormStateValuesTraitStub())->setValues([
//	    'foo' => 'one',
//	    'bar' => [
//	      'baz' => 'two',
//	    ],
//	  ]);
//	  $this->assertSame($expected, $form_state->getValue($key, $default));
//	}
func FormStateValuesTraitTest_testGetValue(t *testing.T, a testkit.Args) {
	formState := formStateValuesTraitStubWith(phparray.Of(
		"foo", "one",
		"bar", phparray.Of(
			"baz", "two",
		),
	))
	assert.Same(t, testkit.Array(a.Get(1, nil)), formState.Value(testkit.Array(a.Get(0, nil)), a.Get(2, nil)))
}

// FormStateValuesTraitTest_testGetValueModifyReturn ports:
//
//	public function testGetValueModifyReturn(): void {
//	  $initial_values = $values = [
//	    'foo' => 'one',
//	    'bar' => [
//	      'baz' => 'two',
//	    ],
//	  ];
//	  $form_state = (new FormStateValuesTraitStub())->setValues($values);
//
//	  $value = &$form_state->getValue(NULL);
//	  $this->assertSame($initial_values, $value);
//	  $value = ['bing' => 'bang'];
//	  $this->assertSame(['bing' => 'bang'], $form_state->getValues());
//	  $this->assertSame('bang', $form_state->getValue('bing'));
//	  $this->assertSame(['bing' => 'bang'], $form_state->getValue(NULL));
//	}
func FormStateValuesTraitTest_testGetValueModifyReturn(t *testing.T) {
	values := phparray.Of(
		"foo", "one",
		"bar", phparray.Of(
			"baz", "two",
		),
	)
	initialValues := values.Copy()
	formState := formStateValuesTraitStubWith(values)

	value := formState.Value(nil, nil)
	assert.Same(t, initialValues, value)
	// adapt: $value = &getValue(NULL) is a reference to the values; Go returns the array
	// itself, and assigning through the reference is AssignValues().
	assert.True(t, value == any(formState.Values()), "getValue(NULL) is the values array")
	formState.AssignValues(phparray.Of("bing", "bang"))
	assert.Same(t, phparray.Of("bing", "bang"), formState.Values())
	assert.Same(t, "bang", formState.Value("bing", nil))
	assert.Same(t, phparray.Of("bing", "bang"), formState.Value(nil, nil))
}

// FormStateValuesTraitTest_testSetValue ports:
//
//	#[DataProvider('providerSetValue')]
//	public function testSetValue($key, $value, $expected): void {
//	  $form_state = (new FormStateValuesTraitStub())->setValues([
//	    'bar' => 'wrong',
//	  ]);
//	  $form_state->setValue($key, $value);
//	  $this->assertSame($expected, $form_state->getValues());
//	}
func FormStateValuesTraitTest_testSetValue(t *testing.T, a testkit.Args) {
	formState := formStateValuesTraitStubWith(phparray.Of(
		"bar", "wrong",
	))
	formState.SetValue(testkit.Array(a.Get(0, nil)), a.Get(1, nil))
	assert.Same(t, testkit.Array(a.Get(2, nil)), formState.Values())
}

// FormStateValuesTraitTest_testHasValue ports:
//
//	#[DataProvider('providerHasValue')]
//	public function testHasValue($key, $expected): void {
//	  $form_state = (new FormStateValuesTraitStub())->setValues([
//	    'foo' => 'one',
//	    'bar' => [
//	      'baz' => 'two',
//	    ],
//	    'true' => TRUE,
//	    'false' => FALSE,
//	    'null' => NULL,
//	  ]);
//	  $this->assertSame($expected, $form_state->hasValue($key));
//	}
func FormStateValuesTraitTest_testHasValue(t *testing.T, a testkit.Args) {
	formState := formStateValuesTraitStubWith(phparray.Of(
		"foo", "one",
		"bar", phparray.Of(
			"baz", "two",
		),
		"true", true,
		"false", false,
		"null", nil,
	))
	assert.Same(t, a.Get(1, nil), formState.HasValue(testkit.Array(a.Get(0, nil))))
}

// FormStateValuesTraitTest_testIsValueEmpty ports:
//
//	#[DataProvider('providerIsValueEmpty')]
//	public function testIsValueEmpty($key, $expected): void {
//	  $form_state = (new FormStateValuesTraitStub())->setValues([
//	    'foo' => 'one',
//	    'bar' => [
//	      'baz' => 'two',
//	    ],
//	    'true' => TRUE,
//	    'false' => FALSE,
//	    'null' => NULL,
//	  ]);
//	  $this->assertSame($expected, $form_state->isValueEmpty($key));
//	}
func FormStateValuesTraitTest_testIsValueEmpty(t *testing.T, a testkit.Args) {
	formState := formStateValuesTraitStubWith(phparray.Of(
		"foo", "one",
		"bar", phparray.Of(
			"baz", "two",
		),
		"true", true,
		"false", false,
		"null", nil,
	))
	assert.Same(t, a.Get(1, nil), formState.IsValueEmpty(testkit.Array(a.Get(0, nil))))
}

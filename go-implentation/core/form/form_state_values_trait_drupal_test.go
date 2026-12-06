// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormStateValuesTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

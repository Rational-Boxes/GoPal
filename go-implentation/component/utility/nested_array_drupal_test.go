// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/NestedArrayTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// NestedArrayTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Create a form structure with a nested element.
//	  $this->form['details']['element'] = [
//	    '#value' => 'Nested element',
//	  ];
//
//	  // Set up parent array.
//	  $this->parents = ['details', 'element'];
//	}
func NestedArrayTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// NestedArrayTest_testGetValue ports:
//
//	public function testGetValue(): void {
//	  // Verify getting a value of a nested element.
//	  $value = NestedArray::getValue($this->form, $this->parents);
//	  $this->assertSame('Nested element', $value['#value'], 'Nested element value found.');
//
//	  // Verify changing a value of a nested element by reference.
//	  $value = &NestedArray::getValue($this->form, $this->parents);
//	  $value['#value'] = 'New value';
//	  $value = NestedArray::getValue($this->form, $this->parents);
//	  $this->assertSame('New value', $value['#value'], 'Nested element value was changed by reference.');
//	  $this->assertSame('New value', $this->form['details']['element']['#value'], 'Nested element value was changed by reference.');
//
//	  // Verify that an existing key is reported back.
//	  $key_exists = NULL;
//	  NestedArray::getValue($this->form, $this->parents, $key_exists);
//	  $this->assertTrue($key_exists, 'Existing key found.');
//
//	  // Verify that a non-existing key is reported back and throws no errors.
//	  $key_exists = NULL;
//	  $parents = $this->parents;
//	  $parents[] = 'foo';
//	  NestedArray::getValue($this->form, $parents, $key_exists);
//	  $this->assertFalse($key_exists, 'Non-existing key not found.');
//	}
func NestedArrayTest_testGetValue(t *testing.T) {
	testkit.TODO(t)
}

// NestedArrayTest_testSetValue ports:
//
//	public function testSetValue(): void {
//	  $new_value = [
//	    '#value' => 'New value',
//	    '#required' => TRUE,
//	  ];
//
//	  // Verify setting the value of a nested element.
//	  NestedArray::setValue($this->form, $this->parents, $new_value);
//	  $this->assertSame('New value', $this->form['details']['element']['#value'], 'Changed nested element value found.');
//	  $this->assertTrue($this->form['details']['element']['#required'], 'New nested element value found.');
//
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('Cannot create key "child" on non-array value.');
//	  NestedArray::setValue($this->form, ['details', 'element', '#value', 'child'], $new_value);
//	}
func NestedArrayTest_testSetValue(t *testing.T) {
	testkit.TODO(t)
}

// NestedArrayTest_testSetValueForce ports:
//
//	public function testSetValueForce(): void {
//	  $new_value = [
//	    'one',
//	  ];
//	  $this->form['details']['non-array-parent'] = 'string';
//	  $parents = ['details', 'non-array-parent', 'child'];
//	  NestedArray::setValue($this->form, $parents, $new_value, TRUE);
//	  $this->assertSame($new_value, $this->form['details']['non-array-parent']['child'], 'The nested element was not forced to the new value.');
//	}
func NestedArrayTest_testSetValueForce(t *testing.T) {
	testkit.TODO(t)
}

// NestedArrayTest_testUnsetValue ports:
//
//	public function testUnsetValue(): void {
//	  // Verify unsetting a non-existing nested element throws no errors and the
//	  // non-existing key is properly reported.
//	  $key_existed = NULL;
//	  $parents = $this->parents;
//	  $parents[] = 'foo';
//	  NestedArray::unsetValue($this->form, $parents, $key_existed);
//	  $this->assertTrue(isset($this->form['details']['element']['#value']), 'Outermost nested element key still exists.');
//	  $this->assertFalse($key_existed, 'Non-existing key not found.');
//
//	  // Verify unsetting a nested element.
//	  $key_existed = NULL;
//	  NestedArray::unsetValue($this->form, $this->parents, $key_existed);
//	  $this->assertFalse(isset($this->form['details']['element']), 'Removed nested element not found.');
//	  $this->assertTrue($key_existed, 'Existing key was found.');
//	}
func NestedArrayTest_testUnsetValue(t *testing.T) {
	testkit.TODO(t)
}

// NestedArrayTest_testKeyExists ports:
//
//	public function testKeyExists(): void {
//	  // Verify that existing key is found.
//	  $this->assertTrue(NestedArray::keyExists($this->form, $this->parents), 'Nested key found.');
//
//	  // Verify that non-existing keys are not found.
//	  $parents = $this->parents;
//	  $parents[] = 'foo';
//	  $this->assertFalse(NestedArray::keyExists($this->form, $parents), 'Non-existing nested key not found.');
//	}
func NestedArrayTest_testKeyExists(t *testing.T) {
	testkit.TODO(t)
}

// NestedArrayTest_testMergeDeepArray ports:
//
//	public function testMergeDeepArray(): void {
//	  $link_options_1 = [
//	    'fragment' => 'x',
//	    'attributes' => ['title' => 'X', 'class' => ['a', 'b']],
//	    'language' => 'en',
//	  ];
//	  $link_options_2 = [
//	    'fragment' => 'y',
//	    'attributes' => ['title' => 'Y', 'class' => ['c', 'd']],
//	    'absolute' => TRUE,
//	  ];
//	  $expected = [
//	    'fragment' => 'y',
//	    'attributes' => ['title' => 'Y', 'class' => ['a', 'b', 'c', 'd']],
//	    'language' => 'en',
//	    'absolute' => TRUE,
//	  ];
//	  $this->assertSame($expected, NestedArray::mergeDeepArray([$link_options_1, $link_options_2]), 'NestedArray::mergeDeepArray() returned a properly merged array.');
//	  // Test wrapper function, NestedArray::mergeDeep().
//	  $this->assertSame($expected, NestedArray::mergeDeep($link_options_1, $link_options_2), 'NestedArray::mergeDeep() returned a properly merged array.');
//	}
func NestedArrayTest_testMergeDeepArray(t *testing.T) {
	testkit.TODO(t)
}

// NestedArrayTest_testMergeImplicitKeys ports:
//
//	public function testMergeImplicitKeys(): void {
//	  $a = [
//	    'subkey' => ['X', 'Y'],
//	  ];
//	  $b = [
//	    'subkey' => ['X'],
//	  ];
//
//	  // Drupal core behavior.
//	  $expected = [
//	    'subkey' => ['X', 'Y', 'X'],
//	  ];
//	  $actual = NestedArray::mergeDeepArray([$a, $b]);
//	  $this->assertSame($expected, $actual, 'drupal_array_merge_deep() creates new numeric keys in the implicit sequence.');
//	}
func NestedArrayTest_testMergeImplicitKeys(t *testing.T) {
	testkit.TODO(t)
}

// NestedArrayTest_testMergeExplicitKeys ports:
//
//	public function testMergeExplicitKeys(): void {
//	  $a = [
//	    'subkey' => [
//	      0 => 'A',
//	      1 => 'B',
//	    ],
//	  ];
//	  $b = [
//	    'subkey' => [
//	      0 => 'C',
//	      1 => 'D',
//	    ],
//	  ];
//
//	  // Drupal core behavior.
//	  $expected = [
//	    'subkey' => [
//	      0 => 'A',
//	      1 => 'B',
//	      2 => 'C',
//	      3 => 'D',
//	    ],
//	  ];
//	  $actual = NestedArray::mergeDeepArray([$a, $b]);
//	  $this->assertSame($expected, $actual, 'drupal_array_merge_deep() creates new numeric keys in the explicit sequence.');
//	}
func NestedArrayTest_testMergeExplicitKeys(t *testing.T) {
	testkit.TODO(t)
}

// NestedArrayTest_testMergeOutOfSequenceKeys ports:
//
//	public function testMergeOutOfSequenceKeys(): void {
//	  $a = [
//	    'subkey' => [
//	      10 => 'A',
//	      30 => 'B',
//	    ],
//	  ];
//	  $b = [
//	    'subkey' => [
//	      20 => 'C',
//	      0 => 'D',
//	    ],
//	  ];
//
//	  // Drupal core behavior.
//	  $expected = [
//	    'subkey' => [
//	      0 => 'A',
//	      1 => 'B',
//	      2 => 'C',
//	      3 => 'D',
//	    ],
//	  ];
//	  $actual = NestedArray::mergeDeepArray([$a, $b]);
//	  $this->assertSame($expected, $actual, 'drupal_array_merge_deep() ignores numeric key order when merging.');
//	}
func NestedArrayTest_testMergeOutOfSequenceKeys(t *testing.T) {
	testkit.TODO(t)
}

// NestedArrayTest_testFilter ports:
//
//	#[DataProvider('providerTestFilter')]
//	public function testFilter($array, $callable, $expected): void {
//	  $this->assertEquals($expected, NestedArray::filter($array, $callable));
//	}
func NestedArrayTest_testFilter(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

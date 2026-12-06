// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/NestedArrayTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// nestedForm and nestedParents are NestedArrayTest's $this->form and $this->parents.
var (
	nestedForm    *phparray.Array
	nestedParents []any
)

// withFoo is "$parents = $this->parents; $parents[] = 'foo';".
func withFoo(parents []any) []any { return append(append([]any(nil), parents...), "foo") }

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
	// Create a form structure with a nested element.
	nestedForm = testkit.Parse("details", testkit.Map{{Key: "element", Value: testkit.Map{{Key: "#value", Value: "Nested element"}}}})
	// Set up parent array.
	nestedParents = []any{"details", "element"}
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
	// Verify getting a value of a nested element.
	value, _ := utility.GetValue(nestedForm, nestedParents)
	element, _ := value.(*phparray.Array)
	assert.Same(t, "Nested element", element.Value("#value"), "Nested element value found.")

	// Verify changing a value of a nested element by reference.
	// (Go: the returned nested array is shared, like PHP's reference return.)
	if element != nil {
		element.Set("#value", "New value")
	}
	value, _ = utility.GetValue(nestedForm, nestedParents)
	element, _ = value.(*phparray.Array)
	assert.Same(t, "New value", element.Value("#value"), "Nested element value was changed by reference.")
	formElement, _ := nestedForm.Value("details").(*phparray.Array).Value("element").(*phparray.Array)
	assert.Same(t, "New value", formElement.Value("#value"), "Nested element value was changed by reference.")

	// Verify that an existing key is reported back.
	_, keyExists := utility.GetValue(nestedForm, nestedParents)
	assert.True(t, keyExists, "Existing key found.")

	// Verify that a non-existing key is reported back and throws no errors.
	_, keyExists = utility.GetValue(nestedForm, withFoo(nestedParents))
	assert.False(t, keyExists, "Non-existing key not found.")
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
	newValue := testkit.Parse("#value", "New value", "#required", true)

	// Verify setting the value of a nested element.
	assert.NoError(t, utility.SetValue(nestedForm, nestedParents, newValue, false))
	element, _ := nestedForm.Value("details").(*phparray.Array).Value("element").(*phparray.Array)
	assert.Same(t, "New value", element.Value("#value"), "Changed nested element value found.")
	assert.True(t, element.Value("#required") == true, "New nested element value found.")

	// PHP: expectException(\LogicException::class) with this message.
	err := utility.SetValue(nestedForm, []any{"details", "element", "#value", "child"}, newValue, false)
	if assert.Error(t, err) {
		assert.Same(t, `Cannot create key "child" on non-array value.`, err.Error())
	}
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
	newValue := phparray.List("one")
	nestedForm.Value("details").(*phparray.Array).Set("non-array-parent", "string")
	parents := []any{"details", "non-array-parent", "child"}
	assert.NoError(t, utility.SetValue(nestedForm, parents, newValue, true))
	parent, _ := nestedForm.Value("details").(*phparray.Array).Value("non-array-parent").(*phparray.Array)
	assert.Same(t, newValue, parent.Value("child"), "The nested element was not forced to the new value.")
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
	// Verify unsetting a non-existing nested element throws no errors and the
	// non-existing key is properly reported.
	keyExisted := utility.UnsetValue(nestedForm, withFoo(nestedParents))
	_, stillThere := utility.GetValue(nestedForm, []any{"details", "element", "#value"})
	assert.True(t, stillThere, "Outermost nested element key still exists.")
	assert.False(t, keyExisted, "Non-existing key not found.")

	// Verify unsetting a nested element.
	keyExisted = utility.UnsetValue(nestedForm, nestedParents)
	_, stillThere = utility.GetValue(nestedForm, []any{"details", "element"})
	assert.False(t, stillThere, "Removed nested element not found.")
	assert.True(t, keyExisted, "Existing key was found.")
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
	// Verify that existing key is found.
	assert.True(t, utility.KeyExists(nestedForm, nestedParents), "Nested key found.")
	// Verify that non-existing keys are not found.
	assert.False(t, utility.KeyExists(nestedForm, withFoo(nestedParents)), "Non-existing nested key not found.")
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
	linkOptions1 := testkit.Parse(
		"fragment", "x",
		"attributes", testkit.Map{{Key: "title", Value: "X"}, {Key: "class", Value: testkit.List{"a", "b"}}},
		"language", "en",
	)
	linkOptions2 := testkit.Parse(
		"fragment", "y",
		"attributes", testkit.Map{{Key: "title", Value: "Y"}, {Key: "class", Value: testkit.List{"c", "d"}}},
		"absolute", true,
	)
	expected := testkit.Parse(
		"fragment", "y",
		"attributes", testkit.Map{{Key: "title", Value: "Y"}, {Key: "class", Value: testkit.List{"a", "b", "c", "d"}}},
		"language", "en",
		"absolute", true,
	)
	assert.Same(t, expected, utility.MergeDeepArray([]*phparray.Array{linkOptions1, linkOptions2}, false), "NestedArray::mergeDeepArray() returned a properly merged array.")
	// Test wrapper function, NestedArray::mergeDeep().
	assert.Same(t, expected, utility.MergeDeep(linkOptions1, linkOptions2), "NestedArray::mergeDeep() returned a properly merged array.")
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
	a := testkit.Parse("subkey", testkit.List{"X", "Y"})
	b := testkit.Parse("subkey", testkit.List{"X"})
	// Drupal core behavior.
	expected := testkit.Parse("subkey", testkit.List{"X", "Y", "X"})
	actual := utility.MergeDeepArray([]*phparray.Array{a, b}, false)
	assert.Same(t, expected, actual, "drupal_array_merge_deep() creates new numeric keys in the implicit sequence.")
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
	a := testkit.Parse("subkey", testkit.Map{{Key: int64(0), Value: "A"}, {Key: int64(1), Value: "B"}})
	b := testkit.Parse("subkey", testkit.Map{{Key: int64(0), Value: "C"}, {Key: int64(1), Value: "D"}})
	// Drupal core behavior.
	expected := testkit.Parse("subkey", testkit.Map{{Key: int64(0), Value: "A"}, {Key: int64(1), Value: "B"}, {Key: int64(2), Value: "C"}, {Key: int64(3), Value: "D"}})
	actual := utility.MergeDeepArray([]*phparray.Array{a, b}, false)
	assert.Same(t, expected, actual, "drupal_array_merge_deep() creates new numeric keys in the explicit sequence.")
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
	a := testkit.Parse("subkey", testkit.Map{{Key: int64(10), Value: "A"}, {Key: int64(30), Value: "B"}})
	b := testkit.Parse("subkey", testkit.Map{{Key: int64(20), Value: "C"}, {Key: int64(0), Value: "D"}})
	// Drupal core behavior.
	expected := testkit.Parse("subkey", testkit.Map{{Key: int64(0), Value: "A"}, {Key: int64(1), Value: "B"}, {Key: int64(2), Value: "C"}, {Key: int64(3), Value: "D"}})
	actual := utility.MergeDeepArray([]*phparray.Array{a, b}, false)
	assert.Same(t, expected, actual, "drupal_array_merge_deep() ignores numeric key order when merging.")
}

// NestedArrayTest_testFilter ports:
//
//	#[DataProvider('providerTestFilter')]
//	public function testFilter($array, $callable, $expected): void {
//	  $this->assertEquals($expected, NestedArray::filter($array, $callable));
//	}
func NestedArrayTest_testFilter(t *testing.T, a testkit.Args) {
	array, expected := testkit.ToArray(a.Get(0, nil)), testkit.ToArray(a.Get(2, nil))
	var keep func(any) bool
	switch t.Name()[strings.LastIndex(t.Name(), "/")+1:] {
	case "1d-array-callable":
		// function ($element) { return $element === ''; }
		keep = func(element any) bool { return element == "" }
	case "2d-array-callable":
		// function ($element) { return is_array($element) || $element === 3; }
		keep = func(element any) bool {
			_, isArray := element.(*phparray.Array)
			return isArray || element == int64(3)
		}
	}
	assert.Equal(t, expected, utility.Filter(array, keep))
}

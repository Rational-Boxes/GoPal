// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/ElementTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// children is Element::children() for a test, failing on an error.
func children(t *testing.T, element *phparray.Array, sortChildren bool) []any {
	t.Helper()
	keys, err := render.Children(element, sortChildren)
	if err != nil {
		t.Fatal(err)
	}
	if keys == nil {
		keys = []any{}
	}
	return keys
}

func keyList(keys ...any) []any {
	if keys == nil {
		return []any{}
	}
	return keys
}

// accessResult is AccessResult::allowed() and AccessResult::forbidden() (core/access is not
// ported yet).
type accessResult bool

func (a accessResult) IsAllowed() bool { return bool(a) }

// elementValue converts a provider value, resolving the PHP expressions ElementTest's providers
// use; $base is providerTestSetAttributes()'s ['#id' => 'id', '#class' => []].
func elementValue(t *testing.T, v any) any {
	t.Helper()
	base := func() *phparray.Array { return phparray.Of("#id", "id", "#class", phparray.New()) }
	plus := func(attrs *phparray.Array) *phparray.Array {
		b := base()
		b.Set("#attributes", attrs)
		return b
	}
	var resolve func(v any) any
	resolve = func(v any) any {
		switch x := v.(type) {
		case testkit.PHP:
			switch x.Source {
			case "AccessResult::allowed()":
				return accessResult(true)
			case "AccessResult::forbidden()":
				return accessResult(false)
			case "$base + ['#attributes' => ['id' => 'id', 'class' => []]]":
				return plus(phparray.Of("id", "id", "class", phparray.New()))
			case "$base + ['#attributes' => ['id' => 'id-not-overwritten']]":
				return plus(phparray.Of("id", "id-not-overwritten"))
			case "$base + ['#attributes' => ['id' => 'id-not-overwritten', 'class' => []]]":
				return plus(phparray.Of("id", "id-not-overwritten", "class", phparray.New()))
			}
			t.Fatalf("unresolved PHP value %s", x.Source)
		case *phparray.Array:
			out := phparray.New()
			for k, e := range x.All() {
				out.Set(k, resolve(e))
			}
			return out
		}
		return v
	}
	return resolve(testkit.Array(v))
}

// ElementTest_testProperty ports:
//
//	public function testProperty(): void {
//	  $this->assertTrue(Element::property('#property'));
//	  $this->assertFalse(Element::property('property'));
//	  $this->assertFalse(Element::property('property#'));
//	  $this->assertFalse(Element::property(0));
//	}
func ElementTest_testProperty(t *testing.T) {
	assert.True(t, render.IsProperty("#property"))
	assert.False(t, render.IsProperty("property"))
	assert.False(t, render.IsProperty("property#"))
	assert.False(t, render.IsProperty(int64(0)))
}

// ElementTest_testProperties ports:
//
//	public function testProperties(): void {
//	  $element = [
//	    '#property1' => 'property1',
//	    '#property2' => 'property2',
//	    'property3' => 'property3',
//	    0 => [],
//	  ];
//
//	  $properties = Element::properties($element);
//
//	  $this->assertSame(['#property1', '#property2'], $properties);
//	}
func ElementTest_testProperties(t *testing.T) {
	element := phparray.Of(
		"#property1", "property1",
		"#property2", "property2",
		"property3", "property3",
		int64(0), phparray.New(),
	)
	properties := render.Properties(element)
	assert.Equal(t, keyList("#property1", "#property2"), properties)
}

// ElementTest_testChild ports:
//
//	public function testChild(): void {
//	  $this->assertFalse(Element::child('#property'));
//	  $this->assertTrue(Element::child('property'));
//	  $this->assertTrue(Element::child('property#'));
//	}
func ElementTest_testChild(t *testing.T) {
	assert.False(t, render.IsChild("#property"))
	assert.True(t, render.IsChild("property"))
	assert.True(t, render.IsChild("property#"))
}

// ElementTest_testChildren ports:
//
//	public function testChildren(): void {
//	  $element = [
//	    'child2' => ['#weight' => 10],
//	    'child1' => ['#weight' => 0],
//	    'child3' => ['#weight' => 20],
//	    '#property' => 'property',
//	  ];
//
//	  $expected = ['child2', 'child1', 'child3'];
//	  $element_copy = $element;
//	  $this->assertSame($expected, Element::children($element_copy));
//
//	  // If #sorted is already set, no sorting should happen.
//	  $element_copy = $element;
//	  $element_copy['#sorted'] = TRUE;
//	  $expected = ['child2', 'child1', 'child3'];
//	  $this->assertSame($expected, Element::children($element_copy, TRUE));
//
//	  // Test with weight sorting, #sorted property should be added.
//	  $expected = ['child1', 'child2', 'child3'];
//	  $element_copy = $element;
//	  $this->assertSame($expected, Element::children($element_copy, TRUE));
//	  $this->assertArrayHasKey('#sorted', $element_copy);
//	  $this->assertTrue($element_copy['#sorted']);
//
//	  // The order should stay the same if no weights present.
//	  $element_no_weight = [
//	    'child2' => [],
//	    'child1' => [],
//	    'child3' => [],
//	    '#property' => 'property',
//	  ];
//
//	  $expected = ['child2', 'child1', 'child3'];
//	  $this->assertSame($expected, Element::children($element_no_weight, TRUE));
//
//	  // The order of children with same weight should be preserved.
//	  $element_mixed_weight = [
//	    'child5' => ['#weight' => 10],
//	    'child3' => ['#weight' => -10],
//	    'child1' => [],
//	    'child4' => ['#weight' => 10],
//	    'child2' => [],
//	  ];
//
//	  $expected = ['child3', 'child1', 'child2', 'child5', 'child4'];
//	  $this->assertSame($expected, Element::children($element_mixed_weight, TRUE));
//	}
func ElementTest_testChildren(t *testing.T) {
	element := phparray.Of(
		"child2", phparray.Of("#weight", int64(10)),
		"child1", phparray.Of("#weight", int64(0)),
		"child3", phparray.Of("#weight", int64(20)),
		"#property", "property",
	)

	expected := keyList("child2", "child1", "child3")
	elementCopy := element.Copy()
	assert.Equal(t, expected, children(t, elementCopy, false))

	// If #sorted is already set, no sorting should happen.
	elementCopy = element.Copy()
	elementCopy.Set("#sorted", true)
	expected = keyList("child2", "child1", "child3")
	assert.Equal(t, expected, children(t, elementCopy, true))

	// Test with weight sorting, #sorted property should be added.
	expected = keyList("child1", "child2", "child3")
	elementCopy = element.Copy()
	assert.Equal(t, expected, children(t, elementCopy, true))
	assert.True(t, elementCopy.Has("#sorted"))
	assert.Same(t, true, elementCopy.Value("#sorted"))

	// The order should stay the same if no weights present.
	elementNoWeight := phparray.Of(
		"child2", phparray.New(),
		"child1", phparray.New(),
		"child3", phparray.New(),
		"#property", "property",
	)
	expected = keyList("child2", "child1", "child3")
	assert.Equal(t, expected, children(t, elementNoWeight, true))

	// The order of children with same weight should be preserved.
	elementMixedWeight := phparray.Of(
		"child5", phparray.Of("#weight", int64(10)),
		"child3", phparray.Of("#weight", int64(-10)),
		"child1", phparray.New(),
		"child4", phparray.Of("#weight", int64(10)),
		"child2", phparray.New(),
	)
	expected = keyList("child3", "child1", "child2", "child5", "child4")
	assert.Equal(t, expected, children(t, elementMixedWeight, true))
}

// ElementTest_testInvalidChildren ports:
//
//	public function testInvalidChildren(): void {
//	  $element = [
//	    'foo' => 'bar',
//	  ];
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('"foo" is an invalid render array key. Value should be an array but got a string.');
//	  Element::children($element);
//	}
func ElementTest_testInvalidChildren(t *testing.T) {
	element := phparray.Of("foo", "bar")
	_, err := render.Children(element, false)
	if assert.ErrorIs(t, err, render.ErrInvalidArgument) {
		assert.Equal(t, `invalid argument: "foo" is an invalid render array key. Value should be an array but got a string.`, err.Error())
	}
}

// ElementTest_testIgnoredChildren ports:
//
//	public function testIgnoredChildren(): void {
//	  $element = [
//	    'foo' => NULL,
//	  ];
//	  $this->assertSame([], Element::children($element));
//	}
func ElementTest_testIgnoredChildren(t *testing.T) {
	element := phparray.Of("foo", nil)
	assert.Equal(t, keyList(), children(t, element, false))
}

// ElementTest_testVisibleChildren ports:
//
//	#[DataProvider('providerVisibleChildren')]
//	public function testVisibleChildren(array $element, array $expected_keys): void {
//	  $this->assertSame($expected_keys, Element::getVisibleChildren($element));
//	}
func ElementTest_testVisibleChildren(t *testing.T, a testkit.Args) {
	keys, err := render.VisibleChildren(elementValue(t, a.Get(0, nil)).(*phparray.Array))
	assert.NoError(t, err)
	if keys == nil {
		keys = []any{}
	}
	assert.Equal(t, []any(testkit.ToArray(a.Get(1, nil)).Values()), keys)
}

// ElementTest_testSetAttributes ports:
//
//	#[DataProvider('providerTestSetAttributes')]
//	public function testSetAttributes($element, $map, $expected_element): void {
//	  Element::setAttributes($element, $map);
//	  $this->assertSame($expected_element, $element);
//	}
func ElementTest_testSetAttributes(t *testing.T, a testkit.Args) {
	element := elementValue(t, a.Get(0, nil)).(*phparray.Array)
	render.SetAttributes(element, testkit.ToArray(a.Get(1, nil)))
	assert.Same(t, elementValue(t, a.Get(2, nil)), element)
}

// ElementTest_testIsEmpty ports:
//
//	#[DataProvider('providerTestIsEmpty')]
//	public function testIsEmpty(array $element, $expected): void {
//	  $this->assertSame(Element::isEmpty($element), $expected);
//	}
func ElementTest_testIsEmpty(t *testing.T, a testkit.Args) {
	assert.Same(t, render.IsEmpty(testkit.ToArray(a.Get(0, nil))), a.Get(1, nil))
}

// ElementTest_testIsRenderArray ports:
//
//	#[DataProvider('dataProviderIsRenderArray')]
//	public function testIsRenderArray($build, $expected): void {
//	  $this->assertSame(
//	    $expected,
//	    Element::isRenderArray($build)
//	  );
//	}
func ElementTest_testIsRenderArray(t *testing.T, a testkit.Args) {
	assert.Same(t, a.Get(1, nil), render.IsRenderArray(testkit.Array(a.Get(0, nil))))
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Template/AttributeHelperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package coretemplate_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AttributeHelperTest_testAttributeExists ports:
//
//	#[DataProvider('providerTestAttributeExists')]
//	public function testAttributeExists(array $test_data, $test_attribute, $expected): void {
//	  $this->assertSame($expected, AttributeHelper::attributeExists($test_attribute, $test_data));
//	  $attributes = new Attribute($test_data);
//	  $this->assertSame($expected, AttributeHelper::attributeExists($test_attribute, $attributes));
//	}
func AttributeHelperTest_testAttributeExists(t *testing.T, a testkit.Args) {
	testData := testkit.ToArray(a.Get(0, nil))
	got, err := coretemplate.AttributeExists(a.Str(1), testData)
	assert.NoError(t, err)
	assert.Same(t, a.Bool(2), got)
	attributes := coretemplate.NewAttribute(testData)
	got, err = coretemplate.AttributeExists(a.Str(1), attributes)
	assert.NoError(t, err)
	assert.Same(t, a.Bool(2), got)
}

// AttributeHelperTest_testMergeCollections ports:
//
//	#[DataProvider('providerTestMergeCollections')]
//	public function testMergeCollections($original, $merge, $expected): void {
//	  $this->assertEquals($expected, AttributeHelper::mergeCollections($original, $merge));
//	  $this->assertEquals(new Attribute($expected), AttributeHelper::mergeCollections(new Attribute($original), $merge));
//	}
func AttributeHelperTest_testMergeCollections(t *testing.T, a testkit.Args) {
	collection := func(v any) any {
		if n, ok := v.(testkit.New); ok {
			return newAttribute(t, n)
		}
		return testkit.ToArray(v)
	}
	expected := testkit.ToArray(a.Get(2, nil))
	got, err := coretemplate.MergeCollections(collection(a.Get(0, nil)), collection(a.Get(1, nil)))
	assert.NoError(t, err)
	assert.Equal[any](t, expected, got)
	got, err = coretemplate.MergeCollections(coretemplate.NewAttribute(testkit.ToArray(a.Get(0, nil))), collection(a.Get(1, nil)))
	assert.NoError(t, err)
	assert.Equal[any](t, coretemplate.NewAttribute(expected), got)
}

// AttributeHelperTest_testMergeCollectionsArgumentException ports:
//
//	public function testMergeCollectionsArgumentException(): void {
//	  $attributes = new Attribute(['class' => ['example-class']]);
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('Invalid collection argument');
//	  AttributeHelper::mergeCollections($attributes, 'not an array');
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('Invalid collection argument');
//	  AttributeHelper::mergeCollections('not an array', $attributes);
//	}
func AttributeHelperTest_testMergeCollectionsArgumentException(t *testing.T) {
	attributes := coretemplate.NewAttribute(arr("class", list("example-class")))
	_, err := coretemplate.MergeCollections(attributes, "not an array")
	if assert.ErrorIs(t, err, coretemplate.ErrInvalidArgument) {
		assert.Equal(t, "Invalid collection argument", err.Error())
	}
	_, err = coretemplate.MergeCollections("not an array", attributes)
	if assert.ErrorIs(t, err, coretemplate.ErrInvalidArgument) {
		assert.Equal(t, "Invalid collection argument", err.Error())
	}
}

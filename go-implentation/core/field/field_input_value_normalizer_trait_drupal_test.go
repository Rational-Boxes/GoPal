// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Field/FieldInputValueNormalizerTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package field_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FieldInputValueNormalizerTraitTest_testKeyValueByDelta ports:
//
//	#[DataProvider('keyValueByDeltaTestCases')]
//	public function testKeyValueByDelta($input_value, $expected_value, $main_property_name = 'value'): void {
//	  $this->assertEquals($expected_value, $this->normalizeValue($input_value, $main_property_name));
//	}
func FieldInputValueNormalizerTraitTest_testKeyValueByDelta(t *testing.T, a testkit.Args) {
	mainPropertyName := "value"
	if a.Has(2) {
		mainPropertyName = a.Str(2)
	}
	got, err := field.NormalizeValue(testkit.Array(a.Get(0, nil)), mainPropertyName)
	assert.NoError(t, err)
	assert.Equal(t, testkit.ToArray(a.Get(1, nil)), got)
}

// FieldInputValueNormalizerTraitTest_testScalarWithNoMainProperty ports:
//
//	public function testScalarWithNoMainProperty(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('A main property is required when normalizing scalar field values.');
//	  $value = 'foo';
//	  $this->normalizeValue($value, NULL);
//	}
func FieldInputValueNormalizerTraitTest_testScalarWithNoMainProperty(t *testing.T) {
	_, err := field.NormalizeValue("foo", "")
	assert.ErrorIs(t, err, field.ErrInvalidArgument)
	assert.ErrorContains(t, err, "A main property is required when normalizing scalar field values.")
}

// FieldInputValueNormalizerTraitTest_testKeyValueByDeltaUndefinedVariables ports:
//
//	public function testKeyValueByDeltaUndefinedVariables(): void {
//	  $this->assertEquals([], $this->normalizeValue($undefined_variable, 'value'));
//	  $this->assertEquals([], $this->normalizeValue($undefined_variable['undefined_key'], 'value'));
//	}
func FieldInputValueNormalizerTraitTest_testKeyValueByDeltaUndefinedVariables(t *testing.T) {
	// adapt: an undefined variable (and an undefined key of one) is NULL.
	got, err := field.NormalizeValue(nil, "value")
	assert.NoError(t, err)
	assert.Equal(t, phparray.New(), got)
	got, err = field.NormalizeValue(nil, "value")
	assert.NoError(t, err)
	assert.Equal(t, phparray.New(), got)
}

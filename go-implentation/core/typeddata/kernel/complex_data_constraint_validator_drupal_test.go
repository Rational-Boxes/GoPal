// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/TypedData/ComplexDataConstraintValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ComplexDataConstraintValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->typedDataManager = $this->container->get('typed_data_manager');
//	}
func ComplexDataConstraintValidatorTest_setUp(t *testing.T) {
	complexDataTypedDataManager = kernelTypedDataManager(t)
}

// ComplexDataConstraintValidatorTest_testValidation ports:
//
//	public function testValidation(): void {
//	  // Create a definition that specifies some ComplexData constraint.
//	  $definition = MapDataDefinition::create()
//	    ->setPropertyDefinition('key', DataDefinition::create('integer'))
//	    ->addConstraint('ComplexData', [
//	      'key' => [
//	        'AllowedValues' => [
//	          'choices' => [1, 2, 3],
//	        ],
//	      ],
//	    ]);
//
//	  // Test the validation.
//	  $typed_data = $this->typedDataManager->create($definition, ['key' => 1]);
//	  $violations = $typed_data->validate();
//	  $this->assertEquals(0, $violations->count(), 'Validation passed for correct value.');
//
//	  // Test the validation when an invalid value is passed.
//	  $typed_data = $this->typedDataManager->create($definition, ['key' => 4]);
//	  $violations = $typed_data->validate();
//	  $this->assertEquals(1, $violations->count(), 'Validation failed for incorrect value.');
//
//	  // Make sure the information provided by a violation is correct.
//	  $violation = $violations[0];
//	  $this->assertEquals('The value you selected is not a valid choice.', $violation->getMessage(), 'The message for invalid value is correct.');
//	  $this->assertEquals($typed_data, $violation->getRoot(), 'Violation root is correct.');
//	  $this->assertEquals(4, $violation->getInvalidValue(), 'The invalid value is set correctly in the violation.');
//
//	  // Test using the constraint with a map without the specified key. This
//	  // should be ignored as long as there is no NotNull or NotBlank constraint.
//	  $typed_data = $this->typedDataManager->create($definition, ['foo' => 'bar']);
//	  $violations = $typed_data->validate();
//	  $this->assertEquals(0, $violations->count(), 'Constraint on non-existing key is ignored.');
//
//	  $definition = MapDataDefinition::create()
//	    ->setPropertyDefinition('key', DataDefinition::create('integer'))
//	    ->addConstraint('ComplexData', [
//	      'properties' => [
//	        'key' => [
//	          'NotNull' => [],
//	        ],
//	      ],
//	    ]);
//
//	  $typed_data = $this->typedDataManager->create($definition, ['foo' => 'bar']);
//	  $violations = $typed_data->validate();
//	  $this->assertEquals(1, $violations->count(), 'Key is required.');
//	}
func ComplexDataConstraintValidatorTest_testValidation(t *testing.T) {
	m := complexDataTypedDataManager
	// Create a definition that specifies some ComplexData constraint.
	definition := typeddata.CreateMapDataDefinition("").
		SetPropertyDefinition("key", typeddata.Create("integer"))
	definition.AddConstraint("ComplexData", phparray.Of(
		"key", phparray.Of(
			"AllowedValues", phparray.Of(
				"choices", phparray.List(int64(1), int64(2), int64(3)),
			),
		),
	))

	// Test the validation.
	typedData, err := m.Create(definition, phparray.Of("key", int64(1)), nil, nil)
	assert.NoError(t, err)
	violations, err := typedData.Validate()
	assert.NoError(t, err)
	assert.Equal(t, 0, violations.Count(), "Validation passed for correct value.")

	// Test the validation when an invalid value is passed.
	typedData, err = m.Create(definition, phparray.Of("key", int64(4)), nil, nil)
	assert.NoError(t, err)
	violations, err = typedData.Validate()
	assert.NoError(t, err)
	assert.Equal(t, 1, violations.Count(), "Validation failed for incorrect value.")

	// Make sure the information provided by a violation is correct.
	violation := violations.At(0)
	assert.Equal(t, "The value you selected is not a valid choice.", validation.MessageString(violation.Message()), "The message for invalid value is correct.")
	assert.True(t, violation.Root() == any(typedData), "Violation root is correct.")
	assert.True(t, phparray.LooseEqual(4, violation.InvalidValue()), "The invalid value is set correctly in the violation.")

	// Test using the constraint with a map without the specified key. This should be
	// ignored as long as there is no NotNull or NotBlank constraint.
	typedData, err = m.Create(definition, phparray.Of("foo", "bar"), nil, nil)
	assert.NoError(t, err)
	violations, err = typedData.Validate()
	assert.NoError(t, err)
	assert.Equal(t, 0, violations.Count(), "Constraint on non-existing key is ignored.")

	definition = typeddata.CreateMapDataDefinition("").
		SetPropertyDefinition("key", typeddata.Create("integer"))
	definition.AddConstraint("ComplexData", phparray.Of(
		"properties", phparray.Of(
			"key", phparray.Of(
				"NotNull", phparray.New(),
			),
		),
	))
	typedData, err = m.Create(definition, phparray.Of("foo", "bar"), nil, nil)
	assert.NoError(t, err)
	violations, err = typedData.Validate()
	assert.NoError(t, err)
	assert.Equal(t, 1, violations.Count(), "Key is required.")
}

var complexDataTypedDataManager *typeddata.TypedDataManager

// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/TypedData/AllowedValuesConstraintValidatorTest.php.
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

// AllowedValuesConstraintValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->typedDataManager = $this->container->get('typed_data_manager');
//	}
func AllowedValuesConstraintValidatorTest_setUp(t *testing.T) {
	allowedValuesTypedDataManager = kernelTypedDataManager(t)
}

// AllowedValuesConstraintValidatorTest_testValidation ports:
//
//	public function testValidation(): void {
//	  // Create a definition that specifies some AllowedValues.
//	  $definition = DataDefinition::create('integer')
//	    ->addConstraint('AllowedValues', ['choices' => [1, 2, 3]]);
//
//	  // Test the validation.
//	  $typed_data = $this->typedDataManager->create($definition, 1);
//	  $violations = $typed_data->validate();
//	  $this->assertEquals(0, $violations->count(), 'Validation passed for correct value.');
//
//	  // Test the validation when an invalid value is passed.
//	  $typed_data = $this->typedDataManager->create($definition, 4);
//	  $violations = $typed_data->validate();
//	  $this->assertEquals(1, $violations->count(), 'Validation failed for incorrect value.');
//
//	  // Make sure the information provided by a violation is correct.
//	  $violation = $violations[0];
//	  $this->assertEquals('The value you selected is not a valid choice.', $violation->getMessage(), 'The message for invalid value is correct.');
//	  $this->assertEquals($typed_data, $violation->getRoot(), 'Violation root is correct.');
//	  $this->assertEquals(4, $violation->getInvalidValue(), 'The invalid value is set correctly in the violation.');
//
//	  // Test the validation when a value of an incorrect type is passed.
//	  $typed_data = $this->typedDataManager->create($definition, '1');
//	  $violations = $typed_data->validate();
//	  $this->assertEquals(0, $violations->count(), 'Value is coerced to the correct type and is valid.');
//	}
func AllowedValuesConstraintValidatorTest_testValidation(t *testing.T) {
	m := allowedValuesTypedDataManager
	// Create a definition that specifies some AllowedValues.
	definition := typeddata.Create("integer")
	definition.AddConstraint("AllowedValues", phparray.Of("choices", phparray.List(int64(1), int64(2), int64(3))))

	// Test the validation.
	typedData, err := m.Create(definition, int64(1), nil, nil)
	assert.NoError(t, err)
	violations, err := typedData.Validate()
	assert.NoError(t, err)
	assert.Equal(t, 0, violations.Count(), "Validation passed for correct value.")

	// Test the validation when an invalid value is passed.
	typedData, err = m.Create(definition, int64(4), nil, nil)
	assert.NoError(t, err)
	violations, err = typedData.Validate()
	assert.NoError(t, err)
	assert.Equal(t, 1, violations.Count(), "Validation failed for incorrect value.")

	// Make sure the information provided by a violation is correct.
	violation := violations.At(0)
	assert.Equal(t, "The value you selected is not a valid choice.", validation.MessageString(violation.Message()), "The message for invalid value is correct.")
	assert.True(t, violation.Root() == any(typedData), "Violation root is correct.")
	assert.True(t, phparray.LooseEqual(4, violation.InvalidValue()), "The invalid value is set correctly in the violation.")

	// Test the validation when a value of an incorrect type is passed.
	typedData, err = m.Create(definition, "1", nil, nil)
	assert.NoError(t, err)
	violations, err = typedData.Validate()
	assert.NoError(t, err)
	assert.Equal(t, 0, violations.Count(), "Value is coerced to the correct type and is valid.")
}

// AllowedValuesConstraintValidatorTest_testValidationCallback ports:
//
//	public function testValidationCallback(): void {
//	  // Create a definition that specifies some AllowedValues and a callback.
//	  // This tests that callbacks have a higher priority than a supplied list of
//	  // values and can be used to coerce the value to the correct type.
//	  $definition = DataDefinition::create('string')
//	    ->addConstraint('AllowedValues', ['choices' => [1, 2, 3], 'callback' => [static::class, 'allowedValueCallback']]);
//	  $typed_data = $this->typedDataManager->create($definition, 'a');
//	  $violations = $typed_data->validate();
//	  $this->assertEquals(0, $violations->count(), 'Validation passed for correct value.');
//
//	  $typed_data = $this->typedDataManager->create($definition, 1);
//	  $violations = $typed_data->validate();
//	  $this->assertEquals(0, $violations->count(), 'Validation passed for value that will be cast to the correct type.');
//
//	  $typed_data = $this->typedDataManager->create($definition, 2);
//	  $violations = $typed_data->validate();
//	  $this->assertEquals(1, $violations->count(), 'Validation failed for incorrect value.');
//
//	  $typed_data = $this->typedDataManager->create($definition, 'd');
//	  $violations = $typed_data->validate();
//	  $this->assertEquals(1, $violations->count(), 'Validation failed for incorrect value.');
//
//	  $typed_data = $this->typedDataManager->create($definition, 0);
//	  $violations = $typed_data->validate();
//	  $this->assertEquals(1, $violations->count(), 'Validation failed for incorrect value.');
//	}
func AllowedValuesConstraintValidatorTest_testValidationCallback(t *testing.T) {
	m := allowedValuesTypedDataManager
	// Create a definition that specifies some AllowedValues and a callback. This tests
	// that callbacks have a higher priority than a supplied list of values and can be
	// used to coerce the value to the correct type.
	// adapt: the [static::class, 'allowedValueCallback'] callable is a Go function.
	definition := typeddata.Create("string")
	definition.AddConstraint("AllowedValues", phparray.Of(
		"choices", phparray.List(int64(1), int64(2), int64(3)),
		"callback", validation.ChoicesCallback(allowedValueCallback),
	))
	for _, c := range []struct {
		value      any
		violations int
		message    string
	}{
		{"a", 0, "Validation passed for correct value."},
		{int64(1), 0, "Validation passed for value that will be cast to the correct type."},
		{int64(2), 1, "Validation failed for incorrect value."},
		{"d", 1, "Validation failed for incorrect value."},
		{int64(0), 1, "Validation failed for incorrect value."},
	} {
		typedData, err := m.Create(definition, c.value, nil, nil)
		assert.NoError(t, err)
		violations, err := typedData.Validate()
		assert.NoError(t, err)
		assert.Equal(t, c.violations, violations.Count(), c.message)
	}
}

// AllowedValuesConstraintValidatorTest_testValidationCallbackException ports:
//
//	public function testValidationCallbackException(): void {
//	  // Create a definition that specifies some AllowedValues and a callback.
//	  // This tests that callbacks have a higher priority than a supplied list of
//	  // values and can be used to coerce the value to the correct type.
//	  $definition = DataDefinition::create('string')
//	    ->addConstraint('AllowedValues', ['choices' => [1, 2, 3], 'callback' => [static::class, 'doesNotExist']]);
//	  $typed_data = $this->typedDataManager->create($definition, 1);
//
//	  $this->expectException(\TypeError::class);
//	  $this->expectExceptionMessage('Symfony\Component\Validator\Constraints\Choice::__construct(): Argument #3 ($callback) must be of type callable|string|null, array given');
//	  $typed_data->validate();
//	}
func AllowedValuesConstraintValidatorTest_testValidationCallbackException(t *testing.T) {
	m := allowedValuesTypedDataManager
	// Create a definition that specifies some AllowedValues and a callback. This tests
	// that callbacks have a higher priority than a supplied list of values and can be
	// used to coerce the value to the correct type.
	definition := typeddata.Create("string")
	definition.AddConstraint("AllowedValues", phparray.Of(
		"choices", phparray.List(int64(1), int64(2), int64(3)),
		"callback", phparray.List(`Drupal\KernelTests\Core\TypedData\AllowedValuesConstraintValidatorTest`, "doesNotExist"),
	))
	typedData, err := m.Create(definition, int64(1), nil, nil)
	assert.NoError(t, err)
	_, err = typedData.Validate()
	assert.ErrorIs(t, err, validation.ErrType)
	assert.ErrorContains(t, err, `Symfony\Component\Validator\Constraints\Choice::__construct(): Argument #3 ($callback) must be of type callable|string|null, array given`)
}

var allowedValuesTypedDataManager *typeddata.TypedDataManager

// allowedValueCallback ports:
//
//	public static function allowedValueCallback(): array {
//	  return ['a', 'b', 'c', '1'];
//	}
func allowedValueCallback() (*phparray.Array, error) {
	return phparray.List("a", "b", "c", "1"), nil
}

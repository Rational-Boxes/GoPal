// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Validation/AtLeastOneOfConstraintValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// AtLeastOneOfConstraintValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->typedDataManager = $this->container->get('typed_data_manager');
//	}
func AtLeastOneOfConstraintValidatorTest_setUp(t *testing.T) {
	setUpKernel(t, "config_test")
	typedData = kernel.TypedData
}

// AtLeastOneOfConstraintValidatorTest_testValidation ports:
//
//	#[DataProvider('dataProvider')]
//	public function testValidation($type, $value, $at_least_one_of_constraints, $expectedViolations, $extra_constraints = []): void {
//	  // Create a definition that specifies some AllowedValues.
//	  $definition = DataDefinition::create($type);
//
//	  if (count($extra_constraints) > 0) {
//	    foreach ($extra_constraints as $name => $settings) {
//	      $definition->addConstraint($name, $settings);
//	    }
//	  }
//
//	  $definition->addConstraint('AtLeastOneOf', [
//	    'constraints' => $at_least_one_of_constraints,
//	  ]);
//
//	  // Test the validation.
//	  $typed_data = $this->typedDataManager->create($definition, $value);
//	  $violations = $typed_data->validate();
//
//	  $violationMessages = [];
//	  foreach ($violations as $violation) {
//	    $violationMessages[] = (string) $violation->getMessage();
//	  }
//
//	  $this->assertEquals($expectedViolations, $violationMessages, 'Validation passed for correct value.');
//	}
func AtLeastOneOfConstraintValidatorTest_testValidation(t *testing.T, a testkit.Args) {
	typ, value := a[0].(string), toPHP(a[1])
	constraints := testkit.ToArray(a[2])
	expected := testkit.ToStrings(a[3])
	// Create a definition that specifies some AllowedValues.
	definition := typeddata.Create(typ)
	if len(a) > 4 {
		for name, settings := range testkit.ToArray(a[4]).All() {
			definition.AddConstraint(phparray.ScalarString(name), settings)
		}
	}
	definition.AddConstraint("AtLeastOneOf", phparray.Of("constraints", constraints))

	// Test the validation.
	typed, err := typedData.Create(definition, value, nil, nil)
	assert.NoError(t, err)
	violations := validate(t, typed)
	if expected == nil {
		expected = []string{}
	}
	assert.Equal(t, expected, messages(violations), "Validation passed for correct value.")
}

// AtLeastOneOfConstraintValidatorTest_testConfigValidation ports:
//
//	public function testConfigValidation(): void {
//	  $this->installConfig('config_test');
//
//	  $config = \Drupal::configFactory()->getEditable('config_test.validation');
//	  /** @var \Drupal\Core\Config\TypedConfigManagerInterface $typed_config_manager */
//	  $typed_config_manager = \Drupal::service('config.typed');
//
//	  $config->set('composite.at_least_one_of', 6);
//	  $result = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get())->validate();
//	  $this->assertCount(0, $result);
//
//	  $config->set('composite.at_least_one_of', 25);
//	  $result = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get())->validate();
//	  $this->assertCount(0, $result);
//
//	  $config->set('composite.at_least_one_of', 15);
//	  $result = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get())->validate();
//	  $this->assertCount(1, $result);
//	  $this->assertEquals('This value should satisfy at least one of the following constraints: [1] This value should be between 0 and 10. [2] This value should be between 20 and 30.', $result->get(0)->getMessage());
//	  $this->assertEquals('composite.at_least_one_of', $result->get(0)->getPropertyPath());
//	}
func AtLeastOneOfConstraintValidatorTest_testConfigValidation(t *testing.T) {
	installConfig(t, "config_test")
	const name = "config_test.validation"

	configSet(t, name, "composite.at_least_one_of", int64(6))
	result := typedConfigValidate(t, name, configData(name))
	assert.Equal(t, 0, result.Count())

	configSet(t, name, "composite.at_least_one_of", int64(25))
	result = typedConfigValidate(t, name, configData(name))
	assert.Equal(t, 0, result.Count())

	configSet(t, name, "composite.at_least_one_of", int64(15))
	result = typedConfigValidate(t, name, configData(name))
	assert.Equal(t, 1, result.Count())
	assert.Equal(t, "This value should satisfy at least one of the following constraints: [1] This value should be between 0 and 10. [2] This value should be between 20 and 30.", message(result.At(0)))
	assert.Equal(t, "composite.at_least_one_of", result.At(0).PropertyPath())
}

// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Validation/NestedCompositeConstraintValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"testing"
)

// NestedCompositeConstraintValidatorTest_testConfigValidation ports:
//
//	public function testConfigValidation(): void {
//	  $this->installConfig('config_test');
//
//	  $config = \Drupal::configFactory()->getEditable('config_test.validation');
//	  /** @var \Drupal\Core\Config\TypedConfigManagerInterface $typed_config_manager */
//	  $typed_config_manager = \Drupal::service('config.typed');
//
//	  $config->set('composite.nested', 'green');
//	  $result = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get())->validate();
//	  $this->assertCount(0, $result);
//
//	  $config->set('composite.nested', 'green is a bit longer than 20');
//	  $result = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get())->validate();
//	  $this->assertCount(0, $result);
//
//	  $config->set('composite.nested', '');
//	  $result = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get())->validate();
//	  $this->assertCount(1, $result);
//	  $this->assertEquals('This value should not be blank.', $result->get(0)->getMessage());
//	  $this->assertEquals('composite.nested', $result->get(0)->getPropertyPath());
//
//	  $config->set('composite.nested', '12345678901');
//	  $result = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get())->validate();
//	  $this->assertCount(1, $result);
//	  $this->assertEquals('This value should satisfy at least one of the following constraints: [1] This value is too long. It should have 10 characters or less. [2] This value is too short. It should have 20 characters or more.', $result->get(0)->getMessage());
//	  $this->assertEquals('composite.nested', $result->get(0)->getPropertyPath());
//	}
func NestedCompositeConstraintValidatorTest_testConfigValidation(t *testing.T) {
	installConfig(t, "config_test")
	const name = "config_test.validation"

	configSet(t, name, "composite.nested", "green")
	result := typedConfigValidate(t, name, configData(name))
	assert.Equal(t, 0, result.Count())

	configSet(t, name, "composite.nested", "green is a bit longer than 20")
	result = typedConfigValidate(t, name, configData(name))
	assert.Equal(t, 0, result.Count())

	configSet(t, name, "composite.nested", "")
	result = typedConfigValidate(t, name, configData(name))
	assert.Equal(t, 1, result.Count())
	assert.Equal(t, "This value should not be blank.", message(result.At(0)))
	assert.Equal(t, "composite.nested", result.At(0).PropertyPath())

	configSet(t, name, "composite.nested", "12345678901")
	result = typedConfigValidate(t, name, configData(name))
	assert.Equal(t, 1, result.Count())
	assert.Equal(t, "This value should satisfy at least one of the following constraints: [1] This value is too long. It should have 10 characters or less. [2] This value is too short. It should have 20 characters or more.", message(result.At(0)))
	assert.Equal(t, "composite.nested", result.At(0).PropertyPath())
}

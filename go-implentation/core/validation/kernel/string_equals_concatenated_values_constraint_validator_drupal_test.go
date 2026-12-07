// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Validation/StringEqualsConcatenatedValuesConstraintValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// StringEqualsConcatenatedValuesConstraintValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->installConfig('config_test');
//	}
func StringEqualsConcatenatedValuesConstraintValidatorTest_setUp(t *testing.T) {
	setUpKernel(t, "config_test")
	installConfig(t, "config_test")
}

// StringEqualsConcatenatedValuesConstraintValidatorTest_testStringEqualsConcatenatedValuesConstraint ports:
//
//	public function testStringEqualsConcatenatedValuesConstraint(): void {
//	  /** @var \Drupal\Core\Config\TypedConfigManagerInterface $typed_config_manager */
//	  $typed_config_manager = \Drupal::service('config.typed');
//	  /** @var \Drupal\Core\Config\Schema\TypedConfigInterface $typed_config */
//	  $typed_config = $typed_config_manager->get('config_test.validation');
//
//	  // Test valid names.
//	  $typed_config->get('string_concat_values')->setValue('localhost.llama');
//	  $this->assertCount(0, $typed_config->validate());
//
//	  // Test invalid names.
//	  $typed_config->get('string_concat_values')->setValue('drupal.kitten');
//
//	  $constraintViolationList = $typed_config->validate();
//	  $this->assertCount(1, $constraintViolationList);
//
//	  $this->assertSame("Expected 'localhost.llama', not 'drupal.kitten'. Format: '&lt;%parent.string_concat_value_1&gt;.&lt;%parent.string_concat_value_2&gt;'.", (string) $constraintViolationList->get(0)->getMessage());
//	}
func StringEqualsConcatenatedValuesConstraintValidatorTest_testStringEqualsConcatenatedValuesConstraint(t *testing.T) {
	typed := typedConfigGet(t, "config_test.validation")

	// Test valid names.
	setValue(t, element(t, typed, "string_concat_values"), "localhost.llama")
	assert.Equal(t, 0, validate(t, typed).Count())

	// Test invalid names.
	setValue(t, element(t, typed, "string_concat_values"), "drupal.kitten")
	violations := validate(t, typed)
	assert.Equal(t, 1, violations.Count())
	assert.Same(t, "Expected 'localhost.llama', not 'drupal.kitten'. Format: '&lt;%parent.string_concat_value_1&gt;.&lt;%parent.string_concat_value_2&gt;'.", validation.MessageString(violations.At(0).Message()))
}

// StringEqualsConcatenatedValuesConstraintValidatorTest_testInvalidReferenceToProperties ports:
//
//	public function testInvalidReferenceToProperties(): void {
//	  $this->expectExceptionMessage('Schema errors for config_test.validation with the following errors: 0 [string_concat_values_invalid] This validation constraint is configured to inspect the properties &lt;em class=&quot;placeholder&quot;&gt;%parent.invalid, %parent.reference&lt;/em&gt;, but some do not exist: &lt;em class=&quot;placeholder&quot;&gt;%parent.invalid, %parent.reference&lt;/em&gt;.');
//
//	  /** @var \Drupal\Core\Config\Config $editable_config */
//	  $editable_config = \Drupal::configFactory()->getEditable('config_test.validation');
//	  $editable_config->set('string_concat_values_invalid', 'test');
//	  $editable_config->save();
//	}
func StringEqualsConcatenatedValuesConstraintValidatorTest_testInvalidReferenceToProperties(t *testing.T) {
	const name = "config_test.validation"
	configSet(t, name, "string_concat_values_invalid", "test")
	assert.ErrorContains(t, configSave(t, name), "Schema errors for config_test.validation with the following errors: 0 [string_concat_values_invalid] This validation constraint is configured to inspect the properties &lt;em class=&quot;placeholder&quot;&gt;%parent.invalid, %parent.reference&lt;/em&gt;, but some do not exist: &lt;em class=&quot;placeholder&quot;&gt;%parent.invalid, %parent.reference&lt;/em&gt;.")
}

// StringEqualsConcatenatedValuesConstraintValidatorTest_testReservedCharacters ports:
//
//	public function testReservedCharacters(): void {
//	  /** @var \Drupal\Core\Config\Config $editable_config */
//	  $editable_config = \Drupal::configFactory()->getEditable('config_test.validation');
//	  $editable_config->set('string_concat_value_1', 'test|||value');
//	  $editable_config->set('string_concat_values', 'test>>>value.llama');
//	  $editable_config->save();
//
//	  $this->expectExceptionMessage('Schema errors for config_test.validation with the following errors: 0 [string_concat_values] Expected &#039;test&amp;gt;&amp;gt;&amp;gt;value.llama&#039;, not &#039;test|||value.llama&#039;. Format: &#039;&amp;lt;%parent.string_concat_value_1&amp;gt;.&amp;lt;%parent.string_concat_value_2&amp;gt;&#039;.');
//
//	  $editable_config->set('string_concat_values', 'test|||value.llama');
//	  $editable_config->save();
//	}
func StringEqualsConcatenatedValuesConstraintValidatorTest_testReservedCharacters(t *testing.T) {
	const name = "config_test.validation"
	configSet(t, name, "string_concat_value_1", "test|||value")
	configSet(t, name, "string_concat_values", "test>>>value.llama")
	assert.NoError(t, configSave(t, name))

	configSet(t, name, "string_concat_values", "test|||value.llama")
	assert.ErrorContains(t, configSave(t, name), "Schema errors for config_test.validation with the following errors: 0 [string_concat_values] Expected &#039;test&amp;gt;&amp;gt;&amp;gt;value.llama&#039;, not &#039;test|||value.llama&#039;. Format: &#039;&amp;lt;%parent.string_concat_value_1&amp;gt;.&amp;lt;%parent.string_concat_value_2&amp;gt;&#039;.")
}

// StringEqualsConcatenatedValuesConstraintValidatorTest_testValueTypes ports:
//
//	#[DataProvider('valueTypesProvider')]
//	public function testValueTypes($first_value, $second_value, $result, $invalid_result): void {
//	  $editable_config = \Drupal::configFactory()->getEditable('config_test.validation');
//	  $editable_config->set('string_concat_value_1', $first_value);
//	  $editable_config->set('string_concat_value_2', $second_value);
//	  $editable_config->set('string_concat_values', $result);
//	  $editable_config->save();
//
//	  $this->expectExceptionMessage("Schema errors for config_test.validation with the following errors: 0 [string_concat_values] Expected &#039;$result&#039;, not &#039;$invalid_result&#039;. Format: &#039;&amp;lt;%parent.string_concat_value_1&amp;gt;.&amp;lt;%parent.string_concat_value_2&amp;gt;&#039;");
//	  $editable_config->set('string_concat_values', $invalid_result);
//	  $editable_config->save();
//	}
func StringEqualsConcatenatedValuesConstraintValidatorTest_testValueTypes(t *testing.T, a testkit.Args) {
	firstValue, secondValue, result, invalidResult := a[0], a[1], a[2].(string), a[3].(string)
	const name = "config_test.validation"
	configSet(t, name, "string_concat_value_1", firstValue)
	configSet(t, name, "string_concat_value_2", secondValue)
	configSet(t, name, "string_concat_values", result)
	assert.NoError(t, configSave(t, name))

	configSet(t, name, "string_concat_values", invalidResult)
	assert.ErrorContains(t, configSave(t, name), "Schema errors for config_test.validation with the following errors: 0 [string_concat_values] Expected &#039;"+result+"&#039;, not &#039;"+invalidResult+"&#039;. Format: &#039;&amp;lt;%parent.string_concat_value_1&amp;gt;.&amp;lt;%parent.string_concat_value_2&amp;gt;&#039;")
}

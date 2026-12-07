// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Validation/MappingCollectionConstrainTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"testing"
)

// MappingCollectionConstrainTest_testConfigValidation ports:
//
//	public function testConfigValidation(): void {
//	  $this->installConfig('config_test');
//
//	  $config = \Drupal::configFactory()->getEditable('config_test.validation');
//	  /** @var \Drupal\Core\Config\TypedConfigManagerInterface $typed_config_manager */
//	  $typed_config_manager = \Drupal::service('config.typed');
//
//	  // Should fail if neither block_id and block_revision_id, or block_serialized must be provided
//	  $config->set('block_id', NULL);
//	  $config->set('block_revision_id', NULL);
//	  $config->set('block_serialized', NULL);
//	  $config_updated = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get());
//	  $result = $config_updated->validate();
//	  $this->assertCount(1, $result);
//
//	  // Should pass if block_id and block_revision_id are provided, even though block_serialized is missing
//	  $config->set('block_id', 1);
//	  $config->set('block_revision_id', 1);
//	  $config->clear('block_serialized');
//	  $config_updated = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get());
//	  $result = $config_updated->validate();
//	  $this->assertCount(0, $result);
//
//	  // Should pass if block_serialized is provided
//	  $config->clear('block_id');
//	  $config->clear('block_revision_id');
//	  $config->set('block_serialized', 'a:1:{s:3:"foo";s:3:"bar";}');
//	  $config_updated = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get());
//	  $result = $config_updated->validate();
//	  $this->assertCount(0, $result);
//
//	  // Should fail if neither block_id and block_revision_id, or block_serialized must be provided
//	  $config->clear('block_id');
//	  $config->clear('block_revision_id');
//	  $config->clear('block_serialized');
//	  $config_updated = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get());
//	  $result = $config_updated->validate();
//	  $this->assertCount(1, $result);
//
//	  // Should fail if block_id and block_serialized are not provided
//	  $config->clear('block_id');
//	  $config->set('block_revision_id', 1);
//	  $config->clear('block_serialized');
//	  $config_updated = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get());
//	  $result = $config_updated->validate();
//	  $this->assertCount(1, $result);
//
//	  // Should fail if only block_id is provided
//	  $config->set('block_id', 1);
//	  $config->clear('block_revision_id');
//	  $config->clear('block_serialized');
//	  $config_updated = $typed_config_manager->createFromNameAndData('config_test.validation', $config->get());
//	  $result = $config_updated->validate();
//	  $this->assertCount(1, $result);
//
//	}
func MappingCollectionConstrainTest_testConfigValidation(t *testing.T) {
	installConfig(t, "config_test")
	const name = "config_test.validation"
	check := func(want int) {
		t.Helper()
		assert.Equal(t, want, typedConfigValidate(t, name, configData(name)).Count())
	}

	// Should fail if neither block_id and block_revision_id, or block_serialized must be provided
	configSet(t, name, "block_id", nil)
	configSet(t, name, "block_revision_id", nil)
	configSet(t, name, "block_serialized", nil)
	check(1)

	// Should pass if block_id and block_revision_id are provided, even though block_serialized is missing
	configSet(t, name, "block_id", int64(1))
	configSet(t, name, "block_revision_id", int64(1))
	configClear(t, name, "block_serialized")
	check(0)

	// Should pass if block_serialized is provided
	configClear(t, name, "block_id")
	configClear(t, name, "block_revision_id")
	configSet(t, name, "block_serialized", `a:1:{s:3:"foo";s:3:"bar";}`)
	check(0)

	// Should fail if neither block_id and block_revision_id, or block_serialized must be provided
	configClear(t, name, "block_id")
	configClear(t, name, "block_revision_id")
	configClear(t, name, "block_serialized")
	check(1)

	// Should fail if block_id and block_serialized are not provided
	configClear(t, name, "block_id")
	configSet(t, name, "block_revision_id", int64(1))
	configClear(t, name, "block_serialized")
	check(1)

	// Should fail if only block_id is provided
	configSet(t, name, "block_id", int64(1))
	configClear(t, name, "block_revision_id")
	configClear(t, name, "block_serialized")
	check(1)
}

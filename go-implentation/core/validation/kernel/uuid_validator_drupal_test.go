// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Validation/UuidValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/uuid"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"testing"
)

// UuidValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->installConfig('config_test');
//	}
func UuidValidatorTest_setUp(t *testing.T) {
	setUpKernel(t, "config_test")
	installConfig(t, "config_test")
}

// UuidValidatorTest_testUuid ports:
//
//	public function testUuid(): void {
//	  $typed_config_manager = \Drupal::service('config.typed');
//	  /** @var \Drupal\Core\Config\Schema\TypedConfigInterface $typed_config */
//	  $typed_config = $typed_config_manager->get('config_test.validation');
//	  $typed_config->get('uuid')
//	    ->setValue(\Drupal::service('uuid')->generate());
//
//	  $this->assertCount(0, $typed_config->validate());
//
//	  $typed_config->get('uuid')
//	    ->setValue(\Drupal::service('uuid')->generate() . '-invalid');
//	  $this->assertCount(1, $typed_config->validate());
//	}
func UuidValidatorTest_testUuid(t *testing.T) {
	typed := typedConfigGet(t, "config_test.validation")
	setValue(t, element(t, typed, "uuid"), uuid.Random{}.Generate())
	assert.Equal(t, 0, validate(t, typed).Count())

	setValue(t, element(t, typed, "uuid"), uuid.Random{}.Generate()+"-invalid")
	assert.Equal(t, 1, validate(t, typed).Count())
}

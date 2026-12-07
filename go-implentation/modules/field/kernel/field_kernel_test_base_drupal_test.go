// Ported from Drupal 11.4.14 the base class FieldKernelTestBase (inherited by core/modules/field/tests/src/Kernel/FieldTypePluginManagerTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
)

// FieldKernelTestBase_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->fieldTestData = new \ArrayObject([], \ArrayObject::ARRAY_AS_PROPS);
//
//	  $this->installEntitySchema('entity_test');
//	  $this->installEntitySchema('user');
//
//	  // Set default storage backend and configure the theme system.
//	  $this->installConfig(['field', 'system', 'user']);
//
//	  // Create user 1.
//	  $storage = \Drupal::entityTypeManager()->getStorage('user');
//	  $storage
//	    ->create([
//	      'uid' => 1,
//	      'name' => 'entity-test',
//	      'mail' => 'entity@localhost',
//	      'status' => TRUE,
//	    ])
//	    ->save();
//	}
func FieldKernelTestBase_setUp(t *testing.T) {
	// adapt: installConfig() has nothing to install (the field, system and user default
	// configuration is not used by the ported tests); see fieldtest.NewKernel.
	k = fieldtest.NewKernel(t)
}

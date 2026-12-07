// Ported from Drupal 11.4.14 the base class KernelTestBase (inherited by core/tests/Drupal/KernelTests/Core/Field/FieldStorageCreateCheckTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/field/fieldtest"
	"testing"
)

// KernelTestBase_setUp ports:
//
//	protected function setUp(): void {
//	  if ($this->valueObjectForEvents()->metadata()->isRunTestsInSeparateProcesses()->isEmpty()) {
//	    @trigger_error('Kernel test classes must specify the #[RunTestsInSeparateProcesses] attribute, not doing so is deprecated in drupal:11.3.0 and will throw an exception in drupal:12.0.0. See https://www.drupal.org/node/3548485', E_USER_DEPRECATED);
//	  }
//
//	  parent::setUp();
//
//	  // Allow tests to compare MarkupInterface objects via assertEquals().
//	  $this->registerComparator(new MarkupInterfaceComparator());
//
//	  chdir($this->root);
//	  $this->initFileCache();
//	  $this->bootEnvironment();
//	  $this->bootKernel();
//	}
func KernelTestBase_setUp(t *testing.T) {
	// adapt: static::$modules (entity_test, field, user, plus field_test) are enabled and
	// no entity schema is installed; see fieldtest.NewBareKernel.
	k = fieldtest.NewBareKernel(t)
}

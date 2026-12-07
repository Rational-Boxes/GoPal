// Ported from Drupal 11.4.14 the base class KernelTestBase (inherited by core/modules/text/tests/src/Kernel/TextItemBaseTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package text_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/modules/text/texttest"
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
	t.Helper()
	// adapt: the kernel of $modules (filter, text, entity_test, field, user, system) is the
	// text test kernel without entity schema (texttest.NewKernel bare).
	kernel = texttest.NewKernel(t, []string{"user"}, true)
}

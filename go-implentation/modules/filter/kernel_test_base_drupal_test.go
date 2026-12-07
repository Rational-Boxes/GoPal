// Ported from Drupal 11.4.14 the base class KernelTestBase (inherited by core/modules/filter/tests/src/Kernel/FilterNoFormatTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package filter_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/modules/filter/filtertest"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// kernel is the test's kernel ($this->container).
var kernel *filtertest.Kernel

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
	// adapt: the kernel is the filter module's test kernel (filtertest.NewKernel) with the
	// class's $modules: entity_test's kernel (system, user, field) plus the filter_format
	// entity type, plugin.manager.filter, the processed_text element and, for user, the
	// user_role entity type. Config is installed by installConfig() as in PHP.
	modules := map[string][]string{
		"FilterNoFormatTest":       {"filter"},
		"FilterSecurityKernelTest": {"filter"},
		"FilterCrudTest":           {"filter", "filter_test", "system", "user"},
		"FilterDefaultConfigTest":  {"system", "user", "filter", "filter_test"},
		"FilterAPITest":            {"system", "filter", "filter_test", "user"},
	}[testkit.Class(t)]
	kernel = filtertest.NewKernel(t, modules)
}

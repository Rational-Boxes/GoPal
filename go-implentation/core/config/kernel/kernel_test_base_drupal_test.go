// Ported from Drupal 11.4.14 the base class KernelTestBase (inherited by core/tests/Drupal/KernelTests/Config/Schema/MappingTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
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
	// adapt: bootKernel() is configtest.NewKernel with no modules; the only class in this
	// package using KernelTestBase::setUp() directly is MappingTest, whose
	// $configSchemaCheckerExclusions are passed here.
	setUpKernel(t, nil, "config_schema_deprecated_test.settings")
}

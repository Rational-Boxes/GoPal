// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/GenericTestExistsTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// GenericTestExistsTest_testGenericTestExists ports:
//
//	#[DataProvider('coreModuleListDataProvider')]
//	public function testGenericTestExists(string $module_name): void {
//	  if (in_array($module_name, $this->modulesNoTest, TRUE)) {
//	    $this->markTestSkipped();
//	  }
//	  $this->assertFileExists("{$this->root}/core/modules/{$module_name}/tests/src/Functional/GenericTest.php");
//	}
func GenericTestExistsTest_testGenericTestExists(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// GenericTestExistsTest_coreModuleListDataProvider_manual ports the data provider:
func GenericTestExistsTest_coreModuleListDataProvider_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

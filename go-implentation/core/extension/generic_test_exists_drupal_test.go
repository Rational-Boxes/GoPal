// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/GenericTestExistsTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// genericTestExistsModulesNoTest is $modulesNoTest: modules that do not require a Generic
// test.
var genericTestExistsModulesNoTest = []string{"help_topics", "sdc"}

// GenericTestExistsTest_testGenericTestExists ports:
//
//	#[DataProvider('coreModuleListDataProvider')]
//	public function testGenericTestExists(string $module_name): void {
//	  if (in_array($module_name, $this->modulesNoTest, TRUE)) {
//	    $this->markTestSkipped();
//	  }
//	  $this->assertFileExists("{$this->root}/core/modules/{$module_name}/tests/src/Functional/GenericTest.php");
//	}
//
// The modules are the checkout's core/modules: the test is about Drupal's module tree (each
// core module ships a Generic functional test), which is the tree Gopal reads module YAML
// from. Gopal's own Go modules have no PHP functional tests to look for.
func GenericTestExistsTest_testGenericTestExists(t *testing.T, a testkit.Args) {
	moduleName := a[0].(string)
	if slices.Contains(genericTestExistsModulesNoTest, moduleName) {
		testkit.Skip(t, "markTestSkipped(): "+moduleName+" needs no Generic test")
	}
	file := filepath.Join(testkit.DrupalRoot(t), "core/modules", moduleName, "tests/src/Functional/GenericTest.php")
	_, err := os.Stat(file)
	assert.NoError(t, err, "assertFileExists "+file)
}

// GenericTestExistsTest_coreModuleListDataProvider_manual ports the data provider:
// FileSystemModuleDiscoveryDataProviderTrait::coreModuleListDataProvider().
func GenericTestExistsTest_coreModuleListDataProvider_manual() []testkit.Case {
	return coreModuleListDataProvider()
}

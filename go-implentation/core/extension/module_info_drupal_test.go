// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ModuleInfoTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ModuleInfoTest_testModuleInfo ports:
//
//	#[DataProvider('coreModuleListDataProvider')]
//	public function testModuleInfo($module): void {
//	  $module_directory = __DIR__ . '/../../../../../modules/' . $module;
//	  $info = Yaml::decode(file_get_contents($module_directory . '/' . $module . '.info.yml'));
//	  $this->assertArrayHasKey('version', $info);
//	  $this->assertEquals('VERSION', $info['version']);
//	}
func ModuleInfoTest_testModuleInfo(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ModuleInfoTest_coreModuleListDataProvider_manual ports the data provider:
func ModuleInfoTest_coreModuleListDataProvider_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

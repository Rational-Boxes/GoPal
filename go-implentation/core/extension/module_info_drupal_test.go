// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ModuleInfoTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// packagingScriptMarker starts the block drupal.org's packaging script appends to the info
// files of a release tarball.
const packagingScriptMarker = "# Information added by Drupal.org packaging script"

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
	module := a[0].(string)
	moduleDirectory := filepath.Join(testkit.DrupalRoot(t), "core/modules", module)
	raw, err := os.ReadFile(filepath.Join(moduleDirectory, module+".info.yml"))
	if !assert.NoError(t, err) {
		return
	}
	decoded, err := serialization.YAMLDecode(string(raw))
	if !assert.NoError(t, err) {
		return
	}
	info, _ := decoded.(*phparray.Array)
	assert.True(t, info.Has("version"), "assertArrayHasKey('version')")
	version := phparray.ScalarString(info.Value("version"))
	// adapt: drupal-latest/ is the drupal.org release tarball, whose packaging script
	// comments out the source's `version: VERSION` and appends the release's version (the
	// composer-installed core of the reference site keeps `version: VERSION`, and the PHP
	// test passes there). In a packaged file the source line must be the comment and the
	// version \Drupal::VERSION, which is what InfoParserDynamic turns 'VERSION' into.
	if text := string(raw); strings.Contains(text, packagingScriptMarker) {
		assert.True(t, strings.Contains(text, "\n# version: VERSION\n"), "the packaged file keeps the source's version: VERSION")
		assert.Equal(t, sdk.DrupalVersion, version)
		return
	}
	assert.Equal(t, "VERSION", version)
}

// ModuleInfoTest_coreModuleListDataProvider_manual ports the data provider:
// FileSystemModuleDiscoveryDataProviderTrait::coreModuleListDataProvider().
func ModuleInfoTest_coreModuleListDataProvider_manual() []testkit.Case {
	return coreModuleListDataProvider()
}

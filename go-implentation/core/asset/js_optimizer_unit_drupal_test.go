// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/JsOptimizerUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"os"
	"regexp"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

var jsOptimizer asset.JSOptimizer

var jsTestFile = regexp.MustCompile(`\$path \. '([^']+)'`)

// jsTestFileContents is file_get_contents($path . 'NAME') of a provider value, $path being
// js_test_files/.
func jsTestFileContents(t *testing.T, v any) string {
	t.Helper()
	m := jsTestFile.FindStringSubmatch(v.(testkit.PHP).Source)
	data, err := os.ReadFile(testkit.DrupalRoot(t) + "/core/tests/Drupal/Tests/Core/Asset/js_test_files/" + m[1])
	must(t, err)
	return string(data)
}

// JsOptimizerUnitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $logger = $this->createMock('\Psr\Log\LoggerInterface');
//	  $this->optimizer = new JsOptimizer($logger);
//	}
func JsOptimizerUnitTest_setUp(t *testing.T) {
	jsOptimizer = asset.JSOptimizer{}
}

// JsOptimizerUnitTest_testClean ports:
//
//	#[DataProvider('providerTestClean')]
//	public function testClean($js_asset, $expected): void {
//	  $this->assertEquals($expected, $this->optimizer->clean($js_asset));
//	}
func JsOptimizerUnitTest_testClean(t *testing.T, a testkit.Args) {
	assertEquals(t, jsTestFileContents(t, a.Get(1, nil)), jsOptimizer.Clean(jsTestFileContents(t, a.Get(0, nil))))
}

// JsOptimizerUnitTest_testOptimize ports:
//
//	#[DataProvider('providerTestOptimize')]
//	public function testOptimize($js_asset, $expected): void {
//	  $this->assertEquals($expected, $this->optimizer->optimize($js_asset));
//	}
func JsOptimizerUnitTest_testOptimize(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

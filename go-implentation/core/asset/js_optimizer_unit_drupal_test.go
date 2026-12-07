// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/JsOptimizerUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

var jsOptimizer *asset.JSOptimizer

// jsTestFilesVars are the providers' $path: __DIR__ . '/js_test_files/'.
var jsTestFilesVars = map[string]string{"$path": assetTestDir + "/js_test_files/"}

// jsTestFileContents evaluates a provider value: file_get_contents($path . 'NAME').
func jsTestFileContents(t *testing.T, v any) string {
	t.Helper()
	return evalProviderExpr(t, v, jsTestFilesVars)
}

// JsOptimizerUnitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $logger = $this->createMock('\Psr\Log\LoggerInterface');
//	  $this->optimizer = new JsOptimizer($logger);
//	}
func JsOptimizerUnitTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: the logger mock is a no-op Log function; Root is the Drupal root that PHP
	// reads the assets from.
	jsOptimizer = &asset.JSOptimizer{Root: drupalRoot, Log: func(string, ...any) {}}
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
	jsAsset := testkit.Map{}
	for _, p := range a.Map(0) {
		if _, ok := p.Value.(testkit.PHP); ok {
			p.Value = evalProviderExpr(t, p.Value, jsTestFilesVars)
		}
		jsAsset = append(jsAsset, p)
	}
	got, err := jsOptimizer.Optimize(testkit.ToArray(jsAsset))
	assert.NoError(t, err)
	assertEquals(t, jsTestFileContents(t, a.Get(1, nil)), got)
}

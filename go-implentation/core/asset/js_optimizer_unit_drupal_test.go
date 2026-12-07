// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/JsOptimizerUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"path"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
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
	// reads the assets from. Minify is Gopal's minifier (asset.MinifyJS, tdewolff/minify),
	// which stands for Peast (project decision 24).
	jsOptimizer = &asset.JSOptimizer{Root: drupalRoot, Minify: asset.MinifyJS, Log: func(string, ...any) {}}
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

// jsOptimizeGoOutput is what Gopal's minifier makes of each providerTestOptimize() asset,
// next to Drupal's expected Peast output (the *.optimized.js fixtures):
//
//	utf8_bom.js        Drupal: var utf8BOM='☃';
//	                   Gopal:  var utf8BOM="☃"
//	utf16_bom.js       Drupal: var utf8BOM='☃';
//	                   Gopal:  var utf8BOM="☃"
//	latin_9.js         Drupal: var latin9Char='€';
//	                   Gopal:  var latin9Char="€"
//	to_be_minified.js  Drupal: (function foo(){if(true)'print 1';else 'print 2';});
//	                   Gopal:  !function(){"print 1"}
//	syntax_error.js    both:   the source unchanged (the minifier fails; the error is logged)
var jsOptimizeGoOutput = map[string]string{
	"utf8_bom.js":       `var utf8BOM="☃"`,
	"utf16_bom.js":      `var utf8BOM="☃"`,
	"latin_9.js":        `var latin9Char="€"`,
	"to_be_minified.js": `!function(){"print 1"}`,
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
	assetArray := testkit.ToArray(jsAsset)
	got, err := jsOptimizer.Optimize(assetArray)
	assert.NoError(t, err)
	drupalExpected := jsTestFileContents(t, a.Get(1, nil))
	// adapt: Drupal minifies with Peast's CompactFormatter; Gopal with tdewolff/minify
	// (project decision 24), whose output is valid and equivalent but not Peast's bytes:
	// it picks double quotes, drops the last semicolon and, for to_be_minified.js, folds
	// the constant if (true) to its first branch, drops the unused function name and
	// writes the unused function expression as !function(){...}. So the test asserts
	// Gopal's output (jsOptimizeGoOutput, which lists Drupal's next to it) and, where it
	// can be checked mechanically, that it is Drupal's up to those differences: the same
	// text with Drupal's single quotes as double quotes and without the trailing ';'.
	// The syntax error case keeps Drupal's expected value: the unminified source.
	file := path.Base(phparray.ScalarString(assetArray.Value("data")))
	want, minified := jsOptimizeGoOutput[file]
	if !minified {
		assertEquals(t, drupalExpected, got)
		return
	}
	assertEquals(t, want, got)
	if file != "to_be_minified.js" {
		assertEquals(t, strings.TrimSuffix(strings.ReplaceAll(drupalExpected, "'", `"`), ";"), got)
	}
	if _, err := asset.MinifyJS(got); err != nil {
		t.Errorf("the minified script does not parse: %v", err)
	}
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/CssOptimizerUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

var cssOptimizer *asset.CSSOptimizer

// generatedRelativeURL is the setUp() mock of FileUrlGeneratorInterface::generateString().
func generatedRelativeURL(uri string) string {
	return "generated-relative-url:" + uri
}

// CssOptimizerUnitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->fileUrlGenerator = $this->createMock(FileUrlGeneratorInterface::class);
//	  $this->fileUrlGenerator->expects($this->any())
//	    ->method('generateString')
//	    ->with($this->isString())
//	    ->willReturnCallback(function ($uri) {
//	      return 'generated-relative-url:' . $uri;
//	    });
//	  $this->optimizer = new CssOptimizer($this->fileUrlGenerator);
//	}
func CssOptimizerUnitTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	cssOptimizer = asset.NewCSSOptimizer(drupalRoot, generatedRelativeURL)
}

// CssOptimizerUnitTest_testOptimize ports:
//
//	#[DataProvider('providerTestOptimize')]
//	public function testOptimize($css_asset, $expected): void {
//	  global $base_path;
//	  $original_base_path = $base_path;
//	  $base_path = '/';
//
//	  $this->assertEquals($expected, $this->optimizer->optimize($css_asset), 'Group of file CSS assets optimized correctly.');
//
//	  $base_path = $original_base_path;
//	}
func CssOptimizerUnitTest_testOptimize(t *testing.T, a testkit.Args) {
	// adapt: global $base_path only matters to the real file URL generator; the mock
	// ignores it.
	path := assetTestDir + "/css_test_files/"
	expected := evalProviderExpr(t, a.Get(1, nil), map[string]string{"$path": path, "$absolute_path": path})
	got, err := cssOptimizer.Optimize(testkit.ToArray(a.Get(0, nil)))
	assert.NoError(t, err)
	assertEquals(t, expected, got)
}

// CssOptimizerUnitTest_testTypeFilePreprocessingDisabled ports:
//
//	public function testTypeFilePreprocessingDisabled(): void {
//	  $this->expectException('Exception');
//	  $this->expectExceptionMessage('Only file CSS assets with preprocessing enabled can be optimized.');
//
//	  $css_asset = [
//	    'group' => -100,
//	    'type' => 'file',
//	    'weight' => 0.012,
//	    'media' => 'all',
//	    // Preprocessing disabled.
//	    'preprocess' => FALSE,
//	    'data' => 'tests/Drupal/Tests/Core/Asset/foo.css',
//	    'basename' => 'foo.css',
//	  ];
//	  $this->optimizer->optimize($css_asset);
//	}
func CssOptimizerUnitTest_testTypeFilePreprocessingDisabled(t *testing.T) {
	cssAsset := testkit.Parse(
		"group", -100,
		"type", "file",
		"weight", 0.012,
		"media", "all",
		// Preprocessing disabled.
		"preprocess", false,
		"data", "tests/Drupal/Tests/Core/Asset/foo.css",
		"basename", "foo.css",
	)
	_, err := cssOptimizer.Optimize(cssAsset)
	expectException(t, err, asset.ErrOptimize, "Only file CSS assets with preprocessing enabled can be optimized.")
}

// CssOptimizerUnitTest_testTypeExternal ports:
//
//	public function testTypeExternal(): void {
//	  $this->expectException('Exception');
//	  $this->expectExceptionMessage('Only file CSS assets can be optimized.');
//
//	  $css_asset = [
//	    'group' => -100,
//	    // Type external.
//	    'type' => 'external',
//	    'weight' => 0.012,
//	    'media' => 'all',
//	    'preprocess' => TRUE,
//	    'data' => 'http://example.com/foo.js',
//	  ];
//	  $this->optimizer->optimize($css_asset);
//	}
func CssOptimizerUnitTest_testTypeExternal(t *testing.T) {
	cssAsset := testkit.Parse(
		"group", -100,
		// Type external.
		"type", "external",
		"weight", 0.012,
		"media", "all",
		"preprocess", true,
		"data", "http://example.com/foo.js",
	)
	_, err := cssOptimizer.Optimize(cssAsset)
	expectException(t, err, asset.ErrOptimize, "Only file CSS assets can be optimized.")
}

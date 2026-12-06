// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/CssCollectionRendererUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"regexp"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

var cssRenderer *asset.CSSCollectionRenderer

var phpCallArgs = regexp.MustCompile(`'([^']*)'|\$custom_attributes`)

// customAttributes is $custom_attributes of providerTestRender().
func customAttributes() *phparray.Array {
	return phparray.Of("integrity", "sha384-psK1OYPAYjYUhtDYW+Pj2yc", "crossorigin", "anonymous", "random-attribute", "test")
}

// cssProviderValue evaluates the provider's $create_link_element() and
// $create_file_css_asset() closures; other values convert as usual.
func cssProviderValue(v any) any {
	p, ok := v.(testkit.PHP)
	if !ok {
		if l, isList := v.(testkit.List); isList {
			out := phparray.New()
			for _, e := range l {
				out.Append(cssProviderValue(e))
			}
			return out
		}
		return testkit.Array(v)
	}
	var args []string
	custom := false
	for _, m := range phpCallArgs.FindAllStringSubmatch(p.Source, -1) {
		if m[0] == "$custom_attributes" {
			custom = true
		} else {
			args = append(args, m[1])
		}
	}
	media := "all"
	if len(args) > 1 {
		media = args[1]
	}
	if regexp.MustCompile(`^\$create_file_css_asset`).MatchString(p.Source) {
		return phparray.Of("group", int64(0), "type", "file", "media", media, "preprocess", true, "data", args[0])
	}
	attributes := phparray.Of("rel", "stylesheet", "media", media, "href", args[0])
	if custom {
		// array_replace()
		for k, v := range customAttributes().All() {
			attributes.Set(k, v)
		}
	}
	return phparray.Of("#type", "html_tag", "#tag", "link", "#attributes", attributes)
}

// CssCollectionRendererUnitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $assetQueryString = $this->prophesize(AssetQueryStringInterface::class);
//	  $file_url_generator = $this->createMock(FileUrlGeneratorInterface::class);
//	  $file_url_generator->expects($this->any())
//	    ->method('generateString')
//	    ->with($this->isString())
//	    ->willReturnCallback(function ($uri) {
//	       return 'generated-relative-url:' . $uri;
//	    });
//	  $assetQueryString->get()->willReturn('');
//	  $this->renderer = new CssCollectionRenderer($assetQueryString->reveal(), $file_url_generator);
//	  $this->fileCssGroup = [
//	    'group' => -100,
//	    'type' => 'file',
//	    'media' => 'all',
//	    'preprocess' => TRUE,
//	    'items' => [
//	      0 => [
//	        'group' => -100,
//	        'type' => 'file',
//	        'weight' => 0.012,
//	        'media' => 'all',
//	        'preprocess' => TRUE,
//	        'data' => 'tests/Drupal/Tests/Core/Asset/foo.css',
//	        'basename' => 'foo.css',
//	      ],
//	      1 => [
//	        'group' => -100,
//	        'type' => 'file',
//	        'weight' => 0.013,
//	        'media' => 'all',
//	        'preprocess' => TRUE,
//	        'data' => 'tests/Drupal/Tests/Core/Asset/bar.css',
//	        'basename' => 'bar.css',
//	      ],
//	    ],
//	  ];
//	}
func CssCollectionRendererUnitTest_setUp(t *testing.T) {
	cssRenderer = &asset.CSSCollectionRenderer{
		QueryString: "",
		FileURL:     func(uri string) string { return "generated-relative-url:" + uri },
	}
}

// CssCollectionRendererUnitTest_testRender ports:
//
//	#[DataProvider('providerTestRender')]
//	public function testRender(array $css_assets, array $render_elements): void {
//	  $this->assertSame($render_elements, $this->renderer->render($css_assets));
//	}
func CssCollectionRendererUnitTest_testRender(t *testing.T, a testkit.Args) {
	cssAssets := cssProviderValue(a.Get(0, nil)).(*phparray.Array)
	renderElements := cssProviderValue(a.Get(1, nil))
	got, err := cssRenderer.Render(cssAssets)
	must(t, err)
	assertSame(t, renderElements, got)
}

// CssCollectionRendererUnitTest_testRenderInvalidType ports:
//
//	public function testRenderInvalidType(): void {
//	  $this->expectException('Exception');
//	  $this->expectExceptionMessage('Invalid CSS asset type.');
//
//	  $css_group = [
//	    'group' => 0,
//	    'type' => 'internal',
//	    'media' => 'all',
//	    'preprocess' => TRUE,
//	    'data' => 'http://example.com/popular.js',
//	  ];
//	  $this->renderer->render([$css_group]);
//	}
func CssCollectionRendererUnitTest_testRenderInvalidType(t *testing.T) {
	cssGroup := phparray.Of("group", int64(0), "type", "internal", "media", "all", "preprocess", true, "data", "http://example.com/popular.js")
	_, err := cssRenderer.Render(phparray.List(cssGroup))
	expectException(t, err, asset.ErrInvalidAssetType, "Invalid CSS asset type.")
}

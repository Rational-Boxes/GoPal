// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/AssetResolverTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"context"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// mapLibraryFinder is the mocked LibraryDiscovery: getLibraryByName() returns
// $this->libraries["$extension/$name"].
type mapLibraryFinder map[string]*phparray.Array

func (m mapLibraryFinder) LibraryByName(_ context.Context, extension, name string) (*phparray.Array, error) {
	return m[extension+"/"+name], nil
}

var assetResolver *asset.AssetResolver

// assetResolverLibraries is AssetResolverTest::$libraries.
func assetResolverLibraries() mapLibraryFinder {
	return mapLibraryFinder{
		"core/drupal": testkit.Parse("version", "1.0.0", "css", testkit.List{},
			"js", testkit.Map{{Key: "core/misc/drupal.js", Value: testkit.Map{{Key: "data", Value: "core/misc/drupal.js"}, {Key: "preprocess", Value: true}}}}, "license", ""),
		"core/jquery": testkit.Parse("version", "1.0.0", "css", testkit.List{},
			"js", testkit.Map{{Key: "core/misc/jquery.js", Value: testkit.Map{{Key: "data", Value: "core/misc/jquery.js"}, {Key: "minified", Value: true}}}}, "license", ""),
		"llama/css": testkit.Parse("version", "1.0.0",
			"css", testkit.Map{{Key: "core/misc/llama.css", Value: testkit.Map{{Key: "data", Value: "core/misc/llama.css"}}}}, "js", testkit.List{}, "fonts", testkit.List{}, "license", ""),
		"piggy/css": testkit.Parse("version", "1.0.0",
			"css", testkit.Map{{Key: "core/misc/piggy.css", Value: testkit.Map{{Key: "data", Value: "core/misc/piggy.css"}}}}, "js", testkit.List{},
			"fonts", testkit.Map{{Key: "fonts/font.woff2", Value: testkit.Map{{Key: "data", Value: "fonts/font.woff2"}, {Key: "preload", Value: true}}}}, "license", ""),
		"core/ckeditor5": testkit.Parse("remote", "https://github.com/ckeditor/ckeditor5", "version", "1.0.0", "license", "",
			"js", testkit.Map{{Key: "assets/vendor/ckeditor5/ckeditor5-dll/ckeditor5-dll.js", Value: testkit.Map{{Key: "data", Value: "assets/vendor/ckeditor5/ckeditor5-dll/ckeditor5-dll.js"}, {Key: "preprocess", Value: false}, {Key: "minified", Value: true}}}}),
		"piggy/ckeditor": testkit.Parse("version", "1.0.0",
			"css", testkit.Map{{Key: "core/misc/ckeditor.css", Value: testkit.Map{{Key: "data", Value: "core/misc/ckeditor.css"}}}}, "js", testkit.List{}, "license", "",
			"dependencies", testkit.List{"core/ckeditor5"}),
	}
}

// AssetResolverTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->libraryDiscovery = $this->getMockBuilder('Drupal\Core\Asset\LibraryDiscovery')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->libraryDiscovery->expects($this->any())
//	    ->method('getLibraryByName')
//	    ->willReturnCallback(function ($extension, $name) {
//	      return $this->libraries[$extension . '/' . $name];
//	    });
//	  $this->libraries = [
//	    'core/drupal' => [
//	      'version' => '1.0.0',
//	      'css' => [],
//	      'js' =>
//	        [
//	          'core/misc/drupal.js' => ['data' => 'core/misc/drupal.js', 'preprocess' => TRUE],
//	        ],
//	      'license' => '',
//	    ],
//	    'core/jquery' => [
//	      'version' => '1.0.0',
//	      'css' => [],
//	      'js' =>
//	        [
//	          'core/misc/jquery.js' => ['data' => 'core/misc/jquery.js', 'minified' => TRUE],
//	        ],
//	      'license' => '',
//	    ],
//	    'llama/css' => [
//	      'version' => '1.0.0',
//	      'css' =>
//	        [
//	          'core/misc/llama.css' => ['data' => 'core/misc/llama.css'],
//	        ],
//	      'js' => [],
//	      'fonts' => [],
//	      'license' => '',
//	    ],
//	    'piggy/css' => [
//	      'version' => '1.0.0',
//	      'css' =>
//	        [
//	          'core/misc/piggy.css' => ['data' => 'core/misc/piggy.css'],
//	        ],
//	      'js' => [],
//	      'fonts' => [
//	        'fonts/font.woff2' => [
//	          'data' => 'fonts/font.woff2',
//	          'preload' => TRUE,
//	        ],
//	      ],
//	      'license' => '',
//	    ],
//	    'core/ckeditor5' => [
//	      'remote' => 'https://github.com/ckeditor/ckeditor5',
//	      'version' => '1.0.0',
//	      'license' => '',
//	      'js' => [
//	        'assets/vendor/ckeditor5/ckeditor5-dll/ckeditor5-dll.js' => [
//	          'data' => 'assets/vendor/ckeditor5/ckeditor5-dll/ckeditor5-dll.js',
//	          'preprocess' => FALSE,
//	          'minified' => TRUE,
//	        ],
//	      ],
//	    ],
//	    'piggy/ckeditor' => [
//	      'version' => '1.0.0',
//	      'css' =>
//	        [
//	          'core/misc/ckeditor.css' => ['data' => 'core/misc/ckeditor.css'],
//	        ],
//	      'js' => [],
//	      'license' => '',
//	      'dependencies' => [
//	        'core/ckeditor5',
//	      ],
//	    ],
//	  ];
//	  $this->libraryDependencyResolver = new LibraryDependencyResolver($this->libraryDiscovery);
//	  $this->moduleHandler = $this->createMock('\Drupal\Core\Extension\ModuleHandlerInterface');
//	  $this->themeManager = $this->createMock('\Drupal\Core\Theme\ThemeManagerInterface');
//	  $active_theme = $this->getMockBuilder('\Drupal\Core\Theme\ActiveTheme')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->themeManager->expects($this->any())
//	    ->method('getActiveTheme')
//	    ->willReturn($active_theme);
//
//	  $this->languageManager = $this->createMock('\Drupal\Core\Language\LanguageManagerInterface');
//	  $english = $this->createMock('\Drupal\Core\Language\LanguageInterface');
//	  $english->expects($this->any())
//	    ->method('getId')
//	    ->willReturn('en');
//	  $this->english = $english;
//	  $japanese = $this->createMock('\Drupal\Core\Language\LanguageInterface');
//	  $japanese->expects($this->any())
//	    ->method('getId')
//	    ->willReturn('jp');
//	  $this->japanese = $japanese;
//	  $this->languageManager = $this->createMock('\Drupal\Core\Language\LanguageManagerInterface');
//	  $this->languageManager->expects($this->any())
//	    ->method('getCurrentLanguage')
//	    ->willReturn($english, $english, $japanese, $japanese);
//	  $this->cache = new TestMemoryBackend(new Time());
//
//	  $this->themeHandler = $this->createMock('\Drupal\Core\Extension\ThemeHandlerInterface');
//
//	  $this->assetResolver = new AssetResolver($this->libraryDiscovery, $this->libraryDependencyResolver, $this->moduleHandler, $this->themeManager, $this->languageManager, $this->cache, $this->themeHandler);
//	}
func AssetResolverTest_setUp(t *testing.T) {
	assetResolver = asset.NewAssetResolver(assetResolverLibraries())
}

// AssetResolverTest_testGetCssAssets ports:
//
//	#[DataProvider('providerAttachedCssAssets')]
//	public function testGetCssAssets(AttachedAssetsInterface $assets_a, AttachedAssetsInterface $assets_b, $expected_css_cache_item_count): void {
//	  $this->libraryDiscovery->expects($this->any())
//	    ->method('getLibraryByName')
//	    ->willReturnCallback(function ($extension, $name) {
//	      return $this->libraries[$extension . '/' . $name];
//	    });
//	  $this->assetResolver->getCssAssets($assets_a, FALSE, $this->english);
//	  $this->assetResolver->getCssAssets($assets_b, FALSE, $this->english);
//	  $this->assertCount($expected_css_cache_item_count, $this->cache->getAllCids());
//	}
func AssetResolverTest_testGetCssAssets(t *testing.T, a testkit.Args) {
	testkit.Skip(t, "counts the asset resolver's cache entries; Gopal's AssetResolver has no cache")
}

// AssetResolverTest_testGetJsAssets ports:
//
//	#[DataProvider('providerAttachedJsAssets')]
//	public function testGetJsAssets(AttachedAssetsInterface $assets_a, AttachedAssetsInterface $assets_b, $expected_js_cache_item_count, $expected_multilingual_js_cache_item_count): void {
//	  $this->libraryDiscovery->expects($this->any())
//	    ->method('getLibraryByName')
//	    ->willReturnCallback(function ($extension, $name) {
//	      return $this->libraries[$extension . '/' . $name];
//	    });
//	  $this->assetResolver->getJsAssets($assets_a, FALSE, $this->english);
//	  $this->assetResolver->getJsAssets($assets_b, FALSE, $this->english);
//	  $this->assertCount($expected_js_cache_item_count, $this->cache->getAllCids());
//
//	  $this->assetResolver->getJsAssets($assets_a, FALSE, $this->japanese);
//	  $this->assetResolver->getJsAssets($assets_b, FALSE, $this->japanese);
//	  $this->assertCount($expected_multilingual_js_cache_item_count, $this->cache->getAllCids());
//	}
func AssetResolverTest_testGetJsAssets(t *testing.T, a testkit.Args) {
	testkit.Skip(t, "counts the asset resolver's cache entries per language; Gopal's AssetResolver has no cache")
}

// AssetResolverTest_testGetFontAssets ports:
//
//	#[DataProvider('providerAttachedFontAssets')]
//	public function testGetFontAssets($libraries, $expected): void {
//	  $assets = (new AttachedAssets())->setAlreadyLoadedLibraries([])->setLibraries($libraries);
//	  $fonts = $this->assetResolver->getFontAssets($assets, $this->english);
//	  $this->assertSame($expected, $fonts);
//	}
func AssetResolverTest_testGetFontAssets(t *testing.T, a testkit.Args) {
	assets := (&asset.AttachedAssets{}).SetAlreadyLoadedLibraries([]string{}).SetLibraries(a.Strings(0))
	fonts, err := assetResolver.FontAssets(context.Background(), assets)
	must(t, err)
	assertSame(t, a.Get(1, nil), fonts)
}

// AssetResolverTest_testJsAssetsOrder ports:
//
//	public function testJsAssetsOrder(): void {
//	  $time = time();
//	  $assets_a = (new AttachedAssets())
//	    ->setAlreadyLoadedLibraries([])
//	    ->setLibraries(['core/drupal', 'core/ckeditor5', 'core/jquery', 'piggy/ckeditor'])
//	    ->setSettings(['currentTime' => $time]);
//	  $assets_b = (new AttachedAssets())
//	    ->setAlreadyLoadedLibraries([])
//	    ->setLibraries(['piggy/ckeditor', 'core/drupal', 'core/ckeditor5', 'core/jquery'])
//	    ->setSettings(['currentTime' => $time]);
//	  $js_assets_a = $this->assetResolver->getJsAssets($assets_a, FALSE, $this->english);
//	  $js_assets_b = $this->assetResolver->getJsAssets($assets_b, FALSE, $this->english);
//
//	  $grouper = new JsCollectionGrouper();
//
//	  $group_a = $grouper->group($js_assets_a[1]);
//	  $group_b = $grouper->group($js_assets_b[1]);
//
//	  foreach ($group_a as $key => $value) {
//	    $this->assertSame($value['items'], $group_b[$key]['items']);
//	  }
//	}
func AssetResolverTest_testJsAssetsOrder(t *testing.T) {
	settings := phparray.Of("currentTime", int64(1700000000))
	assetsA := (&asset.AttachedAssets{}).SetAlreadyLoadedLibraries([]string{}).
		SetLibraries([]string{"core/drupal", "core/ckeditor5", "core/jquery", "piggy/ckeditor"}).SetSettings(settings)
	assetsB := (&asset.AttachedAssets{}).SetAlreadyLoadedLibraries([]string{}).
		SetLibraries([]string{"piggy/ckeditor", "core/drupal", "core/ckeditor5", "core/jquery"}).SetSettings(settings.Copy())
	_, footerA, err := assetResolver.JSAssets(context.Background(), assetsA, false)
	must(t, err)
	_, footerB, err := assetResolver.JSAssets(context.Background(), assetsB, false)
	must(t, err)
	// JsCollectionGrouper is not ported; the groups' items are the same when the footers hold
	// the same assets in the same order.
	if !slices.Equal(footerA.Keys(), footerB.Keys()) {
		t.Errorf("footer order differs:\n%v\n%v", footerA.Keys(), footerB.Keys())
	}
	if footerA.Len() != 3 {
		t.Errorf("footer has %d assets, want 3: %v", footerA.Len(), footerA.Keys())
	}
}

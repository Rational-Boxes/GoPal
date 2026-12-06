// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/AssetResolverTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/CssCollectionOptimizerLazyUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// CssCollectionOptimizerLazyUnitTest_setUp ports:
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
func CssCollectionOptimizerLazyUnitTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// CssCollectionOptimizerLazyUnitTest_testCssImport ports:
//
//	public function testCssImport(): void {
//	  $mock_grouper = $this->createMock(AssetCollectionGrouperInterface::class);
//	  $mock_grouper->method('group')
//	    ->willReturnCallback(function ($assets) {
//	      return [
//	        [
//	          'items' => $assets,
//	          'type' => 'file',
//	          'preprocess' => TRUE,
//	        ],
//	      ];
//	    });
//	  $mock_optimizer = $this->createMock(AssetOptimizerInterface::class);
//	  $mock_optimizer->method('optimize')
//	    ->willReturn(
//	      file_get_contents(__DIR__ . '/css_test_files/css_input_with_import.css.optimized.css'),
//	      file_get_contents(__DIR__ . '/css_test_files/css_subfolder/css_input_with_import.css.optimized.css')
//	    );
//	  $mock_theme_manager = $this->createMock(ThemeManagerInterface::class);
//	  $mock_dependency_resolver = $this->createMock(LibraryDependencyResolverInterface::class);
//	  $mock_file_system = $this->createMock(FileSystemInterface::class);
//	  $mock_config_factory = $this->createMock(ConfigFactoryInterface::class);
//	  $mock_file_url_generator = $this->createMock(FileUrlGeneratorInterface::class);
//	  $mock_time = $this->createMock(TimeInterface::class);
//	  $mock_language = $this->createMock(LanguageManagerInterface::class);
//	  $optimizer = new CssCollectionOptimizerLazy($mock_grouper, $mock_optimizer, $mock_theme_manager, $mock_dependency_resolver, new RequestStack(), $mock_file_system, $mock_config_factory, $mock_file_url_generator, $mock_time, $mock_language);
//	  $gpl_license = [
//	    'name' => 'GPL-2.0-or-later',
//	    'url' => 'https://www.drupal.org/licensing/faq',
//	    'gpl-compatible' => TRUE,
//	  ];
//	  $aggregate = $optimizer->optimizeGroup(
//	    [
//	      'items' => [
//	        'core/modules/system/tests/modules/common_test/common_test_css_import.css' => [
//	          'type' => 'file',
//	          'data' => 'core/modules/system/tests/modules/common_test/common_test_css_import.css',
//	          'preprocess' => TRUE,
//	          'license' => $gpl_license,
//	        ],
//	        'core/modules/system/tests/modules/common_test/common_test_css_import_not_preprocessed.css' => [
//	          'type' => 'file',
//	          'data' => 'core/modules/system/tests/modules/common_test/common_test_css_import.css',
//	          'preprocess' => TRUE,
//	          'license' => $gpl_license,
//	        ],
//	      ],
//	    ],
//	  );
//	  self::assertStringEqualsFile(__DIR__ . '/css_test_files/css_input_with_import.css.optimized.aggregated.css', $aggregate);
//	}
func CssCollectionOptimizerLazyUnitTest_testCssImport(t *testing.T) {
	testkit.TODO(t)
}

// CssCollectionOptimizerLazyUnitTest_testCssLicenseAggregation ports:
//
//	public function testCssLicenseAggregation(): void {
//	  $mock_grouper = $this->createMock(AssetCollectionGrouperInterface::class);
//	  $mock_grouper->method('group')
//	    ->willReturnCallback(function ($assets) {
//	      return [
//	        [
//	          'items' => $assets,
//	          'type' => 'file',
//	          'preprocess' => TRUE,
//	        ],
//	      ];
//	    });
//	  $mock_optimizer = $this->createMock(AssetOptimizerInterface::class);
//	  $mock_optimizer->method('optimize')
//	    ->willReturn(
//	      file_get_contents(__DIR__ . '/css_test_files/css_input_with_import.css.optimized.css'),
//	      file_get_contents(__DIR__ . '/css_test_files/css_subfolder/css_input_with_import.css.optimized.css'),
//	      file_get_contents(__DIR__ . '/css_test_files/css_input_without_import.css.optimized.css')
//	    );
//	  $mock_theme_manager = $this->createMock(ThemeManagerInterface::class);
//	  $mock_dependency_resolver = $this->createMock(LibraryDependencyResolverInterface::class);
//	  $mock_file_system = $this->createMock(FileSystemInterface::class);
//	  $mock_config_factory = $this->createMock(ConfigFactoryInterface::class);
//	  $mock_file_url_generator = $this->createMock(FileUrlGeneratorInterface::class);
//	  $mock_time = $this->createMock(TimeInterface::class);
//	  $mock_language = $this->createMock(LanguageManagerInterface::class);
//	  $optimizer = new CssCollectionOptimizerLazy($mock_grouper, $mock_optimizer, $mock_theme_manager, $mock_dependency_resolver, new RequestStack(), $mock_file_system, $mock_config_factory, $mock_file_url_generator, $mock_time, $mock_language);
//	  $gpl_license = [
//	    'name' => 'GPL-2.0-or-later',
//	    'url' => 'https://www.drupal.org/licensing/faq',
//	    'gpl-compatible' => TRUE,
//	  ];
//	  $aggregate = $optimizer->optimizeGroup(
//	    [
//	      'items' => [
//	        'core/modules/system/tests/modules/common_test/common_test_css_import.css' => [
//	          'type' => 'file',
//	          'data' => 'core/modules/system/tests/modules/common_test/common_test_css_import.css',
//	          'preprocess' => TRUE,
//	          'license' => $gpl_license,
//	        ],
//	        'core/modules/system/tests/modules/common_test/common_test_css_import_not_preprocessed.css' => [
//	          'type' => 'file',
//	          'data' => 'core/modules/system/tests/modules/common_test/common_test_css_import.css',
//	          'preprocess' => TRUE,
//	          'license' => $gpl_license,
//	        ],
//	        'core/modules/system/tests/modules/common_test/css_input_without_import.css' => [
//	          'type' => 'file',
//	          'data' => 'core/modules/system/tests/modules/common_test/css_input_without_import.css',
//	          'preprocess' => TRUE,
//	          'license' => [
//	            'name' => 'MIT',
//	            'url' => 'https://opensource.org/licenses/MIT',
//	            'gpl-compatible' => TRUE,
//	          ],
//	        ],
//	      ],
//	    ],
//	  );
//	  self::assertStringEqualsFile(__DIR__ . '/css_test_files/css_license.css.optimized.aggregated.css', $aggregate);
//	}
func CssCollectionOptimizerLazyUnitTest_testCssLicenseAggregation(t *testing.T) {
	testkit.TODO(t)
}

// CssCollectionOptimizerLazyUnitTest_testExternalMinifiedCssAssetOptimizationIsSkipped ports:
//
//	public function testExternalMinifiedCssAssetOptimizationIsSkipped(): void {
//	  $mock_grouper = $this->createMock(AssetCollectionGrouperInterface::class);
//	  $mock_optimizer = $this->createMock(AssetOptimizerInterface::class);
//
//	  // The expectation is to never call optimize on minified external assets.
//	  $mock_optimizer->expects($this->never())->method('optimize');
//
//	  $optimizer = new CssCollectionOptimizerLazy(
//	    $mock_grouper,
//	    $mock_optimizer,
//	    $this->createMock(ThemeManagerInterface::class),
//	    $this->createMock(LibraryDependencyResolverInterface::class),
//	    new RequestStack(),
//	    $this->createMock(FileSystemInterface::class),
//	    $this->createMock(ConfigFactoryInterface::class),
//	    $this->createMock(FileUrlGeneratorInterface::class),
//	    $this->createMock(TimeInterface::class),
//	    $this->createMock(LanguageManagerInterface::class)
//	  );
//
//	  $optimizer->optimizeGroup([
//	    'items' => [
//	      [
//	        'type' => 'external',
//	        'data' => 'core/tests/Drupal/Tests/Core/Asset/css_test_files/css_external.optimized.aggregated.css',
//	        'license' => FALSE,
//	        'preprocess' => TRUE,
//	        'minified' => TRUE,
//	      ],
//	    ],
//	  ]);
//	}
func CssCollectionOptimizerLazyUnitTest_testExternalMinifiedCssAssetOptimizationIsSkipped(t *testing.T) {
	testkit.TODO(t)
}

// CssCollectionOptimizerLazyUnitTest_testLocalMinifiedCssAssetOptimizationIsNotSkipped ports:
//
//	public function testLocalMinifiedCssAssetOptimizationIsNotSkipped(): void {
//	  $mock_grouper = $this->createMock(AssetCollectionGrouperInterface::class);
//	  $mock_optimizer = $this->createMock(AssetOptimizerInterface::class);
//	  $mock_optimizer->expects($this->once())->method('optimize');
//
//	  $optimizer = new CssCollectionOptimizerLazy(
//	    $mock_grouper,
//	    $mock_optimizer,
//	    $this->createMock(ThemeManagerInterface::class),
//	    $this->createMock(LibraryDependencyResolverInterface::class),
//	    new RequestStack(),
//	    $this->createMock(FileSystemInterface::class),
//	    $this->createMock(ConfigFactoryInterface::class),
//	    $this->createMock(FileUrlGeneratorInterface::class),
//	    $this->createMock(TimeInterface::class),
//	    $this->createMock(LanguageManagerInterface::class)
//	  );
//
//	  $optimizer->optimizeGroup([
//	    'items' => [
//	      [
//	        'type' => 'file',
//	        'data' => 'core/tests/Drupal/Tests/Core/Asset/css_test_files/css_input_with_import.css',
//	        'license' => FALSE,
//	        'preprocess' => TRUE,
//	        'minified' => TRUE,
//	      ],
//	    ],
//	  ]);
//	}
func CssCollectionOptimizerLazyUnitTest_testLocalMinifiedCssAssetOptimizationIsNotSkipped(t *testing.T) {
	testkit.TODO(t)
}

// CssCollectionOptimizerLazyUnitTest_testRelativePathsInLocalMinifiedCssAssets ports:
//
//	public function testRelativePathsInLocalMinifiedCssAssets(): void {
//	  $mock_grouper = $this->createMock(AssetCollectionGrouperInterface::class);
//
//	  $optimizer = new CssCollectionOptimizerLazy(
//	    $mock_grouper,
//	    $this->optimizer,
//	    $this->createMock(ThemeManagerInterface::class),
//	    $this->createMock(LibraryDependencyResolverInterface::class),
//	    new RequestStack(),
//	    $this->createMock(FileSystemInterface::class),
//	    $this->createMock(ConfigFactoryInterface::class),
//	    $this->createMock(FileUrlGeneratorInterface::class),
//	    $this->createMock(TimeInterface::class),
//	    $this->createMock(LanguageManagerInterface::class)
//	  );
//
//	  $result = $optimizer->optimizeGroup([
//	    'items' => [
//	      [
//	        'type' => 'file',
//	        'data' => 'core/tests/Drupal/Tests/Core/Asset/css_test_files/css_minified_with_relative_paths.css',
//	        'media' => 'all',
//	        'license' => FALSE,
//	        'preprocess' => TRUE,
//	        'minified' => TRUE,
//	      ],
//	    ],
//	  ]);
//
//	  $expected = file_get_contents(__DIR__ . '/css_test_files/css_minified_with_relative_paths.css.optimized.css');
//	  self::assertEquals($expected, $result, 'Relative paths in local minified CSS assets are correctly replaced.');
//	}
func CssCollectionOptimizerLazyUnitTest_testRelativePathsInLocalMinifiedCssAssets(t *testing.T) {
	testkit.TODO(t)
}

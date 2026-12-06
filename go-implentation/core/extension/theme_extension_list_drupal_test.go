// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ThemeExtensionListTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ThemeExtensionListTest_testRebuildThemeDataWithThemeParents ports:
//
//	public function testRebuildThemeDataWithThemeParents(): void {
//	  $extension_discovery = $this->prophesize(ExtensionDiscovery::class);
//	  $extension_discovery
//	    ->scan('theme')
//	    ->willReturn([
//	      'test_subtheme'  => new Extension($this->root, 'theme', 'core/modules/system/tests/themes/test_subtheme/test_subtheme.info.yml', 'test_subtheme.info.yml'),
//	      'test_base_theme' => new Extension($this->root, 'theme', 'core/modules/system/tests/themes/test_base_theme/test_base_theme.info.yml', 'test_base_theme.info.yml'),
//	    ]);
//	  $extension_discovery
//	    ->scan('theme_engine')
//	    ->willReturn([
//	      'twig' => new Extension($this->root, 'theme_engine', 'core/themes/engines/twig/twig.info.yml', 'twig.engine'),
//	    ]);
//
//	  // Verify that info parser is called with the specified paths.
//	  $argument_condition = function ($path) {
//	    return in_array($path, [
//	      'core/modules/system/tests/themes/test_subtheme/test_subtheme.info.yml',
//	      'core/modules/system/tests/themes/test_base_theme/test_base_theme.info.yml',
//	      'core/themes/engines/twig/twig.info.yml',
//	    ], TRUE);
//	  };
//	  $info_parser = $this->prophesize(InfoParserInterface::class);
//	  $root = $this->root;
//	  $info_parser->parse(Argument::that($argument_condition))
//	    ->shouldBeCalled()
//	    ->will(function ($file) use ($root) {
//	      $info_parser = new InfoParser($root);
//	      return $info_parser->parse($root . '/' . $file[0]);
//	    });
//
//	  $module_handler = $this->prophesize(ModuleHandlerInterface::class);
//	  $module_handler
//	    ->buildModuleDependencies(Argument::type('array'))
//	    ->willReturnArgument(0);
//	  $module_handler
//	    ->alter('system_info', Argument::type('array'), Argument::type(Extension::class), Argument::any())
//	    ->shouldBeCalled();
//
//	  $state = new State(new KeyValueMemoryFactory(), new NullBackend('bin'), new NullLockBackend());
//
//	  $config_factory = $this->getConfigFactoryStub([
//	    'core.extension' => [
//	      'module' => [],
//	      'theme' => [],
//	      'disabled' => [
//	        'theme' => [],
//	      ],
//	      'theme_engine' => '',
//	    ],
//	  ]);
//
//	  $theme_engine_list = new TestThemeEngineExtensionList($this->root, 'theme_engine', new NullBackend('test'), $info_parser->reveal(), $module_handler->reveal(), $state, $config_factory);
//	  $theme_engine_list->setExtensionDiscovery($extension_discovery->reveal());
//
//	  $theme_list = new TestThemeExtensionList($this->root, 'theme', new NullBackend('test'), $info_parser->reveal(), $module_handler->reveal(), $state, $config_factory, $theme_engine_list, 'testing');
//	  $theme_list->setExtensionDiscovery($extension_discovery->reveal());
//
//	  $theme_data = $theme_list->reset()->getList();
//	  $this->assertCount(2, $theme_data);
//
//	  $info_base_theme = $theme_data['test_base_theme'];
//	  $info_subtheme = $theme_data['test_subtheme'];
//
//	  // Ensure some basic properties.
//	  $this->assertInstanceOf('Drupal\Core\Extension\Extension', $info_base_theme);
//	  $this->assertEquals('test_base_theme', $info_base_theme->getName());
//	  $this->assertInstanceOf('Drupal\Core\Extension\Extension', $info_subtheme);
//	  $this->assertEquals('test_subtheme', $info_subtheme->getName());
//
//	  // Test the parent/child-theme properties.
//	  $info_subtheme->info['base theme'] = 'test_base_theme';
//	  $info_base_theme->sub_themes = ['test_subtheme'];
//
//	  $this->assertEquals('core/themes/engines/twig/twig.engine', $info_base_theme->owner);
//	  $this->assertEquals('twig', $info_base_theme->prefix);
//	  $this->assertEquals('core/themes/engines/twig/twig.engine', $info_subtheme->owner);
//	  $this->assertEquals('twig', $info_subtheme->prefix);
//	}
func ThemeExtensionListTest_testRebuildThemeDataWithThemeParents(t *testing.T) {
	testkit.TODO(t)
}

// ThemeExtensionListTest_testGetBaseThemes ports:
//
//	#[DataProvider('providerTestDoGetBaseThemes')]
//	#[IgnoreDeprecations]
//	public function testGetBaseThemes(array $themes, $theme, array $expected): void {
//	  // Mocks and stubs.
//	  $module_handler = $this->prophesize(ModuleHandlerInterface::class);
//	  $state = new State(new KeyValueMemoryFactory(), new NullBackend('bin'), new NullLockBackend());
//	  $config_factory = $this->getConfigFactoryStub([]);
//	  $theme_engine_list = $this->prophesize(ThemeEngineExtensionList::class);
//	  $theme_listing = new ThemeExtensionList($this->root, 'theme', new NullBackend('test'), new InfoParser($this->root), $module_handler->reveal(), $state, $config_factory, $theme_engine_list->reveal(), 'test');
//
//	  $this->expectUserDeprecationMessage("\Drupal\Core\Extension\ThemeExtensionList::getBaseThemes() is deprecated in drupal:10.3.0 and is removed from drupal:12.0.0. There is no direct replacement. See https://www.drupal.org/node/3413187");
//	  $base_themes = $theme_listing->getBaseThemes($themes, $theme);
//
//	  $this->assertEquals($expected, $base_themes);
//	}
func ThemeExtensionListTest_testGetBaseThemes(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ThemeExtensionListTest_testDoGetBaseThemes ports:
//
//	#[DataProvider('providerTestDoGetBaseThemes')]
//	public function testDoGetBaseThemes(array $themes, $theme, array $expected): void {
//	  // Mocks and stubs.
//	  $module_handler = $this->prophesize(ModuleHandlerInterface::class);
//	  $state = new State(new KeyValueMemoryFactory(), new NullBackend('bin'), new NullLockBackend());
//	  $config_factory = $this->getConfigFactoryStub([]);
//	  $theme_engine_list = $this->prophesize(ThemeEngineExtensionList::class);
//	  $theme_listing = new ThemeExtensionList($this->root, 'theme', new NullBackend('test'), new InfoParser($this->root), $module_handler->reveal(), $state, $config_factory, $theme_engine_list->reveal(), 'test');
//
//	  $method_to_test = (new \ReflectionObject($theme_listing))->getMethod('doGetBaseThemes');
//	  $base_themes = $method_to_test->invoke($theme_listing, $themes, $theme);
//
//	  $this->assertEquals($expected, $base_themes);
//	}
func ThemeExtensionListTest_testDoGetBaseThemes(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

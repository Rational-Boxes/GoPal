// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ThemeHandlerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ThemeHandlerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->configFactory = $this->getConfigFactoryStub([
//	    'core.extension' => [
//	      'module' => [],
//	      'theme' => ['stark' => 'stark'],
//	      'disabled' => [
//	        'theme' => [],
//	      ],
//	    ],
//	  ]);
//	  $this->themeList = $this->getMockBuilder(ThemeExtensionList::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->themeHandler = new StubThemeHandler($this->root, $this->configFactory, $this->themeList);
//
//	  $container = $this->createMock('Symfony\Component\DependencyInjection\ContainerInterface');
//	  $container->expects($this->any())
//	    ->method('get')
//	    ->with('class_loader')
//	    ->willReturn($this->createMock(ClassLoader::class));
//	  \Drupal::setContainer($container);
//	}
func ThemeHandlerTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// ThemeHandlerTest_testRebuildThemeData ports:
//
//	#[IgnoreDeprecations]
//	public function testRebuildThemeData(): void {
//	  $this->expectUserDeprecationMessage("\Drupal\Core\Extension\ThemeHandlerInterface::rebuildThemeData() is deprecated in drupal:10.3.0 and is removed from drupal:12.0.0. Use \Drupal::service('extension.list.theme')->reset()->getList() instead. See https://www.drupal.org/node/3413196");
//	  $this->themeList->expects($this->once())
//	    ->method('reset')
//	    ->willReturnSelf();
//	  $this->themeList->expects($this->once())
//	    ->method('getList')
//	    ->willReturn([
//	      'stark' => new Theme($this->root, 'core/themes/stark/stark.info.yml', [], 'stark.theme'),
//	    ]);
//
//	  $theme_data = $this->themeHandler->rebuildThemeData();
//	  $this->assertCount(1, $theme_data);
//	  $info = $theme_data['stark'];
//
//	  // Ensure some basic properties.
//	  $this->assertInstanceOf('Drupal\Core\Extension\Extension', $info);
//	  $this->assertEquals('stark', $info->getName());
//	  $this->assertEquals('core/themes/stark/stark.info.yml', $info->getPathname());
//	  $this->assertEquals('core/themes/stark/stark.theme', $info->getExtensionPathname());
//
//	}
func ThemeHandlerTest_testRebuildThemeData(t *testing.T) {
	testkit.TODO(t)
}

// ThemeHandlerTest_testThemeLibrariesEmpty ports:
//
//	public function testThemeLibrariesEmpty(): void {
//	  $theme = new Theme($this->root, 'core/modules/system/tests/themes/test_theme_libraries_empty', [], 'test_theme_libraries_empty.info.yml');
//	  try {
//	    $this->themeHandler->addTheme($theme);
//	    $this->assertTrue(TRUE, 'Empty libraries key in theme.info.yml does not cause PHP warning');
//	  }
//	  catch (\Exception) {
//	    $this->fail('Empty libraries key in theme.info.yml causes PHP warning.');
//	  }
//	}
func ThemeHandlerTest_testThemeLibrariesEmpty(t *testing.T) {
	testkit.TODO(t)
}

// ThemeHandlerTest_testMissingTheme ports:
//
//	public function testMissingTheme(): void {
//	  $themes = $this->themeHandler->listInfo();
//	  $this->assertSame([], $themes);
//	}
func ThemeHandlerTest_testMissingTheme(t *testing.T) {
	testkit.TODO(t)
}

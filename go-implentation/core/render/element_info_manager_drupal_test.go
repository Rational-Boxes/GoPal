// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/ElementInfoManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ElementInfoManagerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->cache = $this->createMock('Drupal\Core\Cache\CacheBackendInterface');
//	  $this->themeHandler = $this->createMock(ThemeHandlerInterface::class);
//	  $this->moduleHandler = $this->createMock('Drupal\Core\Extension\ModuleHandlerInterface');
//	  $this->themeManager = $this->createMock('Drupal\Core\Theme\ThemeManagerInterface');
//
//	  $this->elementInfo = new ElementInfoManager(new \ArrayObject(), $this->cache, $this->themeHandler, $this->moduleHandler, $this->themeManager);
//	}
func ElementInfoManagerTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// ElementInfoManagerTest_testGetInfoElementPlugin ports:
//
//	#[DataProvider('providerTestGetInfoElementPlugin')]
//	public function testGetInfoElementPlugin($plugin_class, $expected_info): void {
//	  $this->moduleHandler->expects($this->once())
//	    ->method('alter')
//	    ->with('element_info', $this->anything())
//	    ->willReturnArgument(0);
//
//	  $plugin = $this->createMock($plugin_class);
//	  $plugin->expects($this->once())
//	    ->method('getInfo')
//	    ->willReturn([
//	      '#theme' => 'page',
//	    ]);
//
//	  $element_info = $this->getMockBuilder('Drupal\Core\Render\ElementInfoManager')
//	    ->setConstructorArgs([
//	      new \ArrayObject(),
//	      $this->cache,
//	      $this->themeHandler,
//	      $this->moduleHandler,
//	      $this->themeManager,
//	    ])
//	    ->onlyMethods(['getDefinitions', 'createInstance'])
//	    ->getMock();
//
//	  $this->themeManager->expects($this->any())
//	    ->method('getActiveTheme')
//	    ->willReturn(new ActiveTheme(['name' => 'test']));
//
//	  $element_info->expects($this->once())
//	    ->method('createInstance')
//	    ->with('page')
//	    ->willReturn($plugin);
//	  $element_info->expects($this->once())
//	    ->method('getDefinitions')
//	    ->willReturn([
//	      'page' => ['class' => 'TestElementPlugin'],
//	    ]);
//
//	  $this->assertEquals($expected_info, $element_info->getInfo('page'));
//	}
func ElementInfoManagerTest_testGetInfoElementPlugin(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ElementInfoManagerTest_testGetInfoProperty ports:
//
//	public function testGetInfoProperty(): void {
//	  $this->themeManager
//	    ->method('getActiveTheme')
//	    ->willReturn(new ActiveTheme(['name' => 'test']));
//
//	  $element_info = new TestElementInfoManager(new \ArrayObject(), $this->cache, $this->themeHandler, $this->moduleHandler, $this->themeManager);
//	  $this->assertSame('baz', $element_info->getInfoProperty('foo', '#bar'));
//	  $this->assertNull($element_info->getInfoProperty('foo', '#non_existing_property'));
//	  $this->assertSame('qux', $element_info->getInfoProperty('foo', '#non_existing_property', 'qux'));
//	}
func ElementInfoManagerTest_testGetInfoProperty(t *testing.T) {
	testkit.TODO(t)
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/ElementInfoManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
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
	// adapt: Go's ElementInfoManager takes no cache backend, theme handler, module handler or
	// theme manager: it builds the info once (a Gopal site has one theme), and
	// hook_element_info_alter() implementations are its Alters. Each test builds its own
	// manager, so there is nothing to set up.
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
	// adapt: the mocked plugin's class (ElementInterface or FormElementInterface) is
	// ElementType.Form; getDefinitions() and createInstance() are the manager's Types; the
	// module handler's alter('element_info') is an Alters entry. The calls are counted, and
	// checked in t.Cleanup as expects($this->once()) is.
	pluginClass := a.Str(0)
	getInfoCalls, alterCalls := 0, 0
	elementInfo := &render.ElementInfoManager{
		Types: map[string]render.ElementType{
			"page": {
				Class: "TestElementPlugin",
				Form:  pluginClass == `Drupal\Core\Render\Element\FormElementInterface`,
				Info: func() *phparray.Array {
					getInfoCalls++
					return phparray.Of("#theme", "page")
				},
			},
		},
		Alters: []func(types *phparray.Array){
			func(types *phparray.Array) { alterCalls++ },
		},
	}
	t.Cleanup(func() {
		assert.Equal(t, 1, getInfoCalls, "getInfo() is called once")
		assert.Equal(t, 1, alterCalls, "alter('element_info') is called once")
	})

	assert.Equal(t, testkit.ToArray(a.Get(1, nil)), elementInfo.Info(context.Background(), "page"))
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
	// adapt: TestElementInfoManager's preset $elementInfo is set with an export_test.go
	// accessor; Go keeps one theme's info, so the 'test' theme level is dropped.
	elementInfo := &render.ElementInfoManager{}
	elementInfo.SetElementInfoForTest(phparray.Of("foo", phparray.Of("#bar", "baz")))
	ctx := context.Background()
	assert.Same(t, "baz", elementInfo.InfoProperty(ctx, "foo", "#bar", nil))
	assert.Nil(t, elementInfo.InfoProperty(ctx, "foo", "#non_existing_property", nil))
	assert.Same(t, "qux", elementInfo.InfoProperty(ctx, "foo", "#non_existing_property", "qux"))
}

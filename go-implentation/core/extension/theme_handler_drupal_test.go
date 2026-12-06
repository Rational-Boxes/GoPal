// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ThemeHandlerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"context"
	"os"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// mockThemeList is the mocked ThemeExtensionList: it counts reset() and getList() and
// returns the list it is given (PHPUnit's default for getList() is NULL, an empty list).
type mockThemeList struct {
	list          *extension.Extensions
	resets, lists int
}

func (m *mockThemeList) Reset(context.Context) error { m.resets++; return nil }

func (m *mockThemeList) GetList(context.Context, bool) (*extension.Extensions, error) {
	m.lists++
	if m.list == nil {
		return extension.NewExtensions(nil), nil
	}
	return m.list, nil
}

func (m *mockThemeList) Name(context.Context, string) (any, error) { return nil, nil }

func (m *mockThemeList) DoGetBaseThemes(*extension.Extensions, string) *phparray.Array {
	return phparray.New()
}

// themeHandlerFixture is what ThemeHandlerTest::setUp() builds.
var themeHandlerFixture struct {
	themeList    *mockThemeList
	themeHandler *extension.ThemeHandler
}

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
	cfg := stubConfig{"core.extension": phparray.Of(
		"module", phparray.New(),
		"theme", phparray.Of("stark", "stark"),
		"disabled", phparray.Of("theme", phparray.New()),
	)}
	themeHandlerFixture.themeList = &mockThemeList{}
	themeHandlerFixture.themeHandler = extension.NewThemeHandler(os.DirFS("."), cfg, themeHandlerFixture.themeList)
	// The class_loader container mock is not needed: Go has no class loader.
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
	f := themeHandlerFixture
	var deprecations []string
	f.themeHandler.Deprecated = func(m string) { deprecations = append(deprecations, m) }
	f.themeList.list = extension.NewExtensions([]*extension.Extension{
		extension.NewTheme(os.DirFS("."), "core/themes/stark/stark.info.yml", phparray.New(), "stark.theme").Extension,
	})
	data, err := f.themeHandler.RebuildThemeData(context.Background())
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, []string{`\Drupal\Core\Extension\ThemeHandlerInterface::rebuildThemeData() is deprecated in drupal:10.3.0 and is removed from drupal:12.0.0. Use \Drupal::service('extension.list.theme')->reset()->getList() instead. See https://www.drupal.org/node/3413196`}, deprecations)
	assert.Same(t, 1, f.themeList.resets, "reset() once")
	assert.Same(t, 1, f.themeList.lists, "getList() once")
	assert.Same(t, 1, data.Len())
	info := data.Get("stark")
	if assert.True(t, info != nil) {
		assert.Same(t, "theme", info.Type(), "instance of Extension (a Theme)")
		assert.Same(t, "stark", info.Name())
		assert.Same(t, "core/themes/stark/stark.info.yml", info.Pathname())
		assert.Same(t, "core/themes/stark/stark.theme", info.ExtensionPathname())
	}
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
	theme := extension.NewTheme(os.DirFS("."), "core/modules/system/tests/themes/test_theme_libraries_empty", phparray.New(), "test_theme_libraries_empty.info.yml")
	themeHandlerFixture.themeHandler.AddTheme(theme.Extension)
	assert.False(t, theme.Has("libraries"), "Empty libraries key in theme.info.yml does not cause PHP warning")
}

// ThemeHandlerTest_testMissingTheme ports:
//
//	public function testMissingTheme(): void {
//	  $themes = $this->themeHandler->listInfo();
//	  $this->assertSame([], $themes);
//	}
func ThemeHandlerTest_testMissingTheme(t *testing.T) {
	themes, err := themeHandlerFixture.themeHandler.ListInfo(context.Background())
	if assert.NoError(t, err) {
		assert.Same(t, 0, themes.Len())
	}
}

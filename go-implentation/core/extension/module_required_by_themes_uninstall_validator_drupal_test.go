// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ModuleRequiredByThemesUninstallValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"context"
	"os"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/translationstub"
)

// prophesizedModules is the prophecy ModuleExtensionList: get() returns an object whose
// info holds the configured name.
type prophesizedModules map[string]string

func (p prophesizedModules) Exists(_ context.Context, name string) (bool, error) {
	_, ok := p[name]
	return ok, nil
}

func (p prophesizedModules) Get(_ context.Context, name string) (*extension.Extension, error) {
	e := extension.NewExtension(os.DirFS("."), "module", "modules/"+name+"/"+name+".info.yml", "")
	e.Info = phparray.Of("name", p[name])
	return e, nil
}

// prophesizedThemes is the prophecy ThemeExtensionList: getAllInstalledInfo() returns info.
type prophesizedThemes struct{ info *phparray.Array }

func (p *prophesizedThemes) AllInstalledInfo(context.Context) (*phparray.Array, error) {
	return p.info, nil
}

var themesValidator struct {
	v       *extension.ModuleRequiredByThemesUninstallValidator
	modules prophesizedModules
	themes  *prophesizedThemes
}

// themeInfo is a theme's info: name and dependencies.
func themeInfo(name string, deps ...any) *phparray.Array {
	return phparray.Of("name", name, "dependencies", phparray.List(deps...))
}

func baseThemes() *phparray.Array {
	return phparray.Of("stark", themeInfo("Stark"), "claro", themeInfo("Claro"))
}

// ModuleRequiredByThemesUninstallValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->moduleExtensionList = $this->prophesize(ModuleExtensionList::class);
//	  $this->themeExtensionList = $this->prophesize(ThemeExtensionList::class);
//	  $this->moduleRequiredByThemeUninstallValidator = new ModuleRequiredByThemesUninstallValidator($this->getStringTranslationStub(), $this->moduleExtensionList->reveal(), $this->themeExtensionList->reveal());
//	}
func ModuleRequiredByThemesUninstallValidatorTest_setUp(t *testing.T) {
	themesValidator.modules = prophesizedModules{}
	themesValidator.themes = &prophesizedThemes{}
	themesValidator.v = extension.NewModuleRequiredByThemesUninstallValidator(translationstub.New(), themesValidator.modules, themesValidator.themes)
}

// ModuleRequiredByThemesUninstallValidatorTest_testValidateNoThemeDependency ports:
//
//	public function testValidateNoThemeDependency(): void {
//	  $this->themeExtensionList->getAllInstalledInfo()->willReturn([
//	    'stark' => [
//	      'name' => 'Stark',
//	      'dependencies' => [],
//	    ],
//	    'claro' => [
//	      'name' => 'Claro',
//	      'dependencies' => [],
//	    ],
//	  ]);
//
//	  $module = $this->randomMachineName();
//	  $expected = [];
//	  $reasons = $this->moduleRequiredByThemeUninstallValidator->validate($module);
//	  $this->assertSame($expected, $reasons);
//	}
func ModuleRequiredByThemesUninstallValidatorTest_testValidateNoThemeDependency(t *testing.T) {
	themesValidator.themes.info = baseThemes()
	module := testkit.RandomMachineName(t, 8)
	reasons, err := themesValidator.v.Validate(context.Background(), module)
	assert.NoError(t, err)
	assert.Equal(t, []string{}, markupStrings(reasons))
}

// ModuleRequiredByThemesUninstallValidatorTest_testValidateOneThemeDependency ports:
//
//	public function testValidateOneThemeDependency(): void {
//	  $module = 'single_module';
//	  $module_name = 'Single Module';
//	  $theme = 'one_theme';
//	  $theme_name = 'One Theme';
//	  $this->themeExtensionList->getAllInstalledInfo()->willReturn([
//	    'stark' => [
//	      'name' => 'Stark',
//	      'dependencies' => [],
//	    ],
//	    'claro' => [
//	      'name' => 'Claro',
//	      'dependencies' => [],
//	    ],
//	    $theme => [
//	      'name' => $theme_name,
//	      'dependencies' => [
//	        $module,
//	      ],
//	    ],
//	  ]);
//
//	  $this->moduleExtensionList->get($module)->willReturn((object) [
//	    'info' => [
//	      'name' => $module_name,
//	    ],
//	  ]);
//
//	  $expected = [
//	    "Required by the theme: $theme_name",
//	  ];
//
//	  $reasons = $this->moduleRequiredByThemeUninstallValidator->validate($module);
//	  $this->assertEquals($expected, $reasons);
//	}
func ModuleRequiredByThemesUninstallValidatorTest_testValidateOneThemeDependency(t *testing.T) {
	module, themeName := "single_module", "One Theme"
	info := baseThemes()
	info.Set("one_theme", themeInfo(themeName, module))
	themesValidator.themes.info = info
	themesValidator.modules[module] = "Single Module"
	reasons, err := themesValidator.v.Validate(context.Background(), module)
	assert.NoError(t, err)
	assert.Equal(t, []string{"Required by the theme: " + themeName}, markupStrings(reasons))
}

// ModuleRequiredByThemesUninstallValidatorTest_testValidateTwoThemeDependencies ports:
//
//	public function testValidateTwoThemeDependencies(): void {
//	  $module = 'popular_module';
//	  $module_name = 'Popular Module';
//	  $theme1 = 'first_theme';
//	  $theme2 = 'second_theme';
//	  $theme_name_1 = 'First Theme';
//	  $theme_name_2 = 'Second Theme';
//	  $this->themeExtensionList->getAllInstalledInfo()->willReturn([
//	    'stark' => [
//	      'name' => 'Stark',
//	      'dependencies' => [],
//	    ],
//	    'claro' => [
//	      'name' => 'Claro',
//	      'dependencies' => [],
//	    ],
//	    $theme1 => [
//	      'name' => $theme_name_1,
//	      'dependencies' => [
//	        $module,
//	      ],
//	    ],
//	    $theme2 => [
//	      'name' => $theme_name_2,
//	      'dependencies' => [
//	        $module,
//	      ],
//	    ],
//	  ]);
//
//	  $this->moduleExtensionList->get($module)->willReturn((object) [
//	    'info' => [
//	      'name' => $module_name,
//	    ],
//	  ]);
//
//	  $expected = [
//	    "Required by the themes: $theme_name_1, $theme_name_2",
//	  ];
//
//	  $reasons = $this->moduleRequiredByThemeUninstallValidator->validate($module);
//	  $this->assertEquals($expected, $reasons);
//	}
func ModuleRequiredByThemesUninstallValidatorTest_testValidateTwoThemeDependencies(t *testing.T) {
	module := "popular_module"
	info := baseThemes()
	info.Set("first_theme", themeInfo("First Theme", module))
	info.Set("second_theme", themeInfo("Second Theme", module))
	themesValidator.themes.info = info
	themesValidator.modules[module] = "Popular Module"
	reasons, err := themesValidator.v.Validate(context.Background(), module)
	assert.NoError(t, err)
	assert.Equal(t, []string{"Required by the themes: First Theme, Second Theme"}, markupStrings(reasons))
}

// ModuleRequiredByThemesUninstallValidatorTest_testValidateOneThemeDependencyWithProjectPrefix ports:
//
//	public function testValidateOneThemeDependencyWithProjectPrefix(): void {
//	  $module = 'single_module';
//	  $theme_name = 'One Theme';
//	  $this->themeExtensionList->getAllInstalledInfo()->willReturn([
//	    'stark' => [
//	      'name' => 'Stark',
//	      'dependencies' => [],
//	    ],
//	    'claro' => [
//	      'name' => 'Claro',
//	      'dependencies' => [],
//	    ],
//	    'one_theme' => [
//	      'name' => $theme_name,
//	      'dependencies' => [
//	        'drupal:' . $module,
//	      ],
//	    ],
//	  ]);
//
//	  $this->moduleExtensionList->get($module)->willReturn((object) [
//	    'info' => [
//	      'name' => 'Single Module',
//	    ],
//	  ]);
//
//	  $reasons = $this->moduleRequiredByThemeUninstallValidator->validate($module);
//	  $this->assertEquals(["Required by the theme: $theme_name"], $reasons);
//	}
func ModuleRequiredByThemesUninstallValidatorTest_testValidateOneThemeDependencyWithProjectPrefix(t *testing.T) {
	module, themeName := "single_module", "One Theme"
	info := baseThemes()
	info.Set("one_theme", themeInfo(themeName, "drupal:"+module))
	themesValidator.themes.info = info
	themesValidator.modules[module] = "Single Module"
	reasons, err := themesValidator.v.Validate(context.Background(), module)
	assert.NoError(t, err)
	assert.Equal(t, []string{"Required by the theme: " + themeName}, markupStrings(reasons))
}

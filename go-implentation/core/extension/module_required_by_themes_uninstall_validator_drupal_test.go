// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ModuleRequiredByThemesUninstallValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ModuleRequiredByThemesUninstallValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->moduleExtensionList = $this->prophesize(ModuleExtensionList::class);
//	  $this->themeExtensionList = $this->prophesize(ThemeExtensionList::class);
//	  $this->moduleRequiredByThemeUninstallValidator = new ModuleRequiredByThemesUninstallValidator($this->getStringTranslationStub(), $this->moduleExtensionList->reveal(), $this->themeExtensionList->reveal());
//	}
func ModuleRequiredByThemesUninstallValidatorTest_setUp(t *testing.T) {
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

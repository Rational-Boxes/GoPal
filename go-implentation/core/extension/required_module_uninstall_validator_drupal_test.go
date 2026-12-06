// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/RequiredModuleUninstallValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/translationstub"
)

// requiredValidator is RequiredModuleUninstallValidatorTest's mocked validator: only
// getModuleInfoByModule() is replaced, and its calls are counted.
var requiredValidator struct {
	v     *extension.RequiredModuleUninstallValidator
	calls int
}

// mockModuleInfo makes getModuleInfoByModule() return info.
func mockModuleInfo(info *phparray.Array) {
	requiredValidator.v.ModuleInfo = func(context.Context, string) (*phparray.Array, error) {
		requiredValidator.calls++
		return info, nil
	}
}

// markupStrings casts each reason to a string.
func markupStrings(reasons []render.Markup) []string {
	out := []string{}
	for _, r := range reasons {
		out = append(out, r.String())
	}
	return out
}

// RequiredModuleUninstallValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->uninstallValidator = $this->getMockBuilder('Drupal\Core\Extension\RequiredModuleUninstallValidator')
//	    ->disableOriginalConstructor()
//	    ->onlyMethods(['getModuleInfoByModule'])
//	    ->getMock();
//	  $this->uninstallValidator->setStringTranslation($this->getStringTranslationStub());
//	}
func RequiredModuleUninstallValidatorTest_setUp(t *testing.T) {
	// disableOriginalConstructor(): no module list; setStringTranslation() with the stub.
	requiredValidator.v = extension.NewRequiredModuleUninstallValidator(nil, nil)
	requiredValidator.v.SetStringTranslation(translationstub.New())
	requiredValidator.calls = 0
}

// RequiredModuleUninstallValidatorTest_testValidateNoModule ports:
//
//	public function testValidateNoModule(): void {
//	  $this->uninstallValidator->expects($this->once())
//	    ->method('getModuleInfoByModule')
//	    ->willReturn([]);
//
//	  $module = $this->randomMachineName();
//	  $expected = [];
//	  $reasons = $this->uninstallValidator->validate($module);
//	  $this->assertSame($expected, $reasons);
//	}
func RequiredModuleUninstallValidatorTest_testValidateNoModule(t *testing.T) {
	mockModuleInfo(phparray.New())
	module := testkit.RandomMachineName(t, 8)
	reasons, err := requiredValidator.v.Validate(context.Background(), module)
	assert.NoError(t, err)
	assert.Equal(t, []string{}, markupStrings(reasons))
	assert.Same(t, 1, requiredValidator.calls)
}

// RequiredModuleUninstallValidatorTest_testValidateNotRequired ports:
//
//	public function testValidateNotRequired(): void {
//	  $module = $this->randomMachineName();
//
//	  $this->uninstallValidator->expects($this->once())
//	    ->method('getModuleInfoByModule')
//	    ->willReturn(['required' => FALSE, 'name' => $module]);
//
//	  $expected = [];
//	  $reasons = $this->uninstallValidator->validate($module);
//	  $this->assertSame($expected, $reasons);
//	}
func RequiredModuleUninstallValidatorTest_testValidateNotRequired(t *testing.T) {
	module := testkit.RandomMachineName(t, 8)
	mockModuleInfo(phparray.Of("required", false, "name", module))
	reasons, err := requiredValidator.v.Validate(context.Background(), module)
	assert.NoError(t, err)
	assert.Equal(t, []string{}, markupStrings(reasons))
	assert.Same(t, 1, requiredValidator.calls)
}

// RequiredModuleUninstallValidatorTest_testValidateRequired ports:
//
//	public function testValidateRequired(): void {
//	  $module = $this->randomMachineName();
//
//	  $this->uninstallValidator->expects($this->once())
//	    ->method('getModuleInfoByModule')
//	    ->willReturn(['required' => TRUE, 'name' => $module]);
//
//	  $expected = ["The $module module is required"];
//	  $reasons = $this->uninstallValidator->validate($module);
//	  $this->assertEquals($expected, $reasons);
//	}
func RequiredModuleUninstallValidatorTest_testValidateRequired(t *testing.T) {
	module := testkit.RandomMachineName(t, 8)
	mockModuleInfo(phparray.Of("required", true, "name", module))
	reasons, err := requiredValidator.v.Validate(context.Background(), module)
	assert.NoError(t, err)
	assert.Equal(t, []string{"The " + module + " module is required"}, markupStrings(reasons))
	assert.Same(t, 1, requiredValidator.calls)
}

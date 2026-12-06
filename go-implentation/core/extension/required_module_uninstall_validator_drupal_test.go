// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/RequiredModuleUninstallValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

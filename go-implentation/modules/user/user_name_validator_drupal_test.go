// Ported from Drupal 11.4.14 core/modules/user/tests/src/Kernel/UserNameValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package user_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// userValidator is the user validator under test.
var userValidator user.UserNameValidator

// UserNameValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->userValidator = $this->container->get('user.name_validator');
//	}
func UserNameValidatorTest_setUp(t *testing.T) {
	// adapt: no kernel or container; user.name_validator is the Go validator.
	userValidator = user.UserNameValidator{}
}

// UserNameValidatorTest_testValidUsernames ports:
//
//	#[DataProvider('validUsernameProvider')]
//	public function testValidUsernames($name): void {
//	  $violations = $this->userValidator->validateName($name);
//	  $this->assertEmpty($violations);
//	}
func UserNameValidatorTest_testValidUsernames(t *testing.T, a testkit.Args) {
	name := a[0].(string)
	violations := userValidator.ValidateName(name)
	assert.Len(t, 0, violations)
}

// UserNameValidatorTest_testInvalidUsernames ports:
//
//	#[DataProvider('invalidUserNameProvider')]
//	public function testInvalidUsernames($name, $expectedMessage): void {
//	  $violations = $this->userValidator->validateName($name);
//	  $this->assertNotEmpty($violations);
//	  $this->assertEquals($expectedMessage, $violations[0]->getMessage());
//	}
func UserNameValidatorTest_testInvalidUsernames(t *testing.T, a testkit.Args) {
	name, expectedMessage := a[0].(string), a[1].(string)
	violations := userValidator.ValidateName(name)
	if !assert.True(t, len(violations) > 0) {
		return
	}
	// adapt: PHPUnit compares the TranslatableMarkup message with the expected string
	// through Drupal's MarkupInterfaceComparator, which strips the tags of both.
	assert.Equal(t, utility.StripTags(expectedMessage), utility.StripTags(violations[0].String()))
}

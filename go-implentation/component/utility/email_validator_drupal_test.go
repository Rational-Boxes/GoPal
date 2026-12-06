// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/EmailValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// EmailValidatorTest_testIsValid ports:
//
//	public function testIsValid(): void {
//	  // Note that \Drupal\Component\Utility\EmailValidator wraps
//	  // \Egulias\EmailValidator\EmailValidator so we don't do anything more than
//	  // test that the wrapping works since the dependency has its own test
//	  // coverage.
//	  $validator = new EmailValidator();
//	  $this->assertTrue($validator->isValid('example@example.com'));
//	  $this->assertFalse($validator->isValid('example@example.com@'));
//	  $this->assertFalse($validator->isValid('example@example .com'));
//	  $this->assertFalse($validator->isValid('example @example.com'));
//	}
func EmailValidatorTest_testIsValid(t *testing.T) {
	// Note that \Drupal\Component\Utility\EmailValidator wraps
	// \Egulias\EmailValidator\EmailValidator; Gopal ports its RFC validation.
	assert.True(t, utility.IsValidEmail("example@example.com"))
	assert.False(t, utility.IsValidEmail("example@example.com@"))
	assert.False(t, utility.IsValidEmail("example@example .com"))
	assert.False(t, utility.IsValidEmail("example @example.com"))
}

// EmailValidatorTest_testIsValidException ports:
//
//	public function testIsValidException(): void {
//	  $validator = new EmailValidator();
//	  $this->expectException(\BadMethodCallException::class);
//	  $this->expectExceptionMessage('Calling \Drupal\Component\Utility\EmailValidator::isValid() with the second argument is not supported. See https://www.drupal.org/node/2997196');
//	  $validator->isValid('example@example.com', (new NoRFCWarningsValidation()));
//	}
func EmailValidatorTest_testIsValidException(t *testing.T) {
	testkit.Skip(t, "tests that PHP rejects a second (validation strategy) argument; IsValidEmail has no such parameter")
}

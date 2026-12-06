// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Password/DefaultPasswordGeneratorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package password_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DefaultPasswordGeneratorTest_testGenerate ports:
//
//	public function testGenerate(): void {
//	  $generator = new DefaultPasswordGenerator();
//	  $password = $generator->generate();
//	  $this->assertEquals(10, strlen($password));
//
//	  $password = $generator->generate(32);
//	  $this->assertEquals(32, strlen($password));
//	}
func DefaultPasswordGeneratorTest_testGenerate(t *testing.T) {
	generator := password.DefaultGenerator{}
	pw := generator.Generate(10) // PHP's default length
	assert.Equal(t, 10, len(pw))
	pw = generator.Generate(32)
	assert.Equal(t, 32, len(pw))
}

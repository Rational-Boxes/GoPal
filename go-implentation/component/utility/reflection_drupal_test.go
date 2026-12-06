// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/ReflectionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ReflectionTest_testGetParameterClassName ports:
//
//	#[DataProvider('providerGetParameterClassName')]
//	public function testGetParameterClassName(?string $expected, \ReflectionParameter $parameter): void {
//	  $this->assertEquals($expected, Reflection::getParameterClassName($parameter));
//	}
func ReflectionTest_testGetParameterClassName(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

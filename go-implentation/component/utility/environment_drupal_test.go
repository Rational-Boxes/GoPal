// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/EnvironmentTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// EnvironmentTest_testCheckMemoryLimit ports:
//
//	#[DataProvider('providerTestCheckMemoryLimit')]
//	public function testCheckMemoryLimit($required, $custom_memory_limit, $expected): void {
//	  $actual = Environment::checkMemoryLimit($required, $custom_memory_limit);
//	  $this->assertEquals($expected, $actual);
//	}
func EnvironmentTest_testCheckMemoryLimit(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

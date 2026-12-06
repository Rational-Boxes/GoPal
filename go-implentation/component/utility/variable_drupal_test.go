// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/VariableTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// VariableTest_testCallableToString ports:
//
//	#[DataProvider('providerCallableToString')]
//	public function testCallableToString($callable, string $expected_name): void {
//	  $this->assertSame($expected_name, Variable::callableToString($callable));
//	}
func VariableTest_testCallableToString(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// VariableTest_testExport ports:
//
//	#[DataProvider('providerTestExport')]
//	public function testExport($expected, $variable): void {
//	  $this->assertEquals($expected, Variable::export($variable));
//	}
func VariableTest_testExport(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

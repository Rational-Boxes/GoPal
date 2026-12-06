// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/BytesTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// BytesTest_testToNumber ports:
//
//	#[DataProvider('providerTestToNumber')]
//	public function testToNumber($size, float $expected_number): void {
//	  $this->assertSame($expected_number, Bytes::toNumber($size));
//	}
func BytesTest_testToNumber(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// BytesTest_testValidate ports:
//
//	#[DataProvider('providerTestValidate')]
//	public function testValidate($string, bool $expected_result): void {
//	  $this->assertSame($expected_result, Bytes::validate($string));
//
//	  $execution_context = $this->prophesize(ExecutionContextInterface::class);
//	  if ($expected_result) {
//	    $execution_context->addViolation(Argument::cetera())
//	      ->shouldNotBeCalled();
//	  }
//	  else {
//	    $execution_context->addViolation(Argument::cetera())
//	      ->shouldBeCalledTimes(1);
//	  }
//	  Bytes::validateConstraint($string, $execution_context->reveal());
//	}
func BytesTest_testValidate(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

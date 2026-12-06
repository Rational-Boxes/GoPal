// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/BytesTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// violationCounter is a fake utility.ViolationAdder.
type violationCounter struct{ n int }

func (v *violationCounter) AddViolation(string, map[string]any) { v.n++ }

// BytesTest_testToNumber ports:
//
//	#[DataProvider('providerTestToNumber')]
//	public function testToNumber($size, float $expected_number): void {
//	  $this->assertSame($expected_number, Bytes::toNumber($size));
//	}
func BytesTest_testToNumber(t *testing.T, a testkit.Args) {
	size, expectedNumber := testkit.ToStr(a.Get(0, nil)), a.Float(1)
	assert.Same(t, expectedNumber, utility.BytesToNumber(size))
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
	str, expectedResult := testkit.ToStr(a.Get(0, nil)), a.Bool(1)
	assert.Same(t, expectedResult, utility.BytesValidate(str))
	// PHP prophesizes ExecutionContextInterface; a counting fake does the same job.
	ctx := &violationCounter{}
	utility.BytesValidateConstraint(a.Get(0, nil), ctx)
	if expectedResult {
		assert.Equal(t, 0, ctx.n, "addViolation() should not be called")
	} else {
		assert.Equal(t, 1, ctx.n, "addViolation() should be called once")
	}
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/NumberTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// NumberTest_testValidStep ports:
//
//	#[DataProvider('providerTestValidStep')]
//	public function testValidStep($value, $step, $expected): void {
//	  $return = Number::validStep($value, $step);
//	  $this->assertEquals($expected, $return);
//	}
func NumberTest_testValidStep(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// NumberTest_testValidStepOffset ports:
//
//	#[DataProvider('providerTestValidStepOffset')]
//	public function testValidStepOffset($value, $step, $offset, $expected): void {
//	  $return = Number::validStep($value, $step, $offset);
//	  $this->assertEquals($expected, $return);
//	}
func NumberTest_testValidStepOffset(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// NumberTest_testConversions ports:
//
//	#[DataProvider('providerTestConversions')]
//	public function testConversions($value, $expected): void {
//	  $this->assertSame(Number::intToAlphadecimal($value), $expected);
//	  $this->assertSame($value, Number::alphadecimalToInt($expected));
//	}
func NumberTest_testConversions(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// NumberTest_testAlphadecimalToIntThrowsExceptionWithMalformedStrings ports:
//
//	public function testAlphadecimalToIntThrowsExceptionWithMalformedStrings(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  $nonAlphanumericChar = '#';
//	  Number::alphadecimalToInt($nonAlphanumericChar);
//	}
func NumberTest_testAlphadecimalToIntThrowsExceptionWithMalformedStrings(t *testing.T) {
	testkit.TODO(t)
}

// NumberTest_testAlphadecimalToIntReturnsZeroWithNullAndEmptyString ports:
//
//	#[IgnoreDeprecations]
//	public function testAlphadecimalToIntReturnsZeroWithNullAndEmptyString(): void {
//	  $deprecationMessage = 'Passing NULL or an empty string to Drupal\Component\Utility\Number::alphadecimalToInt() is deprecated in drupal:11.2.0 and will be removed in drupal:12.0.0. See https://www.drupal.org/node/3494472';
//	  $this->expectUserDeprecationMessage($deprecationMessage);
//	  $this->assertSame(0, Number::alphadecimalToInt(NULL));
//	  $this->expectUserDeprecationMessage($deprecationMessage);
//	  $this->assertSame(0, Number::alphadecimalToInt(''));
//	}
func NumberTest_testAlphadecimalToIntReturnsZeroWithNullAndEmptyString(t *testing.T) {
	testkit.TODO(t)
}

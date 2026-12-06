// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/ColorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ColorTest_testValidateHex ports:
//
//	#[DataProvider('providerTestValidateHex')]
//	public function testValidateHex($expected, $value): void {
//	  $this->assertSame($expected, Color::validateHex($value));
//	}
func ColorTest_testValidateHex(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ColorTest_testHexToRgb ports:
//
//	#[DataProvider('providerTestHexToRgb')]
//	public function testHexToRgb($value, $expected, $invalid = FALSE): void {
//	  if ($invalid) {
//	    $this->expectException('InvalidArgumentException');
//	  }
//	  $this->assertSame($expected, Color::hexToRgb($value));
//	}
func ColorTest_testHexToRgb(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ColorTest_testRgbToHex ports:
//
//	#[DataProvider('providerTestRbgToHex')]
//	public function testRgbToHex($value, $expected): void {
//	  $this->assertSame($expected, Color::rgbToHex($value));
//	}
func ColorTest_testRgbToHex(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ColorTest_testNormalizeHexLength ports:
//
//	#[DataProvider('providerTestNormalizeHexLength')]
//	public function testNormalizeHexLength($value, $expected): void {
//	  $this->assertSame($expected, Color::normalizeHexLength($value));
//	}
func ColorTest_testNormalizeHexLength(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ColorTest_providerTestHexToRgb_manual ports the data provider:
//
//	public static function providerTestHexToRgb(): array {
//	  $invalid = [];
//	  // Any invalid arguments should throw an exception.
//	  foreach (['', '-1', '1', '12', '12345', '1234567', '123456789', '123456789a', 'foo'] as $value) {
//	    $invalid[] = [$value, '', TRUE];
//	  }
//	  // Duplicate all invalid value tests with additional '#' prefix.
//	  // The '#' prefix inherently turns the data type into a string.
//	  foreach ($invalid as $value) {
//	    $invalid[] = ['#' . $value[0], '', TRUE];
//	  }
//	  // Add invalid data types (hex value must be a string).
//	  foreach ([
//	    1, 12, 1234, 12345, 123456, 1234567, 12345678, 123456789, 123456789,
//	    -1, PHP_INT_MAX, PHP_INT_MAX + 1, -PHP_INT_MAX, 0x0, 0x010,
//	  ] as $value) {
//	    $invalid[] = [$value, '', TRUE];
//	  }
//	  // And some valid values.
//	  $valid = [
//	    // Shorthands without alpha.
//	    ['value' => '#000', 'expected' => ['red' => 0, 'green' => 0, 'blue' => 0]],
//	    ['value' => '#fff', 'expected' => ['red' => 255, 'green' => 255, 'blue' => 255]],
//	    ['value' => '#abc', 'expected' => ['red' => 170, 'green' => 187, 'blue' => 204]],
//	    ['value' => 'cba', 'expected' => ['red' => 204, 'green' => 187, 'blue' => 170]],
//	    // Full without alpha.
//	    ['value' => '#000000', 'expected' => ['red' => 0, 'green' => 0, 'blue' => 0]],
//	    ['value' => '#ffffff', 'expected' => ['red' => 255, 'green' => 255, 'blue' => 255]],
//	    ['value' => '#010203', 'expected' => ['red' => 1, 'green' => 2, 'blue' => 3]],
//	  ];
//	  return array_merge($invalid, $valid);
//	}
func ColorTest_providerTestHexToRgb_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

// ColorTest_providerTestRbgToHex_manual ports the data provider:
//
//	public static function providerTestRbgToHex() {
//	  // Input using named RGB array (e.g., as returned by Color::hexToRgb()).
//	  $tests = [
//	    [['red' => 0, 'green' => 0, 'blue' => 0], '#000000'],
//	    [['red' => 255, 'green' => 255, 'blue' => 255], '#ffffff'],
//	    [['red' => 119, 'green' => 119, 'blue' => 119], '#777777'],
//	    [['red' => 1, 'green' => 2, 'blue' => 3], '#010203'],
//	  ];
//	  // Input using indexed RGB array (e.g.: [10, 10, 10]).
//	  foreach ($tests as $test) {
//	    $tests[] = [array_values($test[0]), $test[1]];
//	  }
//	  // Input using CSS RGB string notation (e.g.: 10, 10, 10).
//	  foreach ($tests as $test) {
//	    $tests[] = [implode(', ', $test[0]), $test[1]];
//	  }
//	  return $tests;
//	}
func ColorTest_providerTestRbgToHex_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/UnicodeTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// UnicodeTest_testUcfirst ports:
//
//	#[DataProvider('providerUcfirst')]
//	public function testUcfirst($text, $expected): void {
//	  $this->assertEquals($expected, Unicode::ucfirst($text));
//	}
func UnicodeTest_testUcfirst(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UnicodeTest_testLcfirst ports:
//
//	#[DataProvider('providerLcfirst')]
//	public function testLcfirst($text, $expected): void {
//	  $this->assertEquals($expected, Unicode::lcfirst($text));
//	}
func UnicodeTest_testLcfirst(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UnicodeTest_testUcwords ports:
//
//	#[DataProvider('providerUcwords')]
//	public function testUcwords($text, $expected): void {
//	  $this->assertEquals($expected, Unicode::ucwords($text));
//	}
func UnicodeTest_testUcwords(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UnicodeTest_testTruncate ports:
//
//	#[DataProvider('providerTruncate')]
//	public function testTruncate($text, $max_length, $expected, $wordsafe = FALSE, $add_ellipsis = FALSE): void {
//	  $this->assertEquals($expected, Unicode::truncate($text, $max_length, $wordsafe, $add_ellipsis));
//	}
func UnicodeTest_testTruncate(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UnicodeTest_testTruncateBytes ports:
//
//	#[DataProvider('providerTestTruncateBytes')]
//	public function testTruncateBytes($text, $max_length, $expected): void {
//	  $this->assertEquals($expected, Unicode::truncateBytes($text, $max_length), 'The string was not correctly truncated.');
//	}
func UnicodeTest_testTruncateBytes(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UnicodeTest_testValidateUtf8 ports:
//
//	#[DataProvider('providerTestValidateUtf8')]
//	public function testValidateUtf8($text, $expected, $message): void {
//	  $this->assertEquals($expected, Unicode::validateUtf8($text), $message);
//	}
func UnicodeTest_testValidateUtf8(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UnicodeTest_testConvertToUtf8 ports:
//
//	#[DataProvider('providerTestConvertToUtf8')]
//	public function testConvertToUtf8($data, $encoding, $expected): void {
//	  $this->assertEquals($expected, Unicode::convertToUtf8($data, $encoding));
//	}
func UnicodeTest_testConvertToUtf8(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/CryptTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// CryptTest_testHashBase64 ports:
//
//	#[DataProvider('providerTestHashBase64')]
//	public function testHashBase64($data, $expected_hash): void {
//	  $hash = Crypt::hashBase64($data);
//	  $this->assertEquals($expected_hash, $hash, 'The correct hash was not calculated.');
//	}
func CryptTest_testHashBase64(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// CryptTest_testHmacBase64 ports:
//
//	#[DataProvider('providerTestHmacBase64')]
//	public function testHmacBase64($data, $key, $expected_hmac): void {
//	  $hmac = Crypt::hmacBase64($data, $key);
//	  $this->assertEquals($expected_hmac, $hmac, 'The correct hmac was not calculated.');
//	}
func CryptTest_testHmacBase64(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// CryptTest_testHmacBase64Invalid ports:
//
//	#[DataProvider('providerTestHmacBase64Invalid')]
//	public function testHmacBase64Invalid($data, $key): void {
//	  $this->expectException('InvalidArgumentException');
//	  Crypt::hmacBase64($data, $key);
//	}
func CryptTest_testHmacBase64Invalid(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

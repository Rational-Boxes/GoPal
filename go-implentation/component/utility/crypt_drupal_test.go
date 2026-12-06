// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/CryptTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CryptTest_testHashBase64 ports:
//
//	#[DataProvider('providerTestHashBase64')]
//	public function testHashBase64($data, $expected_hash): void {
//	  $hash = Crypt::hashBase64($data);
//	  $this->assertEquals($expected_hash, $hash, 'The correct hash was not calculated.');
//	}
func CryptTest_testHashBase64(t *testing.T, a testkit.Args) {
	data, expectedHash := a.Str(0), a.Str(1)
	hash := utility.HashBase64(data)
	assert.Equal(t, expectedHash, hash, "The correct hash was not calculated.")
}

// CryptTest_testHmacBase64 ports:
//
//	#[DataProvider('providerTestHmacBase64')]
//	public function testHmacBase64($data, $key, $expected_hmac): void {
//	  $hmac = Crypt::hmacBase64($data, $key);
//	  $this->assertEquals($expected_hmac, $hmac, 'The correct hmac was not calculated.');
//	}
func CryptTest_testHmacBase64(t *testing.T, a testkit.Args) {
	data, key, expectedHmac := a.Str(0), a.Str(1), a.Str(2)
	hmac := utility.HmacBase64(data, key)
	assert.Equal(t, expectedHmac, hmac, "The correct hmac was not calculated.")
}

// CryptTest_testHmacBase64Invalid ports:
//
//	#[DataProvider('providerTestHmacBase64Invalid')]
//	public function testHmacBase64Invalid($data, $key): void {
//	  $this->expectException('InvalidArgumentException');
//	  Crypt::hmacBase64($data, $key);
//	}
func CryptTest_testHmacBase64Invalid(t *testing.T, a testkit.Args) {
	// Every data set passes an object (or NULL) where PHP expects a scalar and throws
	// \InvalidArgumentException. HmacBase64 takes strings, so the compiler rejects these.
	testkit.Skip(t, "Go's string parameters rule out non-scalar data and keys")
}

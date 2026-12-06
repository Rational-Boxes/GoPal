// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Serialization/YamlPeclTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package serialization_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// YamlPeclTest_testEncodeDecode ports:
//
//	#[DataProvider('providerEncodeDecodeTests')]
//	public function testEncodeDecode(array $data): void {
//	  $this->assertEquals($data, YamlPecl::decode(YamlPecl::encode($data)));
//	}
func YamlPeclTest_testEncodeDecode(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// YamlPeclTest_testObjectSupportDisabled ports:
//
//	public function testObjectSupportDisabled(): void {
//	  $object = new \stdClass();
//	  $object->foo = 'bar';
//	  $this->assertEquals(['O:8:"stdClass":1:{s:3:"foo";s:3:"bar";}'], YamlPecl::decode(YamlPecl::encode([$object])));
//	  $this->assertEquals(0, ini_get('yaml.decode_php'));
//	}
func YamlPeclTest_testObjectSupportDisabled(t *testing.T) {
	testkit.TODO(t)
}

// YamlPeclTest_testDecode ports:
//
//	#[DataProvider('providerDecodeTests')]
//	public function testDecode($string, $data): void {
//	  $this->assertEquals($data, YamlPecl::decode($string));
//	}
func YamlPeclTest_testDecode(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// YamlPeclTest_testEncode ports:
//
//	public function testEncode(): void {
//	    // cSpell:disable
//	    $this->assertEquals('---
//	foo:
//	  bar: Lorem ipsum dolor sit amet, consectetur adipiscing elit. Vivamus sapien ex, venenatis vitae nisi eu, posuere luctus dolor. Nullam convallis
//	...
//	', YamlPecl::encode(['foo' => ['bar' => 'Lorem ipsum dolor sit amet, consectetur adipiscing elit. Vivamus sapien ex, venenatis vitae nisi eu, posuere luctus dolor. Nullam convallis']]));
//	    // cSpell:enable
//	  }
func YamlPeclTest_testEncode(t *testing.T) {
	testkit.TODO(t)
}

// YamlPeclTest_testApplyBooleanCallbacks ports:
//
//	#[DataProvider('providerBoolTest')]
//	public function testApplyBooleanCallbacks($string, $expected): void {
//	  $this->assertEquals($expected, YamlPecl::applyBooleanCallbacks($string, 'bool', NULL));
//	}
func YamlPeclTest_testApplyBooleanCallbacks(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// YamlPeclTest_testGetFileExtension ports:
//
//	public function testGetFileExtension(): void {
//	  $this->assertEquals('yml', YamlPecl::getFileExtension());
//	}
func YamlPeclTest_testGetFileExtension(t *testing.T) {
	testkit.TODO(t)
}

// YamlPeclTest_testError ports:
//
//	public function testError(): void {
//	  $this->expectException(InvalidDataTypeException::class);
//	  YamlPecl::decode('foo: [ads');
//	}
func YamlPeclTest_testError(t *testing.T) {
	testkit.TODO(t)
}

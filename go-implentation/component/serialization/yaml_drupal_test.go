// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Serialization/YamlTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package serialization_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// YamlTest_testEncodeDecode ports:
//
//	#[DataProvider('providerEncodeDecodeTests')]
//	public function testEncodeDecode(array $data): void {
//	  $this->assertSame($data, Yaml::decode(Yaml::encode($data)));
//	}
func YamlTest_testEncodeDecode(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// YamlTest_testDecode ports:
//
//	#[DataProvider('providerDecodeTests')]
//	public function testDecode($string, $data): void {
//	  $this->assertSame($data, Yaml::decode($string));
//	}
func YamlTest_testDecode(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// YamlTest_testEncode ports:
//
//	public function testEncode(): void {
//	    // cSpell:disable
//	    $this->assertSame('foo:
//	  bar: \'Lorem ipsum dolor sit amet, consectetur adipiscing elit. Vivamus sapien ex, venenatis vitae nisi eu, posuere luctus dolor. Nullam convallis\'
//	', Yaml::encode(['foo' => ['bar' => 'Lorem ipsum dolor sit amet, consectetur adipiscing elit. Vivamus sapien ex, venenatis vitae nisi eu, posuere luctus dolor. Nullam convallis']]));
//	    // cSpell:enable
//	  }
func YamlTest_testEncode(t *testing.T) {
	testkit.TODO(t)
}

// YamlTest_testGetFileExtension ports:
//
//	public function testGetFileExtension(): void {
//	  $this->assertSame('yml', Yaml::getFileExtension());
//	}
func YamlTest_testGetFileExtension(t *testing.T) {
	testkit.TODO(t)
}

// YamlTest_testError ports:
//
//	public function testError(): void {
//	  $this->expectException(InvalidDataTypeException::class);
//	  Yaml::decode('foo: [ads');
//	}
func YamlTest_testError(t *testing.T) {
	testkit.TODO(t)
}

// YamlTest_testEncodeObjectSupportDisabled ports:
//
//	public function testEncodeObjectSupportDisabled(): void {
//	  $this->expectException(InvalidDataTypeException::class);
//	  $this->expectExceptionMessage('Object support when dumping a YAML file has been disabled.');
//	  $object = new \stdClass();
//	  $object->foo = 'bar';
//	  Yaml::encode([$object]);
//	}
func YamlTest_testEncodeObjectSupportDisabled(t *testing.T) {
	testkit.TODO(t)
}

// YamlTest_testDecodeObjectSupportDisabled ports:
//
//	public function testDecodeObjectSupportDisabled(): void {
//	  $this->expectException(InvalidDataTypeException::class);
//	  $this->expectExceptionMessageMatches('/^Object support when parsing a YAML file has been disabled/');
//	  $yaml = <<<YAML
//	  obj: !php/object "O:8:\"stdClass\":1:{s:3:\"foo\";s:3:\"bar\";}"
//	  YAML;
//
//	  Yaml::decode($yaml);
//	}
func YamlTest_testDecodeObjectSupportDisabled(t *testing.T) {
	testkit.TODO(t)
}

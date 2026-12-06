// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Serialization/YamlTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package serialization_test

import (
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// YamlTest_testEncodeDecode ports:
//
//	#[DataProvider('providerEncodeDecodeTests')]
//	public function testEncodeDecode(array $data): void {
//	  $this->assertSame($data, Yaml::decode(Yaml::encode($data)));
//	}
func YamlTest_testEncodeDecode(t *testing.T, a testkit.Args) {
	data := testkit.ToArray(a.Get(0, nil))
	encoded, err := serialization.YAMLEncode(data)
	assert.NoError(t, err)
	decoded, err := serialization.YAMLDecode(encoded)
	assert.NoError(t, err)
	assert.Same(t, data, decoded)
}

// YamlTest_testDecode ports:
//
//	#[DataProvider('providerDecodeTests')]
//	public function testDecode($string, $data): void {
//	  $this->assertSame($data, Yaml::decode($string));
//	}
func YamlTest_testDecode(t *testing.T, a testkit.Args) {
	str, data := a.Str(0), testkit.Array(a.Get(1, nil))
	decoded, err := serialization.YAMLDecode(str)
	assert.NoError(t, err)
	assert.Same(t, data, decoded)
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
	// cSpell:disable
	encoded, err := serialization.YAMLEncode(phparray.Of("foo", phparray.Of("bar", "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Vivamus sapien ex, venenatis vitae nisi eu, posuere luctus dolor. Nullam convallis")))
	assert.NoError(t, err)
	assert.Same(t, "foo:\n  bar: 'Lorem ipsum dolor sit amet, consectetur adipiscing elit. Vivamus sapien ex, venenatis vitae nisi eu, posuere luctus dolor. Nullam convallis'\n", encoded)
	// cSpell:enable
}

// YamlTest_testGetFileExtension ports:
//
//	public function testGetFileExtension(): void {
//	  $this->assertSame('yml', Yaml::getFileExtension());
//	}
func YamlTest_testGetFileExtension(t *testing.T) {
	assert.Same(t, "yml", serialization.YAMLFileExtension)
}

// YamlTest_testError ports:
//
//	public function testError(): void {
//	  $this->expectException(InvalidDataTypeException::class);
//	  Yaml::decode('foo: [ads');
//	}
func YamlTest_testError(t *testing.T) {
	_, err := serialization.YAMLDecode("foo: [ads")
	assert.ErrorIs(t, err, serialization.ErrInvalidDataType)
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
	// adapt: PHP dumps a \stdClass; the Go counterpart of an object is a struct value.
	object := struct{ Foo string }{Foo: "bar"}
	_, err := serialization.YAMLEncode(phparray.List(object))
	assert.ErrorIs(t, err, serialization.ErrInvalidDataType)
	assert.ErrorContains(t, err, "Object support when dumping a YAML file has been disabled.")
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
	yaml := `obj: !php/object "O:8:\"stdClass\":1:{s:3:\"foo\";s:3:\"bar\";}"`
	_, err := serialization.YAMLDecode(yaml)
	assert.ErrorIs(t, err, serialization.ErrInvalidDataType)
	if assert.Error(t, err) {
		assert.True(t, strings.HasPrefix(err.Error(), "Object support when parsing a YAML file has been disabled"),
			"expectExceptionMessageMatches('/^Object support when parsing a YAML file has been disabled/'): "+err.Error())
	}
}

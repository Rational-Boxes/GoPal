// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Serialization/JsonTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package serialization_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// JsonTest's fields, set by setUp().
var (
	// asciiString is a string with the full ASCII table (1..127).
	asciiString string
	// htmlUnsafe are the characters that must be escaped. " is checked separately.
	htmlUnsafe []string
	// htmlUnsafeEscaped are the encoded forms of '<', '>', "'", '&', and '"'.
	htmlUnsafeEscaped []string
)

// JsonTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Setup a string with the full ASCII table.
//	  // @todo Add tests for non-ASCII characters and Unicode.
//	  $this->string = '';
//	  for ($i = 1; $i < 128; $i++) {
//	    $this->string .= chr($i);
//	  }
//
//	  // Characters that must be escaped.
//	  // We check for unescaped " separately.
//	  $this->htmlUnsafe = ['<', '>', '\'', '&'];
//	  // The following are the encoded forms of '<', '>', "'", '&', and '"'.
//	  $this->htmlUnsafeEscaped = ['\u003C', '\u003E', '\u0027', '\u0026', '\u0022'];
//	}
func JsonTest_setUp(t *testing.T) {
	// Setup a string with the full ASCII table.
	// @todo Add tests for non-ASCII characters and Unicode.
	var b strings.Builder
	for i := 1; i < 128; i++ {
		b.WriteByte(byte(i))
	}
	asciiString = b.String()
	htmlUnsafe = []string{"<", ">", "'", "&"}
	htmlUnsafeEscaped = []string{`\u003C`, `\u003E`, `\u0027`, `\u0026`, `\u0022`}
}

// JsonTest_testEncodingAscii ports:
//
//	public function testEncodingAscii(): void {
//	  // Verify there aren't character encoding problems with the source string.
//	  $this->assertSame(127, strlen($this->string), 'A string with the full ASCII table has the correct length.');
//	  foreach ($this->htmlUnsafe as $char) {
//	    $this->assertStringContainsString($char, $this->string, sprintf('A string with the full ASCII table includes %s.', $char));
//	  }
//	}
func JsonTest_testEncodingAscii(t *testing.T) {
	// Verify there aren't character encoding problems with the source string.
	assert.Same(t, 127, len(asciiString), "A string with the full ASCII table has the correct length.")
	for _, char := range htmlUnsafe {
		assert.Contains(t, char, asciiString, fmt.Sprintf("A string with the full ASCII table includes %s.", char))
	}
}

// JsonTest_testEncodingLength ports:
//
//	public function testEncodingLength(): void {
//	  // Verify that JSON encoding produces a string with all of the characters.
//	  $json = Json::encode($this->string);
//	  // Verify that a JSON-encoded string is larger than the source string.
//	  $this->assertGreaterThan(strlen($this->string), strlen($json));
//	}
func JsonTest_testEncodingLength(t *testing.T) {
	// Verify that JSON encoding produces a string with all of the characters.
	json, err := serialization.JSONEncode(asciiString)
	assert.NoError(t, err)
	// Verify that a JSON-encoded string is larger than the source string.
	assert.True(t, len(json) > len(asciiString), "assertGreaterThan(strlen($this->string), strlen($json))")
}

// JsonTest_testEncodingStartEnd ports:
//
//	public function testEncodingStartEnd(): void {
//	  $json = Json::encode($this->string);
//	  // The first and last characters should be ", and no others.
//	  $this->assertStringStartsWith('"', $json, 'A JSON encoded string begins with ".');
//	  $this->assertStringEndsWith('"', $json, 'A JSON encoded string ends with ".');
//	  $this->assertSame(2, substr_count($json, '"'), 'A JSON encoded string contains exactly two ".');
//	}
func JsonTest_testEncodingStartEnd(t *testing.T) {
	json, err := serialization.JSONEncode(asciiString)
	assert.NoError(t, err)
	// The first and last characters should be ", and no others.
	assert.True(t, strings.HasPrefix(json, `"`), `A JSON encoded string begins with ".`)
	assert.True(t, strings.HasSuffix(json, `"`), `A JSON encoded string ends with ".`)
	assert.Same(t, 2, strings.Count(json, `"`), `A JSON encoded string contains exactly two ".`)
}

// JsonTest_testReversibility ports:
//
//	public function testReversibility(): void {
//	  $json = Json::encode($this->string);
//	  // Verify that encoding/decoding is reversible.
//	  $json_decoded = Json::decode($json);
//	  $this->assertSame($this->string, $json_decoded, 'Encoding a string to JSON and decoding back results in the original string.');
//	}
func JsonTest_testReversibility(t *testing.T) {
	json, err := serialization.JSONEncode(asciiString)
	assert.NoError(t, err)
	// Verify that encoding/decoding is reversible.
	jsonDecoded, err := serialization.JSONDecode(json)
	assert.NoError(t, err)
	assert.Same(t, any(asciiString), jsonDecoded, "Encoding a string to JSON and decoding back results in the original string.")
}

// JsonTest_testStructuredReversibility ports:
//
//	public function testStructuredReversibility(): void {
//	  // Verify reversibility for structured data. Also verify that necessary
//	  // characters are escaped.
//	  $source = [TRUE, FALSE, 0, 1, '0', '1', $this->string, ['key1' => $this->string, 'key2' => ['nested' => TRUE]]];
//	  $json = Json::encode($source);
//	  foreach ($this->htmlUnsafe as $char) {
//	    $this->assertStringNotContainsString($char, $json, sprintf('A JSON encoded string does not contain %s.', $char));
//	  }
//	  // Verify that JSON encoding escapes the HTML unsafe characters.
//	  foreach ($this->htmlUnsafeEscaped as $char) {
//	    $this->assertStringContainsString($char, $json, sprintf('A JSON encoded string contains %s.', $char));
//	  }
//	  $json_decoded = Json::decode($json);
//	  $this->assertNotSame($source, $json, 'An array encoded in JSON is identical to the source.');
//	  $this->assertSame($source, $json_decoded, 'Encoding structured data to JSON and decoding back not results in the original data.');
//	}
func JsonTest_testStructuredReversibility(t *testing.T) {
	// Verify reversibility for structured data. Also verify that necessary
	// characters are escaped.
	source := phparray.List(true, false, int64(0), int64(1), "0", "1", asciiString,
		phparray.Of("key1", asciiString, "key2", phparray.Of("nested", true)))
	json, err := serialization.JSONEncode(source)
	assert.NoError(t, err)
	for _, char := range htmlUnsafe {
		assert.NotContains(t, char, json, fmt.Sprintf("A JSON encoded string does not contain %s.", char))
	}
	// Verify that JSON encoding escapes the HTML unsafe characters.
	for _, char := range htmlUnsafeEscaped {
		assert.Contains(t, char, json, fmt.Sprintf("A JSON encoded string contains %s.", char))
	}
	jsonDecoded, err := serialization.JSONDecode(json)
	assert.NoError(t, err)
	assert.False(t, phparray.Identical(source, json), "An array encoded in JSON is identical to the source.")
	assert.Same(t, source, jsonDecoded, "Encoding structured data to JSON and decoding back not results in the original data.")
}

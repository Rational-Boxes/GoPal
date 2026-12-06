// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Serialization/JsonTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package serialization_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

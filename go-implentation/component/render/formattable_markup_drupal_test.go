// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Render/FormattableMarkupTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// FormattableMarkupTest_testToString ports:
//
//	public function testToString(): void {
//	  $string = 'Can I have a @replacement';
//	  $formattable_string = new FormattableMarkup($string, ['@replacement' => 'kitten']);
//	  $text = (string) $formattable_string;
//	  $this->assertEquals('Can I have a kitten', $text);
//	  $text = $formattable_string->jsonSerialize();
//	  $this->assertEquals('Can I have a kitten', $text);
//	}
func FormattableMarkupTest_testToString(t *testing.T) {
	testkit.TODO(t)
}

// FormattableMarkupTest_testCount ports:
//
//	public function testCount(): void {
//	  $string = 'Can I have a @replacement';
//	  $formattable_string = new FormattableMarkup($string, ['@replacement' => 'kitten']);
//	  $this->assertEquals(strlen($string), $formattable_string->count());
//	}
func FormattableMarkupTest_testCount(t *testing.T) {
	testkit.TODO(t)
}

// FormattableMarkupTest_testUnexpectedPlaceholder ports:
//
//	#[DataProvider('providerTestUnexpectedPlaceholder')]
//	public function testUnexpectedPlaceholder($string, $arguments, $error_number, $error_message): void {
//	  // We set a custom error handler because of
//	  // https://github.com/sebastianbergmann/phpunit/issues/487
//	  set_error_handler([$this, 'errorHandler']);
//	  // We want this to trigger an error.
//	  $markup = new FormattableMarkup($string, $arguments);
//	  // Cast it to a string which will generate the errors.
//	  $output = (string) $markup;
//	  restore_error_handler();
//	  // The string should not change.
//	  $this->assertEquals($string, $output);
//	  $this->assertEquals($error_number, $this->lastErrorNumber);
//	  $this->assertEquals($error_message, $this->lastErrorMessage);
//	}
func FormattableMarkupTest_testUnexpectedPlaceholder(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Render/FormattableMarkupTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"encoding/json"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// renderArgs converts a provider's placeholder array to render.Args.
func renderArgs(v any) render.Args {
	args := render.Args{}
	if m, ok := v.(testkit.Map); ok {
		for _, p := range m {
			args[testkit.ToStr(p.Key)] = p.Value
		}
	}
	return args
}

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
	str := "Can I have a @replacement"
	formattableString := render.NewFormattableMarkup(str, render.Args{"@replacement": "kitten"})
	text := formattableString.String()
	assert.Equal(t, "Can I have a kitten", text)
	jsonText, err := json.Marshal(formattableString)
	assert.NoError(t, err)
	assert.Equal(t, `"Can I have a kitten"`, string(jsonText))
}

// FormattableMarkupTest_testCount ports:
//
//	public function testCount(): void {
//	  $string = 'Can I have a @replacement';
//	  $formattable_string = new FormattableMarkup($string, ['@replacement' => 'kitten']);
//	  $this->assertEquals(strlen($string), $formattable_string->count());
//	}
func FormattableMarkupTest_testCount(t *testing.T) {
	str := "Can I have a @replacement"
	formattableString := render.NewFormattableMarkup(str, render.Args{"@replacement": "kitten"})
	assert.Equal(t, len(str), formattableString.Count())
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
	// adapt: PHP's E_USER_WARNING (caught with set_error_handler) is the error Format returns;
	// the error number has no Go counterpart beyond "there was a warning".
	str, arguments, errorMessage := a.Str(0), renderArgs(a.Get(1, nil)), a.Str(3)
	markup := render.NewFormattableMarkup(str, arguments)
	output, err := markup.Format()
	// The string should not change.
	assert.Equal(t, str, output)
	if a.IsNull(2) {
		assert.NoError(t, err)
	} else if assert.Error(t, err) {
		assert.Equal(t, errorMessage, err.Error())
	}
}

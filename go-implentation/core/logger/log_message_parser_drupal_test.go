// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Logger/LogMessageParserTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package logger_test

import (
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// phpObjects turns the provider's objects into Go values: FormattableMarkup, a stdClass
// (a struct with no string form), a closure and a resource (an open file).
func phpObjects(t *testing.T, a *phparray.Array) *phparray.Array {
	out := phparray.New()
	for k, v := range a.All() {
		switch x := v.(type) {
		case testkit.New:
			if x.Class == "stdClass" {
				v = &struct{}{}
			} else {
				v = crender.NewFormattableMarkup(testkit.ToStr(x.Args[0]), nil)
			}
		case testkit.PHP:
			if x.Source == "function (): void {}" {
				v = func() {}
			} else {
				f, err := os.Open(os.DevNull)
				assert.NoError(t, err)
				t.Cleanup(func() { f.Close() })
				v = f
			}
		}
		out.Set(k, v)
	}
	return out
}

// LogMessageParserTest_testParseMessagePlaceholders ports:
//
//	#[DataProvider('providerTestParseMessagePlaceholders')]
//	public function testParseMessagePlaceholders(array $value, array $expected): void {
//	  $parser = new LogMessageParser();
//	  $message_placeholders = $parser->parseMessagePlaceholders($value['message'], $value['context']);
//	  $this->assertEquals($expected['message'], $value['message']);
//	  $this->assertEquals($expected['context'], $message_placeholders);
//	}
func LogMessageParserTest_testParseMessagePlaceholders(t *testing.T, a testkit.Args) {
	value, expected := testkit.ToArray(a[0]), testkit.ToArray(a[1])
	message := phparray.ScalarString(value.Value("message"))
	// adapt: objects, closures and resources in the provider become Go values.
	ctx := phpObjects(t, value.Value("context").(*phparray.Array))
	messagePlaceholders := logger.ParseMessagePlaceholders(&message, ctx)
	assert.Equal[any](t, expected.Value("message"), message)
	assert.Equal[any](t, expected.Value("context"), messagePlaceholders)
}

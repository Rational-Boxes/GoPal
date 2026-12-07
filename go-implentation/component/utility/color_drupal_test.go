// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/ColorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// rgbOf converts a PHP ['red' => …, 'green' => …, 'blue' => …] array.
func rgbOf(m testkit.Map) utility.RGB {
	return utility.RGB{
		Red:   int(testkit.ToInt(m.Get("red"))),
		Green: int(testkit.ToInt(m.Get("green"))),
		Blue:  int(testkit.ToInt(m.Get("blue"))),
	}
}

// ColorTest_testValidateHex ports:
//
//	#[DataProvider('providerTestValidateHex')]
//	public function testValidateHex($expected, $value): void {
//	  $this->assertSame($expected, Color::validateHex($value));
//	}
func ColorTest_testValidateHex(t *testing.T, a testkit.Args) {
	expected := a.Bool(0)
	value, isString := a.Get(1, nil).(string)
	if !isString {
		// PHP's is_string() check returns FALSE for 123456; ValidateHex takes a string.
		testkit.Skip(t, "Go's string parameter rules out non-string hex values")
	}
	assert.Same(t, expected, utility.ValidateHex(value))
}

// ColorTest_testHexToRgb ports:
//
//	#[DataProvider('providerTestHexToRgb')]
//	public function testHexToRgb($value, $expected, $invalid = FALSE): void {
//	  if ($invalid) {
//	    $this->expectException('InvalidArgumentException');
//	  }
//	  $this->assertSame($expected, Color::hexToRgb($value));
//	}
func ColorTest_testHexToRgb(t *testing.T, a testkit.Args) {
	value, isString := a.Get(0, nil).(string)
	if !isString {
		// PHP rejects non-string input at run time; HexToRGB takes a string.
		testkit.Skip(t, "Go's string parameter rules out non-string hex values")
	}
	got, err := utility.HexToRGB(value)
	if a.Bool(2) {
		// PHP: expectException('InvalidArgumentException').
		assert.Error(t, err)
		return
	}
	assert.NoError(t, err)
	assert.Same(t, rgbOf(a.Map(1)), got)
}

// ColorTest_testRgbToHex ports:
//
//	#[DataProvider('providerTestRbgToHex')]
//	public function testRgbToHex($value, $expected): void {
//	  $this->assertSame($expected, Color::rgbToHex($value));
//	}
func ColorTest_testRgbToHex(t *testing.T, a testkit.Args) {
	expected := a.Str(1)
	var c utility.RGB
	switch v := a.Get(0, nil).(type) {
	case testkit.Map: // named RGB array
		c = rgbOf(v)
	case testkit.List: // indexed RGB array
		c = utility.RGB{Red: int(testkit.ToInt(v[0])), Green: int(testkit.ToInt(v[1])), Blue: int(testkit.ToInt(v[2]))}
	case testkit.PHP:
		// The provider's second loop adds implode(', ', $test[0]) for every earlier row; the
		// generator could not evaluate it for rows #8-#11, the named arrays #0-#3. Their
		// strings are the same as rows #12-#15 (the indexed arrays), keyed by expected value.
		css := map[string]string{"#000000": "0, 0, 0", "#ffffff": "255, 255, 255", "#777777": "119, 119, 119", "#010203": "1, 2, 3"}[expected]
		var err error
		c, err = utility.ParseRGB(css)
		assert.NoError(t, err)
	case string: // CSS "r, g, b" notation
		var err error
		c, err = utility.ParseRGB(v)
		assert.NoError(t, err)
	}
	assert.Same(t, expected, utility.RGBToHex(c))
}

// ColorTest_testNormalizeHexLength ports:
//
//	#[DataProvider('providerTestNormalizeHexLength')]
//	public function testNormalizeHexLength($value, $expected): void {
//	  $this->assertSame($expected, Color::normalizeHexLength($value));
//	}
func ColorTest_testNormalizeHexLength(t *testing.T, a testkit.Args) {
	value, expected := a.Str(0), a.Str(1)
	assert.Same(t, expected, utility.NormalizeHexLength(value))
}

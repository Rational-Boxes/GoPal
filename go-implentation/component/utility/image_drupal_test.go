// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/ImageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ImageTest_testScaleDimensions ports:
//
//	#[DataProvider('providerTestScaleDimensions')]
//	public function testScaleDimensions($input, $output): void {
//	  // Process the test dataset.
//	  $return_value = Image::scaleDimensions($input['dimensions'], $input['width'], $input['height'], $input['upscale']);
//
//	  // Check the width.
//	  $this->assertEquals($output['dimensions']['width'], $input['dimensions']['width'], sprintf('Computed width (%s) does not equal expected width (%s)', $output['dimensions']['width'], $input['dimensions']['width']));
//
//	  // Check the height.
//	  $this->assertEquals($output['dimensions']['height'], $input['dimensions']['height'], sprintf('Computed height (%s) does not equal expected height (%s)', $output['dimensions']['height'], $input['dimensions']['height']));
//
//	  // Check the return value.
//	  $this->assertEquals($output['return_value'], $return_value, 'Incorrect return value.');
//	}
func ImageTest_testScaleDimensions(t *testing.T, a testkit.Args) {
	input, output := a.Map(0), a.Map(1)
	dims := testkit.ToMap(input.Get("dimensions"))
	d := utility.Dimensions{Width: int(testkit.ToInt(dims.Get("width"))), Height: int(testkit.ToInt(dims.Get("height")))}
	// Process the test dataset. (PHP's NULL width/height becomes 0, which PHP treats alike.)
	returnValue := utility.ScaleDimensions(&d, int(testkit.ToInt(input.Get("width"))), int(testkit.ToInt(input.Get("height"))), testkit.ToBool(input.Get("upscale")))
	want := testkit.ToMap(output.Get("dimensions"))
	wantW, wantH := int(testkit.ToInt(want.Get("width"))), int(testkit.ToInt(want.Get("height")))
	// Check the width.
	assert.Equal(t, wantW, d.Width, fmt.Sprintf("Computed width (%d) does not equal expected width (%d)", wantW, d.Width))
	// Check the height.
	assert.Equal(t, wantH, d.Height, fmt.Sprintf("Computed height (%d) does not equal expected height (%d)", wantH, d.Height))
	// Check the return value.
	assert.Equal(t, testkit.ToBool(output.Get("return_value")), returnValue, "Incorrect return value.")
}

// ImageTest_testInvalidGetKeywordOffset ports:
//
//	public function testInvalidGetKeywordOffset(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('Invalid anchor \'foo\' provided to getKeywordOffset()');
//	  Image::getKeywordOffset('foo', 0, 0);
//	}
func ImageTest_testInvalidGetKeywordOffset(t *testing.T) {
	_, err := utility.GetKeywordOffset("foo", 0, 0)
	if assert.Error(t, err) {
		assert.Same(t, "Invalid anchor 'foo' provided to getKeywordOffset()", err.Error())
	}
}

// ImageTest_testGetKeywordOffset ports:
//
//	#[DataProvider('providerTestGetKeywordOffset')]
//	public function testGetKeywordOffset(array $input, int $expected): void {
//	  $this->assertSame($expected, Image::getKeywordOffset($input['anchor'], $input['current'], $input['new']));
//	}
func ImageTest_testGetKeywordOffset(t *testing.T, a testkit.Args) {
	input, expected := a.Map(0), int(a.Int(1))
	got, err := utility.GetKeywordOffset(testkit.ToStr(input.Get("anchor")), int(testkit.ToInt(input.Get("current"))), int(testkit.ToInt(input.Get("new"))))
	assert.NoError(t, err)
	assert.Same(t, expected, got)
}

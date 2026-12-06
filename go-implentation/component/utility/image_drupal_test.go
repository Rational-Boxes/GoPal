// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/ImageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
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
	testkit.TODO(t)
}

// ImageTest_testInvalidGetKeywordOffset ports:
//
//	public function testInvalidGetKeywordOffset(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('Invalid anchor \'foo\' provided to getKeywordOffset()');
//	  Image::getKeywordOffset('foo', 0, 0);
//	}
func ImageTest_testInvalidGetKeywordOffset(t *testing.T) {
	testkit.TODO(t)
}

// ImageTest_testGetKeywordOffset ports:
//
//	#[DataProvider('providerTestGetKeywordOffset')]
//	public function testGetKeywordOffset(array $input, int $expected): void {
//	  $this->assertSame($expected, Image::getKeywordOffset($input['anchor'], $input['current'], $input['new']));
//	}
func ImageTest_testGetKeywordOffset(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

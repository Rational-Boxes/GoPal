// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/RectangleTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// RectangleTest_testWrongWidth ports:
//
//	public function testWrongWidth(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  new Rectangle(-40, 20);
//	}
func RectangleTest_testWrongWidth(t *testing.T) {
	testkit.TODO(t)
}

// RectangleTest_testWrongHeight ports:
//
//	public function testWrongHeight(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  new Rectangle(40, 0);
//	}
func RectangleTest_testWrongHeight(t *testing.T) {
	testkit.TODO(t)
}

// RectangleTest_testRotateDimensions ports:
//
//	#[DataProvider('providerPhp55RotateDimensions')]
//	public function testRotateDimensions($width, $height, $angle, $exp_width, $exp_height): void {
//	  $rect = new Rectangle($width, $height);
//	  $rect->rotate($angle);
//	  $this->assertEquals($exp_width, $rect->getBoundingWidth());
//	  $this->assertEquals($exp_height, $rect->getBoundingHeight());
//	}
func RectangleTest_testRotateDimensions(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// RectangleTest_providerPhp55RotateDimensions_manual ports the data provider:
//
//	public static function providerPhp55RotateDimensions(): mixed {
//	  // The dataset is stored in a .json file because it is very large and causes
//	  // problems for PHPCS.
//	  return json_decode(file_get_contents(__DIR__ . '/fixtures/RectangleTest.json'));
//	}
func RectangleTest_providerPhp55RotateDimensions_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

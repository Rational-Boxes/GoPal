// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/RectangleTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RectangleTest_testWrongWidth ports:
//
//	public function testWrongWidth(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  new Rectangle(-40, 20);
//	}
func RectangleTest_testWrongWidth(t *testing.T) {
	// PHP: expectException(\InvalidArgumentException::class).
	_, err := utility.NewRectangle(-40, 20)
	assert.Error(t, err)
}

// RectangleTest_testWrongHeight ports:
//
//	public function testWrongHeight(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  new Rectangle(40, 0);
//	}
func RectangleTest_testWrongHeight(t *testing.T) {
	_, err := utility.NewRectangle(40, 0)
	assert.Error(t, err)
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
	width, height, angle, expWidth, expHeight := int(a.Int(0)), int(a.Int(1)), a.Float(2), int(a.Int(3)), int(a.Int(4))
	rect, err := utility.NewRectangle(width, height)
	if !assert.NoError(t, err) {
		return
	}
	rect.Rotate(angle)
	assert.Equal(t, expWidth, rect.BoundingWidth())
	assert.Equal(t, expHeight, rect.BoundingHeight())
}

// RectangleTest_providerPhp55RotateDimensions_manual ports the data provider:
//
//	public static function providerPhp55RotateDimensions(): mixed {
//	  // The dataset is stored in a .json file because it is very large and causes
//	  // problems for PHPCS.
//	  return json_decode(file_get_contents(__DIR__ . '/fixtures/RectangleTest.json'));
//	}
func RectangleTest_providerPhp55RotateDimensions_manual() []testkit.Case {
	// The dataset is stored in a .json file because it is very large and causes
	// problems for PHPCS. Copied verbatim from core/tests/.../Utility/fixtures/RectangleTest.json.
	raw, err := os.ReadFile("testdata/RectangleTest.json")
	if err != nil {
		panic(err)
	}
	var rows [][]float64
	if err := json.Unmarshal(raw, &rows); err != nil {
		panic(err)
	}
	cases := make([]testkit.Case, len(rows))
	for i, r := range rows {
		cases[i] = testkit.Case{Name: fmt.Sprintf("#%d", i), Args: testkit.Args{int64(r[0]), int64(r[1]), r[2], int64(r[3]), int64(r[4])}}
	}
	return cases
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Diff/Engine/HWLDFWordAccumulatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package engine_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// HWLDFWordAccumulatorTest_testGetLinesEmpty ports:
//
//	public function testGetLinesEmpty(): void {
//	  $acc = new HWLDFWordAccumulator();
//	  $this->assertEquals(['&#160;'], $acc->getLines());
//	}
func HWLDFWordAccumulatorTest_testGetLinesEmpty(t *testing.T) {
	testkit.TODO(t)
}

// HWLDFWordAccumulatorTest_testAddWords ports:
//
//	#[DataProvider('provideAddWords')]
//	public function testAddWords($expected, $words, $tag): void {
//	  $acc = new HWLDFWordAccumulator();
//	  $acc->addWords($words, $tag);
//	  $this->assertEquals($expected, $acc->getLines());
//	}
func HWLDFWordAccumulatorTest_testAddWords(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

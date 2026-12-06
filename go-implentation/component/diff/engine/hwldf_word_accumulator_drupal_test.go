// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Diff/Engine/HWLDFWordAccumulatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package engine_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/diff/engine"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// HWLDFWordAccumulatorTest_testGetLinesEmpty ports:
//
//	public function testGetLinesEmpty(): void {
//	  $acc = new HWLDFWordAccumulator();
//	  $this->assertEquals(['&#160;'], $acc->getLines());
//	}
func HWLDFWordAccumulatorTest_testGetLinesEmpty(t *testing.T) {
	acc := engine.NewWordAccumulator()
	assert.Equal(t, []string{"&#160;"}, acc.Lines())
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
	expected, words, tag := a.Strings(0), a.Strings(1), a.Str(2)
	acc := engine.NewWordAccumulator()
	acc.AddWords(words, tag)
	assert.Equal(t, expected, acc.Lines())
}

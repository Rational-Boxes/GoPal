// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Diff/DiffFormatterTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package diff_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/diff"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DiffFormatterTest_testDiff ports:
//
//	#[DataProvider('provideTestDiff')]
//	public function testDiff($expected, $from, $to): void {
//	  $diff = new Diff($from, $to);
//	  $formatter = new DiffFormatter();
//	  $output = $formatter->format($diff);
//	  $this->assertEquals($expected, $output);
//	}
func DiffFormatterTest_testDiff(t *testing.T, a testkit.Args) {
	expected, from, to := a.Str(0), a.Strings(1), a.Strings(2)
	d := diff.New(from, to)
	output := diff.Format(d)
	assert.Equal(t, expected, output)
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Diff/DiffOpOutputBuilderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package diff_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/diff"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// diffOps builds the expected ops from the provider's `new DiffOpXxx(…)` values.
func diffOps(t *testing.T, v any) []diff.Op {
	t.Helper()
	ops := []diff.Op{}
	for _, e := range testkit.ToList(v) {
		n, ok := e.(testkit.New)
		if !ok {
			t.Fatalf("expected op is %#v, want new DiffOpXxx(…)", e)
		}
		switch n.Class {
		case `Drupal\Component\Diff\Engine\DiffOpAdd`:
			ops = append(ops, diff.NewAdd(n.Args.Strings(0)))
		case `Drupal\Component\Diff\Engine\DiffOpCopy`:
			ops = append(ops, diff.NewCopy(n.Args.Strings(0)))
		case `Drupal\Component\Diff\Engine\DiffOpDelete`:
			ops = append(ops, diff.NewDelete(n.Args.Strings(0)))
		case `Drupal\Component\Diff\Engine\DiffOpChange`:
			ops = append(ops, diff.NewChange(n.Args.Strings(0), n.Args.Strings(1)))
		default:
			t.Fatalf("unknown op class %s", n.Class)
		}
	}
	return ops
}

func fixtureLines(t *testing.T, name string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(string(b), "\n")
}

// DiffOpOutputBuilderTest_testToOpsArray ports:
//
//	#[DataProvider('provideTestDiff')]
//	public function testToOpsArray(array $expected, array $from, array $to): void {
//	  $diffOpBuilder = new DiffOpOutputBuilder();
//	  $differ = new Differ($diffOpBuilder);
//	  $diff = $differ->diffToArray($from, $to);
//	  $this->assertEquals($expected, $diffOpBuilder->toOpsArray($diff));
//	}
func DiffOpOutputBuilderTest_testToOpsArray(t *testing.T, a testkit.Args) {
	expected, from, to := diffOps(t, a.Get(0, nil)), a.Strings(1), a.Strings(2)
	assert.Equal(t, expected, diff.Ops(from, to))
}

// DiffOpOutputBuilderTest_testGetDiff ports:
//
//	#[DataProvider('provideTestDiff')]
//	public function testGetDiff(array $expected, array $from, array $to): void {
//	  $differ = new Differ(new DiffOpOutputBuilder());
//	  $diff = $differ->diff($from, $to);
//	  $this->assertEquals($expected, unserialize($diff));
//	}
func DiffOpOutputBuilderTest_testGetDiff(t *testing.T, a testkit.Args) {
	testkit.Skip(t, "getDiff() returns the ops serialize()d to fit sebastian/diff's output-builder interface; Go returns the ops directly, which testToOpsArray covers.")
}

// DiffOpOutputBuilderTest_testDiffInfiniteLoop ports:
//
//	public function testDiffInfiniteLoop(): void {
//	  $from = explode("\n", file_get_contents(__DIR__ . '/Engine/fixtures/file1.txt'));
//	  $to = explode("\n", file_get_contents(__DIR__ . '/Engine/fixtures/file2.txt'));
//	  $diffOpBuilder = new DiffOpOutputBuilder();
//	  $differ = new Differ($diffOpBuilder);
//	  $diff = $differ->diffToArray($from, $to);
//	  $diffOps = $diffOpBuilder->toOpsArray($diff);
//	  $this->assertCount(4, $diffOps);
//	  $this->assertEquals($diffOps[0], new DiffOpAdd(['    - image.style.max_325x325']));
//	  $this->assertEquals($diffOps[1], new DiffOpCopy(['    - image.style.max_650x650']));
//	  $this->assertEquals($diffOps[2], new DiffOpChange(
//	    ['    - image.style.max_325x325'],
//	    ['_core:', '  default_config_hash: random_hash_string_here'],
//	  ));
//	  $this->assertEquals($diffOps[3], new DiffOpCopy(['fallback_image_style: max_325x325', '']));
//	}
func DiffOpOutputBuilderTest_testDiffInfiniteLoop(t *testing.T) {
	// adapt: fixtures copied to testdata/.
	from := fixtureLines(t, "file1.txt")
	to := fixtureLines(t, "file2.txt")
	diffOps := diff.Ops(from, to)
	if !assert.Len(t, 4, diffOps) {
		return
	}
	assert.Equal(t, diffOps[0], diff.NewAdd([]string{"    - image.style.max_325x325"}))
	assert.Equal(t, diffOps[1], diff.NewCopy([]string{"    - image.style.max_650x650"}))
	assert.Equal(t, diffOps[2], diff.NewChange(
		[]string{"    - image.style.max_325x325"},
		[]string{"_core:", "  default_config_hash: random_hash_string_here"},
	))
	assert.Equal(t, diffOps[3], diff.NewCopy([]string{"fallback_image_style: max_325x325", ""}))
}

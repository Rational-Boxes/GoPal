// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Diff/DiffOpOutputBuilderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package diff_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/SortArrayTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// SortArrayTest_testSortByWeightElement ports:
//
//	#[DataProvider('providerSortByWeightElement')]
//	public function testSortByWeightElement($a, $b, $expected): void {
//	  $result = SortArray::sortByWeightElement($a, $b);
//	  $this->assertBothNegativePositiveOrZero($expected, $result);
//	}
func SortArrayTest_testSortByWeightElement(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// SortArrayTest_testSortByWeightProperty ports:
//
//	#[DataProvider('providerSortByWeightProperty')]
//	public function testSortByWeightProperty($a, $b, $expected): void {
//	  $result = SortArray::sortByWeightProperty($a, $b);
//	  $this->assertBothNegativePositiveOrZero($expected, $result);
//	}
func SortArrayTest_testSortByWeightProperty(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// SortArrayTest_testSortByTitleElement ports:
//
//	#[DataProvider('providerSortByTitleElement')]
//	public function testSortByTitleElement($a, $b, $expected): void {
//	  $result = SortArray::sortByTitleElement($a, $b);
//	  $this->assertBothNegativePositiveOrZero($expected, $result);
//	}
func SortArrayTest_testSortByTitleElement(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// SortArrayTest_testSortByTitleProperty ports:
//
//	#[DataProvider('providerSortByTitleProperty')]
//	public function testSortByTitleProperty($a, $b, $expected): void {
//	  $result = SortArray::sortByTitleProperty($a, $b);
//	  $this->assertBothNegativePositiveOrZero($expected, $result);
//	}
func SortArrayTest_testSortByTitleProperty(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// SortArrayTest_testRecursiveSortByKey ports:
//
//	public function testRecursiveSortByKey(): void {
//	  // Indexed arrays are sorted already.
//	  $array = ['one', 'two', 'three'];
//	  SortArray::sortByKeyRecursive($array);
//	  $this->assertSame(['one', 'two', 'three'], $array);
//
//	  $array = [
//	    'one key' => ['one', 'two', 'three'],
//	    'another key' => [
//	      'b' => 'see',
//	      'a' => 'bee',
//	    ],
//	  ];
//	  SortArray::sortByKeyRecursive($array);
//	  $this->assertSame($array, [
//	    'another key' => ['a' => 'bee', 'b' => 'see'],
//	    'one key' => ['one', 'two', 'three'],
//	  ]);
//	}
func SortArrayTest_testRecursiveSortByKey(t *testing.T) {
	testkit.TODO(t)
}

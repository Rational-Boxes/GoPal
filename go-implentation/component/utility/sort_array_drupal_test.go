// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/SortArrayTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// assertBothNegativePositiveOrZero is SortArrayTest::assertBothNegativePositiveOrZero().
func assertBothNegativePositiveOrZero(t *testing.T, expected int64, result int) {
	t.Helper()
	message := fmt.Sprintf("Numbers should be both negative, both positive or both zero. Expected: %d, actual: %d", expected, result)
	switch {
	case expected > 0:
		assert.True(t, result > 0, message)
	case expected < 0:
		assert.True(t, result < 0, message)
	default:
		assert.Equal(t, 0, result, message)
	}
}

// SortArrayTest_testSortByWeightElement ports:
//
//	#[DataProvider('providerSortByWeightElement')]
//	public function testSortByWeightElement($a, $b, $expected): void {
//	  $result = SortArray::sortByWeightElement($a, $b);
//	  $this->assertBothNegativePositiveOrZero($expected, $result);
//	}
func SortArrayTest_testSortByWeightElement(t *testing.T, a testkit.Args) {
	result := utility.SortByWeightElement(testkit.ToArray(a.Get(0, nil)), testkit.ToArray(a.Get(1, nil)))
	assertBothNegativePositiveOrZero(t, a.Int(2), result)
}

// SortArrayTest_testSortByWeightProperty ports:
//
//	#[DataProvider('providerSortByWeightProperty')]
//	public function testSortByWeightProperty($a, $b, $expected): void {
//	  $result = SortArray::sortByWeightProperty($a, $b);
//	  $this->assertBothNegativePositiveOrZero($expected, $result);
//	}
func SortArrayTest_testSortByWeightProperty(t *testing.T, a testkit.Args) {
	result := utility.SortByWeightProperty(testkit.ToArray(a.Get(0, nil)), testkit.ToArray(a.Get(1, nil)))
	assertBothNegativePositiveOrZero(t, a.Int(2), result)
}

// SortArrayTest_testSortByTitleElement ports:
//
//	#[DataProvider('providerSortByTitleElement')]
//	public function testSortByTitleElement($a, $b, $expected): void {
//	  $result = SortArray::sortByTitleElement($a, $b);
//	  $this->assertBothNegativePositiveOrZero($expected, $result);
//	}
func SortArrayTest_testSortByTitleElement(t *testing.T, a testkit.Args) {
	result := utility.SortByTitleElement(testkit.ToArray(a.Get(0, nil)), testkit.ToArray(a.Get(1, nil)))
	assertBothNegativePositiveOrZero(t, a.Int(2), result)
}

// SortArrayTest_testSortByTitleProperty ports:
//
//	#[DataProvider('providerSortByTitleProperty')]
//	public function testSortByTitleProperty($a, $b, $expected): void {
//	  $result = SortArray::sortByTitleProperty($a, $b);
//	  $this->assertBothNegativePositiveOrZero($expected, $result);
//	}
func SortArrayTest_testSortByTitleProperty(t *testing.T, a testkit.Args) {
	result := utility.SortByTitleProperty(testkit.ToArray(a.Get(0, nil)), testkit.ToArray(a.Get(1, nil)))
	assertBothNegativePositiveOrZero(t, a.Int(2), result)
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
	// Indexed arrays are sorted already.
	array := phparray.List("one", "two", "three")
	utility.SortByKeyRecursive(array)
	assert.Same(t, phparray.List("one", "two", "three"), array)

	array = testkit.Parse(
		"one key", testkit.List{"one", "two", "three"},
		"another key", testkit.Map{{Key: "b", Value: "see"}, {Key: "a", Value: "bee"}},
	)
	utility.SortByKeyRecursive(array)
	assert.Same(t, array, testkit.Parse(
		"another key", testkit.Map{{Key: "a", Value: "bee"}, {Key: "b", Value: "see"}},
		"one key", testkit.List{"one", "two", "three"},
	))
}

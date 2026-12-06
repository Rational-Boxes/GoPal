// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/FilterArrayTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// FilterArrayTest_testRemoveEmptyStrings ports:
//
//	#[DataProvider('providerRemoveEmptyStrings')]
//	public function testRemoveEmptyStrings(array $values, array $expected): void {
//	  $this->assertEquals($expected, array_values(FilterArray::removeEmptyStrings($values)));
//	}
func FilterArrayTest_testRemoveEmptyStrings(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

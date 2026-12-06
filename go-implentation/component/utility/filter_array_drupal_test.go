// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/FilterArrayTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// stringable ports the anonymous \Stringable class in providerRemoveEmptyStrings().
type stringable struct{}

func (stringable) String() string { return "foo" }

// stringables replaces the provider's "new $stringable()" values.
func stringables(l testkit.List) testkit.List {
	out := make(testkit.List, len(l))
	for i, v := range l {
		if _, isPHP := v.(testkit.PHP); isPHP {
			v = stringable{}
		}
		out[i] = v
	}
	return out
}

// FilterArrayTest_testRemoveEmptyStrings ports:
//
//	#[DataProvider('providerRemoveEmptyStrings')]
//	public function testRemoveEmptyStrings(array $values, array $expected): void {
//	  $this->assertEquals($expected, array_values(FilterArray::removeEmptyStrings($values)));
//	}
func FilterArrayTest_testRemoveEmptyStrings(t *testing.T, a testkit.Args) {
	values, expected := stringables(a.List(0)), stringables(a.List(1))
	assert.Equal(t, []any(expected), utility.RemoveEmptyStrings(values))
}

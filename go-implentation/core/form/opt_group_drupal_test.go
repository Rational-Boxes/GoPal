// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/OptGroupTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// OptGroupTest_testFlattenOptions ports:
//
//	#[DataProvider('providerTestFlattenOptions')]
//	public function testFlattenOptions($options): void {
//	  $this->assertSame(['foo' => 'foo'], OptGroup::flattenOptions($options));
//	}
func OptGroupTest_testFlattenOptions(t *testing.T, a testkit.Args) {
	options := testkit.ToArray(a.Get(0, nil))
	assert.Same(t, phparray.Of("foo", "foo"), form.FlattenOptions(options))
}

// OptGroupTest_providerTestFlattenOptions_manual ports the data provider:
//
//	public static function providerTestFlattenOptions(): array {
//	  $object1 = new \stdClass();
//	  $object1->option = ['foo' => 'foo'];
//	  $object2 = new \stdClass();
//	  $object2->option = [['foo' => 'foo'], ['foo' => 'foo']];
//	  $object3 = new \stdClass();
//	  return [
//	    [['foo' => 'foo']],
//	    [[['foo' => 'foo']]],
//	    [[$object1]],
//	    [[$object2]],
//	    [[$object1, $object2]],
//	    [['foo' => $object3, $object1, ['foo' => 'foo']]],
//	  ];
//	}
func OptGroupTest_providerTestFlattenOptions_manual() []testkit.Case {
	// adapt: the \stdClass objects with an "option" property are *form.OptionObject.
	object1 := &form.OptionObject{Option: phparray.Of("foo", "foo")}
	object2 := &form.OptionObject{Option: phparray.List(phparray.Of("foo", "foo"), phparray.Of("foo", "foo"))}
	object3 := &form.OptionObject{}
	return []testkit.Case{
		{Name: "#0", Args: testkit.Args{testkit.Map{{Key: "foo", Value: "foo"}}}},
		{Name: "#1", Args: testkit.Args{testkit.List{testkit.Map{{Key: "foo", Value: "foo"}}}}},
		{Name: "#2", Args: testkit.Args{testkit.List{object1}}},
		{Name: "#3", Args: testkit.Args{testkit.List{object2}}},
		{Name: "#4", Args: testkit.Args{testkit.List{object1, object2}}},
		{Name: "#5", Args: testkit.Args{testkit.Map{{Key: "foo", Value: object3}, {Key: int64(0), Value: object1}, {Key: int64(1), Value: testkit.Map{{Key: "foo", Value: "foo"}}}}}},
	}
}

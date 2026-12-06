// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/OptGroupTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// OptGroupTest_testFlattenOptions ports:
//
//	#[DataProvider('providerTestFlattenOptions')]
//	public function testFlattenOptions($options): void {
//	  $this->assertSame(['foo' => 'foo'], OptGroup::flattenOptions($options));
//	}
func OptGroupTest_testFlattenOptions(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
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
	return nil // not translated yet: the test fails until this returns cases
}

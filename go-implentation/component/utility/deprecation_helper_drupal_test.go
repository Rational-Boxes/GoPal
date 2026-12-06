// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/DeprecationHelperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// DeprecationHelperTest_testDeprecationHelper ports:
//
//	#[DataProvider('deprecatedHelperTestCases')]
//	public function testDeprecationHelper(string $currentVersion, array $tests): void {
//	  foreach ($tests as $deprecatedVersion => $expectedCallable) {
//	    $result = DeprecationHelper::backwardsCompatibleCall(
//	      $currentVersion,
//	      $deprecatedVersion,
//	      fn(): string => 'current',
//	      fn(): string => 'deprecated',
//	    );
//	    $this->assertEquals($expectedCallable, $result, "Change introduced in $deprecatedVersion should return $expectedCallable for core version $currentVersion");
//	  }
//	}
func DeprecationHelperTest_testDeprecationHelper(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/DatabaseDriverListTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// DatabaseDriverListTest_testGet ports:
//
//	#[DataProvider('providerDatabaseDrivers')]
//	public function testGet(string $driverName, string $moduleName, string $driverExtensionName): void {
//	  $driverExtension = Database::getDriverList()->includeTestDrivers(TRUE)->get($driverExtensionName);
//	  $this->assertSame($driverExtensionName, $driverExtension->getName());
//	  $this->assertSame($moduleName, $driverExtension->getModule()->getName());
//	  $this->assertSame($driverName, $driverExtension->getDriverName());
//	}
func DatabaseDriverListTest_testGet(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

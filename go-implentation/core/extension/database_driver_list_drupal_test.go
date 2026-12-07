// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/DatabaseDriverListTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"context"
	"os"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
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
//
// Database::getDriverList() without a container is a DatabaseDriverList of DRUPAL_ROOT, the
// Drupal checkout.
func DatabaseDriverListTest_testGet(t *testing.T, a testkit.Args) {
	driverName, moduleName, driverExtensionName := a[0].(string), a[1].(string), a[2].(string)
	include := true
	list := extension.NewDatabaseDriverList(os.DirFS(testkit.DrupalRoot(t)), "database_driver", extension.DiscoveryOptions{})
	driverExtension, err := list.IncludeTestDrivers(&include).Get(context.Background(), driverExtensionName)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, driverExtensionName, driverExtension.Name())
	assert.Same(t, moduleName, driverExtension.Module().Name())
	assert.Same(t, driverName, driverExtension.DriverName())
}

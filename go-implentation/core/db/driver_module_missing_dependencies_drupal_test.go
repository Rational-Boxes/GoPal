// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Database/DriverModuleMissingDependenciesTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package db_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DriverModuleMissingDependenciesTest_testDetermineDriversAutoloadingFailingOnMissingDependency ports:
//
//	public function testDetermineDriversAutoloadingFailingOnMissingDependency(): void {
//	  $root = realpath(dirname(__FILE__) . '/fixtures');
//
//	  // Mock the container so we don't need to mock drupal_valid_test_ua().
//	  // @see \Drupal\Core\Extension\ExtensionDiscovery::scan()
//	  $container = $this->createMock(ContainerInterface::class);
//	  $container->expects($this->any())
//	    ->method('has')
//	    ->with('kernel')
//	    ->willReturn(TRUE);
//	  $container->expects($this->any())
//	    ->method('getParameter')
//	    ->with()
//	    ->willReturnMap([
//	        ['install_profile', ''],
//	        ['site.path', ''],
//	    ]);
//	  $container->expects($this->any())
//	    ->method('get')
//	    ->with('extension.list.database_driver')
//	    ->willReturn(new DatabaseDriverList($root, 'database_driver', new NullBackend('database_driver')));
//	  \Drupal::setContainer($container);
//
//	  $this->expectException(UnknownExtensionException::class);
//	  $this->expectExceptionMessage("The database_driver a_really_missing_module\dependent_driver does not exist.");
//	  $container->get('extension.list.database_driver')
//	    ->includeTestDrivers(TRUE)
//	    ->get('a_really_missing_module\\dependent_driver')
//	    ->getAutoloadInfo();
//	}
func DriverModuleMissingDependenciesTest_testDetermineDriversAutoloadingFailingOnMissingDependency(t *testing.T) {
	// adapt: Gopal's drivers are compiled in, so there is no module whose driver depends on
	// a missing module to discover; what the test shows remains: such a driver is not in
	// the list, and getting it is UnknownExtensionException.
	_, err := db.GetDatabaseDriver(`a_really_missing_module\dependent_driver`)
	if assert.ErrorIs(t, err, db.ErrUnknownDriver) {
		assert.Same(t, `The database_driver a_really_missing_module\dependent_driver does not exist.`, err.Error())
	}
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Database/UrlConversionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package db_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// registerTestDrivers is $include_test_drivers = TRUE: the driver_test module's
// DriverTestMysql and DriverTestPgsql and the dummydb module's driver, which extend the
// core drivers' URL handling.
func registerTestDrivers(t *testing.T) {
	db.RegisterURLDriver("driver_test", "DriverTestMysql", db.GenericURLDriver{})
	db.RegisterURLDriver("driver_test", "DriverTestPgsql", db.GenericURLDriver{})
	db.RegisterURLDriver("dummydb", "dummydb", db.GenericURLDriver{})
	t.Cleanup(func() {
		db.UnregisterURLDriver("DriverTestMysql")
		db.UnregisterURLDriver("DriverTestPgsql")
		db.UnregisterURLDriver("dummydb")
	})
}

// connectionOptions is a provider's connection array without Drupal's class-loading keys
// (namespace, autoload, dependencies), which Gopal's compiled-in drivers do not have.
func connectionOptions(m testkit.Map) *phparray.Array {
	out := phparray.New()
	for _, p := range m {
		switch p.Key {
		case "namespace", "autoload", "dependencies":
			continue
		}
		out.Set(p.Key, p.Value)
	}
	return out
}

// UrlConversionTest_testDbUrlToConnectionConversion ports:
//
//	#[DataProvider('providerConvertDbUrlToConnectionInfo')]
//	public function testDbUrlToConnectionConversion($url, $database_array, $include_test_drivers): void {
//	  $result = Database::convertDbUrlToConnectionInfo($url, $include_test_drivers);
//	  $this->assertEquals($database_array, $result);
//	}
func UrlConversionTest_testDbUrlToConnectionConversion(t *testing.T, a testkit.Args) {
	// adapt: Drupal's namespace, autoload and dependencies keys are left out.
	if a.Bool(2) {
		registerTestDrivers(t)
	}
	result, err := db.ConvertDbURLToConnectionInfo(a.Str(0))
	if assert.NoError(t, err) {
		assert.True(t, connectionOptions(a.Map(1)).Equal(result), result)
	}
}

// UrlConversionTest_testGetInvalidArgumentExceptionInUrlConversion ports:
//
//	#[DataProvider('providerInvalidArgumentsUrlConversion')]
//	public function testGetInvalidArgumentExceptionInUrlConversion($url, $expected_exception_message): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage($expected_exception_message);
//	  Database::convertDbUrlToConnectionInfo($url);
//	}
func UrlConversionTest_testGetInvalidArgumentExceptionInUrlConversion(t *testing.T, a testkit.Args) {
	_, err := db.ConvertDbURLToConnectionInfo(a.Str(0))
	if assert.ErrorIs(t, err, db.ErrInvalidArgument) {
		assert.Contains(t, a.Str(1), err.Error())
	}
}

// UrlConversionTest_testNoModuleSpecifiedDefaultsToDriverName ports:
//
//	public function testNoModuleSpecifiedDefaultsToDriverName(): void {
//	  $url = 'dummydb://test_user:test_pass@test_host/test_database';
//	  $connection_info = Database::convertDbUrlToConnectionInfo($url, TRUE);
//	  $expected = [
//	    'driver' => 'dummydb',
//	    'username' => 'test_user',
//	    'password' => 'test_pass',
//	    'host' => 'test_host',
//	    'database' => 'test_database',
//	    'namespace' => 'Drupal\dummydb\Driver\Database\dummydb',
//	    'autoload' => 'core/modules/system/tests/modules/dummydb/src/Driver/Database/dummydb/',
//	    'dependencies' => [
//	      'mysql' => [
//	        'namespace' => 'Drupal\mysql',
//	        'autoload' => 'core/modules/mysql/src/',
//	      ],
//	    ],
//	  ];
//	  $this->assertSame($expected, $connection_info);
//	}
func UrlConversionTest_testNoModuleSpecifiedDefaultsToDriverName(t *testing.T) {
	registerTestDrivers(t)
	info, err := db.ConvertDbURLToConnectionInfo("dummydb://test_user:test_pass@test_host/test_database")
	assert.NoError(t, err)
	expected := phparray.Of(
		"driver", "dummydb",
		"username", "test_user",
		"password", "test_pass",
		"host", "test_host",
		"database", "test_database",
	)
	assert.Same(t, expected, info)
}

// UrlConversionTest_testGetConnectionInfoAsUrl ports:
//
//	#[DataProvider('providerGetConnectionInfoAsUrl')]
//	public function testGetConnectionInfoAsUrl(array $info, $expected_url): void {
//	  Database::addConnectionInfo('default', 'default', $info);
//	  $url = Database::getConnectionInfoAsUrl();
//	  $this->assertEquals($expected_url, $url);
//	}
func UrlConversionTest_testGetConnectionInfoAsUrl(t *testing.T, a testkit.Args) {
	// adapt: the connection options are passed in, not registered with
	// Database::addConnectionInfo(); the module comes from the driver's registration.
	registerTestDrivers(t)
	url, err := db.ConnectionInfoAsURL(connectionOptions(a.Map(0)))
	assert.NoError(t, err)
	assert.Equal(t, a.Str(1), url)
}

// UrlConversionTest_testGetInvalidArgumentGetConnectionInfoAsUrl ports:
//
//	#[DataProvider('providerInvalidArgumentGetConnectionInfoAsUrl')]
//	public function testGetInvalidArgumentGetConnectionInfoAsUrl(array $connection_options, $expected_exception_message): void {
//	  Database::addConnectionInfo('default', 'default', $connection_options);
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage($expected_exception_message);
//	  Database::getConnectionInfoAsUrl();
//	}
func UrlConversionTest_testGetInvalidArgumentGetConnectionInfoAsUrl(t *testing.T, a testkit.Args) {
	_, err := db.ConnectionInfoAsURL(connectionOptions(a.Map(0)))
	if assert.ErrorIs(t, err, db.ErrInvalidArgument) {
		assert.Contains(t, a.Str(1), err.Error())
	}
}

// UrlConversionTest_testDriverModuleDoesNotExist ports:
//
//	public function testDriverModuleDoesNotExist(): void {
//	  $url = 'foo_bar_mysql://test_user:test_pass@test_host:3306/test_database?module=foo_bar';
//	  $this->expectException(UnknownExtensionException::class);
//	  $this->expectExceptionMessage("The database_driver Drupal\\foo_bar\\Driver\\Database\\foo_bar_mysql does not exist.");
//	  Database::convertDbUrlToConnectionInfo($url, TRUE);
//	}
func UrlConversionTest_testDriverModuleDoesNotExist(t *testing.T) {
	registerTestDrivers(t)
	_, err := db.ConvertDbURLToConnectionInfo("foo_bar_mysql://test_user:test_pass@test_host:3306/test_database?module=foo_bar")
	if assert.ErrorIs(t, err, db.ErrUnknownDriver) {
		assert.Contains(t, `The database_driver Drupal\foo_bar\Driver\Database\foo_bar_mysql does not exist.`, err.Error())
	}
}

// UrlConversionTest_testModuleDriverDoesNotExist ports:
//
//	public function testModuleDriverDoesNotExist(): void {
//	  $url = 'driver_test_mysql://test_user:test_pass@test_host:3306/test_database?module=driver_test';
//	  $this->expectException(UnknownExtensionException::class);
//	  $this->expectExceptionMessage("The database_driver Drupal\\driver_test\\Driver\\Database\\driver_test_mysql does not exist.");
//	  Database::convertDbUrlToConnectionInfo($url, TRUE);
//	}
func UrlConversionTest_testModuleDriverDoesNotExist(t *testing.T) {
	registerTestDrivers(t)
	_, err := db.ConvertDbURLToConnectionInfo("driver_test_mysql://test_user:test_pass@test_host:3306/test_database?module=driver_test")
	if assert.ErrorIs(t, err, db.ErrUnknownDriver) {
		assert.Contains(t, `The database_driver Drupal\driver_test\Driver\Database\driver_test_mysql does not exist.`, err.Error())
	}
}

// UrlConversionTest_testDeprecationOfRootParameter ports:
//
//	#[IgnoreDeprecations]
//	public function testDeprecationOfRootParameter(): void {
//	  $this->expectUserDeprecationMessage('Passing a string $root value to Drupal\\Core\\Database\\Database::convertDbUrlToConnectionInfo() is deprecated in drupal:11.3.0 and will be removed in drupal:12.0.0. There is no replacement. See https://www.drupal.org/node/3511287');
//	  Database::convertDbUrlToConnectionInfo('sqlite://localhost/test_database', $this->root, TRUE);
//	}
func UrlConversionTest_testDeprecationOfRootParameter(t *testing.T) {
	// replace: the deprecated $root argument does not exist in Go, so there is nothing to
	// deprecate; the call without it works.
	info, err := db.ConvertDbURLToConnectionInfo("sqlite://localhost/test_database")
	assert.NoError(t, err)
	assert.Same(t, phparray.Of("driver", "sqlite", "host", "localhost", "database", "test_database"), info)
}

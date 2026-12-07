// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/ConnectionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"reflect"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ConnectionTest_testConnectionRouting ports:
//
//	public function testConnectionRouting(): void {
//	  // Clone the primary credentials to a replica connection.
//	  // Note this will result in two independent connection objects that happen
//	  // to point to the same place.
//	  $connection_info = Database::getConnectionInfo('default');
//	  Database::addConnectionInfo('default', 'replica', $connection_info['default']);
//
//	  $db1 = Database::getConnection('default', 'default');
//	  $db2 = Database::getConnection('replica', 'default');
//
//	  $this->assertNotNull($db1, 'default connection is a real connection object.');
//	  $this->assertNotNull($db2, 'replica connection is a real connection object.');
//	  $this->assertNotSame($db1, $db2, 'Each target refers to a different connection.');
//
//	  // Try to open those targets another time, that should return the same
//	  // objects.
//	  $db1b = Database::getConnection('default', 'default');
//	  $db2b = Database::getConnection('replica', 'default');
//	  $this->assertSame($db1, $db1b, 'A second call to getConnection() returns the same object.');
//	  $this->assertSame($db2, $db2b, 'A second call to getConnection() returns the same object.');
//
//	  // Try to open an unknown target.
//	  $unknown_target = $this->randomMachineName();
//	  $db3 = Database::getConnection($unknown_target, 'default');
//	  $this->assertNotNull($db3, 'Opening an unknown target returns a real connection object.');
//	  $this->assertSame($db1, $db3, 'An unknown target opens the default connection.');
//
//	  // Try to open that unknown target another time, that should return the same
//	  // object.
//	  $db3b = Database::getConnection($unknown_target, 'default');
//	  $this->assertSame($db3, $db3b, 'A second call to getConnection() returns the same object.');
//	}
func ConnectionTest_testConnectionRouting(t *testing.T) {
	// Clone the primary credentials to a replica connection.
	// Note this will result in two independent connection objects that happen
	// to point to the same place.
	connectionInfo := database.GetConnectionInfo("default")
	database.AddConnectionInfo("default", "replica", connectionInfo.Value("default").(*phparray.Array))
	db1 := must(database.GetConnection(ctx, "default", "default"))
	db2 := must(database.GetConnection(ctx, "replica", "default"))
	assert.True(t, db1 != nil, "default connection is a real connection object.")
	assert.True(t, db2 != nil, "replica connection is a real connection object.")
	assert.True(t, db1 != db2, "Each target refers to a different connection.")
	// Try to open those targets another time, that should return the same
	// objects.
	db1b := must(database.GetConnection(ctx, "default", "default"))
	db2b := must(database.GetConnection(ctx, "replica", "default"))
	assert.True(t, db1 == db1b, "A second call to getConnection() returns the same object.")
	assert.True(t, db2 == db2b, "A second call to getConnection() returns the same object.")
	// Try to open an unknown target.
	unknownTarget := testkit.RandomMachineName(t, 8)
	db3 := must(database.GetConnection(ctx, unknownTarget, "default"))
	assert.True(t, db3 != nil, "Opening an unknown target returns a real connection object.")
	assert.True(t, db1 == db3, "An unknown target opens the default connection.")
	// Try to open that unknown target another time, that should return the same
	// object.
	db3b := must(database.GetConnection(ctx, unknownTarget, "default"))
	assert.True(t, db3 == db3b, "A second call to getConnection() returns the same object.")
}

// ConnectionTest_testConnectionRoutingOverride ports:
//
//	public function testConnectionRoutingOverride(): void {
//	  // Clone the primary credentials to a replica connection.
//	  // Note this will result in two independent connection objects that happen
//	  // to point to the same place.
//	  $connection_info = Database::getConnectionInfo('default');
//	  Database::addConnectionInfo('default', 'replica', $connection_info['default']);
//
//	  Database::ignoreTarget('default', 'replica');
//
//	  $db1 = Database::getConnection('default', 'default');
//	  $db2 = Database::getConnection('replica', 'default');
//
//	  $this->assertSame($db1, $db2, 'Both targets refer to the same connection.');
//	}
func ConnectionTest_testConnectionRoutingOverride(t *testing.T) {
	// Clone the primary credentials to a replica connection.
	// Note this will result in two independent connection objects that happen
	// to point to the same place.
	connectionInfo := database.GetConnectionInfo("default")
	database.AddConnectionInfo("default", "replica", connectionInfo.Value("default").(*phparray.Array))
	database.IgnoreTarget("default", "replica")
	db1 := must(database.GetConnection(ctx, "default", "default"))
	db2 := must(database.GetConnection(ctx, "replica", "default"))
	assert.True(t, db1 == db2, "Both targets refer to the same connection.")
}

// ConnectionTest_testConnectionClosing ports:
//
//	public function testConnectionClosing(): void {
//	  // Open the default target so we have an object to compare.
//	  $db1 = Database::getConnection('default', 'default');
//
//	  // Try to close the default connection, then open a new one.
//	  Database::closeConnection('default', 'default');
//	  $db2 = Database::getConnection('default', 'default');
//
//	  // Opening a connection after closing it should yield an object different
//	  // than the original.
//	  $this->assertNotSame($db1, $db2, 'Opening the default connection after it is closed returns a new object.');
//	}
func ConnectionTest_testConnectionClosing(t *testing.T) {
	// Open the default target so we have an object to compare.
	db1 := must(database.GetConnection(ctx, "default", "default"))
	// Try to close the default connection, then open a new one.
	database.CloseConnection("default", "default")
	db2 := must(database.GetConnection(ctx, "default", "default"))
	// Opening a connection after closing it should yield an object different
	// than the original.
	assert.True(t, db1 != db2, "Opening the default connection after it is closed returns a new object.")
}

// ConnectionTest_testConnectionOptions ports:
//
//	public function testConnectionOptions(): void {
//	  $connection_info = Database::getConnectionInfo('default');
//
//	  // Be sure we're connected to the default database.
//	  $db = Database::getConnection('default', 'default');
//	  $connectionOptions = $db->getConnectionOptions();
//
//	  // In the MySQL driver, the port can be different, so check individual
//	  // options.
//	  $this->assertEquals($connection_info['default']['driver'], $connectionOptions['driver'], 'The default connection info driver matches the current connection options driver.');
//	  $this->assertEquals($connection_info['default']['database'], $connectionOptions['database'], 'The default connection info database matches the current connection options database.');
//
//	  // Set up identical replica and confirm connection options are identical.
//	  Database::addConnectionInfo('default', 'replica', $connection_info['default']);
//	  $db2 = Database::getConnection('replica', 'default');
//	  $connectionOptions2 = $db2->getConnectionOptions();
//
//	  // Get a fresh copy of the default connection options.
//	  $connectionOptions = $db->getConnectionOptions();
//	  $this->assertSame($connectionOptions2, $connectionOptions, 'The default and replica connection options are identical.');
//
//	  // Set up a new connection with different connection info.
//	  $test = $connection_info['default'];
//	  $test['database'] .= 'test';
//	  Database::addConnectionInfo('test', 'default', $test);
//	  $connection_info = Database::getConnectionInfo('test');
//
//	  // Get a fresh copy of the default connection options.
//	  $connectionOptions = $db->getConnectionOptions();
//	  $this->assertNotEquals($connection_info['default']['database'], $connectionOptions['database'], 'The test connection info database does not match the current connection options database.');
//	}
func ConnectionTest_testConnectionOptions(t *testing.T) {
	connectionInfo := database.GetConnectionInfo("default")
	defaultInfo := connectionInfo.Value("default").(*phparray.Array)
	// Be sure we're connected to the default database.
	db1 := must(database.GetConnection(ctx, "default", "default"))
	connectionOptions := db1.ConnectionOptions()
	// In the MySQL driver, the port can be different, so check individual
	// options.
	assertEquals(t, defaultInfo.Value("driver"), connectionOptions.Value("driver"), "The default connection info driver matches the current connection options driver.")
	assertEquals(t, defaultInfo.Value("database"), connectionOptions.Value("database"), "The default connection info database matches the current connection options database.")
	// Set up identical replica and confirm connection options are identical.
	database.AddConnectionInfo("default", "replica", defaultInfo)
	db2 := must(database.GetConnection(ctx, "replica", "default"))
	connectionOptions2 := db2.ConnectionOptions()
	// Get a fresh copy of the default connection options.
	connectionOptions = db1.ConnectionOptions()
	assert.Same(t, connectionOptions2, connectionOptions, "The default and replica connection options are identical.")
	// Set up a new connection with different connection info.
	test := defaultInfo.Copy()
	test.Set("database", phparray.ScalarString(test.Value("database"))+"test")
	database.AddConnectionInfo("test", "default", test)
	connectionInfo = database.GetConnectionInfo("test")
	// Get a fresh copy of the default connection options.
	connectionOptions = db1.ConnectionOptions()
	assert.False(t, phparray.LooseEqual(connectionInfo.Value("default").(*phparray.Array).Value("database"), connectionOptions.Value("database")), "The test connection info database does not match the current connection options database.")
}

// ConnectionTest_testPerTablePrefixOption ports:
//
//	public function testPerTablePrefixOption(): void {
//	  $connection_info = Database::getConnectionInfo('default');
//	  $new_connection_info = $connection_info['default'];
//	  $new_connection_info['prefix'] = [
//	    'default' => $connection_info['default']['prefix'],
//	    'test_table' => $connection_info['default']['prefix'] . '_bar',
//	  ];
//	  Database::addConnectionInfo('default', 'foo', $new_connection_info);
//	  $this->expectException(\AssertionError::class);
//	  Database::getConnection('foo', 'default');
//	}
func ConnectionTest_testPerTablePrefixOption(t *testing.T) {
	connectionInfo := database.GetConnectionInfo("default")
	newConnectionInfo := connectionInfo.Value("default").(*phparray.Array).Copy()
	newConnectionInfo.Set("prefix", arr(
		"default", newConnectionInfo.Value("prefix"),
		"test_table", phparray.ScalarString(newConnectionInfo.Value("prefix"))+"_bar",
	))
	database.AddConnectionInfo("default", "foo", newConnectionInfo)
	// adapt: \AssertionError is the ErrAssertion sentinel.
	_, err := database.GetConnection(ctx, "foo", "default")
	assert.ErrorIs(t, err, db.ErrAssertion)
}

// ConnectionTest_testPrefixArrayOption ports:
//
//	public function testPrefixArrayOption(): void {
//	  $connection_info = Database::getConnectionInfo('default');
//	  $new_connection_info = $connection_info['default'];
//	  $new_connection_info['prefix'] = [
//	    'default' => $connection_info['default']['prefix'],
//	  ];
//	  Database::addConnectionInfo('default', 'foo', $new_connection_info);
//	  $this->expectException(\AssertionError::class);
//	  Database::getConnection('foo', 'default');
//	}
func ConnectionTest_testPrefixArrayOption(t *testing.T) {
	connectionInfo := database.GetConnectionInfo("default")
	newConnectionInfo := connectionInfo.Value("default").(*phparray.Array).Copy()
	newConnectionInfo.Set("prefix", arr(
		"default", newConnectionInfo.Value("prefix"),
	))
	database.AddConnectionInfo("default", "foo", newConnectionInfo)
	// adapt: \AssertionError is the ErrAssertion sentinel.
	_, err := database.GetConnection(ctx, "foo", "default")
	assert.ErrorIs(t, err, db.ErrAssertion)
}

// ConnectionTest_testMultipleStatementsQuery ports:
//
//	public function testMultipleStatementsQuery(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  Database::getConnection('default', 'default')->query('SELECT * FROM {test}; SELECT * FROM {test_people}');
//	}
func ConnectionTest_testMultipleStatementsQuery(t *testing.T) {
	_, err := must(database.GetConnection(ctx, "default", "default")).Query(ctx, "SELECT * FROM {test}; SELECT * FROM {test_people}", nil, nil)
	assert.ErrorIs(t, err, db.ErrInvalidArgument)
}

// ConnectionTest_testMultipleStatements ports:
//
//	public function testMultipleStatements(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  Database::getConnection('default', 'default')->prepareStatement('SELECT * FROM {test}; SELECT * FROM {test_people}', []);
//	}
func ConnectionTest_testMultipleStatements(t *testing.T) {
	_, err := must(database.GetConnection(ctx, "default", "default")).PrepareStatement(ctx, "SELECT * FROM {test}; SELECT * FROM {test_people}", db.QueryOptions{}, false)
	assert.ErrorIs(t, err, db.ErrInvalidArgument)
}

// ConnectionTest_testCondition ports:
//
//	public function testCondition(): void {
//	  $connection = Database::getConnection('default', 'default');
//	  $namespace = (new \ReflectionObject($connection))->getNamespaceName() . "\\Condition";
//	  if (!class_exists($namespace)) {
//	    $namespace = Condition::class;
//	  }
//	  $condition = $connection->condition('AND');
//	  $this->assertSame($namespace, get_class($condition));
//	}
func ConnectionTest_testCondition(t *testing.T) {
	connection := must(database.GetConnection(ctx, "default", "default"))
	// adapt: pgsql has no Condition class of its own (Go drivers customise conditions
	// through MapConditionOperator), so the condition is core's Condition, as in PHP.
	condition := connection.Condition("AND")
	assert.Same(t, reflect.TypeFor[*db.Condition](), reflect.TypeOf(condition))
}

// ConnectionTest_testHasJson ports:
//
//	public function testHasJson(): void {
//	  $this->assertTrue($this->connection->hasJson());
//	}
func ConnectionTest_testHasJson(t *testing.T) {
	assert.True(t, connection.HasJSON(ctx))
}

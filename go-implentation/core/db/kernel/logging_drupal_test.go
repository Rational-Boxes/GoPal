// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/LoggingTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// LoggingTest_testEnableLogging ports:
//
//	public function testEnableLogging(): void {
//	  Database::startLog('testing');
//
//	  $start = microtime(TRUE);
//	  $this->connection->query('SELECT [name] FROM {test} WHERE [age] > :age', [':age' => 25])->fetchCol();
//	  $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Ringo'])->fetchCol();
//
//	  // Trigger a call that does not have file in the backtrace.
//	  call_user_func_array(
//	    [Database::getConnection(), 'query'],
//	    ['SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Ringo']]
//	  )->fetchCol();
//
//	  $queries = Database::getLog('testing', 'default');
//
//	  $this->assertCount(3, $queries, 'Correct number of queries recorded.');
//
//	  foreach ($queries as $query) {
//	    $this->assertEquals(__FUNCTION__, $query['caller']['function'], 'Correct function in query log.');
//	    $this->assertIsFloat($query['start']);
//	    $this->assertGreaterThanOrEqual($start, $query['start']);
//	  }
//	}
func LoggingTest_testEnableLogging(t *testing.T) {
	must(database.StartLog("testing", "default"))
	start := float64(time.Now().UnixNano()) / 1e9
	must(must(connection.Query(ctx, "SELECT [name] FROM {test} WHERE [age] > :age", arr(":age", int64(25)), nil)).FetchCol(0))
	must(must(connection.Query(ctx, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Ringo"), nil)).FetchCol(0))
	// Trigger a call that does not have file in the backtrace.
	// adapt: Go has no call_user_func_array(); the method expression is the nearest dynamic
	// call, and adds no frame of its own.
	call := (*db.Connection).Query
	must(must(call(must(database.GetConnection(ctx, "default", "")), ctx, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Ringo"), nil)).FetchCol(0))
	queries := database.GetLog("testing", "default")
	assert.Len(t, 3, queries, "Correct number of queries recorded.")
	for _, query := range queries {
		// adapt: __FUNCTION__ is the Go function the PHP method became.
		assertEquals(t, "LoggingTest_testEnableLogging", query.Caller.Function, "Correct function in query log.")
		assert.True(t, query.Start >= start)
	}
}

// LoggingTest_testEnableMultiLogging ports:
//
//	public function testEnableMultiLogging(): void {
//	  Database::startLog('testing1');
//
//	  $this->connection->query('SELECT [name] FROM {test} WHERE [age] > :age', [':age' => 25])->fetchCol();
//
//	  Database::startLog('testing2');
//
//	  $this->connection->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Ringo'])->fetchCol();
//
//	  $queries1 = Database::getLog('testing1');
//	  $queries2 = Database::getLog('testing2');
//
//	  $this->assertCount(2, $queries1, 'Correct number of queries recorded for log 1.');
//	  $this->assertCount(1, $queries2, 'Correct number of queries recorded for log 2.');
//	}
func LoggingTest_testEnableMultiLogging(t *testing.T) {
	must(database.StartLog("testing1", "default"))
	must(query(t, "SELECT [name] FROM {test} WHERE [age] > :age", arr(":age", int64(25))).FetchCol(0))
	must(database.StartLog("testing2", "default"))
	must(query(t, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Ringo")).FetchCol(0))
	queries1 := database.GetLog("testing1", "default")
	queries2 := database.GetLog("testing2", "default")
	assert.Len(t, 2, queries1, "Correct number of queries recorded for log 1.")
	assert.Len(t, 1, queries2, "Correct number of queries recorded for log 2.")
}

// LoggingTest_testEnableTargetLogging ports:
//
//	public function testEnableTargetLogging(): void {
//	  // Clone the primary credentials to a replica connection and to another fake
//	  // connection.
//	  $connection_info = Database::getConnectionInfo('default');
//	  Database::addConnectionInfo('default', 'replica', $connection_info['default']);
//
//	  Database::startLog('testing1');
//
//	  $this->connection->query('SELECT [name] FROM {test} WHERE [age] > :age', [':age' => 25])->fetchCol();
//
//	  Database::getConnection('replica')->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Ringo'])->fetchCol();
//
//	  $queries1 = Database::getLog('testing1');
//
//	  $this->assertCount(2, $queries1, 'Recorded queries from all targets.');
//	  $this->assertEquals('default', $queries1[0]['target'], 'First query used default target.');
//	  $this->assertEquals('replica', $queries1[1]['target'], 'Second query used replica target.');
//	}
func LoggingTest_testEnableTargetLogging(t *testing.T) {
	// Clone the primary credentials to a replica connection and to another fake
	// connection.
	connectionInfo := database.GetConnectionInfo("default")
	database.AddConnectionInfo("default", "replica", connectionInfo.Value("default").(*phparray.Array))
	must(database.StartLog("testing1", "default"))
	must(query(t, "SELECT [name] FROM {test} WHERE [age] > :age", arr(":age", int64(25))).FetchCol(0))
	must(must(must(database.GetConnection(ctx, "replica", "")).Query(ctx, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Ringo"), nil)).FetchCol(0))
	queries1 := database.GetLog("testing1", "default")
	if !assert.Len(t, 2, queries1, "Recorded queries from all targets.") {
		return
	}
	assertEquals(t, "default", queries1[0].Target, "First query used default target.")
	assertEquals(t, "replica", queries1[1].Target, "Second query used replica target.")
}

// LoggingTest_testEnableTargetLoggingNoTarget ports:
//
//	public function testEnableTargetLoggingNoTarget(): void {
//	  Database::startLog('testing1');
//
//	  $this->connection->query('SELECT [name] FROM {test} WHERE [age] > :age', [':age' => 25])->fetchCol();
//
//	  // We use "fake" here as a target because any non-existent target will do.
//	  // However, because all of the tests in this class share a single page
//	  // request there is likely to be a target of "replica" from one of the other
//	  // unit tests, so we use a target here that we know with absolute certainty
//	  // does not exist.
//	  Database::getConnection('fake')->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Ringo'])->fetchCol();
//
//	  $queries1 = Database::getLog('testing1');
//
//	  $this->assertCount(2, $queries1, 'Recorded queries from all targets.');
//	  $this->assertEquals('default', $queries1[0]['target'], 'First query used default target.');
//	  $this->assertEquals('default', $queries1[1]['target'], 'Second query used default target as fallback.');
//	}
func LoggingTest_testEnableTargetLoggingNoTarget(t *testing.T) {
	must(database.StartLog("testing1", "default"))
	must(query(t, "SELECT [name] FROM {test} WHERE [age] > :age", arr(":age", int64(25))).FetchCol(0))
	// We use "fake" here as a target because any non-existent target will do.
	// However, because all of the tests in this class share a single page
	// request there is likely to be a target of "replica" from one of the other
	// unit tests, so we use a target here that we know with absolute certainty
	// does not exist.
	must(must(must(database.GetConnection(ctx, "fake", "")).Query(ctx, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Ringo"), nil)).FetchCol(0))
	queries1 := database.GetLog("testing1", "default")
	if !assert.Len(t, 2, queries1, "Recorded queries from all targets.") {
		return
	}
	assertEquals(t, "default", queries1[0].Target, "First query used default target.")
	assertEquals(t, "default", queries1[1].Target, "Second query used default target as fallback.")
}

// LoggingTest_testEnableMultiConnectionLogging ports:
//
//	public function testEnableMultiConnectionLogging(): void {
//	  // Clone the primary credentials to a fake connection.
//	  // That both connections point to the same physical database is irrelevant.
//	  $connection_info = Database::getConnectionInfo('default');
//	  Database::addConnectionInfo('test2', 'default', $connection_info['default']);
//
//	  Database::startLog('testing1');
//	  Database::startLog('testing1', 'test2');
//
//	  $this->connection->query('SELECT [name] FROM {test} WHERE [age] > :age', [':age' => 25])->fetchCol();
//
//	  $old_key = Database::setActiveConnection('test2');
//
//	  Database::getConnection('replica')->query('SELECT [age] FROM {test} WHERE [name] = :name', [':name' => 'Ringo'])->fetchCol();
//
//	  Database::setActiveConnection($old_key);
//
//	  $queries1 = Database::getLog('testing1');
//	  $queries2 = Database::getLog('testing1', 'test2');
//
//	  $this->assertCount(1, $queries1, 'Correct number of queries recorded for first connection.');
//	  $this->assertCount(1, $queries2, 'Correct number of queries recorded for second connection.');
//	}
func LoggingTest_testEnableMultiConnectionLogging(t *testing.T) {
	// Clone the primary credentials to a fake connection.
	// That both connections point to the same physical database is irrelevant.
	connectionInfo := database.GetConnectionInfo("default")
	database.AddConnectionInfo("test2", "default", connectionInfo.Value("default").(*phparray.Array))
	must(database.StartLog("testing1", "default"))
	must(database.StartLog("testing1", "test2"))
	must(query(t, "SELECT [name] FROM {test} WHERE [age] > :age", arr(":age", int64(25))).FetchCol(0))
	oldKey, _ := database.SetActiveConnection("test2")
	must(must(must(database.GetConnection(ctx, "replica", "")).Query(ctx, "SELECT [age] FROM {test} WHERE [name] = :name", arr(":name", "Ringo"), nil)).FetchCol(0))
	database.SetActiveConnection(oldKey)
	queries1 := database.GetLog("testing1", "default")
	queries2 := database.GetLog("testing1", "test2")
	assert.Len(t, 1, queries1, "Correct number of queries recorded for first connection.")
	assert.Len(t, 1, queries2, "Correct number of queries recorded for second connection.")
}

// LoggingTest_testGetLoggingWrongKey ports:
//
//	public function testGetLoggingWrongKey(): void {
//	  $result = Database::getLog('wrong');
//
//	  $this->assertEquals([], $result, 'The function getLog with a wrong key returns an empty array.');
//	}
func LoggingTest_testGetLoggingWrongKey(t *testing.T) {
	result := database.GetLog("wrong", "default")
	assert.Len(t, 0, result, "The function getLog with a wrong key returns an empty array.")
}

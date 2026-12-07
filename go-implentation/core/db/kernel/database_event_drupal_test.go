// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Database/DatabaseEventTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DatabaseEventTest_testStatementExecutionEvents ports:
//
//	public function testStatementExecutionEvents(): void {
//	  $subscriber = $this->container->get(DatabaseEventSubscriber::class);
//
//	  // At first, no events have occurred, and events are not enabled.
//	  $this->assertSame(0, $subscriber->countStatementStarts);
//	  $this->assertSame(0, $subscriber->countStatementEnds);
//	  $this->assertEmpty($subscriber->statementIdsInExecution);
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionStartEvent::class));
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionEndEvent::class));
//
//	  // Execute a query, still no events captured.
//	  $this->connection->query('SELECT * FROM {test}');
//	  $this->assertSame(0, $subscriber->countStatementStarts);
//	  $this->assertSame(0, $subscriber->countStatementEnds);
//	  $this->assertEmpty($subscriber->statementIdsInExecution);
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionStartEvent::class));
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionEndEvent::class));
//
//	  // Enable the statement execution start event and execute a query, start
//	  // event captured but no end one.
//	  $this->connection->enableEvents([StatementExecutionStartEvent::class]);
//	  $this->connection->query('SELECT * FROM {test}');
//	  $this->assertSame(1, $subscriber->countStatementStarts);
//	  $this->assertSame(0, $subscriber->countStatementEnds);
//	  $this->assertCount(1, $subscriber->statementIdsInExecution);
//	  $this->assertTrue($this->connection->isEventEnabled(StatementExecutionStartEvent::class));
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionEndEvent::class));
//	  // Reset the statements in execution map to cleanup for following tests.
//	  $subscriber->statementIdsInExecution = [];
//
//	  // Enable the statement execution end event and execute a query, both
//	  // events captured.
//	  $this->connection->enableEvents([StatementExecutionEndEvent::class]);
//	  $this->connection->query('SELECT * FROM {test}');
//	  $this->assertSame(2, $subscriber->countStatementStarts);
//	  $this->assertSame(1, $subscriber->countStatementEnds);
//	  $this->assertEmpty($subscriber->statementIdsInExecution);
//	  $this->assertTrue($this->connection->isEventEnabled(StatementExecutionStartEvent::class));
//	  $this->assertTrue($this->connection->isEventEnabled(StatementExecutionEndEvent::class));
//
//	  // Enable the statement execution failure event and execute a failing
//	  // query.
//	  $this->connection->enableEvents([StatementExecutionFailureEvent::class]);
//	  try {
//	    $this->connection->query('bananas on the palm tree');
//	    $this->fail('An exception was expected, but was not thrown');
//	  }
//	  catch (\Exception) {
//	    // Expected, keep going.
//	  }
//	  $this->assertSame(3, $subscriber->countStatementStarts);
//	  $this->assertSame(1, $subscriber->countStatementEnds);
//	  $this->assertSame(1, $subscriber->countStatementFailures);
//	  $this->assertEmpty($subscriber->statementIdsInExecution);
//	  $this->assertTrue($this->connection->isEventEnabled(StatementExecutionStartEvent::class));
//	  $this->assertTrue($this->connection->isEventEnabled(StatementExecutionEndEvent::class));
//	  $this->assertTrue($this->connection->isEventEnabled(StatementExecutionFailureEvent::class));
//
//	  // Disable all events, no more events captured.
//	  $this->connection->disableEvents(StatementEvent::all());
//	  $this->connection->query('SELECT * FROM {test}');
//	  $this->assertSame(3, $subscriber->countStatementStarts);
//	  $this->assertSame(1, $subscriber->countStatementEnds);
//	  $this->assertSame(1, $subscriber->countStatementFailures);
//	  $this->assertEmpty($subscriber->statementIdsInExecution);
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionStartEvent::class));
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionEndEvent::class));
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionFailureEvent::class));
//
//	  // Enable the statement execution end only, no events captured since the
//	  // start event is required before the end one can be fired.
//	  $this->connection->enableEvents([StatementExecutionEndEvent::class]);
//	  $this->connection->query('SELECT * FROM {test}');
//	  $this->assertSame(3, $subscriber->countStatementStarts);
//	  $this->assertSame(1, $subscriber->countStatementEnds);
//	  $this->assertEmpty($subscriber->statementIdsInExecution);
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionStartEvent::class));
//	  $this->assertTrue($this->connection->isEventEnabled(StatementExecutionEndEvent::class));
//	}
func DatabaseEventTest_testStatementExecutionEvents(t *testing.T) {
	subscriber := databaseEventSubscriber
	// At first, no events have occurred, and events are not enabled.
	assert.Same(t, int64(0), subscriber.CountStatementStarts)
	assert.Same(t, int64(0), subscriber.CountStatementEnds)
	assert.Len(t, 0, slices.Collect(maps.Keys(subscriber.StatementIDsInExecution)))
	assert.False(t, connection.IsEventEnabled(db.ExecutionStart))
	assert.False(t, connection.IsEventEnabled(db.ExecutionEnd))
	// Execute a query, still no events captured.
	query(t, "SELECT * FROM {test}", nil)
	assert.Same(t, int64(0), subscriber.CountStatementStarts)
	assert.Same(t, int64(0), subscriber.CountStatementEnds)
	assert.Len(t, 0, slices.Collect(maps.Keys(subscriber.StatementIDsInExecution)))
	assert.False(t, connection.IsEventEnabled(db.ExecutionStart))
	assert.False(t, connection.IsEventEnabled(db.ExecutionEnd))
	// Enable the statement execution start event and execute a query, start
	// event captured but no end one.
	must(0, connection.EnableEvents(db.ExecutionStart))
	query(t, "SELECT * FROM {test}", nil)
	assert.Same(t, int64(1), subscriber.CountStatementStarts)
	assert.Same(t, int64(0), subscriber.CountStatementEnds)
	assert.Len(t, 1, slices.Collect(maps.Keys(subscriber.StatementIDsInExecution)))
	assert.True(t, connection.IsEventEnabled(db.ExecutionStart))
	assert.False(t, connection.IsEventEnabled(db.ExecutionEnd))
	// Reset the statements in execution map to cleanup for following tests.
	subscriber.StatementIDsInExecution = map[int64]bool{}
	// Enable the statement execution end event and execute a query, both
	// events captured.
	must(0, connection.EnableEvents(db.ExecutionEnd))
	query(t, "SELECT * FROM {test}", nil)
	assert.Same(t, int64(2), subscriber.CountStatementStarts)
	assert.Same(t, int64(1), subscriber.CountStatementEnds)
	assert.Len(t, 0, slices.Collect(maps.Keys(subscriber.StatementIDsInExecution)))
	assert.True(t, connection.IsEventEnabled(db.ExecutionStart))
	assert.True(t, connection.IsEventEnabled(db.ExecutionEnd))
	// Enable the statement execution failure event and execute a failing
	// query.
	must(0, connection.EnableEvents(db.ExecutionFailure))
	if _, err := connection.Query(ctx, "bananas on the palm tree", nil, nil); err == nil {
		t.Error("An exception was expected, but was not thrown")
	}
	assert.Same(t, int64(3), subscriber.CountStatementStarts)
	assert.Same(t, int64(1), subscriber.CountStatementEnds)
	assert.Same(t, int64(1), subscriber.CountStatementFailures)
	assert.Len(t, 0, slices.Collect(maps.Keys(subscriber.StatementIDsInExecution)))
	assert.True(t, connection.IsEventEnabled(db.ExecutionStart))
	assert.True(t, connection.IsEventEnabled(db.ExecutionEnd))
	assert.True(t, connection.IsEventEnabled(db.ExecutionFailure))
	// Disable all events, no more events captured.
	must(0, connection.DisableEvents(db.AllStatementEvents()...))
	query(t, "SELECT * FROM {test}", nil)
	assert.Same(t, int64(3), subscriber.CountStatementStarts)
	assert.Same(t, int64(1), subscriber.CountStatementEnds)
	assert.Same(t, int64(1), subscriber.CountStatementFailures)
	assert.Len(t, 0, slices.Collect(maps.Keys(subscriber.StatementIDsInExecution)))
	assert.False(t, connection.IsEventEnabled(db.ExecutionStart))
	assert.False(t, connection.IsEventEnabled(db.ExecutionEnd))
	assert.False(t, connection.IsEventEnabled(db.ExecutionFailure))
	// Enable the statement execution end only, no events captured since the
	// start event is required before the end one can be fired.
	must(0, connection.EnableEvents(db.ExecutionEnd))
	query(t, "SELECT * FROM {test}", nil)
	assert.Same(t, int64(3), subscriber.CountStatementStarts)
	assert.Same(t, int64(1), subscriber.CountStatementEnds)
	assert.Len(t, 0, slices.Collect(maps.Keys(subscriber.StatementIDsInExecution)))
	assert.False(t, connection.IsEventEnabled(db.ExecutionStart))
	assert.True(t, connection.IsEventEnabled(db.ExecutionEnd))
}

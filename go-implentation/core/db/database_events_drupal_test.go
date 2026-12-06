// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Database/DatabaseEventsTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package db_test

import (
	"testing"

	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// eventsConnection is DatabaseEventsTest's StubConnection: its event switches.
var eventsConnection *db.Events

// DatabaseEventsTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->connection = new StubConnection($this->createMock(StubPDO::class), []);
//	}
func DatabaseEventsTest_setUp(t *testing.T) {
	eventsConnection = &db.Events{}
}

// DatabaseEventsTest_testEventEnablingAndDisabling ports:
//
//	public function testEventEnablingAndDisabling(): void {
//	  $this->connection->enableEvents(StatementEvent::all());
//	  $this->assertTrue($this->connection->isEventEnabled(StatementExecutionStartEvent::class));
//	  $this->assertTrue($this->connection->isEventEnabled(StatementExecutionEndEvent::class));
//	  $this->assertTrue($this->connection->isEventEnabled(StatementExecutionFailureEvent::class));
//	  $this->connection->disableEvents([
//	    StatementExecutionEndEvent::class,
//	  ]);
//	  $this->assertTrue($this->connection->isEventEnabled(StatementExecutionStartEvent::class));
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionEndEvent::class));
//	  $this->assertTrue($this->connection->isEventEnabled(StatementExecutionFailureEvent::class));
//	  $this->connection->disableEvents(StatementEvent::all());
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionStartEvent::class));
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionEndEvent::class));
//	  $this->assertFalse($this->connection->isEventEnabled(StatementExecutionFailureEvent::class));
//	}
func DatabaseEventsTest_testEventEnablingAndDisabling(t *testing.T) {
	c := eventsConnection
	assert.NoError(t, c.EnableEvents(db.AllStatementEvents()...))
	assert.True(t, c.IsEventEnabled(db.ExecutionStart))
	assert.True(t, c.IsEventEnabled(db.ExecutionEnd))
	assert.True(t, c.IsEventEnabled(db.ExecutionFailure))
	assert.NoError(t, c.DisableEvents(db.ExecutionEnd))
	assert.True(t, c.IsEventEnabled(db.ExecutionStart))
	assert.False(t, c.IsEventEnabled(db.ExecutionEnd))
	assert.True(t, c.IsEventEnabled(db.ExecutionFailure))
	assert.NoError(t, c.DisableEvents(db.AllStatementEvents()...))
	assert.False(t, c.IsEventEnabled(db.ExecutionStart))
	assert.False(t, c.IsEventEnabled(db.ExecutionEnd))
	assert.False(t, c.IsEventEnabled(db.ExecutionFailure))
}

// DatabaseEventsTest_testEnableInvalidEvent ports:
//
//	public function testEnableInvalidEvent(): void {
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('Event class foo does not exist');
//	  $this->connection->enableEvents(['foo']);
//	}
func DatabaseEventsTest_testEnableInvalidEvent(t *testing.T) {
	err := eventsConnection.EnableEvents("foo")
	if assert.True(t, err != nil, "an error") {
		assert.Same(t, "Event class foo does not exist", err.Error())
	}
}

// DatabaseEventsTest_testDisableInvalidEvent ports:
//
//	public function testDisableInvalidEvent(): void {
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('Event class bar does not exist');
//	  $this->connection->disableEvents(['bar']);
//	}
func DatabaseEventsTest_testDisableInvalidEvent(t *testing.T) {
	err := eventsConnection.DisableEvents("bar")
	if assert.True(t, err != nil, "an error") {
		assert.Same(t, "Event class bar does not exist", err.Error())
	}
}

// DatabaseEventsTest_testEventDispatchingWhenNoContainerAvailable ports:
//
//	public function testEventDispatchingWhenNoContainerAvailable(): void {
//	  $this->expectException(EventException::class);
//	  $this->expectExceptionMessage('The event dispatcher service is not available. Database API events can only be fired if the container is initialized');
//	  $this->connection->dispatchEvent($this->createMock(DatabaseEvent::class));
//	}
func DatabaseEventsTest_testEventDispatchingWhenNoContainerAvailable(t *testing.T) {
	_, err := eventsConnection.DispatchEvent(context.Background(), struct{}{}, "")
	if assert.ErrorIs(t, err, db.ErrEvent) {
		assert.Same(t, "The event dispatcher service is not available. Database API events can only be fired if the container is initialized", err.Error())
	}
}

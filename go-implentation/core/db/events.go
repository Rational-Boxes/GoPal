package db

import (
	"context"
	"errors"
	"fmt"
)

// ErrRowCount is RowCountException.
var ErrRowCount = errors.New("row count")

// defaultRowCountMessage is RowCountException's message when none is given.
const defaultRowCountMessage = "rowCount() is supported for DELETE, INSERT, or UPDATE statements performed with structured query builders only, since they would not be portable across database engines otherwise. If the query builders are not sufficient, use a prepareStatement() with an $allow_row_count argument set to TRUE, execute() the Statement and get the number of matched rows via rowCount()."

// RowCountError is `new RowCountException($message)`: "" gives the default message.
func RowCountError(message string) error {
	if message == "" {
		message = defaultRowCountMessage
	}
	return &queryError{ErrRowCount, message}
}

// StatementEvent is the StatementEvent enum: the statement events a connection can fire,
// named by their PHP classes.
type StatementEvent string

// The statement events.
const (
	ExecutionStart   StatementEvent = `Drupal\Core\Database\Event\StatementExecutionStartEvent`
	ExecutionEnd     StatementEvent = `Drupal\Core\Database\Event\StatementExecutionEndEvent`
	ExecutionFailure StatementEvent = `Drupal\Core\Database\Event\StatementExecutionFailureEvent`
)

// AllStatementEvents is StatementEvent::all().
func AllStatementEvents() []StatementEvent {
	return []StatementEvent{ExecutionStart, ExecutionEnd, ExecutionFailure}
}

// ErrEvent is EventException.
var ErrEvent = errors.New("database event")

// EventDispatcher is the event_dispatcher service as the database layer uses it.
type EventDispatcher interface {
	Dispatch(ctx context.Context, event any, name string) (any, error)
}

// Events is the event switches and dispatch of Connection.
type Events struct {
	// Dispatcher is the event dispatcher; nil until the kernel is up.
	Dispatcher EventDispatcher
	enabled    map[StatementEvent]bool
}

func (e *Events) set(names []StatementEvent, on bool) error {
	for _, n := range names {
		switch n {
		case ExecutionStart, ExecutionEnd, ExecutionFailure:
		default:
			// PHP: assert(class_exists($eventName)).
			return fmt.Errorf("Event class %s does not exist", n)
		}
	}
	if e.enabled == nil {
		e.enabled = map[StatementEvent]bool{}
	}
	for _, n := range names {
		e.enabled[n] = on
	}
	return nil
}

// EnableEvents is enableEvents(). An unknown event is an error (PHP's failed assertion)
// and enables nothing.
func (e *Events) EnableEvents(names ...StatementEvent) error { return e.set(names, true) }

// DisableEvents is disableEvents().
func (e *Events) DisableEvents(names ...StatementEvent) error { return e.set(names, false) }

// IsEventEnabled is isEventEnabled().
func (e *Events) IsEventEnabled(name StatementEvent) bool { return e.enabled[name] }

// DispatchEvent is dispatchEvent(): ErrEvent without a dispatcher.
func (e *Events) DispatchEvent(ctx context.Context, event any, name string) (any, error) {
	if e.Dispatcher == nil {
		return nil, &queryError{ErrEvent, "The event dispatcher service is not available. Database API events can only be fired if the container is initialized"}
	}
	return e.Dispatcher.Dispatch(ctx, event, name)
}

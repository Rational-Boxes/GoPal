package db

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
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

// microtime is microtime(TRUE): seconds since the epoch, as a float.
func microtime() float64 { return float64(time.Now().UnixNano()) / 1e9 }

// StatementExecutionStartEvent is fired before a statement runs. StatementObjectID stands
// in for spl_object_id(): it identifies the statement among those alive.
type StatementExecutionStartEvent struct {
	StatementObjectID int64
	Key, Target       string
	QueryString       string
	Args              *phparray.Array
	// Caller is findCallerFromDebugBacktrace(); HasCaller is false for PHP's [].
	Caller    Frame
	HasCaller bool
	// Time is when the event was made (DatabaseEvent::$time).
	Time float64
}

// StatementExecutionEndEvent is fired after a statement ran.
type StatementExecutionEndEvent struct {
	StatementObjectID int64
	Key, Target       string
	QueryString       string
	Args              *phparray.Array
	Caller            Frame
	HasCaller         bool
	// StartTime is the start event's time; Time when this event was made.
	StartTime, Time float64
}

// ElapsedTime is getElapsedTime().
func (e *StatementExecutionEndEvent) ElapsedTime() float64 { return e.Time - e.StartTime }

// StatementExecutionFailureEvent is fired when a statement failed: the end event and the
// exception's class, code and message.
type StatementExecutionFailureEvent struct {
	StatementExecutionEndEvent
	ExceptionClass   string
	ExceptionCode    any
	ExceptionMessage string
}

// nextStatementID numbers statements for the events' statement object ids.
var nextStatementID atomic.Int64

func (s *Statement) dispatchStart(ctx context.Context, args *phparray.Array) (*StatementExecutionStartEvent, error) {
	c := s.conn
	if c == nil || !c.IsEventEnabled(ExecutionStart) {
		return nil, nil
	}
	caller, ok := c.FindCallerFromDebugBacktrace()
	ev := &StatementExecutionStartEvent{
		StatementObjectID: s.id, Key: c.Key(), Target: c.Target(), QueryString: s.queryString,
		Args: args, Caller: caller, HasCaller: ok, Time: microtime(),
	}
	if _, err := c.DispatchEvent(ctx, ev, string(ExecutionStart)); err != nil {
		return nil, err
	}
	return ev, nil
}

func (s *Statement) endEvent(start *StatementExecutionStartEvent) StatementExecutionEndEvent {
	return StatementExecutionEndEvent{
		StatementObjectID: start.StatementObjectID, Key: start.Key, Target: start.Target,
		QueryString: start.QueryString, Args: start.Args, Caller: start.Caller,
		HasCaller: start.HasCaller, StartTime: start.Time, Time: microtime(),
	}
}

func (s *Statement) dispatchEnd(ctx context.Context, start *StatementExecutionStartEvent) error {
	if start == nil || !s.conn.IsEventEnabled(ExecutionEnd) {
		return nil
	}
	ev := s.endEvent(start)
	_, err := s.conn.DispatchEvent(ctx, &ev, string(ExecutionEnd))
	return err
}

func (s *Statement) dispatchFailure(ctx context.Context, start *StatementExecutionStartEvent, failure error) error {
	if start == nil || !s.conn.IsEventEnabled(ExecutionFailure) {
		return nil
	}
	ev := &StatementExecutionFailureEvent{StatementExecutionEndEvent: s.endEvent(start), ExceptionClass: "Exception", ExceptionCode: int64(0), ExceptionMessage: failure.Error()}
	var ce *ClientError
	if errors.As(failure, &ce) {
		ev.ExceptionClass, ev.ExceptionCode = "PDOException", ce.SQLState
	}
	_, err := s.conn.DispatchEvent(ctx, ev, string(ExecutionFailure))
	return err
}

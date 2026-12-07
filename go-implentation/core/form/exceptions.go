package form

import (
	"errors"
	"fmt"
)

// The PHP exception classes the form API throws. An error made by newException
// matches its class with errors.Is, and its message is the PHP exception's message.
var (
	// ErrLogic is \LogicException.
	ErrLogic = errors.New("LogicException")
	// ErrUnexpectedValue is \UnexpectedValueException.
	ErrUnexpectedValue = errors.New("UnexpectedValueException")
	// ErrRuntime is \RuntimeException.
	ErrRuntime = errors.New("RuntimeException")
	// ErrInvalidArgument is \InvalidArgumentException.
	ErrInvalidArgument = errors.New("InvalidArgumentException")
)

// exception is a PHP exception: its class (one of the Err sentinels) and its message.
type exception struct {
	class   error
	message string
}

func (e *exception) Error() string        { return e.message }
func (e *exception) Is(target error) bool { return target == e.class }

// newException is `new <class>(sprintf(format, args...))`.
func newException(class error, format string, args ...any) error {
	if len(args) > 0 {
		format = fmt.Sprintf(format, args...)
	}
	return &exception{class: class, message: format}
}

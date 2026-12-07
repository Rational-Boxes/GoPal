package validation

import (
	"errors"
	"fmt"
)

// Errors for the exceptions of the Symfony validator and Drupal's validation code. Each
// error matches its PHP parent classes with errors.Is.
var (
	ErrLogic           = errors.New("logic")            // \LogicException
	ErrInvalidArgument = errors.New("invalid argument") // \InvalidArgumentException
	ErrRuntime         = errors.New("runtime")          // \RuntimeException
	// ErrValidator is Symfony's ValidatorException (a \RuntimeException).
	ErrValidator = errors.New("validator")
	// ErrConstraintDefinition is ConstraintDefinitionException.
	ErrConstraintDefinition = errors.New("constraint definition")
	// ErrInvalidOptions is InvalidOptionsException.
	ErrInvalidOptions = errors.New("invalid options")
	// ErrMissingOptions is MissingOptionsException.
	ErrMissingOptions = errors.New("missing options")
	// ErrUnexpectedType is UnexpectedTypeException.
	ErrUnexpectedType = errors.New("unexpected type")
	// ErrUnexpectedValue is UnexpectedValueException (an UnexpectedTypeException).
	ErrUnexpectedValue = errors.New("unexpected value")
	// ErrType is PHP's \TypeError.
	ErrType = errors.New("type")
	// ErrUnknownNamedParameter is PHP's \Error for an unknown named argument.
	ErrUnknownNamedParameter = errors.New("unknown named parameter")
)

var parents = map[error][]error{
	ErrValidator:            {ErrRuntime},
	ErrConstraintDefinition: {ErrValidator, ErrRuntime},
	ErrInvalidOptions:       {ErrValidator, ErrRuntime},
	ErrMissingOptions:       {ErrValidator, ErrRuntime},
	ErrUnexpectedType:       {ErrValidator, ErrRuntime},
	ErrUnexpectedValue:      {ErrUnexpectedType, ErrValidator, ErrRuntime},
}

// Error is an exception of a validation error kind with PHP's message. Options holds the
// option names of InvalidOptionsException and MissingOptionsException.
type Error struct {
	Kind    error
	Message string
	Options []string
}

func (e *Error) Error() string { return e.Message }

// Is matches the error's kind and the kind's parent classes.
func (e *Error) Is(target error) bool {
	if target == e.Kind {
		return true
	}
	for _, p := range parents[e.Kind] {
		if p == target {
			return true
		}
	}
	return false
}

// Errorf returns an *Error of the kind with a formatted message.
func Errorf(kind error, format string, args ...any) error {
	return &Error{Kind: kind, Message: fmt.Sprintf(format, args...)}
}

// UnexpectedTypeError is `new UnexpectedTypeException($value, $expectedType)`.
func UnexpectedTypeError(value any, expectedType string) error {
	return Errorf(ErrUnexpectedType, "Expected argument of type \"%s\", \"%s\" given", expectedType, DebugType(value))
}

// UnexpectedValueError is `new UnexpectedValueException($value, $expectedType)`.
func UnexpectedValueError(value any, expectedType string) error {
	return Errorf(ErrUnexpectedValue, "Expected argument of type \"%s\", \"%s\" given", expectedType, DebugType(value))
}

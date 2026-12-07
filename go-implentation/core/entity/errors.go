package entity

import (
	"errors"
	"fmt"
)

// Errors for Drupal's entity exceptions. Each error returned wraps one of these and keeps
// Drupal's message.
var (
	ErrEntityTypeIDLength         = errors.New("entity type id length")         // Exception\EntityTypeIdLengthException
	ErrInvalidArgument            = errors.New("invalid argument")              // \InvalidArgumentException
	ErrLogic                      = errors.New("logic")                         // \LogicException
	ErrEntityMalformed            = errors.New("entity malformed")              // EntityMalformedException
	ErrEntityStorage              = errors.New("entity storage")                // EntityStorageException
	ErrUndefinedLinkTemplate      = errors.New("undefined link template")       // Exception\UndefinedLinkTemplateException
	ErrInvalidLinkTemplate        = errors.New("invalid link template")         // Exception\InvalidLinkTemplateException
	ErrNoCorrespondingEntityClass = errors.New("no corresponding entity class") // Exception\NoCorrespondingEntityClassException
	ErrAmbiguousEntityClass       = errors.New("ambiguous entity class")        // Exception\AmbiguousEntityClassException
	ErrConfigEntityIDLength       = errors.New("config entity id length")       // Config\Entity\Exception\ConfigEntityIdLengthException
	ErrInvalidPluginDefinition    = errors.New("invalid plugin definition")     // Component\Plugin\Exception\InvalidPluginDefinitionException
	ErrPluginNotFound             = errors.New("plugin not found")              // Component\Plugin\Exception\PluginNotFoundException
	ErrNotImplemented             = errors.New("not implemented")               // a part of the Entity API Gopal has not ported yet
)

// Error is an entity exception: Kind is the sentinel it matches, Msg Drupal's message, and
// Wrapped an optional previous exception.
type Error struct {
	Kind    error
	Msg     string
	Wrapped error
}

func (e *Error) Error() string { return e.Msg }

// Is matches the exception's kind. EntityStorageException is the parent of
// EntityMalformedException, and PluginNotFoundException of InvalidPluginDefinitionException's
// sibling, so those relations are kept.
func (e *Error) Is(target error) bool {
	if target == e.Kind {
		return true
	}
	return target == ErrEntityStorage && e.Kind == ErrEntityMalformed
}

func (e *Error) Unwrap() error { return e.Wrapped }

// Errorf returns an Error of the given kind with a formatted message.
func Errorf(kind error, format string, args ...any) error {
	return &Error{Kind: kind, Msg: fmt.Sprintf(format, args...)}
}

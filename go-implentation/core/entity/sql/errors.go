package sql

import (
	"errors"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
)

// ErrSQLContentEntityStorage is SqlContentEntityStorageException, an
// EntityStorageException.
var ErrSQLContentEntityStorage = errors.New("sql content entity storage")

type sqlError struct {
	kind error
	msg  string
	prev error
}

func (e *sqlError) Error() string { return e.msg }
func (e *sqlError) Unwrap() error { return e.prev }

func (e *sqlError) Is(target error) bool {
	return target == e.kind || (e.kind == ErrSQLContentEntityStorage && target == entity.ErrEntityStorage)
}

// storageError is `new SqlContentEntityStorageException($message)`.
func storageError(format string, args ...any) error {
	return &sqlError{kind: ErrSQLContentEntityStorage, msg: fmt.Sprintf(format, args...)}
}

// entityStorageError is `new EntityStorageException($message, 0, $previous)`.
func entityStorageError(prev error, format string, args ...any) error {
	return &sqlError{kind: entity.ErrEntityStorage, msg: fmt.Sprintf(format, args...), prev: prev}
}

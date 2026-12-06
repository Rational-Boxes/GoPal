package lock

import (
	"context"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// Null is NullLockBackend: every lock is granted at once and nothing is held.
type Null struct {
	once sync.Once
	id   string
}

var _ Backend = (*Null)(nil)

// Acquire always succeeds.
func (*Null) Acquire(context.Context, string, float64) (bool, error) { return true, nil }

// LockMayBeAvailable is always true.
func (*Null) LockMayBeAvailable(context.Context, string) (bool, error) { return true, nil }

// Wait returns at once; PHP's returns NULL, which callers read as "no need to wait".
func (*Null) Wait(context.Context, string, int) (bool, error) { return false, nil }

// Release does nothing.
func (*Null) Release(context.Context, string) error { return nil }

// ReleaseAll does nothing.
func (*Null) ReleaseAll(context.Context, string) error { return nil }

// LockID is a random ID made on first use.
func (n *Null) LockID() string {
	n.once.Do(func() {
		n.id = utility.RandomBytesBase64(16)
	})
	return n.id
}

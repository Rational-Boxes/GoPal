package lock

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// Backend is LockBackendInterface.
type Backend interface {
	Acquire(ctx context.Context, name string, timeout float64) (bool, error)
	LockMayBeAvailable(ctx context.Context, name string) (bool, error)
	Wait(ctx context.Context, name string, delay int) (bool, error)
	Release(ctx context.Context, name string) error
	ReleaseAll(ctx context.Context, lockID string) error
	LockID() string
}

// Base is LockBackendAbstract: Wait and LockID on top of a backend's MayBeAvailable. Sleep
// nil means time.Sleep (honouring ctx); tests replace it to avoid waiting.
type Base struct {
	MayBeAvailable func(ctx context.Context, name string) (bool, error)
	Sleep          func(ctx context.Context, d time.Duration) error

	once   sync.Once
	lockID string
}

// Wait is wait(): sleeps in growing steps (25ms, +25ms each, at most 500ms) for up to delay
// seconds until the lock may be available. It returns true when the caller should keep
// waiting (the lock is still held), false when it may try to acquire it.
func (b *Base) Wait(ctx context.Context, name string, delay int) (bool, error) {
	// Microseconds, as in PHP.
	remaining := int64(delay) * 1000000
	step := int64(25000)
	for remaining > 0 {
		if err := b.sleep(ctx, time.Duration(step)*time.Microsecond); err != nil {
			return false, err
		}
		remaining -= step
		step = min(500000, step+25000, remaining)
		available, err := b.MayBeAvailable(ctx, name)
		if err != nil {
			return false, err
		}
		if available {
			return false, nil
		}
	}
	return true, nil
}

func (b *Base) sleep(ctx context.Context, d time.Duration) error {
	if b.Sleep != nil {
		return b.Sleep(ctx, d)
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// LockID is getLockId(): a per-backend random ID in PHP's uniqid(mt_rand(), TRUE) form,
// hex digits, a dot and digits ("7213141505232b6ee2cb967.27683891").
func (b *Base) LockID() string {
	b.once.Do(func() {
		// uniqid(mt_rand(), TRUE): the prefix, 8+5 hex digits of seconds and microseconds,
		// and lcg_value() * 10 with 8 decimals.
		now := time.Now()
		b.lockID = fmt.Sprintf("%d%08x%05x%.8f", rand.Int32(), now.Unix(), now.Nanosecond()/1000, rand.Float64()*10)
	})
	return b.lockID
}

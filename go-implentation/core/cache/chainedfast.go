package cache

import (
	"context"
	"math"
	"slices"
	"sync"
	"time"
)

// LastWriteTimestampPrefix is ChainedFastBackend::LAST_WRITE_TIMESTAMP_PREFIX.
const LastWriteTimestampPrefix = "last_write_timestamp_"

// ChainedFastBackend is Drupal\Core\Cache\ChainedFastBackend: a fast, possibly inconsistent
// backend (per-process memory, APCu in PHP) in front of a consistent one (the database). Every
// write goes to the consistent backend and stores a "last write" timestamp there, a second in
// the future; fast-backend items created before that timestamp are treated as stale.
type ChainedFastBackend struct {
	consistent Backend
	fast       Backend
	bin        string

	mu             sync.Mutex
	lastWrite      float64
	lastWriteKnown bool
}

var (
	_ Backend         = (*ChainedFastBackend)(nil)
	_ TagsInvalidator = (*ChainedFastBackend)(nil)
)

// NewChainedFastBackend is `new ChainedFastBackend($consistent_backend, $fast_backend, $bin)`.
func NewChainedFastBackend(consistent, fast Backend, bin string) *ChainedFastBackend {
	return &ChainedFastBackend{consistent: consistent, fast: fast, bin: "cache_" + bin}
}

// microtime is round(microtime(TRUE) + offset, 3).
func microtime(offset float64) float64 {
	now := float64(time.Now().UnixMicro())/1e6 + offset
	return math.Round(now*1000) / 1000
}

// Get is get().
func (b *ChainedFastBackend) Get(ctx context.Context, cid string, allowInvalid bool) (*Item, error) {
	items, _, err := b.GetMultiple(ctx, []string{cid}, allowInvalid)
	if err != nil {
		return nil, err
	}
	return items[cid], nil
}

// GetMultiple is getMultiple().
func (b *ChainedFastBackend) GetMultiple(ctx context.Context, cids []string, allowInvalid bool) (map[string]*Item, []string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	result := map[string]*Item{}
	lastWrite, err := b.lastWriteTimestamp(ctx)
	if err != nil {
		return nil, nil, err
	}
	if lastWrite == 0 {
		// No writes recorded yet: record one, so the fast backend is not trusted for items
		// written before now.
		if err := b.markAsOutdated(ctx); err != nil {
			return nil, nil, err
		}
	}
	compare := microtime(0)
	remaining := cids
	if lastWrite != 0 && compare > lastWrite {
		items, missing, err := b.fast.GetMultiple(ctx, cids, allowInvalid)
		if err != nil {
			// A failing fast backend is skipped, as PHP catches its exceptions.
			items, missing = nil, cids
		}
		need := map[string]bool{}
		for _, cid := range missing {
			need[cid] = true
		}
		for cid, it := range items {
			if it.Created < lastWrite {
				need[cid] = true // stale: written before the last write anywhere
			} else {
				result[cid] = it
			}
		}
		remaining = nil
		for _, cid := range cids {
			if need[cid] {
				remaining = append(remaining, cid)
			}
		}
	}
	if len(remaining) > 0 {
		items, missing, err := b.consistent.GetMultiple(ctx, remaining, allowInvalid)
		if err != nil {
			return nil, nil, err
		}
		for _, it := range items {
			result[it.CID] = it
			if (!allowInvalid || it.Valid) && compare > lastWrite {
				if err := b.fast.Set(ctx, it.CID, it.Data, it.Expire, it.Tags); err != nil {
					return nil, nil, err
				}
			}
		}
		remaining = missing
	}
	return result, remaining, nil
}

// Set is set().
func (b *ChainedFastBackend) Set(ctx context.Context, cid string, data any, expire int64, tags []string) error {
	return b.write(ctx, func() error { return b.consistent.Set(ctx, cid, data, expire, tags) })
}

func (b *ChainedFastBackend) write(ctx context.Context, f func() error) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := f(); err != nil {
		return err
	}
	return b.markAsOutdated(ctx)
}

// SetMultiple is setMultiple().
func (b *ChainedFastBackend) SetMultiple(ctx context.Context, items []SetItem) error {
	return b.write(ctx, func() error { return b.consistent.SetMultiple(ctx, items) })
}

// Delete is delete().
func (b *ChainedFastBackend) Delete(ctx context.Context, cid string) error {
	return b.DeleteMultiple(ctx, []string{cid})
}

// DeleteMultiple is deleteMultiple().
func (b *ChainedFastBackend) DeleteMultiple(ctx context.Context, cids []string) error {
	return b.write(ctx, func() error { return b.consistent.DeleteMultiple(ctx, cids) })
}

// DeleteAll is deleteAll().
func (b *ChainedFastBackend) DeleteAll(ctx context.Context) error {
	return b.write(ctx, func() error { return b.consistent.DeleteAll(ctx) })
}

// Invalidate is invalidate().
func (b *ChainedFastBackend) Invalidate(ctx context.Context, cid string) error {
	return b.InvalidateMultiple(ctx, []string{cid})
}

// InvalidateMultiple is invalidateMultiple().
func (b *ChainedFastBackend) InvalidateMultiple(ctx context.Context, cids []string) error {
	return b.write(ctx, func() error { return b.consistent.InvalidateMultiple(ctx, slices.Clone(cids)) })
}

// InvalidateTags is invalidateTags(): passed to both backends when they invalidate tags.
func (b *ChainedFastBackend) InvalidateTags(ctx context.Context, tags []string) error {
	for _, be := range []Backend{b.consistent, b.fast} {
		if i, ok := be.(TagsInvalidator); ok {
			if err := i.InvalidateTags(ctx, tags); err != nil {
				return err
			}
		}
	}
	return nil
}

// InvalidateAll is invalidateAll() (deprecated in Drupal 11.2).
func (b *ChainedFastBackend) InvalidateAll(ctx context.Context) error {
	return b.write(ctx, func() error { return b.consistent.InvalidateAll(ctx) })
}

// GarbageCollection is garbageCollection().
func (b *ChainedFastBackend) GarbageCollection(ctx context.Context) error {
	if err := b.consistent.GarbageCollection(ctx); err != nil {
		return err
	}
	return b.fast.GarbageCollection(ctx)
}

// RemoveBin is removeBin().
func (b *ChainedFastBackend) RemoveBin(ctx context.Context) error {
	if err := b.consistent.RemoveBin(ctx); err != nil {
		return err
	}
	return b.fast.RemoveBin(ctx)
}

// Reset is reset(): the last write timestamp is read again on next use.
func (b *ChainedFastBackend) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastWriteKnown = false
}

// lastWriteTimestamp is getLastWriteTimestamp() (the caller holds mu): 0 when none is stored.
func (b *ChainedFastBackend) lastWriteTimestamp(ctx context.Context) (float64, error) {
	if !b.lastWriteKnown {
		it, err := b.consistent.Get(ctx, LastWriteTimestampPrefix+b.bin, false)
		if err != nil {
			return 0, err
		}
		b.lastWrite = 0
		if it != nil {
			b.lastWrite = toFloat(it.Data)
		}
		b.lastWriteKnown = true
	}
	return b.lastWrite, nil
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int64:
		return float64(x)
	case int:
		return float64(x)
	}
	return 0
}

// markAsOutdated is markAsOutdated() (the caller holds mu): stores a last write timestamp a
// second ahead, unless the stored one is still ahead of now.
func (b *ChainedFastBackend) markAsOutdated(ctx context.Context) error {
	last, err := b.lastWriteTimestamp(ctx)
	if err != nil {
		return err
	}
	if microtime(0.001) > last {
		b.lastWrite = microtime(1)
		return b.consistent.Set(ctx, LastWriteTimestampPrefix+b.bin, b.lastWrite, Permanent, nil)
	}
	return nil
}

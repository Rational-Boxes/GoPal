package cache

import (
	"context"
	"slices"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// MemoryBackend is Drupal\Core\Cache\MemoryBackend: a bin kept in memory, timed by the
// request time. PHP serializes the data on set() and unserializes it on get(), so neither
// the stored value nor the one returned shares state with the other: Gopal deep-copies the
// containers of the data (*phparray.Array, map[string]any, []any, []string) on both sides.
// Other values (pointers to structs, for example) are stored as given; callers must not
// change them after storing them or after getting them back.
type MemoryBackend struct {
	time  RequestTimer
	mu    sync.Mutex
	cache map[string]*Item
}

var (
	_ Backend         = (*MemoryBackend)(nil)
	_ TagsInvalidator = (*MemoryBackend)(nil)
)

// NewMemoryBackend is `new MemoryBackend($time)`.
func NewMemoryBackend(time RequestTimer) *MemoryBackend {
	return &MemoryBackend{time: time, cache: map[string]*Item{}}
}

// prepare is prepareItem() (the caller holds mu).
func (b *MemoryBackend) prepare(it *Item, allowInvalid bool) *Item {
	p := *it
	p.Tags = slices.Clone(it.Tags)
	p.Data = copyValue(it.Data)
	p.Valid = p.Expire == Permanent || p.Expire >= b.time.RequestTime()
	if !allowInvalid && !p.Valid {
		return nil
	}
	return &p
}

// Get is get().
func (b *MemoryBackend) Get(_ context.Context, cid string, allowInvalid bool) (*Item, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if it, ok := b.cache[cid]; ok {
		return b.prepare(it, allowInvalid), nil
	}
	return nil, nil
}

// GetMultiple is getMultiple().
func (b *MemoryBackend) GetMultiple(_ context.Context, cids []string, allowInvalid bool) (map[string]*Item, []string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	items := map[string]*Item{}
	var missing []string
	for _, cid := range cids {
		if it, ok := b.cache[cid]; ok {
			if p := b.prepare(it, allowInvalid); p != nil {
				items[cid] = p
				continue
			}
		}
		missing = append(missing, cid)
	}
	return items, missing, nil
}

// Set is set().
func (b *MemoryBackend) Set(_ context.Context, cid string, data any, expire int64, tags []string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.cache[cid] = &Item{CID: cid, Data: copyValue(data), Created: float64(b.time.RequestTime()), Expire: expire, Tags: sortedUnique(tags)}
	return nil
}

// SetMultiple is setMultiple().
func (b *MemoryBackend) SetMultiple(ctx context.Context, items []SetItem) error {
	for _, it := range items {
		if err := b.Set(ctx, it.CID, it.Data, it.Expire, it.Tags); err != nil {
			return err
		}
	}
	return nil
}

// Delete is delete().
func (b *MemoryBackend) Delete(_ context.Context, cid string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.cache, cid)
	return nil
}

// DeleteMultiple is deleteMultiple().
func (b *MemoryBackend) DeleteMultiple(_ context.Context, cids []string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, cid := range cids {
		delete(b.cache, cid)
	}
	return nil
}

// DeleteAll is deleteAll().
func (b *MemoryBackend) DeleteAll(context.Context) error {
	b.Reset()
	return nil
}

// Invalidate is invalidate(): the item expires a second before the request time.
func (b *MemoryBackend) Invalidate(ctx context.Context, cid string) error {
	return b.InvalidateMultiple(ctx, []string{cid})
}

// InvalidateMultiple is invalidateMultiple().
func (b *MemoryBackend) InvalidateMultiple(_ context.Context, cids []string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, cid := range cids {
		if it, ok := b.cache[cid]; ok {
			it.Expire = b.time.RequestTime() - 1
		}
	}
	return nil
}

// InvalidateTags is invalidateTags().
func (b *MemoryBackend) InvalidateTags(_ context.Context, tags []string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, it := range b.cache {
		for _, t := range tags {
			if slices.Contains(it.Tags, t) {
				it.Expire = b.time.RequestTime() - 1
				break
			}
		}
	}
	return nil
}

// InvalidateAll is invalidateAll() (deprecated in Drupal 11.2).
func (b *MemoryBackend) InvalidateAll(context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, it := range b.cache {
		it.Expire = b.time.RequestTime() - 1
	}
	return nil
}

// GarbageCollection is garbageCollection(): drops expired items.
func (b *MemoryBackend) GarbageCollection(context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.time.RequestTime()
	for cid, it := range b.cache {
		if it.Expire != Permanent && it.Expire < now {
			delete(b.cache, cid)
		}
	}
	return nil
}

// RemoveBin is removeBin().
func (b *MemoryBackend) RemoveBin(context.Context) error {
	b.Reset()
	return nil
}

// Reset is reset(): empties the bin.
func (b *MemoryBackend) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.cache = map[string]*Item{}
}

// copyValue is serialize() then unserialize() for the containers of cache data: a deep copy
// of *phparray.Array, map[string]any, []any and []string; any other value is returned as is.
func copyValue(v any) any {
	switch x := v.(type) {
	case *phparray.Array:
		if x == nil {
			return x
		}
		out := x.Copy() // copies nested arrays, keeping the next free index
		copyArrayMembers(out)
		return out
	case map[string]any:
		if x == nil {
			return x
		}
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[k] = copyValue(val)
		}
		return out
	case []any:
		if x == nil {
			return x
		}
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = copyValue(val)
		}
		return out
	case []string:
		return slices.Clone(x)
	}
	return v
}

// copyArrayMembers replaces the maps and slices in a (freshly copied) array, at any depth,
// with copies.
func copyArrayMembers(a *phparray.Array) {
	for k, val := range a.All() {
		switch x := val.(type) {
		case *phparray.Array:
			copyArrayMembers(x)
		case map[string]any, []any, []string:
			a.Set(k, copyValue(x))
		}
	}
}

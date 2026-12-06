package cache

import (
	"context"
	"slices"
)

// BackendChain is Drupal\Core\Cache\BackendChain: reads try the backends in order and copy a
// hit into the faster backends before it; writes go to every backend.
type BackendChain struct {
	backends []Backend
}

var (
	_ Backend         = (*BackendChain)(nil)
	_ TagsInvalidator = (*BackendChain)(nil)
)

// AppendBackend is appendBackend().
func (c *BackendChain) AppendBackend(b Backend) *BackendChain {
	c.backends = append(c.backends, b)
	return c
}

// PrependBackend is prependBackend().
func (c *BackendChain) PrependBackend(b Backend) *BackendChain {
	c.backends = append([]Backend{b}, c.backends...)
	return c
}

// Get is get().
func (c *BackendChain) Get(ctx context.Context, cid string, allowInvalid bool) (*Item, error) {
	for index, b := range c.backends {
		it, err := b.Get(ctx, cid, allowInvalid)
		if err != nil {
			return nil, err
		}
		if it == nil {
			continue
		}
		for i := index - 1; i >= 0; i-- {
			if err := c.backends[i].Set(ctx, cid, it.Data, it.Expire, it.Tags); err != nil {
				return nil, err
			}
		}
		return it, nil
	}
	return nil, nil
}

// GetMultiple is getMultiple().
func (c *BackendChain) GetMultiple(ctx context.Context, cids []string, allowInvalid bool) (map[string]*Item, []string, error) {
	result := map[string]*Item{}
	for index, b := range c.backends {
		items, missing, err := b.GetMultiple(ctx, cids, allowInvalid)
		if err != nil {
			return nil, nil, err
		}
		for i := index - 1; i >= 0 && len(items) > 0; i-- {
			for _, it := range items {
				if err := c.backends[i].Set(ctx, it.CID, it.Data, it.Expire, it.Tags); err != nil {
					return nil, nil, err
				}
			}
		}
		for cid, it := range items {
			if _, ok := result[cid]; !ok {
				result[cid] = it
			}
		}
		cids = missing
		if len(cids) == 0 {
			break
		}
	}
	return result, cids, nil
}

func (c *BackendChain) each(f func(Backend) error) error {
	for _, b := range c.backends {
		if err := f(b); err != nil {
			return err
		}
	}
	return nil
}

// Set is set().
func (c *BackendChain) Set(ctx context.Context, cid string, data any, expire int64, tags []string) error {
	return c.each(func(b Backend) error { return b.Set(ctx, cid, data, expire, tags) })
}

// SetMultiple is setMultiple().
func (c *BackendChain) SetMultiple(ctx context.Context, items []SetItem) error {
	return c.each(func(b Backend) error { return b.SetMultiple(ctx, slices.Clone(items)) })
}

// Delete is delete().
func (c *BackendChain) Delete(ctx context.Context, cid string) error {
	return c.each(func(b Backend) error { return b.Delete(ctx, cid) })
}

// DeleteMultiple is deleteMultiple().
func (c *BackendChain) DeleteMultiple(ctx context.Context, cids []string) error {
	return c.each(func(b Backend) error { return b.DeleteMultiple(ctx, cids) })
}

// DeleteAll is deleteAll().
func (c *BackendChain) DeleteAll(ctx context.Context) error {
	return c.each(func(b Backend) error { return b.DeleteAll(ctx) })
}

// Invalidate is invalidate().
func (c *BackendChain) Invalidate(ctx context.Context, cid string) error {
	return c.each(func(b Backend) error { return b.Invalidate(ctx, cid) })
}

// InvalidateMultiple is invalidateMultiple().
func (c *BackendChain) InvalidateMultiple(ctx context.Context, cids []string) error {
	return c.each(func(b Backend) error { return b.InvalidateMultiple(ctx, cids) })
}

// InvalidateTags is invalidateTags(): passed to the backends that invalidate tags.
func (c *BackendChain) InvalidateTags(ctx context.Context, tags []string) error {
	return c.each(func(b Backend) error {
		if i, ok := b.(TagsInvalidator); ok {
			return i.InvalidateTags(ctx, tags)
		}
		return nil
	})
}

// InvalidateAll is invalidateAll() (deprecated in Drupal 11.2).
func (c *BackendChain) InvalidateAll(ctx context.Context) error {
	return c.each(func(b Backend) error { return b.InvalidateAll(ctx) })
}

// GarbageCollection is garbageCollection().
func (c *BackendChain) GarbageCollection(ctx context.Context) error {
	return c.each(func(b Backend) error { return b.GarbageCollection(ctx) })
}

// RemoveBin is removeBin().
func (c *BackendChain) RemoveBin(ctx context.Context) error {
	return c.each(func(b Backend) error { return b.RemoveBin(ctx) })
}

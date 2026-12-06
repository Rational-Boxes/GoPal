package cache

import (
	"container/list"
	"context"
	"slices"
	"sync"
)

// MemoryCache is Drupal\Core\Cache\MemoryCache\MemoryCache (MemoryCacheInterface): like
// MemoryBackend, but items are kept in insertion order and returned as stored, not copied.
// Callers share the stored *Item and its data.
type MemoryCache struct {
	time  RequestTimer
	mu    sync.Mutex
	order *list.List // of *Item, least recently set (or used, for LruMemoryCache) first
	index map[string]*list.Element
}

var (
	_ Backend         = (*MemoryCache)(nil)
	_ TagsInvalidator = (*MemoryCache)(nil)
)

// NewMemoryCache is `new MemoryCache($time)`.
func NewMemoryCache(time RequestTimer) *MemoryCache {
	return &MemoryCache{time: time, order: list.New(), index: map[string]*list.Element{}}
}

// prepare is prepareItem() (the caller holds mu): it sets Valid on the stored item.
func (c *MemoryCache) prepare(it *Item, allowInvalid bool) *Item {
	it.Valid = it.Expire == Permanent || it.Expire >= c.time.RequestTime()
	if !allowInvalid && !it.Valid {
		return nil
	}
	return it
}

func (c *MemoryCache) get(cid string, allowInvalid bool) *Item {
	if e, ok := c.index[cid]; ok {
		return c.prepare(e.Value.(*Item), allowInvalid)
	}
	return nil
}

// Get is get().
func (c *MemoryCache) Get(_ context.Context, cid string, allowInvalid bool) (*Item, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.get(cid, allowInvalid), nil
}

// getMultiple returns the hits in cache order, as PHP's array_intersect_key() does, and the
// misses in cids order.
func (c *MemoryCache) getMultiple(cids []string, allowInvalid bool) ([]*Item, []string) {
	want := map[string]bool{}
	for _, cid := range cids {
		want[cid] = true
	}
	var hits []*Item
	found := map[string]bool{}
	for e := c.order.Front(); e != nil; e = e.Next() {
		it := e.Value.(*Item)
		if want[it.CID] {
			if p := c.prepare(it, allowInvalid); p != nil {
				hits = append(hits, p)
				found[it.CID] = true
			}
		}
	}
	missing := []string{}
	for _, cid := range cids {
		if !found[cid] {
			missing = append(missing, cid)
		}
	}
	return hits, missing
}

// GetMultiple is getMultiple().
func (c *MemoryCache) GetMultiple(_ context.Context, cids []string, allowInvalid bool) (map[string]*Item, []string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	hits, missing := c.getMultiple(cids, allowInvalid)
	return itemMap(hits), missing, nil
}

func itemMap(items []*Item) map[string]*Item {
	m := make(map[string]*Item, len(items))
	for _, it := range items {
		m[it.CID] = it
	}
	return m
}

// set stores an item at the most recent end, keeping an existing item's position (the caller
// holds mu).
func (c *MemoryCache) set(cid string, data any, expire int64, tags []string) {
	tags = slices.Compact(sortedStable(tags))
	it := &Item{CID: cid, Data: data, Created: float64(c.time.RequestTime()), Expire: expire, Tags: tags}
	if e, ok := c.index[cid]; ok {
		e.Value = it
		return
	}
	c.index[cid] = c.order.PushBack(it)
}

// sortedStable is array_unique() without sorting: first occurrences, in order.
func sortedStable(tags []string) []string {
	return mergeUnique([][]string{tags})
}

// Set is set().
func (c *MemoryCache) Set(_ context.Context, cid string, data any, expire int64, tags []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.set(cid, data, expire, tags)
	return nil
}

// SetMultiple is setMultiple().
func (c *MemoryCache) SetMultiple(ctx context.Context, items []SetItem) error {
	for _, it := range items {
		if err := c.Set(ctx, it.CID, it.Data, it.Expire, it.Tags); err != nil {
			return err
		}
	}
	return nil
}

func (c *MemoryCache) remove(cid string) {
	if e, ok := c.index[cid]; ok {
		c.order.Remove(e)
		delete(c.index, cid)
	}
}

// Delete is delete().
func (c *MemoryCache) Delete(_ context.Context, cid string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.remove(cid)
	return nil
}

// DeleteMultiple is deleteMultiple().
func (c *MemoryCache) DeleteMultiple(_ context.Context, cids []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, cid := range cids {
		c.remove(cid)
	}
	return nil
}

// DeleteAll is deleteAll().
func (c *MemoryCache) DeleteAll(context.Context) error {
	c.Reset()
	return nil
}

func (c *MemoryCache) invalidate(cid string) {
	if e, ok := c.index[cid]; ok {
		e.Value.(*Item).Expire = c.time.RequestTime() - 1
	}
}

// Invalidate is invalidate().
func (c *MemoryCache) Invalidate(_ context.Context, cid string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.invalidate(cid)
	return nil
}

// InvalidateMultiple is invalidateMultiple().
func (c *MemoryCache) InvalidateMultiple(_ context.Context, cids []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, cid := range cids {
		c.invalidate(cid)
	}
	return nil
}

// InvalidateTags is invalidateTags().
func (c *MemoryCache) InvalidateTags(_ context.Context, tags []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for e := c.order.Front(); e != nil; e = e.Next() {
		it := e.Value.(*Item)
		if hasAny(it.Tags, tags) {
			it.Expire = c.time.RequestTime() - 1
		}
	}
	return nil
}

func hasAny(have, want []string) bool {
	for _, t := range want {
		if slices.Contains(have, t) {
			return true
		}
	}
	return false
}

// InvalidateAll is invalidateAll() (deprecated in Drupal 11.2).
func (c *MemoryCache) InvalidateAll(context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for e := c.order.Front(); e != nil; e = e.Next() {
		e.Value.(*Item).Expire = c.time.RequestTime() - 1
	}
	return nil
}

// GarbageCollection is garbageCollection().
func (c *MemoryCache) GarbageCollection(context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.time.RequestTime()
	for e := c.order.Front(); e != nil; {
		next := e.Next()
		if it := e.Value.(*Item); it.Expire != Permanent && it.Expire < now {
			c.remove(it.CID)
		}
		e = next
	}
	return nil
}

// RemoveBin is removeBin().
func (c *MemoryCache) RemoveBin(context.Context) error {
	c.Reset()
	return nil
}

// Reset is reset().
func (c *MemoryCache) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.order.Init()
	c.index = map[string]*list.Element{}
}

// LruMemoryCache is Drupal\Core\Cache\MemoryCache\LruMemoryCache: a MemoryCache holding at
// most a fixed number of items, evicting the least recently used. Reads of valid items mark
// them used; invalidated items become the least recently used.
type LruMemoryCache struct {
	*MemoryCache
	slots int
}

// NewLruMemoryCache is `new LruMemoryCache($time, $allowed_slots)`.
func NewLruMemoryCache(time RequestTimer, allowedSlots int) *LruMemoryCache {
	return &LruMemoryCache{MemoryCache: NewMemoryCache(time), slots: allowedSlots}
}

// handleHits is handleCacheHits(): valid hits move to the most recent end, in order.
func (c *LruMemoryCache) handleHits(items []*Item) {
	for _, it := range items {
		if it.Valid {
			c.order.MoveToBack(c.index[it.CID])
		}
	}
}

// Get is get().
func (c *LruMemoryCache) Get(_ context.Context, cid string, allowInvalid bool) (*Item, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	it := c.get(cid, allowInvalid)
	if it != nil {
		c.handleHits([]*Item{it})
	}
	return it, nil
}

// GetMultiple is getMultiple().
func (c *LruMemoryCache) GetMultiple(_ context.Context, cids []string, allowInvalid bool) (map[string]*Item, []string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	hits, missing := c.getMultiple(cids, allowInvalid)
	c.handleHits(hits)
	return itemMap(hits), missing, nil
}

// Set is set(): a new item evicts the least recently used one when the cache is full; an
// existing item becomes the most recently used.
func (c *LruMemoryCache) Set(_ context.Context, cid string, data any, expire int64, tags []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.index[cid]; ok {
		c.remove(cid)
	} else if c.order.Len() > c.slots-1 {
		if front := c.order.Front(); front != nil {
			c.remove(front.Value.(*Item).CID)
		}
	}
	c.set(cid, data, expire, tags)
	return nil
}

// SetMultiple is setMultiple().
func (c *LruMemoryCache) SetMultiple(ctx context.Context, items []SetItem) error {
	for _, it := range items {
		if err := c.Set(ctx, it.CID, it.Data, it.Expire, it.Tags); err != nil {
			return err
		}
	}
	return nil
}

// Invalidate is invalidate().
func (c *LruMemoryCache) Invalidate(ctx context.Context, cid string) error {
	return c.InvalidateMultiple(ctx, []string{cid})
}

// InvalidateMultiple is invalidateMultiple(): the invalidated items, in cids order, become
// the least recently used.
func (c *LruMemoryCache) InvalidateMultiple(_ context.Context, cids []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var moved []*list.Element
	seen := map[string]bool{}
	for _, cid := range cids {
		if e, ok := c.index[cid]; ok && !seen[cid] {
			seen[cid] = true
			c.invalidate(cid)
			moved = append(moved, e)
		}
	}
	for i := len(moved) - 1; i >= 0; i-- {
		c.order.MoveToFront(moved[i])
	}
	return nil
}

// InvalidateTags is invalidateTags(): items with any of the tags are removed.
func (c *LruMemoryCache) InvalidateTags(_ context.Context, tags []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for e := c.order.Front(); e != nil; {
		next := e.Next()
		if it := e.Value.(*Item); hasAny(it.Tags, tags) {
			c.remove(it.CID)
		}
		e = next
	}
	return nil
}

package cache

import (
	"context"
	"maps"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
)

// collectorLockSuffix completes the lock name, cid + ":" + __CLASS__ in PHP.
const collectorLockSuffix = `:Drupal\Core\Cache\CacheCollector`

// Collector is Drupal\Core\Cache\CacheCollector: values resolved on demand during a request
// and written back to one cache item at the end of it (Destruct), under a lock, merged with
// what other requests wrote meanwhile.
//
// PHP subclasses override resolveCacheMiss(); here ResolveMiss is the hook, and it may call
// Store and Persist. A Collector belongs to one request and is not safe for concurrent use.
type Collector struct {
	CID   string
	Cache Backend
	Lock  lock.Backend
	Tags  []string
	// Invalidator is the cache_tags.invalidator service, used by Clear when Tags is set.
	Invalidator TagsInvalidator
	// ResolveMiss is resolveCacheMiss(): the value for a key not in storage (nil if none).
	ResolveMiss func(ctx context.Context, key string) (any, error)

	keysToPersist    *orderedSet // key -> persist
	keysToRemove     *orderedSet
	storage          map[string]any
	cacheCreated     float64
	cacheInvalidated bool
	cacheLoaded      bool
}

// orderedSet keeps keys with a bool in insertion order, like the PHP arrays it replaces.
type orderedSet struct {
	keys []string
	val  map[string]bool
}

func (s *orderedSet) set(k string, v bool) {
	if s.val == nil {
		s.val = map[string]bool{}
	}
	if _, ok := s.val[k]; !ok {
		s.keys = append(s.keys, k)
	}
	s.val[k] = v
}

func (s *orderedSet) unset(k string) {
	if _, ok := s.val[k]; !ok {
		return
	}
	delete(s.val, k)
	for i, x := range s.keys {
		if x == k {
			s.keys = append(s.keys[:i], s.keys[i+1:]...)
			break
		}
	}
}

func (s *orderedSet) empty() bool { return s == nil || len(s.keys) == 0 }

// NewCollector is the CacheCollector constructor.
func NewCollector(cid string, cache Backend, lk lock.Backend, tags []string) *Collector {
	c := &Collector{CID: cid, Cache: cache, Lock: lk, Tags: tags}
	c.Reset()
	return c
}

// Has is has().
func (c *Collector) Has(ctx context.Context, key string) (bool, error) {
	if _, err := c.Get(ctx, key); err != nil {
		return false, err
	}
	_, ok := c.storage[key]
	return ok, nil
}

// Get is get().
func (c *Collector) Get(ctx context.Context, key string) (any, error) {
	if err := c.lazyLoad(ctx); err != nil {
		return nil, err
	}
	if v, ok := c.storage[key]; ok {
		return v, nil
	}
	if c.ResolveMiss == nil {
		return nil, nil
	}
	return c.ResolveMiss(ctx, key)
}

// Set is set().
func (c *Collector) Set(ctx context.Context, key string, value any) error {
	if err := c.lazyLoad(ctx); err != nil {
		return err
	}
	c.storage[key] = value
	c.keysToRemove.unset(key)
	return c.invalidate(ctx)
}

// Delete is delete().
func (c *Collector) Delete(ctx context.Context, key string) error {
	if err := c.lazyLoad(ctx); err != nil {
		return err
	}
	delete(c.storage, key)
	c.keysToRemove.set(key, true)
	c.keysToPersist.unset(key)
	return c.invalidate(ctx)
}

// Store sets a value in the collected storage without invalidating the cache, as subclasses
// write $this->storage[$key] in resolveCacheMiss().
func (c *Collector) Store(key string, value any) { c.storage[key] = value }

// Stored reports the value in storage, without resolving a miss.
func (c *Collector) Stored(key string) (any, bool) {
	v, ok := c.storage[key]
	return v, ok
}

// Persist is persist(): whether key is written to the cache at the end of the request.
func (c *Collector) Persist(key string, persist bool) { c.keysToPersist.set(key, persist) }

// updateCache is updateCache().
func (c *Collector) updateCache(ctx context.Context, useLock bool) error {
	data := map[string]any{}
	for _, k := range c.keysToPersist.keys {
		if c.keysToPersist.val[k] {
			data[k] = c.storage[k]
		}
	}
	if len(data) == 0 && c.keysToRemove.empty() {
		return nil
	}
	lockName := c.CID + collectorLockSuffix
	acquired := true
	if useLock {
		var err error
		if acquired, err = c.Lock.Acquire(ctx, lockName, 30); err != nil {
			return err
		}
	}
	if acquired {
		cached, err := c.Cache.Get(ctx, c.CID, c.cacheInvalidated)
		if err != nil {
			return err
		}
		if cached != nil {
			// Another request changed the item since it was loaded: drop it rather than
			// write stale data.
			if c.cacheInvalidated && cached.Created != c.cacheCreated {
				if err := c.Cache.Delete(ctx, c.CID); err != nil {
					return err
				}
				return c.Lock.Release(ctx, lockName)
			}
			// The item was written after this request started without it: leave it. (As in
			// Drupal, the lock is not released here; it expires.)
			if c.cacheCreated == 0 {
				return nil
			}
			merged, _ := cached.Data.(map[string]any)
			merged = maps.Clone(merged)
			if merged == nil {
				merged = map[string]any{}
			}
			maps.Copy(merged, data)
			data = merged
		} else if c.cacheCreated != 0 {
			// The item was deleted since it was loaded: another request cleared it.
			if useLock {
				return c.Lock.Release(ctx, lockName)
			}
			return nil
		}
		for _, k := range c.keysToRemove.keys {
			delete(data, k)
		}
		if err := c.Cache.Set(ctx, c.CID, data, Permanent, c.Tags); err != nil {
			return err
		}
		if useLock {
			if err := c.Lock.Release(ctx, lockName); err != nil {
				return err
			}
		}
	}
	c.keysToPersist = &orderedSet{}
	c.keysToRemove = &orderedSet{}
	return nil
}

// UpdateCache is updateCache(): writes the persisted keys back to the cache item now.
// useLock false skips the lock (the caller holds it).
func (c *Collector) UpdateCache(ctx context.Context, useLock bool) error {
	return c.updateCache(ctx, useLock)
}

// Reset is reset(): drops the collected data; the cache is read again on next use.
func (c *Collector) Reset() {
	c.storage = map[string]any{}
	c.keysToPersist = &orderedSet{}
	c.keysToRemove = &orderedSet{}
	c.cacheLoaded = false
}

// Clear is clear(): Reset, then invalidate the tags or, without tags, delete the item.
func (c *Collector) Clear(ctx context.Context) error {
	c.Reset()
	if len(c.Tags) > 0 {
		if c.Invalidator == nil {
			return nil
		}
		return c.Invalidator.InvalidateTags(ctx, c.Tags)
	}
	return c.Cache.Delete(ctx, c.CID)
}

// Destruct is destruct(): writes the collected data back and resets. The host calls it at
// the end of the request (DestructableInterface).
func (c *Collector) Destruct(ctx context.Context) error {
	err := c.updateCache(ctx, true)
	c.Reset()
	return err
}

// lazyLoad is lazyLoadCache().
func (c *Collector) lazyLoad(ctx context.Context) error {
	if c.cacheLoaded {
		return nil
	}
	c.cacheLoaded = true
	cached, err := c.Cache.Get(ctx, c.CID, false)
	if err != nil || cached == nil {
		return err
	}
	c.cacheCreated = cached.Created
	if m, ok := cached.Data.(map[string]any); ok {
		c.storage = maps.Clone(m)
	}
	return nil
}

// invalidate is invalidateCache().
func (c *Collector) invalidate(ctx context.Context) error {
	c.cacheInvalidated = true
	return c.Cache.Invalidate(ctx, c.CID)
}

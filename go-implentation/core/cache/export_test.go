package cache

// Contents returns a MemoryCache's items in order without touching LRU state, as
// LruMemoryCacheTest::assertCacheData() reads the protected $cache by reflection.
func Contents(c *MemoryCache) []*Item {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []*Item
	for e := c.order.Front(); e != nil; e = e.Next() {
		out = append(out, e.Value.(*Item))
	}
	return out
}

// SetCacheCreated sets the protected $cacheCreated, as CacheCollectorHelper::setCacheCreated()
// does.
func SetCacheCreated(c *Collector, created float64) { c.cacheCreated = created }

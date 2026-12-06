// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/LruMemoryCacheTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// nowTime is the mocked TimeInterface whose getRequestTime() calls time().
type nowTime struct{}

func (nowTime) RequestTime() int64 { return time.Now().Unix() }

// getLruMemoryCache is LruMemoryCacheTest::getLruMemoryCache().
func getLruMemoryCache(slots int) *cache.LruMemoryCache {
	return cache.NewLruMemoryCache(nowTime{}, slots)
}

// entry is one [cid, data] row; integer cids are written as their decimal strings.
type entry struct {
	cid  any
	data string
}

func cid(v any) string { return fmt.Sprint(v) }

// assertCacheData is LruMemoryCacheTest::assertCacheData(): the stored items, in order,
// read without touching the LRU order.
func assertCacheData(t *testing.T, c *cache.LruMemoryCache, data []entry) {
	t.Helper()
	items := cache.Contents(c.MemoryCache)
	byCID := map[string]*cache.Item{}
	var keys []string
	for _, it := range items {
		byCID[it.CID] = it
		keys = append(keys, it.CID)
	}
	var want []string
	for _, e := range data {
		want = append(want, cid(e.cid))
		if it, ok := byCID[cid(e.cid)]; assert.True(t, ok, fmt.Sprintf("%v found in cache.", e.cid)) {
			assert.Same(t, any(e.data), it.Data, fmt.Sprintf("%v found in cache.", e.cid))
		}
	}
	assert.Equal(t, want, keys)
}

func lruGet(t *testing.T, c *cache.LruMemoryCache, key any, allowInvalid bool) *cache.Item {
	t.Helper()
	it, err := c.Get(context.Background(), cid(key), allowInvalid)
	assert.NoError(t, err)
	return it
}

func lruSet(t *testing.T, c *cache.LruMemoryCache, key any, data string, tags ...string) {
	t.Helper()
	assert.NoError(t, c.Set(context.Background(), cid(key), data, cache.Permanent, tags))
}

func lruGetMultiple(t *testing.T, c *cache.LruMemoryCache, cids []string, allowInvalid bool) (map[string]*cache.Item, []string) {
	t.Helper()
	items, missing, err := c.GetMultiple(context.Background(), cids, allowInvalid)
	assert.NoError(t, err)
	return items, missing
}

// LruMemoryCacheTest_testGetSetDelete ports:
//
//	public function testGetSetDelete(): void {
//	  $lru_cache = $this->getLruMemoryCache(3);
//
//	  $cache_data = [
//	    ['sparrow', 'sparrow'],
//	    ['pigeon', 'pigeon'],
//	    ['crow', 'crow'],
//	  ];
//	  foreach ($cache_data as $items) {
//	    $lru_cache->set($items[0], $items[1]);
//	  }
//	  $this->assertCacheData($lru_cache, [
//	    ['sparrow', 'sparrow'],
//	    ['pigeon', 'pigeon'],
//	    ['crow', 'crow'],
//	  ]);
//
//	  $lru_cache->set('cuckoo', 'cuckoo');
//	  $this->assertCacheData($lru_cache, [
//	    ['pigeon', 'pigeon'],
//	    ['crow', 'crow'],
//	    ['cuckoo', 'cuckoo'],
//	  ]);
//
//	  // Now bring pigeon to the most recently used spot.
//	  $lru_cache->get('pigeon');
//	  $this->assertCacheData($lru_cache, [
//	    ['crow', 'crow'],
//	    ['cuckoo', 'cuckoo'],
//	    ['pigeon', 'pigeon'],
//	  ]);
//
//	  // Confirm that setting the same item multiple times only uses one slot.
//	  $lru_cache->set('bigger_cuckoo', 'bigger_cuckoo');
//	  $lru_cache->set('bigger_cuckoo', 'bigger_cuckoo');
//	  $lru_cache->set('bigger_cuckoo', 'bigger_cuckoo');
//	  $lru_cache->set('bigger_cuckoo', 'bigger_cuckoo');
//	  $lru_cache->set('bigger_cuckoo', 'bigger_cuckoo');
//	  $this->assertCacheData($lru_cache, [
//	    ['cuckoo', 'cuckoo'],
//	    ['pigeon', 'pigeon'],
//	    ['bigger_cuckoo', 'bigger_cuckoo'],
//	  ]);
//
//	  // Confirm that deleting the same item multiple times only frees up one
//	  // slot.
//	  $lru_cache->delete('bigger_cuckoo');
//	  $lru_cache->delete('bigger_cuckoo');
//	  $lru_cache->delete('bigger_cuckoo');
//	  $lru_cache->delete('bigger_cuckoo');
//	  $lru_cache->delete('bigger_cuckoo');
//	  $lru_cache->delete('bigger_cuckoo');
//	  $this->assertCacheData($lru_cache, [
//	    ['cuckoo', 'cuckoo'],
//	    ['pigeon', 'pigeon'],
//	  ]);
//	  $lru_cache->set('crow', 'crow');
//
//	  $this->assertCacheData($lru_cache, [
//	    ['cuckoo', 'cuckoo'],
//	    ['pigeon', 'pigeon'],
//	    ['crow', 'crow'],
//	  ]);
//
//	  // Ensure nothing changes on cache miss for ::get().
//	  $this->assertFalse($lru_cache->get('dodo'));
//	  $this->assertCacheData($lru_cache, [
//	    ['cuckoo', 'cuckoo'],
//	    ['pigeon', 'pigeon'],
//	    ['crow', 'crow'],
//	  ]);
//
//	  // Ensure nothing changes on cache miss for ::getMultiple().
//	  $cids = ['dodo', 'great_auk'];
//	  $this->assertEmpty($lru_cache->getMultiple($cids));
//	  $this->assertCacheData($lru_cache, [
//	    ['cuckoo', 'cuckoo'],
//	    ['pigeon', 'pigeon'],
//	    ['crow', 'crow'],
//	  ]);
//	  $this->assertSame(['dodo', 'great_auk'], $cids);
//
//	  $cids = ['pigeon', 'cuckoo'];
//	  $lru_cache->getMultiple($cids);
//	  // @todo This result suggests the order of the arguments in the
//	  //   \Drupal\Core\Cache\MemoryBackend::getMultiple() array_intersect_key()
//	  //   should be swapped as this order of the cache items returned should
//	  //   probably be in the same order as the passed in $cache_data. I.e. cuckoo
//	  //   should be at the ends of the array and not crow.
//	  $this->assertCacheData($lru_cache, [
//	    ['crow', 'crow'],
//	    ['cuckoo', 'cuckoo'],
//	    ['pigeon', 'pigeon'],
//	  ]);
//	  $this->assertEmpty($cids);
//	}
func LruMemoryCacheTest_testGetSetDelete(t *testing.T) {
	ctx := context.Background()
	lru := getLruMemoryCache(3)
	for _, e := range []entry{{"sparrow", "sparrow"}, {"pigeon", "pigeon"}, {"crow", "crow"}} {
		lruSet(t, lru, e.cid, e.data)
	}
	assertCacheData(t, lru, []entry{{"sparrow", "sparrow"}, {"pigeon", "pigeon"}, {"crow", "crow"}})

	lruSet(t, lru, "cuckoo", "cuckoo")
	assertCacheData(t, lru, []entry{{"pigeon", "pigeon"}, {"crow", "crow"}, {"cuckoo", "cuckoo"}})

	// Now bring pigeon to the most recently used spot.
	lruGet(t, lru, "pigeon", false)
	assertCacheData(t, lru, []entry{{"crow", "crow"}, {"cuckoo", "cuckoo"}, {"pigeon", "pigeon"}})

	// Confirm that setting the same item multiple times only uses one slot.
	for i := 0; i < 5; i++ {
		lruSet(t, lru, "bigger_cuckoo", "bigger_cuckoo")
	}
	assertCacheData(t, lru, []entry{{"cuckoo", "cuckoo"}, {"pigeon", "pigeon"}, {"bigger_cuckoo", "bigger_cuckoo"}})

	// Confirm that deleting the same item multiple times only frees up one slot.
	for i := 0; i < 6; i++ {
		assert.NoError(t, lru.Delete(ctx, "bigger_cuckoo"))
	}
	assertCacheData(t, lru, []entry{{"cuckoo", "cuckoo"}, {"pigeon", "pigeon"}})
	lruSet(t, lru, "crow", "crow")
	assertCacheData(t, lru, []entry{{"cuckoo", "cuckoo"}, {"pigeon", "pigeon"}, {"crow", "crow"}})

	// Ensure nothing changes on cache miss for ::get().
	assert.True(t, lruGet(t, lru, "dodo", false) == nil, "assertFalse(get('dodo'))")
	assertCacheData(t, lru, []entry{{"cuckoo", "cuckoo"}, {"pigeon", "pigeon"}, {"crow", "crow"}})

	// Ensure nothing changes on cache miss for ::getMultiple().
	items, cids := lruGetMultiple(t, lru, []string{"dodo", "great_auk"}, false)
	assert.Equal(t, 0, len(items), "assertEmpty(getMultiple())")
	assertCacheData(t, lru, []entry{{"cuckoo", "cuckoo"}, {"pigeon", "pigeon"}, {"crow", "crow"}})
	assert.Same(t, []string{"dodo", "great_auk"}, cids)

	_, cids = lruGetMultiple(t, lru, []string{"pigeon", "cuckoo"}, false)
	// @todo (Drupal): hits come back in cache order, not in $cids order, so crow ends up
	// first rather than cuckoo last.
	assertCacheData(t, lru, []entry{{"crow", "crow"}, {"cuckoo", "cuckoo"}, {"pigeon", "pigeon"}})
	assert.Equal(t, 0, len(cids), "assertEmpty($cids)")
}

// LruMemoryCacheTest_testSetNumericKeys ports:
//
//	public function testSetNumericKeys(): void {
//	  $lru_cache = $this->getLruMemoryCache(3);
//
//	  $cache_data = [
//	    [4, 'sparrow'],
//	    [10, 'pigeon'],
//	    [7, 'crow'],
//	  ];
//	  foreach ($cache_data as $item) {
//	    $lru_cache->set($item[0], $item[1]);
//	  }
//	  $this->assertCacheData($lru_cache, $cache_data);
//
//	  $lru_cache->set(1, 'cuckoo');
//	  $this->assertCacheData($lru_cache, [
//	    [10, 'pigeon'],
//	    [7, 'crow'],
//	    [1, 'cuckoo'],
//	  ]);
//
//	  $lru_cache->set(7, 'crow');
//	  $this->assertCacheData($lru_cache, [
//	    [10, 'pigeon'],
//	    [1, 'cuckoo'],
//	    [7, 'crow'],
//	  ]);
//	}
func LruMemoryCacheTest_testSetNumericKeys(t *testing.T) {
	// adapt: integer cids are their decimal strings.
	lru := getLruMemoryCache(3)
	data := []entry{{4, "sparrow"}, {10, "pigeon"}, {7, "crow"}}
	for _, e := range data {
		lruSet(t, lru, e.cid, e.data)
	}
	assertCacheData(t, lru, data)

	lruSet(t, lru, 1, "cuckoo")
	assertCacheData(t, lru, []entry{{10, "pigeon"}, {7, "crow"}, {1, "cuckoo"}})

	lruSet(t, lru, 7, "crow")
	assertCacheData(t, lru, []entry{{10, "pigeon"}, {1, "cuckoo"}, {7, "crow"}})
}

// LruMemoryCacheTest_testSetMultiple ports:
//
//	public function testSetMultiple(): void {
//	  $lru_cache = $this->getLruMemoryCache(3);
//
//	  $lru_cache->setMultiple([
//	    'sparrow' => ['data' => 'sparrow'],
//	    'pigeon' => ['data' => 'pigeon'],
//	    'crow' => ['data' => 'crow'],
//	  ]);
//	  $this->assertCacheData($lru_cache, [
//	    ['sparrow', 'sparrow'],
//	    ['pigeon', 'pigeon'],
//	    ['crow', 'crow'],
//	  ]);
//
//	  $lru_cache->setMultiple([
//	    'sparrow' => ['data' => 'sparrow2'],
//	    'bluejay' => ['data' => 'bluejay'],
//	  ]);
//	  $this->assertCacheData($lru_cache, [
//	    ['crow', 'crow'],
//	    ['sparrow', 'sparrow2'],
//	    ['bluejay', 'bluejay'],
//	  ]);
//
//	  $lru_cache->setMultiple([
//	    3 => ['data' => 'pigeon'],
//	    2 => ['data' => 'eagle'],
//	    1 => ['data' => 'wren'],
//	  ]);
//	  $this->assertCacheData($lru_cache, [
//	    [3, 'pigeon'],
//	    [2, 'eagle'],
//	    [1, 'wren'],
//	  ]);
//
//	  $lru_cache->setMultiple([
//	    2 => ['data' => 'eagle2'],
//	    4 => ['data' => 'cuckoo'],
//	  ]);
//	  $this->assertCacheData($lru_cache, [
//	    [1, 'wren'],
//	    [2, 'eagle2'],
//	    [4, 'cuckoo'],
//	  ]);
//	}
func LruMemoryCacheTest_testSetMultiple(t *testing.T) {
	// adapt: PHP's ['cid' => ['data' => …]] becomes ordered cache.SetItem values (no 'expire'
	// key means Permanent); integer cids are their decimal strings.
	ctx := context.Background()
	lru := getLruMemoryCache(3)
	setMultiple := func(items ...entry) {
		var s []cache.SetItem
		for _, e := range items {
			s = append(s, cache.SetItem{CID: cid(e.cid), Data: e.data, Expire: cache.Permanent})
		}
		assert.NoError(t, lru.SetMultiple(ctx, s))
	}

	setMultiple(entry{"sparrow", "sparrow"}, entry{"pigeon", "pigeon"}, entry{"crow", "crow"})
	assertCacheData(t, lru, []entry{{"sparrow", "sparrow"}, {"pigeon", "pigeon"}, {"crow", "crow"}})

	setMultiple(entry{"sparrow", "sparrow2"}, entry{"bluejay", "bluejay"})
	assertCacheData(t, lru, []entry{{"crow", "crow"}, {"sparrow", "sparrow2"}, {"bluejay", "bluejay"}})

	setMultiple(entry{3, "pigeon"}, entry{2, "eagle"}, entry{1, "wren"})
	assertCacheData(t, lru, []entry{{3, "pigeon"}, {2, "eagle"}, {1, "wren"}})

	setMultiple(entry{2, "eagle2"}, entry{4, "cuckoo"})
	assertCacheData(t, lru, []entry{{1, "wren"}, {2, "eagle2"}, {4, "cuckoo"}})
}

// LruMemoryCacheTest_testInvalidate ports:
//
//	public function testInvalidate(): void {
//	  $lru_cache = $this->getLruMemoryCache(3);
//
//	  $cache_data = [
//	    ['sparrow', 'sparrow'],
//	    ['pigeon', 'pigeon'],
//	    ['crow', 'crow'],
//	  ];
//	  foreach ($cache_data as $items) {
//	    $lru_cache->set($items[0], $items[1]);
//	  }
//	  $this->assertCacheData($lru_cache, [
//	    ['sparrow', 'sparrow'],
//	    ['pigeon', 'pigeon'],
//	    ['crow', 'crow'],
//	  ]);
//	  $lru_cache->invalidate('crow');
//	  $this->assertCacheData($lru_cache, [
//	    ['crow', 'crow'],
//	    ['sparrow', 'sparrow'],
//	    ['pigeon', 'pigeon'],
//	  ]);
//	  $this->assertFalse($lru_cache->get('crow'));
//	  // Ensure that getting an invalid cache does not move it to the end of the
//	  // array.
//	  $this->assertSame('crow', $lru_cache->get('crow', TRUE)->data);
//	  $this->assertCacheData($lru_cache, [
//	    ['crow', 'crow'],
//	    ['sparrow', 'sparrow'],
//	    ['pigeon', 'pigeon'],
//	  ]);
//	  $lru_cache->set('cuckoo', 'cuckoo', LruMemoryCache::CACHE_PERMANENT, ['cuckoo']);
//	  $this->assertCacheData($lru_cache, [
//	    ['sparrow', 'sparrow'],
//	    ['pigeon', 'pigeon'],
//	    ['cuckoo', 'cuckoo'],
//	  ]);
//	  $lru_cache->invalidateTags(['cuckoo']);
//	  $this->assertFalse($lru_cache->get('cuckoo'));
//	  $this->assertFalse($lru_cache->get('cuckoo', TRUE));
//	  $lru_cache->set('crow', 'crow');
//	  $this->assertCacheData($lru_cache, [
//	    ['sparrow', 'sparrow'],
//	    ['pigeon', 'pigeon'],
//	    ['crow', 'crow'],
//	  ]);
//
//	  $lru_cache->invalidateMultiple(['pigeon', 'crow']);
//	  $cids = ['pigeon', 'crow'];
//	  $this->assertEmpty($lru_cache->getMultiple($cids));
//	  $this->assertSame(['pigeon', 'crow'], $cids);
//	  $this->assertCount(2, $lru_cache->getMultiple($cids, TRUE));
//	  $this->assertSame([], $cids);
//	  $this->assertCacheData($lru_cache, [
//	    ['pigeon', 'pigeon'],
//	    ['crow', 'crow'],
//	    ['sparrow', 'sparrow'],
//	  ]);
//	  $lru_cache->set('duck', 'duck');
//	  $lru_cache->set('chicken', 'chicken');
//	  $this->assertCacheData($lru_cache, [
//	    ['sparrow', 'sparrow'],
//	    ['duck', 'duck'],
//	    ['chicken', 'chicken'],
//	  ]);
//	}
func LruMemoryCacheTest_testInvalidate(t *testing.T) {
	ctx := context.Background()
	lru := getLruMemoryCache(3)
	for _, e := range []entry{{"sparrow", "sparrow"}, {"pigeon", "pigeon"}, {"crow", "crow"}} {
		lruSet(t, lru, e.cid, e.data)
	}
	assertCacheData(t, lru, []entry{{"sparrow", "sparrow"}, {"pigeon", "pigeon"}, {"crow", "crow"}})

	assert.NoError(t, lru.Invalidate(ctx, "crow"))
	assertCacheData(t, lru, []entry{{"crow", "crow"}, {"sparrow", "sparrow"}, {"pigeon", "pigeon"}})
	assert.True(t, lruGet(t, lru, "crow", false) == nil, "assertFalse(get('crow'))")
	// Ensure that getting an invalid cache does not move it to the end of the array.
	if it := lruGet(t, lru, "crow", true); assert.True(t, it != nil) {
		assert.Same(t, any("crow"), it.Data)
	}
	assertCacheData(t, lru, []entry{{"crow", "crow"}, {"sparrow", "sparrow"}, {"pigeon", "pigeon"}})

	lruSet(t, lru, "cuckoo", "cuckoo", "cuckoo")
	assertCacheData(t, lru, []entry{{"sparrow", "sparrow"}, {"pigeon", "pigeon"}, {"cuckoo", "cuckoo"}})
	assert.NoError(t, lru.InvalidateTags(ctx, []string{"cuckoo"}))
	assert.True(t, lruGet(t, lru, "cuckoo", false) == nil, "assertFalse(get('cuckoo'))")
	assert.True(t, lruGet(t, lru, "cuckoo", true) == nil, "assertFalse(get('cuckoo', TRUE))")

	lruSet(t, lru, "crow", "crow")
	assertCacheData(t, lru, []entry{{"sparrow", "sparrow"}, {"pigeon", "pigeon"}, {"crow", "crow"}})

	assert.NoError(t, lru.InvalidateMultiple(ctx, []string{"pigeon", "crow"}))
	items, cids := lruGetMultiple(t, lru, []string{"pigeon", "crow"}, false)
	assert.Equal(t, 0, len(items), "assertEmpty(getMultiple())")
	assert.Same(t, []string{"pigeon", "crow"}, cids)
	items, cids = lruGetMultiple(t, lru, cids, true)
	assert.Equal(t, 2, len(items), "assertCount(2, getMultiple($cids, TRUE))")
	assert.Equal(t, 0, len(cids), "assertSame([], $cids)")
	assertCacheData(t, lru, []entry{{"pigeon", "pigeon"}, {"crow", "crow"}, {"sparrow", "sparrow"}})

	lruSet(t, lru, "duck", "duck")
	lruSet(t, lru, "chicken", "chicken")
	assertCacheData(t, lru, []entry{{"sparrow", "sparrow"}, {"duck", "duck"}, {"chicken", "chicken"}})
}

// LruMemoryCacheTest_testInvalidateNumeric ports:
//
//	public function testInvalidateNumeric(): void {
//	  $lru_cache = $this->getLruMemoryCache(3);
//
//	  $cache_data = [
//	    [3, 'sparrow'],
//	    [10, 'pigeon'],
//	    [5, 'crow'],
//	  ];
//	  foreach ($cache_data as $items) {
//	    $lru_cache->set($items[0], $items[1], tags: ['bird']);
//	  }
//	  $this->assertCacheData($lru_cache, [
//	    [3, 'sparrow'],
//	    [10, 'pigeon'],
//	    [5, 'crow'],
//	  ]);
//
//	  // Invalidate something not in the cache and ensure nothing changes.
//	  $lru_cache->invalidate(0);
//	  $this->assertCacheData($lru_cache, [
//	    [3, 'sparrow'],
//	    [10, 'pigeon'],
//	    [5, 'crow'],
//	  ]);
//
//	  $lru_cache->invalidate(10);
//	  $this->assertCacheData($lru_cache, [
//	    [10, 'pigeon'],
//	    [3, 'sparrow'],
//	    [5, 'crow'],
//	  ]);
//	  $this->assertFalse($lru_cache->get(10));
//	  $this->assertSame('pigeon', $lru_cache->get(10, TRUE)->data);
//
//	  $lru_cache->invalidateTags(['mammal']);
//	  $this->assertCacheData($lru_cache, [
//	    [10, 'pigeon'],
//	    [3, 'sparrow'],
//	    [5, 'crow'],
//	  ]);
//	  $this->assertSame('sparrow', $lru_cache->get(3)->data);
//	  $this->assertCacheData($lru_cache, [
//	    [10, 'pigeon'],
//	    [5, 'crow'],
//	    [3, 'sparrow'],
//	  ]);
//
//	  $lru_cache->invalidateTags(['mammal', 'bird']);
//	  $this->assertFalse($lru_cache->get(3));
//	  $this->assertFalse($lru_cache->get(10));
//	  $this->assertFalse($lru_cache->get(5));
//	  $this->assertCacheData($lru_cache, []);
//	}
func LruMemoryCacheTest_testInvalidateNumeric(t *testing.T) {
	// adapt: integer cids are their decimal strings.
	ctx := context.Background()
	lru := getLruMemoryCache(3)
	for _, e := range []entry{{3, "sparrow"}, {10, "pigeon"}, {5, "crow"}} {
		lruSet(t, lru, e.cid, e.data, "bird")
	}
	assertCacheData(t, lru, []entry{{3, "sparrow"}, {10, "pigeon"}, {5, "crow"}})

	// Invalidate something not in the cache and ensure nothing changes.
	assert.NoError(t, lru.Invalidate(ctx, cid(0)))
	assertCacheData(t, lru, []entry{{3, "sparrow"}, {10, "pigeon"}, {5, "crow"}})

	assert.NoError(t, lru.Invalidate(ctx, cid(10)))
	assertCacheData(t, lru, []entry{{10, "pigeon"}, {3, "sparrow"}, {5, "crow"}})
	assert.True(t, lruGet(t, lru, 10, false) == nil, "assertFalse(get(10))")
	if it := lruGet(t, lru, 10, true); assert.True(t, it != nil) {
		assert.Same(t, any("pigeon"), it.Data)
	}

	assert.NoError(t, lru.InvalidateTags(ctx, []string{"mammal"}))
	assertCacheData(t, lru, []entry{{10, "pigeon"}, {3, "sparrow"}, {5, "crow"}})
	if it := lruGet(t, lru, 3, false); assert.True(t, it != nil) {
		assert.Same(t, any("sparrow"), it.Data)
	}
	assertCacheData(t, lru, []entry{{10, "pigeon"}, {5, "crow"}, {3, "sparrow"}})

	assert.NoError(t, lru.InvalidateTags(ctx, []string{"mammal", "bird"}))
	assert.True(t, lruGet(t, lru, 3, false) == nil, "assertFalse(get(3))")
	assert.True(t, lruGet(t, lru, 10, false) == nil, "assertFalse(get(10))")
	assert.True(t, lruGet(t, lru, 5, false) == nil, "assertFalse(get(5))")
	assertCacheData(t, lru, []entry{})
}

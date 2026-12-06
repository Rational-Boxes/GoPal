// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/ChainedFastBackendTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// cfMock is a mocked CacheBackendInterface for ChainedFastBackendTest: get() and
// getMultiple() return what onGet and onGetMultiple give (PHPUnit's NULL / [] by default), and
// calls are recorded.
type cfMock struct {
	cache.NullBackend
	onGet         func(cid string) *cache.Item
	onGetMultiple func(cids []string) []*cache.Item
	gets          []string
	getMultiples  [][]string
	sets          []cfSet
	setMultiples  int
}

type cfSet struct {
	cid    string
	data   any
	expire int64
}

func (m *cfMock) Get(_ context.Context, cid string, _ bool) (*cache.Item, error) {
	m.gets = append(m.gets, cid)
	if m.onGet != nil {
		return m.onGet(cid), nil
	}
	return nil, nil
}

func (m *cfMock) GetMultiple(_ context.Context, cids []string, _ bool) (map[string]*cache.Item, []string, error) {
	m.getMultiples = append(m.getMultiples, slices.Clone(cids))
	items := map[string]*cache.Item{}
	if m.onGetMultiple != nil {
		for _, it := range m.onGetMultiple(cids) {
			items[it.CID] = it
		}
	}
	var missing []string
	for _, cid := range cids {
		if _, ok := items[cid]; !ok {
			missing = append(missing, cid)
		}
	}
	return items, missing, nil
}

func (m *cfMock) Set(_ context.Context, cid string, data any, expire int64, _ []string) error {
	m.sets = append(m.sets, cfSet{cid, data, expire})
	return nil
}

func (m *cfMock) SetMultiple(context.Context, []cache.SetItem) error {
	m.setMultiples++
	return nil
}

// timestampCID is ChainedFastBackend::LAST_WRITE_TIMESTAMP_PREFIX . 'cache_foo'.
const timestampCID = cache.LastWriteTimestampPrefix + "cache_foo"

func cfGet(t *testing.T, b *cache.ChainedFastBackend, cid string, allowInvalid bool) *cache.Item {
	t.Helper()
	it, err := b.Get(context.Background(), cid, allowInvalid)
	assert.NoError(t, err)
	return it
}

// ChainedFastBackendTest_testGetDoesNotHitConsistentBackend ports:
//
//	public function testGetDoesNotHitConsistentBackend(): void {
//	  $consistent_cache = $this->createMock('Drupal\Core\Cache\CacheBackendInterface');
//	  $timestamp_cid = ChainedFastBackend::LAST_WRITE_TIMESTAMP_PREFIX . 'cache_foo';
//	  // Use the request time because that is what we will be comparing against.
//	  $timestamp_item = (object) ['cid' => $timestamp_cid, 'data' => (int) $_SERVER['REQUEST_TIME'] - 60];
//	  $consistent_cache->expects($this->once())
//	    ->method('get')->with($timestamp_cid)
//	    ->willReturn($timestamp_item);
//	  $consistent_cache->expects($this->never())
//	    ->method('getMultiple');
//	  $consistent_cache->expects($this->never())
//	    ->method('set');
//
//	  $fast_cache = new MemoryBackend(new Time());
//	  $fast_cache->set('foo', 'baz');
//
//	  $chained_fast_backend = new ChainedFastBackend(
//	    $consistent_cache,
//	    $fast_cache,
//	    'foo'
//	  );
//	  $this->assertEquals('baz', $chained_fast_backend->get('foo')->data);
//	}
func ChainedFastBackendTest_testGetDoesNotHitConsistentBackend(t *testing.T) {
	// Use the request time because that is what we will be comparing against.
	consistentCache := &cfMock{onGet: func(string) *cache.Item {
		return &cache.Item{CID: timestampCID, Data: time.Now().Unix() - 60}
	}}
	fastCache := cache.NewMemoryBackend(&datetime.Time{})
	assert.NoError(t, fastCache.Set(context.Background(), "foo", "baz", cache.Permanent, nil))

	chainedFastBackend := cache.NewChainedFastBackend(consistentCache, fastCache, "foo")
	if it := cfGet(t, chainedFastBackend, "foo", false); assert.True(t, it != nil) {
		assert.Equal(t, any("baz"), it.Data)
	}
	assert.Equal(t, []string{timestampCID}, consistentCache.gets, "get($timestamp_cid) once")
	assert.Equal(t, 0, len(consistentCache.getMultiples), "getMultiple() never called")
	assert.Equal(t, 0, len(consistentCache.sets), "set() never called")
}

// ChainedFastBackendTest_testSetInvalidDataFastBackend ports:
//
//	public function testSetInvalidDataFastBackend(): void {
//	  $cid = $this->randomString();
//	  $item = (object) [
//	    'cid' => $cid,
//	    'data' => serialize($this->randomObject()),
//	    'created' => ChainedFastBackend::LAST_WRITE_TIMESTAMP_PREFIX . 'cache_foo',
//	    'expire' => Cache::PERMANENT,
//	    'tags' => [],
//	    'valid' => FALSE,
//	  ];
//
//	  $consistent_cache = $this->createMock('Drupal\Core\Cache\CacheBackendInterface');
//
//	  $consistent_cache->expects($this->once())
//	    ->method('get')
//	    ->withAnyParameters()
//	    ->willReturn(FALSE);
//	  $consistent_cache->expects($this->once())
//	    ->method('getMultiple')
//	    ->withAnyParameters()
//	    ->willReturn([$item]);
//
//	  $fast_cache = new MemoryBackend(new Time());
//
//	  $chained_fast_backend = new ChainedFastBackend(
//	    $consistent_cache,
//	    $fast_cache,
//	    'foo'
//	  );
//
//	  // Perform a get using the allowing invalid data parameter.
//	  $this->assertEquals($item, $chained_fast_backend->get($cid, TRUE));
//
//	  // Perform a get directly on the fast cache to guarantee the invalid data
//	  // were not saved there.
//	  $this->assertEquals(NULL, $fast_cache->get($cid), 'Invalid data was not saved on the fast cache.');
//	}
func ChainedFastBackendTest_testSetInvalidDataFastBackend(t *testing.T) {
	// adapt: PHP stores serialize($this->randomObject()) and a string in 'created'; Go stores
	// the object's map and leaves Created zero.
	cid := testkit.RandomString(t, 8)
	item := &cache.Item{
		CID:    cid,
		Data:   utility.NewRandom().Object(4),
		Expire: cache.Permanent,
		Tags:   []string{},
		Valid:  false,
	}
	consistentCache := &cfMock{onGetMultiple: func([]string) []*cache.Item { return []*cache.Item{item} }}
	fastCache := cache.NewMemoryBackend(&datetime.Time{})
	chainedFastBackend := cache.NewChainedFastBackend(consistentCache, fastCache, "foo")

	// Perform a get using the allowing invalid data parameter.
	assert.Equal(t, item, cfGet(t, chainedFastBackend, cid, true))

	// Perform a get directly on the fast cache to guarantee the invalid data were not saved
	// there.
	fast, err := fastCache.Get(context.Background(), cid, false)
	assert.NoError(t, err)
	assert.True(t, fast == nil, "Invalid data was not saved on the fast cache.")
	assert.Equal(t, 1, len(consistentCache.gets), "get() once")
	assert.Equal(t, 1, len(consistentCache.getMultiples), "getMultiple() once")
}

// ChainedFastBackendTest_testSet ports:
//
//	public function testSet(): void {
//	  $consistent_cache = $this->createMock(CacheBackendInterface::class);
//	  $fast_cache = $this->createMock(CacheBackendInterface::class);
//
//	  // The initial write to the fast backend should result in two writes to the
//	  // consistent backend, once to invalidate the last write timestamp and once
//	  // for the item itself. However subsequent writes during the same second
//	  // should only write to the cache item without further invalidations.
//
//	  $consistent_cache->expects($this->exactly(5))
//	    ->method('set');
//	  $fast_cache->expects($this->never())
//	    ->method('set');
//	  $fast_cache->expects($this->never())
//	    ->method('setMultiple');
//
//	  $chained_fast_backend = new ChainedFastBackend(
//	    $consistent_cache,
//	    $fast_cache,
//	    'foo'
//	  );
//	  $chained_fast_backend->set('foo', TRUE);
//	  $chained_fast_backend->set('bar', TRUE);
//	  $chained_fast_backend->set('baz', TRUE);
//	  $chained_fast_backend->set('zoo', TRUE);
//	}
func ChainedFastBackendTest_testSet(t *testing.T) {
	// The initial write results in two writes to the consistent backend, once for the last
	// write timestamp and once for the item; later writes in the same second only write the
	// item.
	consistentCache := &cfMock{}
	fastCache := &cfMock{}
	chainedFastBackend := cache.NewChainedFastBackend(consistentCache, fastCache, "foo")
	ctx := context.Background()
	for _, cid := range []string{"foo", "bar", "baz", "zoo"} {
		assert.NoError(t, chainedFastBackend.Set(ctx, cid, true, cache.Permanent, nil))
	}
	assert.Equal(t, 5, len(consistentCache.sets), "consistent set() exactly 5 times")
	assert.Equal(t, 0, len(fastCache.sets), "fast set() never called")
	assert.Equal(t, 0, fastCache.setMultiples, "fast setMultiple() never called")
}

// ChainedFastBackendTest_testFastBackendGracePeriod ports:
//
//	public function testFastBackendGracePeriod(): void {
//	  $timestamp_item = (object) [
//	    'cid' => ChainedFastBackend::LAST_WRITE_TIMESTAMP_PREFIX . 'cache_foo',
//	    // This is set two seconds in the future so that the grace period before
//	    // writing through to the fast backend is observed.
//	    'data' => time() + 2,
//	  ];
//	  $cache_item = (object) [
//	    'cid' => 'foo',
//	    'data' => 'baz',
//	    'created' => time(),
//	    'expire' => time() + 3600,
//	    'tags' => ['tag'],
//	  ];
//
//	  $consistent_cache = $this->createMock(CacheBackendInterface::class);
//	  $fast_cache = $this->createMock(CacheBackendInterface::class);
//
//	  // We should get a call for the timestamp on the consistent backend.
//	  $consistent_cache->expects($this->once())
//	    ->method('get')
//	    ->with($timestamp_item->cid)
//	    ->willReturn($timestamp_item);
//
//	  // We should get a call for the cache item on the consistent backend.
//	  $consistent_cache->expects($this->once())
//	    ->method('getMultiple')
//	    ->with([$cache_item->cid])
//	    ->willReturn([$cache_item->cid => $cache_item]);
//
//	  // We should not get a call for the cache item on the fast backend.
//	  $fast_cache->expects($this->never())
//	    ->method('getMultiple');
//
//	  // We should not get a call to set the cache item on the fast backend.
//	  $fast_cache->expects($this->never())
//	    ->method('set');
//
//	  $chained_fast_backend = new ChainedFastBackend(
//	    $consistent_cache,
//	    $fast_cache,
//	    'foo'
//	  );
//	  $this->assertEquals('baz', $chained_fast_backend->get('foo')->data);
//	}
func ChainedFastBackendTest_testFastBackendGracePeriod(t *testing.T) {
	now := time.Now().Unix()
	// The timestamp is two seconds in the future, so the grace period before writing through
	// to the fast backend is observed.
	timestampItem := &cache.Item{CID: timestampCID, Data: now + 2}
	cacheItem := &cache.Item{CID: "foo", Data: "baz", Created: float64(now), Expire: now + 3600, Tags: []string{"tag"}}
	consistentCache := &cfMock{
		onGet:         func(string) *cache.Item { return timestampItem },
		onGetMultiple: func([]string) []*cache.Item { return []*cache.Item{cacheItem} },
	}
	fastCache := &cfMock{}
	chainedFastBackend := cache.NewChainedFastBackend(consistentCache, fastCache, "foo")

	if it := cfGet(t, chainedFastBackend, "foo", false); assert.True(t, it != nil) {
		assert.Equal(t, any("baz"), it.Data)
	}
	// A call for the timestamp and for the item on the consistent backend.
	assert.Equal(t, []string{timestampCID}, consistentCache.gets)
	assert.Equal(t, [][]string{{"foo"}}, consistentCache.getMultiples)
	// No call for the item, and no set, on the fast backend.
	assert.Equal(t, 0, len(fastCache.getMultiples), "fast getMultiple() never called")
	assert.Equal(t, 0, len(fastCache.sets), "fast set() never called")
}

// ChainedFastBackendTest_testFallThroughToConsistentCache ports:
//
//	public function testFallThroughToConsistentCache(): void {
//	  // Make the last_write_timestamp two seconds in the past so that everything
//	  // is written back to the fast backend.
//	  $timestamp_item = (object) [
//	    'cid' => ChainedFastBackend::LAST_WRITE_TIMESTAMP_PREFIX . 'cache_foo',
//	    'data' => time() - 2,
//	  ];
//	  $cache_item = (object) [
//	    'cid' => 'foo',
//	    'data' => 'baz',
//	    // The created time is set one minute in the past, e.g. before the
//	    // consistent timestamp.
//	    'created' => time() - 60,
//	    'expire' => time() + 3600,
//	    'tags' => ['tag'],
//	  ];
//
//	  $consistent_cache = $this->createMock(CacheBackendInterface::class);
//	  $fast_cache = $this->createMock(CacheBackendInterface::class);
//
//	  // We should get a call for the timestamp on the consistent backend.
//	  $consistent_cache->expects($this->once())
//	    ->method('get')
//	    ->with($timestamp_item->cid)
//	    ->willReturn($timestamp_item);
//
//	  // We should get a call for the cache item on the consistent backend.
//	  $consistent_cache->expects($this->once())
//	    ->method('getMultiple')
//	    ->with([$cache_item->cid])
//	    ->willReturn([$cache_item->cid => $cache_item]);
//
//	  // We should get a call for the cache item on the fast backend.
//	  $fast_cache->expects($this->once())
//	    ->method('getMultiple')
//	    ->with([$cache_item->cid])
//	    ->willReturn([$cache_item->cid => $cache_item]);
//
//	  // We should get a call to set the cache item on the fast backend.
//	  $fast_cache->expects($this->once())
//	    ->method('set')
//	    ->with($cache_item->cid, $cache_item->data, $cache_item->expire);
//
//	  $chained_fast_backend = new ChainedFastBackend(
//	    $consistent_cache,
//	    $fast_cache,
//	    'foo'
//	  );
//	  $this->assertEquals('baz', $chained_fast_backend->get('foo')->data);
//	}
func ChainedFastBackendTest_testFallThroughToConsistentCache(t *testing.T) {
	now := time.Now().Unix()
	// The last write timestamp is two seconds in the past, so everything is written back to
	// the fast backend.
	timestampItem := &cache.Item{CID: timestampCID, Data: now - 2}
	// Created a minute in the past, before the consistent timestamp.
	cacheItem := &cache.Item{CID: "foo", Data: "baz", Created: float64(now - 60), Expire: now + 3600, Tags: []string{"tag"}}
	consistentCache := &cfMock{
		onGet:         func(string) *cache.Item { return timestampItem },
		onGetMultiple: func([]string) []*cache.Item { return []*cache.Item{cacheItem} },
	}
	fastCache := &cfMock{onGetMultiple: func([]string) []*cache.Item { return []*cache.Item{cacheItem} }}
	chainedFastBackend := cache.NewChainedFastBackend(consistentCache, fastCache, "foo")

	if it := cfGet(t, chainedFastBackend, "foo", false); assert.True(t, it != nil) {
		assert.Equal(t, any("baz"), it.Data)
	}
	assert.Equal(t, []string{timestampCID}, consistentCache.gets)
	assert.Equal(t, [][]string{{"foo"}}, consistentCache.getMultiples)
	assert.Equal(t, [][]string{{"foo"}}, fastCache.getMultiples)
	assert.Equal(t, []cfSet{{"foo", "baz", now + 3600}}, fastCache.sets)
}

// ChainedFastBackendTest_testLastWriteTimestampMissing ports:
//
//	public function testLastWriteTimestampMissing(): void {
//	  $timestamp_cid = ChainedFastBackend::LAST_WRITE_TIMESTAMP_PREFIX . 'cache_foo';
//	  $cache_item = (object) [
//	    'cid' => 'foo',
//	    'data' => 'baz',
//	    'created' => time(),
//	    'expire' => time() + 3600,
//	    'tags' => ['tag'],
//	  ];
//
//	  $consistent_cache = $this->createMock(CacheBackendInterface::class);
//	  $fast_cache = $this->createMock(CacheBackendInterface::class);
//
//	  // Simulate the last_write_timestamp being unset on the consistent backend.
//	  $consistent_cache->expects($this->once())
//	    ->method('get')
//	    ->with($timestamp_cid)
//	    ->willReturn(NULL);
//
//	  // Because the last_write_timestamp was missing, it will be newly set on the
//	  // consistent backend.
//	  $consistent_cache->expects($this->once())
//	    ->method('set')
//	    ->with($timestamp_cid);
//
//	  $consistent_cache->expects($this->once())
//	    ->method('getMultiple')
//	    ->with([$cache_item->cid])
//	    ->willReturn([$cache_item->cid => $cache_item]);
//
//	  // We should not get a call for the cache item on the fast backend but
//	  // because the last_write_timestamp is now in place, the item from the
//	  // consistent backend should be written back.
//	  $fast_cache->expects($this->never())
//	    ->method('getMultiple');
//	  $fast_cache->expects($this->once())
//	    ->method('set')
//	    ->with($cache_item->cid);
//
//	  $chained_fast_backend = new ChainedFastBackend(
//	    $consistent_cache,
//	    $fast_cache,
//	    'foo'
//	  );
//	  $this->assertEquals('baz', $chained_fast_backend->get('foo')->data);
//	}
func ChainedFastBackendTest_testLastWriteTimestampMissing(t *testing.T) {
	now := time.Now().Unix()
	cacheItem := &cache.Item{CID: "foo", Data: "baz", Created: float64(now), Expire: now + 3600, Tags: []string{"tag"}}
	// The last write timestamp is unset on the consistent backend (get() returns NULL).
	consistentCache := &cfMock{onGetMultiple: func([]string) []*cache.Item { return []*cache.Item{cacheItem} }}
	fastCache := &cfMock{}
	chainedFastBackend := cache.NewChainedFastBackend(consistentCache, fastCache, "foo")

	if it := cfGet(t, chainedFastBackend, "foo", false); assert.True(t, it != nil) {
		assert.Equal(t, any("baz"), it.Data)
	}
	assert.Equal(t, []string{timestampCID}, consistentCache.gets)
	// Because the timestamp was missing, it is newly set on the consistent backend.
	if assert.Equal(t, 1, len(consistentCache.sets)) {
		assert.Equal(t, timestampCID, consistentCache.sets[0].cid)
	}
	assert.Equal(t, [][]string{{"foo"}}, consistentCache.getMultiples)
	// No call for the item on the fast backend, but the item is written back to it.
	assert.Equal(t, 0, len(fastCache.getMultiples), "fast getMultiple() never called")
	if assert.Equal(t, 1, len(fastCache.sets)) {
		assert.Equal(t, "foo", fastCache.sets[0].cid)
	}
}

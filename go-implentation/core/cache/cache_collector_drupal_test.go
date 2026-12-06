// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/CacheCollectorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"context"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// mockCacheBackend is the mocked CacheBackendInterface: it records calls, and get()
// returns what onGet gives (nil, PHPUnit's NULL, by default). reset() starts counting again,
// as PHPUnit counts only calls made after an expectation is set.
type mockCacheBackend struct {
	cache.NullBackend
	onGet       func(cid string, allowInvalid bool) *cache.Item
	gets        []getCall
	sets        []setCall
	invalidates []string
	deletes     []string
}

type getCall struct {
	cid          string
	allowInvalid bool
}

type setCall struct {
	cid    string
	data   any
	expire int64
	tags   []string
}

func (m *mockCacheBackend) reset() {
	m.gets, m.sets, m.invalidates, m.deletes = nil, nil, nil, nil
}

func (m *mockCacheBackend) Get(_ context.Context, cid string, allowInvalid bool) (*cache.Item, error) {
	m.gets = append(m.gets, getCall{cid, allowInvalid})
	if m.onGet != nil {
		return m.onGet(cid, allowInvalid), nil
	}
	return nil, nil
}

func (m *mockCacheBackend) Set(_ context.Context, cid string, data any, expire int64, tags []string) error {
	m.sets = append(m.sets, setCall{cid, data, expire, tags})
	return nil
}

func (m *mockCacheBackend) Invalidate(_ context.Context, cid string) error {
	m.invalidates = append(m.invalidates, cid)
	return nil
}

func (m *mockCacheBackend) Delete(_ context.Context, cid string) error {
	m.deletes = append(m.deletes, cid)
	return nil
}

// mockLock is the mocked LockBackendInterface: acquire() returns acquireResult (PHPUnit's
// default for a bool method is FALSE).
type mockLock struct {
	acquireResult bool
	acquires      []string
	releases      []string
}

func (l *mockLock) Acquire(_ context.Context, name string, _ float64) (bool, error) {
	l.acquires = append(l.acquires, name)
	return l.acquireResult, nil
}
func (l *mockLock) LockMayBeAvailable(context.Context, string) (bool, error) { return false, nil }
func (l *mockLock) Wait(context.Context, string, int) (bool, error)          { return false, nil }
func (l *mockLock) Release(_ context.Context, name string) error {
	l.releases = append(l.releases, name)
	return nil
}
func (l *mockLock) ReleaseAll(context.Context, string) error { return nil }
func (l *mockLock) LockID() string                           { return "" }

// mockTagsInvalidator is the mocked CacheTagsInvalidatorInterface.
type mockTagsInvalidator struct{ calls [][]string }

func (m *mockTagsInvalidator) InvalidateTags(_ context.Context, tags []string) error {
	m.calls = append(m.calls, tags)
	return nil
}

// collectorHelper is CacheCollectorHelper: set() also persists, and resolveCacheMiss()
// serves setCacheMissData() values, counting misses.
type collectorHelper struct {
	*cache.Collector
	cacheMissData map[string]any
	cacheMisses   int
}

func newCollectorHelper(cid string, backend cache.Backend, lk lock.Backend, tags []string) *collectorHelper {
	h := &collectorHelper{Collector: cache.NewCollector(cid, backend, lk, tags), cacheMissData: map[string]any{}}
	h.ResolveMiss = func(_ context.Context, key string) (any, error) {
		h.cacheMisses++
		if v, ok := h.cacheMissData[key]; ok && v != nil {
			h.Store(key, v)
			h.Persist(key, true)
			return v, nil
		}
		return nil, nil
	}
	return h
}

func (h *collectorHelper) Set(ctx context.Context, key string, value any) error {
	if err := h.Collector.Set(ctx, key, value); err != nil {
		return err
	}
	h.Persist(key, true)
	return nil
}

func (h *collectorHelper) setCacheMissData(key string, value any) { h.cacheMissData[key] = value }

// CacheCollectorTest's fields, set by setUp().
var (
	cacheBackend         *mockCacheBackend
	cacheTagsInvalidator *mockTagsInvalidator
	lockBackend          *mockLock
	collectorCID         string
	collector            *collectorHelper
)

// lockName is $this->cid . ':Drupal\Core\Cache\CacheCollector'.
func lockName() string { return collectorCID + `:Drupal\Core\Cache\CacheCollector` }

func cget(t *testing.T, key string) any {
	t.Helper()
	v, err := collector.Get(context.Background(), key)
	assert.NoError(t, err)
	return v
}

func chas(t *testing.T, key string) bool {
	t.Helper()
	ok, err := collector.Has(context.Background(), key)
	assert.NoError(t, err)
	return ok
}

// requestTime is (int) $_SERVER['REQUEST_TIME'].
var requestTime = float64(time.Now().Unix())

// CacheCollectorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->cacheBackend = $this->createMock('Drupal\Core\Cache\CacheBackendInterface');
//	  $this->cacheTagsInvalidator = $this->createMock('Drupal\Core\Cache\CacheTagsInvalidatorInterface');
//	  $this->lock = $this->createMock('Drupal\Core\Lock\LockBackendInterface');
//	  $this->cid = $this->randomMachineName();
//	  $this->collector = new CacheCollectorHelper($this->cid, $this->cacheBackend, $this->lock);
//
//	  $this->getContainerWithCacheTagsInvalidator($this->cacheTagsInvalidator);
//	}
func CacheCollectorTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	cacheBackend = &mockCacheBackend{}
	cacheTagsInvalidator = &mockTagsInvalidator{}
	lockBackend = &mockLock{}
	collectorCID = testkit.RandomMachineName(t, 8)
	collector = newCollectorHelper(collectorCID, cacheBackend, lockBackend, nil)
	// adapt: getContainerWithCacheTagsInvalidator() puts the invalidator in the container;
	// the Go collector takes it as a field.
	collector.Invalidator = cacheTagsInvalidator
}

// CacheCollectorTest_testResolveCacheMiss ports:
//
//	public function testResolveCacheMiss(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//	  $this->collector->setCacheMissData($key, $value);
//
//	  $this->assertEquals($value, $this->collector->get($key));
//	}
func CacheCollectorTest_testResolveCacheMiss(t *testing.T) {
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)
	collector.setCacheMissData(key, value)
	assert.Equal(t, any(value), cget(t, key))
}

// CacheCollectorTest_testSetAndGet ports:
//
//	public function testSetAndGet(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//
//	  $this->assertNull($this->collector->get($key));
//
//	  $this->collector->set($key, $value);
//	  $this->assertTrue($this->collector->has($key));
//	  $this->assertEquals($value, $this->collector->get($key));
//	}
func CacheCollectorTest_testSetAndGet(t *testing.T) {
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)
	assert.Nil(t, cget(t, key))
	assert.NoError(t, collector.Set(context.Background(), key, value))
	assert.True(t, chas(t, key))
	assert.Equal(t, any(value), cget(t, key))
}

// CacheCollectorTest_testSetAndGetNull ports:
//
//	public function testSetAndGetNull(): void {
//	  $key = $this->randomMachineName();
//	  $value = NULL;
//
//	  $this->cacheBackend->expects($this->once())
//	    ->method('invalidate')
//	    ->with($this->cid);
//	  $this->collector->set($key, $value);
//	  $this->assertTrue($this->collector->has($key));
//	  $this->assertEquals($value, $this->collector->get($key));
//
//	  // Ensure that getting a value that isn't set does not mark it as
//	  // existent.
//	  $non_existing_key = $this->randomMachineName(7);
//	  $this->collector->get($non_existing_key);
//	  $this->assertFalse($this->collector->has($non_existing_key));
//	}
func CacheCollectorTest_testSetAndGetNull(t *testing.T) {
	key := testkit.RandomMachineName(t, 8)
	cacheBackend.reset()
	assert.NoError(t, collector.Set(context.Background(), key, nil))
	assert.True(t, chas(t, key))
	assert.Nil(t, cget(t, key))
	// Ensure that getting a value that isn't set does not mark it as existent.
	nonExistingKey := testkit.RandomMachineName(t, 7)
	cget(t, nonExistingKey)
	assert.False(t, chas(t, nonExistingKey))
	assert.Equal(t, []string{collectorCID}, cacheBackend.invalidates, "invalidate($cid) once")
}

// CacheCollectorTest_testGetFromCache ports:
//
//	public function testGetFromCache(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//
//	  $cache = (object) [
//	    'data' => [$key => $value],
//	    'created' => (int) $_SERVER['REQUEST_TIME'],
//	  ];
//	  $this->cacheBackend->expects($this->once())
//	    ->method('get')
//	    ->with($this->cid)
//	    ->willReturn($cache);
//	  $this->assertTrue($this->collector->has($key));
//	  $this->assertEquals($value, $this->collector->get($key));
//	  $this->assertEquals(0, $this->collector->getCacheMisses());
//	}
func CacheCollectorTest_testGetFromCache(t *testing.T) {
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)
	cached := &cache.Item{Data: map[string]any{key: value}, Created: requestTime}
	cacheBackend.onGet = func(string, bool) *cache.Item { return cached }
	assert.True(t, chas(t, key))
	assert.Equal(t, any(value), cget(t, key))
	assert.Equal(t, 0, collector.cacheMisses)
	assert.Equal(t, []getCall{{collectorCID, false}}, cacheBackend.gets, "get($cid) once")
}

// CacheCollectorTest_testDelete ports:
//
//	public function testDelete(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//
//	  $this->assertNull($this->collector->get($key));
//
//	  $this->collector->set($key, $value);
//	  $this->assertTrue($this->collector->has($key));
//	  $this->assertEquals($value, $this->collector->get($key));
//
//	  $this->cacheBackend->expects($this->once())
//	    ->method('invalidate')
//	    ->with($this->cid);
//	  $this->collector->delete($key);
//	  $this->assertFalse($this->collector->has($key));
//	  $this->assertEquals(NULL, $this->collector->get($key));
//	}
func CacheCollectorTest_testDelete(t *testing.T) {
	ctx := context.Background()
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)
	assert.Nil(t, cget(t, key))
	assert.NoError(t, collector.Set(ctx, key, value))
	assert.True(t, chas(t, key))
	assert.Equal(t, any(value), cget(t, key))

	cacheBackend.reset()
	assert.NoError(t, collector.Delete(ctx, key))
	assert.False(t, chas(t, key))
	assert.Nil(t, cget(t, key))
	assert.Equal(t, []string{collectorCID}, cacheBackend.invalidates, "invalidate($cid) once")
}

// CacheCollectorTest_testUpdateCacheNoChanges ports:
//
//	public function testUpdateCacheNoChanges(): void {
//	  $this->lock->expects($this->never())
//	    ->method('acquire');
//	  $this->cacheBackend->expects($this->never())
//	    ->method('set');
//
//	  // Destruct the object to trigger the update data process.
//	  $this->collector->destruct();
//	}
func CacheCollectorTest_testUpdateCacheNoChanges(t *testing.T) {
	// Destruct the object to trigger the update data process.
	assert.NoError(t, collector.Destruct(context.Background()))
	assert.Equal(t, 0, len(lockBackend.acquires), "acquire() never called")
	assert.Equal(t, 0, len(cacheBackend.sets), "set() never called")
}

// CacheCollectorTest_testUpdateCache ports:
//
//	public function testUpdateCache(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//
//	  $this->collector->setCacheMissData($key, $value);
//	  $this->collector->get($key);
//
//	  // Set up mock objects for the expected calls, first a lock acquire, then
//	  // cache get to look for conflicting cache entries, then a cache set and
//	  // finally the lock is released again.
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with($this->cid . ':Drupal\Core\Cache\CacheCollector')
//	    ->willReturn(TRUE);
//	  $this->cacheBackend->expects($this->once())
//	    ->method('get')
//	    ->with($this->cid, FALSE);
//	  $this->cacheBackend->expects($this->once())
//	    ->method('set')
//	    ->with($this->cid, [$key => $value], Cache::PERMANENT, []);
//	  $this->lock->expects($this->once())
//	    ->method('release')
//	    ->with($this->cid . ':Drupal\Core\Cache\CacheCollector');
//
//	  // Destruct the object to trigger the update data process.
//	  $this->collector->destruct();
//	}
func CacheCollectorTest_testUpdateCache(t *testing.T) {
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)
	collector.setCacheMissData(key, value)
	cget(t, key)

	// Expected: a lock acquire, a cache get to look for conflicting entries, a cache set, and
	// the lock released again.
	lockBackend.acquireResult = true
	cacheBackend.reset()
	assert.NoError(t, collector.Destruct(context.Background()))

	assert.Equal(t, []string{lockName()}, lockBackend.acquires)
	assert.Equal(t, []getCall{{collectorCID, false}}, cacheBackend.gets)
	assert.Equal(t, []setCall{{collectorCID, map[string]any{key: value}, cache.Permanent, nil}}, cacheBackend.sets)
	assert.Equal(t, []string{lockName()}, lockBackend.releases)
}

// CacheCollectorTest_testUpdateCacheLockFail ports:
//
//	public function testUpdateCacheLockFail(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//
//	  $this->collector->setCacheMissData($key, $value);
//	  $this->collector->get($key);
//
//	  // The lock acquire returns false, so the method should abort.
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with($this->cid . ':Drupal\Core\Cache\CacheCollector')
//	    ->willReturn(FALSE);
//	  $this->cacheBackend->expects($this->never())
//	    ->method('set');
//
//	  // Destruct the object to trigger the update data process.
//	  $this->collector->destruct();
//	}
func CacheCollectorTest_testUpdateCacheLockFail(t *testing.T) {
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)
	collector.setCacheMissData(key, value)
	cget(t, key)

	// The lock acquire returns false, so the method should abort.
	lockBackend.acquireResult = false
	cacheBackend.reset()
	assert.NoError(t, collector.Destruct(context.Background()))
	assert.Equal(t, []string{lockName()}, lockBackend.acquires)
	assert.Equal(t, 0, len(cacheBackend.sets), "set() never called")
}

// CacheCollectorTest_testUpdateCacheInvalidatedConflict ports:
//
//	public function testUpdateCacheInvalidatedConflict(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//
//	  // Set up mock cache get with conflicting entries.
//	  $this->cacheBackend->expects($this->exactly(2))
//	    ->method('get')
//	    ->with($this->cid)
//	    ->willReturnOnConsecutiveCalls(
//	      (object) [
//	        'data' => [$key => $value],
//	        'created' => (int) $_SERVER['REQUEST_TIME'],
//	      ],
//	      (object) [
//	        'data' => [$key => $value],
//	        'created' => (int) $_SERVER['REQUEST_TIME'] + 1,
//	      ],
//	    );
//
//	  $this->cacheBackend->expects($this->once())
//	    ->method('invalidate')
//	    ->with($this->cid);
//	  $this->collector->set($key, 'new value');
//
//	  // Set up mock objects for the expected calls, first a lock acquire, then
//	  // when cache get finds conflicting entries it deletes the cache and aborts.
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with($this->cid . ':Drupal\Core\Cache\CacheCollector')
//	    ->willReturn(TRUE);
//	  $this->cacheBackend->expects($this->once())
//	    ->method('delete')
//	    ->with($this->cid);
//	  $this->lock->expects($this->once())
//	    ->method('release')
//	    ->with($this->cid . ':Drupal\Core\Cache\CacheCollector');
//
//	  // Destruct the object to trigger the update data process.
//	  $this->collector->destruct();
//	}
func CacheCollectorTest_testUpdateCacheInvalidatedConflict(t *testing.T) {
	ctx := context.Background()
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)

	// Set up mock cache get with conflicting entries.
	results := []*cache.Item{
		{Data: map[string]any{key: value}, Created: requestTime},
		{Data: map[string]any{key: value}, Created: requestTime + 1},
	}
	cacheBackend.onGet = func(string, bool) *cache.Item {
		r := results[0]
		results = results[1:]
		return r
	}
	assert.NoError(t, collector.Set(ctx, key, "new value"))

	// Expected: a lock acquire; the cache get finds a conflicting entry, so the item is
	// deleted and the update aborted.
	lockBackend.acquireResult = true
	assert.NoError(t, collector.Destruct(ctx))

	assert.Equal(t, 2, len(cacheBackend.gets), "get($cid) exactly twice")
	for _, g := range cacheBackend.gets {
		assert.Equal(t, collectorCID, g.cid)
	}
	assert.Equal(t, []string{collectorCID}, cacheBackend.invalidates, "invalidate($cid) once")
	assert.Equal(t, []string{lockName()}, lockBackend.acquires)
	assert.Equal(t, []string{collectorCID}, cacheBackend.deletes, "delete($cid) once")
	assert.Equal(t, []string{lockName()}, lockBackend.releases)
}

// CacheCollectorTest_testUpdateCacheMerge ports:
//
//	public function testUpdateCacheMerge(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//
//	  $this->collector->setCacheMissData($key, $value);
//	  $this->collector->get($key);
//
//	  // Set up mock objects for the expected calls, first a lock acquire, then
//	  // cache get to look for existing cache entries, which does find
//	  // and then it merges them.
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with($this->cid . ':Drupal\Core\Cache\CacheCollector')
//	    ->willReturn(TRUE);
//	  $cache = (object) [
//	    'data' => ['other key' => 'other value'],
//	    'created' => (int) $_SERVER['REQUEST_TIME'] + 1,
//	  ];
//	  $this->collector->setCacheCreated($cache->created);
//	  $this->cacheBackend->expects($this->once())
//	    ->method('get')
//	    ->with($this->cid)
//	    ->willReturn($cache);
//	  $this->cacheBackend->expects($this->once())
//	    ->method('set')
//	    ->with($this->cid, ['other key' => 'other value', $key => $value], Cache::PERMANENT, []);
//	  $this->lock->expects($this->once())
//	    ->method('release')
//	    ->with($this->cid . ':Drupal\Core\Cache\CacheCollector');
//
//	  // Destruct the object to trigger the update data process.
//	  $this->collector->destruct();
//	}
func CacheCollectorTest_testUpdateCacheMerge(t *testing.T) {
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)
	collector.setCacheMissData(key, value)
	cget(t, key)

	// Expected: a lock acquire, a cache get that finds an existing entry, which is merged.
	lockBackend.acquireResult = true
	cached := &cache.Item{Data: map[string]any{"other key": "other value"}, Created: requestTime + 1}
	cache.SetCacheCreated(collector.Collector, cached.Created)
	cacheBackend.reset()
	cacheBackend.onGet = func(string, bool) *cache.Item { return cached }
	assert.NoError(t, collector.Destruct(context.Background()))

	assert.Equal(t, []string{lockName()}, lockBackend.acquires)
	assert.Equal(t, 1, len(cacheBackend.gets), "get($cid) once")
	assert.Equal(t, []setCall{{collectorCID, map[string]any{"other key": "other value", key: value}, cache.Permanent, nil}}, cacheBackend.sets)
	assert.Equal(t, []string{lockName()}, lockBackend.releases)
}

// CacheCollectorTest_testUpdateCacheRace ports:
//
//	public function testUpdateCacheRace(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//
//	  $this->collector->setCacheMissData($key, $value);
//	  $this->collector->get($key);
//
//	  // Set up mock objects for the expected calls, first a lock acquire, then
//	  // cache get to look for existing cache entries, which does find
//	  // and then it merges them.
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with($this->cid . ':Drupal\Core\Cache\CacheCollector')
//	    ->willReturn(TRUE);
//	  $cache = (object) [
//	    'data' => ['other key' => 'other value'],
//	    'created' => (int) $_SERVER['REQUEST_TIME'] + 1,
//	  ];
//	  $this->cacheBackend->expects($this->once())
//	    ->method('get')
//	    ->with($this->cid)
//	    ->willReturn($cache);
//
//	  // Destruct the object to trigger the update data process.
//	  $this->collector->destruct();
//	}
func CacheCollectorTest_testUpdateCacheRace(t *testing.T) {
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)
	collector.setCacheMissData(key, value)
	cget(t, key)

	// Expected: a lock acquire and a cache get that finds an entry written meanwhile; the
	// update then leaves it alone.
	lockBackend.acquireResult = true
	cached := &cache.Item{Data: map[string]any{"other key": "other value"}, Created: requestTime + 1}
	cacheBackend.reset()
	cacheBackend.onGet = func(string, bool) *cache.Item { return cached }
	assert.NoError(t, collector.Destruct(context.Background()))

	assert.Equal(t, []string{lockName()}, lockBackend.acquires)
	assert.Equal(t, 1, len(cacheBackend.gets), "get($cid) once")
}

// CacheCollectorTest_testUpdateCacheDelete ports:
//
//	public function testUpdateCacheDelete(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//
//	  $cache = (object) [
//	    'data' => [$key => $value],
//	    'created' => (int) $_SERVER['REQUEST_TIME'],
//	  ];
//	  // Set up mock expectation, on the second call the with the second argument
//	  // set to TRUE because we triggered a cache invalidation.
//	  $allow_invalid = [FALSE, TRUE];
//	  $this->cacheBackend->expects($this->exactly(2))
//	    ->method('get')
//	    ->with($this->cid, $this->callback(function ($value) use (&$allow_invalid) {
//	      return array_shift($allow_invalid) === $value;
//	    }))
//	    ->willReturn($cache);
//
//	  $this->collector->delete($key);
//
//	  // Set up mock objects for the expected calls, first a lock acquire, then
//	  // a cache set and finally the lock is released again.
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with($this->cid . ':Drupal\Core\Cache\CacheCollector')
//	    ->willReturn(TRUE);
//	  $this->cacheBackend->expects($this->once())
//	    ->method('set')
//	    ->with($this->cid, [], Cache::PERMANENT, []);
//	  $this->lock->expects($this->once())
//	    ->method('release')
//	    ->with($this->cid . ':Drupal\Core\Cache\CacheCollector');
//
//	  // Destruct the object to trigger the update data process.
//	  $this->collector->destruct();
//	}
func CacheCollectorTest_testUpdateCacheDelete(t *testing.T) {
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)
	cached := &cache.Item{Data: map[string]any{key: value}, Created: requestTime}
	// The second get has allow_invalid TRUE, because the delete invalidated the cache.
	cacheBackend.onGet = func(string, bool) *cache.Item { return cached }
	assert.NoError(t, collector.Delete(context.Background(), key))

	// Expected: a lock acquire, a cache set and the lock released again.
	lockBackend.acquireResult = true
	assert.NoError(t, collector.Destruct(context.Background()))

	assert.Equal(t, []getCall{{collectorCID, false}, {collectorCID, true}}, cacheBackend.gets, "get() exactly twice, allow_invalid FALSE then TRUE")
	assert.Equal(t, []string{lockName()}, lockBackend.acquires)
	assert.Equal(t, []setCall{{collectorCID, map[string]any{}, cache.Permanent, nil}}, cacheBackend.sets)
	assert.Equal(t, []string{lockName()}, lockBackend.releases)
}

// CacheCollectorTest_testUpdateCacheReset ports:
//
//	public function testUpdateCacheReset(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//
//	  // Set the data and request it.
//	  $this->collector->setCacheMissData($key, $value);
//	  $this->assertEquals($value, $this->collector->get($key));
//	  $this->assertEquals($value, $this->collector->get($key));
//
//	  // Should have been added to the storage and only be requested once.
//	  $this->assertEquals(1, $this->collector->getCacheMisses());
//
//	  // Reset the collected cache, should call it again.
//	  $this->collector->reset();
//	  $this->assertEquals($value, $this->collector->get($key));
//	  $this->assertEquals(2, $this->collector->getCacheMisses());
//	}
func CacheCollectorTest_testUpdateCacheReset(t *testing.T) {
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)

	// Set the data and request it.
	collector.setCacheMissData(key, value)
	assert.Equal(t, any(value), cget(t, key))
	assert.Equal(t, any(value), cget(t, key))

	// Should have been added to the storage and only be requested once.
	assert.Equal(t, 1, collector.cacheMisses)

	// Reset the collected cache, should call it again.
	collector.Reset()
	assert.Equal(t, any(value), cget(t, key))
	assert.Equal(t, 2, collector.cacheMisses)
}

// CacheCollectorTest_testUpdateCacheClear ports:
//
//	public function testUpdateCacheClear(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//
//	  // Set the data and request it.
//	  $this->collector->setCacheMissData($key, $value);
//	  $this->assertEquals($value, $this->collector->get($key));
//	  $this->assertEquals($value, $this->collector->get($key));
//
//	  // Should have been added to the storage and only be requested once.
//	  $this->assertEquals(1, $this->collector->getCacheMisses());
//
//	  // Clear the collected cache, should call it again.
//	  $this->cacheBackend->expects($this->once())
//	    ->method('delete')
//	    ->with($this->cid);
//	  $this->cacheTagsInvalidator->expects($this->never())
//	    ->method('invalidateTags');
//	  $this->collector->clear();
//	  $this->assertEquals($value, $this->collector->get($key));
//	  $this->assertEquals(2, $this->collector->getCacheMisses());
//	}
func CacheCollectorTest_testUpdateCacheClear(t *testing.T) {
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)

	// Set the data and request it.
	collector.setCacheMissData(key, value)
	assert.Equal(t, any(value), cget(t, key))
	assert.Equal(t, any(value), cget(t, key))

	// Should have been added to the storage and only be requested once.
	assert.Equal(t, 1, collector.cacheMisses)

	// Clear the collected cache, should call it again.
	cacheBackend.reset()
	assert.NoError(t, collector.Clear(context.Background()))
	assert.Equal(t, any(value), cget(t, key))
	assert.Equal(t, 2, collector.cacheMisses)
	assert.Equal(t, []string{collectorCID}, cacheBackend.deletes, "delete($cid) once")
	assert.Equal(t, 0, len(cacheTagsInvalidator.calls), "invalidateTags() never called")
}

// CacheCollectorTest_testUpdateCacheClearTags ports:
//
//	public function testUpdateCacheClearTags(): void {
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//	  $tags = [$this->randomMachineName()];
//	  $this->collector = new CacheCollectorHelper($this->cid, $this->cacheBackend, $this->lock, $tags);
//
//	  // Set the data and request it.
//	  $this->collector->setCacheMissData($key, $value);
//	  $this->assertEquals($value, $this->collector->get($key));
//	  $this->assertEquals($value, $this->collector->get($key));
//
//	  // Should have been added to the storage and only be requested once.
//	  $this->assertEquals(1, $this->collector->getCacheMisses());
//
//	  // Clear the collected cache using the tags, should call it again.
//	  $this->cacheBackend->expects($this->never())
//	    ->method('delete');
//	  $this->cacheTagsInvalidator->expects($this->once())
//	    ->method('invalidateTags')
//	    ->with($tags);
//	  $this->collector->clear();
//	  $this->assertEquals($value, $this->collector->get($key));
//	  $this->assertEquals(2, $this->collector->getCacheMisses());
//	}
func CacheCollectorTest_testUpdateCacheClearTags(t *testing.T) {
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)
	tags := []string{testkit.RandomMachineName(t, 8)}
	collector = newCollectorHelper(collectorCID, cacheBackend, lockBackend, tags)
	collector.Invalidator = cacheTagsInvalidator

	// Set the data and request it.
	collector.setCacheMissData(key, value)
	assert.Equal(t, any(value), cget(t, key))
	assert.Equal(t, any(value), cget(t, key))

	// Should have been added to the storage and only be requested once.
	assert.Equal(t, 1, collector.cacheMisses)

	// Clear the collected cache using the tags, should call it again.
	cacheBackend.reset()
	assert.NoError(t, collector.Clear(context.Background()))
	assert.Equal(t, any(value), cget(t, key))
	assert.Equal(t, 2, collector.cacheMisses)
	assert.Equal(t, 0, len(cacheBackend.deletes), "delete() never called")
	assert.Equal(t, [][]string{tags}, cacheTagsInvalidator.calls, "invalidateTags($tags) once")
}

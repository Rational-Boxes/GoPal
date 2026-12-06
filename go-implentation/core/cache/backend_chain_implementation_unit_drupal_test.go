// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/BackendChainImplementationUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// BackendChainImplementationUnitTest's fields, set by setUp().
var (
	firstBackend, secondBackend, thirdBackend *cache.MemoryBackend
	chain                                     *cache.BackendChain
)

// cached is $backend->get($cid): nil for FALSE.
func cached(t *testing.T, b cache.Backend, cid string) *cache.Item {
	t.Helper()
	it, err := b.Get(context.Background(), cid, false)
	assert.NoError(t, err)
	return it
}

func set(t *testing.T, b cache.Backend, cid string, data any, expire int64, tags ...string) {
	t.Helper()
	assert.NoError(t, b.Set(context.Background(), cid, data, expire, tags))
}

// removeBinCounter is a mocked CacheBackendInterface expecting removeBin() once.
type removeBinCounter struct {
	cache.NullBackend
	removeBin int
}

func (r *removeBinCounter) RemoveBin(context.Context) error {
	r.removeBin++
	return nil
}

// BackendChainImplementationUnitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Set up three memory backends to be used in the chain.
//	  $time = new Time();
//	  $this->firstBackend = new MemoryBackend($time);
//	  $this->secondBackend = new MemoryBackend($time);
//	  $this->thirdBackend = new MemoryBackend($time);
//
//	  // Set an initial fixed dataset for all testing. The next three data
//	  // collections will test two edge cases (last backend has the data, and
//	  // first backend has the data) and will test a normal use case (middle
//	  // backend has the data). We should have a complete unit test with those.
//	  // Note that in all cases, when the same key is set on more than one
//	  // backend, the values are voluntarily different, this ensures in which
//	  // backend we actually fetched the key when doing get calls.
//
//	  // Set a key present on all backends (for delete).
//	  $this->firstBackend->set('t123', 1231);
//	  $this->secondBackend->set('t123', 1232);
//	  $this->thirdBackend->set('t123', 1233);
//
//	  // Set a key present on the second and the third (for get), those two will
//	  // be different, this will ensure from where we get the key.
//	  $this->secondBackend->set('t23', 232);
//	  $this->thirdBackend->set('t23', 233);
//
//	  // Set a key on only the third, we will ensure propagation using this one.
//	  $this->thirdBackend->set('t3', 33);
//
//	  // Create the chain.
//	  $this->chain = new BackendChain();
//	  $this->chain
//	    ->appendBackend($this->firstBackend)
//	    ->appendBackend($this->secondBackend)
//	    ->appendBackend($this->thirdBackend);
//	}
func BackendChainImplementationUnitTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// Set up three memory backends to be used in the chain.
	tm := &datetime.Time{}
	firstBackend = cache.NewMemoryBackend(tm)
	secondBackend = cache.NewMemoryBackend(tm)
	thirdBackend = cache.NewMemoryBackend(tm)

	// Set an initial fixed dataset for all testing. When the same key is set on more than one
	// backend, the values differ, so a get shows which backend answered.

	// Set a key present on all backends (for delete).
	set(t, firstBackend, "t123", 1231, cache.Permanent)
	set(t, secondBackend, "t123", 1232, cache.Permanent)
	set(t, thirdBackend, "t123", 1233, cache.Permanent)

	// Set a key present on the second and the third (for get).
	set(t, secondBackend, "t23", 232, cache.Permanent)
	set(t, thirdBackend, "t23", 233, cache.Permanent)

	// Set a key on only the third, we will ensure propagation using this one.
	set(t, thirdBackend, "t3", 33, cache.Permanent)

	// Create the chain.
	chain = &cache.BackendChain{}
	chain.AppendBackend(firstBackend).AppendBackend(secondBackend).AppendBackend(thirdBackend)
}

// BackendChainImplementationUnitTest_testGet ports:
//
//	public function testGet(): void {
//	  $cached = $this->chain->get('t123');
//	  $this->assertNotFalse($cached, 'Got key that is on all backends');
//	  $this->assertSame(1231, $cached->data, 'Got the key from the backend 1');
//
//	  $cached = $this->chain->get('t23');
//	  $this->assertNotFalse($cached, 'Got key that is on backends 2 and 3');
//	  $this->assertSame(232, $cached->data, 'Got the key from the backend 2');
//
//	  $cached = $this->chain->get('t3');
//	  $this->assertNotFalse($cached, 'Got key that is on the backend 3');
//	  $this->assertSame(33, $cached->data, 'Got the key from the backend 3');
//	}
func BackendChainImplementationUnitTest_testGet(t *testing.T) {
	c := cached(t, chain, "t123")
	if assert.True(t, c != nil, "Got key that is on all backends") {
		assert.Same(t, 1231, c.Data, "Got the key from the backend 1")
	}
	c = cached(t, chain, "t23")
	if assert.True(t, c != nil, "Got key that is on backends 2 and 3") {
		assert.Same(t, 232, c.Data, "Got the key from the backend 2")
	}
	c = cached(t, chain, "t3")
	if assert.True(t, c != nil, "Got key that is on the backend 3") {
		assert.Same(t, 33, c.Data, "Got the key from the backend 3")
	}
}

// BackendChainImplementationUnitTest_testGetMultiple ports:
//
//	public function testGetMultiple(): void {
//	  $cids = ['t123', 't23', 't3', 't4'];
//
//	  $ret = $this->chain->getMultiple($cids);
//	  $this->assertSame($ret['t123']->data, 1231, 'Got key 123 and value is from the first backend');
//	  $this->assertSame($ret['t23']->data, 232, 'Got key 23 and value is from the second backend');
//	  $this->assertSame($ret['t3']->data, 33, 'Got key 3 and value is from the third backend');
//	  $this->assertArrayNotHasKey('t4', $ret);
//
//	  $this->assertNotContains('t123', $cids, "Existing key 123 has been removed from &\$cids");
//	  $this->assertNotContains('t23', $cids, "Existing key 23 has been removed from &\$cids");
//	  $this->assertNotContains('t3', $cids, "Existing key 3 has been removed from &\$cids");
//	  $this->assertContains('t4', $cids, "Non existing key 4 is still in &\$cids");
//	}
func BackendChainImplementationUnitTest_testGetMultiple(t *testing.T) {
	cids := []string{"t123", "t23", "t3", "t4"}
	ret, cids, err := chain.GetMultiple(context.Background(), cids, false)
	assert.NoError(t, err)
	assert.Same(t, 1231, ret["t123"].Data, "Got key 123 and value is from the first backend")
	assert.Same(t, 232, ret["t23"].Data, "Got key 23 and value is from the second backend")
	assert.Same(t, 33, ret["t3"].Data, "Got key 3 and value is from the third backend")
	_, has := ret["t4"]
	assert.False(t, has, "assertArrayNotHasKey('t4')")
	assert.False(t, slices.Contains(cids, "t123"), "Existing key 123 has been removed from &$cids")
	assert.False(t, slices.Contains(cids, "t23"), "Existing key 23 has been removed from &$cids")
	assert.False(t, slices.Contains(cids, "t3"), "Existing key 3 has been removed from &$cids")
	assert.True(t, slices.Contains(cids, "t4"), "Non existing key 4 is still in &$cids")
}

// BackendChainImplementationUnitTest_testSet ports:
//
//	public function testSet(): void {
//	  $this->chain->set('test', 123);
//
//	  $cached = $this->firstBackend->get('test');
//	  $this->assertNotFalse($cached, 'Test key is in the first backend');
//	  $this->assertSame(123, $cached->data, 'Test key has the right value');
//
//	  $cached = $this->secondBackend->get('test');
//	  $this->assertNotFalse($cached, 'Test key is in the second backend');
//	  $this->assertSame(123, $cached->data, 'Test key has the right value');
//
//	  $cached = $this->thirdBackend->get('test');
//	  $this->assertNotFalse($cached, 'Test key is in the third backend');
//	  $this->assertSame(123, $cached->data, 'Test key has the right value');
//	}
func BackendChainImplementationUnitTest_testSet(t *testing.T) {
	set(t, chain, "test", 123, cache.Permanent)
	for i, b := range []cache.Backend{firstBackend, secondBackend, thirdBackend} {
		c := cached(t, b, "test")
		if assert.True(t, c != nil, fmt.Sprintf("Test key is in backend %d", i+1)) {
			assert.Same(t, 123, c.Data, "Test key has the right value")
		}
	}
}

// BackendChainImplementationUnitTest_testDelete ports:
//
//	public function testDelete(): void {
//	  $this->chain->set('test', 5);
//
//	  $cached = $this->firstBackend->get('test');
//	  $this->assertNotFalse($cached, 'Test key has been added to the first backend');
//	  $cached = $this->secondBackend->get('test');
//	  $this->assertNotFalse($cached, 'Test key has been added to the first backend');
//	  $cached = $this->thirdBackend->get('test');
//	  $this->assertNotFalse($cached, 'Test key has been added to the first backend');
//
//	  $this->chain->delete('test');
//
//	  $cached = $this->firstBackend->get('test');
//	  $this->assertFalse($cached, 'Test key is removed from the first backend');
//	  $cached = $this->secondBackend->get('test');
//	  $this->assertFalse($cached, 'Test key is removed from the second backend');
//	  $cached = $this->thirdBackend->get('test');
//	  $this->assertFalse($cached, 'Test key is removed from the third backend');
//	}
func BackendChainImplementationUnitTest_testDelete(t *testing.T) {
	set(t, chain, "test", 5, cache.Permanent)
	assert.True(t, cached(t, firstBackend, "test") != nil, "Test key has been added to the first backend")
	assert.True(t, cached(t, secondBackend, "test") != nil, "Test key has been added to the first backend")
	assert.True(t, cached(t, thirdBackend, "test") != nil, "Test key has been added to the first backend")

	assert.NoError(t, chain.Delete(context.Background(), "test"))
	assert.True(t, cached(t, firstBackend, "test") == nil, "Test key is removed from the first backend")
	assert.True(t, cached(t, secondBackend, "test") == nil, "Test key is removed from the second backend")
	assert.True(t, cached(t, thirdBackend, "test") == nil, "Test key is removed from the third backend")
}

// BackendChainImplementationUnitTest_testGetHasPropagated ports:
//
//	public function testGetHasPropagated(): void {
//	  $this->chain->get('t23');
//	  $cached = $this->firstBackend->get('t23');
//	  $this->assertNotFalse($cached, 'Test 2 has been propagated to the first backend');
//
//	  $this->chain->get('t3');
//	  $cached = $this->firstBackend->get('t3');
//	  $this->assertNotFalse($cached, 'Test 3 has been propagated to the first backend');
//	  $cached = $this->secondBackend->get('t3');
//	  $this->assertNotFalse($cached, 'Test 3 has been propagated to the second backend');
//	}
func BackendChainImplementationUnitTest_testGetHasPropagated(t *testing.T) {
	cached(t, chain, "t23")
	assert.True(t, cached(t, firstBackend, "t23") != nil, "Test 2 has been propagated to the first backend")

	cached(t, chain, "t3")
	assert.True(t, cached(t, firstBackend, "t3") != nil, "Test 3 has been propagated to the first backend")
	assert.True(t, cached(t, secondBackend, "t3") != nil, "Test 3 has been propagated to the second backend")
}

// BackendChainImplementationUnitTest_testGetMultipleHasPropagated ports:
//
//	public function testGetMultipleHasPropagated(): void {
//	  $cids = ['t3', 't23'];
//	  $this->chain->getMultiple($cids);
//
//	  $cached = $this->firstBackend->get('t3');
//	  $this->assertNotFalse($cached, 'Test 3 has been propagated to the first backend');
//	  $this->assertSame(33, $cached->data, 'And value has been kept');
//	  $cached = $this->secondBackend->get('t3');
//	  $this->assertNotFalse($cached, 'Test 3 has been propagated to the second backend');
//	  $this->assertSame(33, $cached->data, 'And value has been kept');
//
//	  $cached = $this->firstBackend->get('t23');
//	  $this->assertNotFalse($cached, 'Test 2 has been propagated to the first backend');
//	  $this->assertSame(232, $cached->data, 'And value has been kept');
//	}
func BackendChainImplementationUnitTest_testGetMultipleHasPropagated(t *testing.T) {
	cids := []string{"t3", "t23"}
	_, _, err := chain.GetMultiple(context.Background(), cids, false)
	assert.NoError(t, err)

	for _, c := range []struct {
		b    cache.Backend
		cid  string
		want int
		msg  string
	}{
		{firstBackend, "t3", 33, "Test 3 has been propagated to the first backend"},
		{secondBackend, "t3", 33, "Test 3 has been propagated to the second backend"},
		{firstBackend, "t23", 232, "Test 2 has been propagated to the first backend"},
	} {
		it := cached(t, c.b, c.cid)
		if assert.True(t, it != nil, c.msg) {
			assert.Same(t, c.want, it.Data, "And value has been kept")
		}
	}
}

// BackendChainImplementationUnitTest_testDeleteAllPropagation ports:
//
//	public function testDeleteAllPropagation(): void {
//	  // Set both expiring and permanent keys.
//	  $this->chain->set('test1', 1, Cache::PERMANENT);
//	  $this->chain->set('test2', 3, time() + 1000);
//	  $this->chain->deleteAll();
//
//	  $this->assertFalse($this->firstBackend->get('test1'), 'First key has been deleted in first backend.');
//	  $this->assertFalse($this->firstBackend->get('test2'), 'Second key has been deleted in first backend.');
//	  $this->assertFalse($this->secondBackend->get('test1'), 'First key has been deleted in second backend.');
//	  $this->assertFalse($this->secondBackend->get('test2'), 'Second key has been deleted in second backend.');
//	  $this->assertFalse($this->thirdBackend->get('test1'), 'First key has been deleted in third backend.');
//	  $this->assertFalse($this->thirdBackend->get('test2'), 'Second key has been deleted in third backend.');
//	}
func BackendChainImplementationUnitTest_testDeleteAllPropagation(t *testing.T) {
	// Set both expiring and permanent keys.
	set(t, chain, "test1", 1, cache.Permanent)
	set(t, chain, "test2", 3, time.Now().Unix()+1000)
	assert.NoError(t, chain.DeleteAll(context.Background()))

	for i, b := range []cache.Backend{firstBackend, secondBackend, thirdBackend} {
		assert.True(t, cached(t, b, "test1") == nil, fmt.Sprintf("First key has been deleted in backend %d.", i+1))
		assert.True(t, cached(t, b, "test2") == nil, fmt.Sprintf("Second key has been deleted in backend %d.", i+1))
	}
}

// BackendChainImplementationUnitTest_testDeleteTagsPropagation ports:
//
//	public function testDeleteTagsPropagation(): void {
//	  // Create two cache entries with the same tag and tag value.
//	  $this->chain->set('test_cid_clear1', 'foo', Cache::PERMANENT, ['test_tag:2']);
//	  $this->chain->set('test_cid_clear2', 'foo', Cache::PERMANENT, ['test_tag:2']);
//	  $this->assertNotFalse($this->firstBackend->get('test_cid_clear1')
//	    && $this->firstBackend->get('test_cid_clear2')
//	    && $this->secondBackend->get('test_cid_clear1')
//	    && $this->secondBackend->get('test_cid_clear2')
//	    && $this->thirdBackend->get('test_cid_clear1')
//	    && $this->thirdBackend->get('test_cid_clear2'),
//	    'Two cache items were created in all backends.');
//
//	  // Invalidate test_tag of value 1. This should invalidate both entries.
//	  $this->chain->invalidateTags(['test_tag:2']);
//	  $this->assertFalse($this->firstBackend->get('test_cid_clear1')
//	    && $this->firstBackend->get('test_cid_clear2')
//	    && $this->secondBackend->get('test_cid_clear1')
//	    && $this->secondBackend->get('test_cid_clear2')
//	    && $this->thirdBackend->get('test_cid_clear1')
//	    && $this->thirdBackend->get('test_cid_clear2'),
//	    'Two caches removed from all backends after clearing a cache tag.');
//
//	  // Create two cache entries with the same tag and an array tag value.
//	  $this->chain->set('test_cid_clear1', 'foo', Cache::PERMANENT, ['test_tag:1']);
//	  $this->chain->set('test_cid_clear2', 'foo', Cache::PERMANENT, ['test_tag:1']);
//	  $this->assertNotFalse($this->firstBackend->get('test_cid_clear1')
//	    && $this->firstBackend->get('test_cid_clear2')
//	    && $this->secondBackend->get('test_cid_clear1')
//	    && $this->secondBackend->get('test_cid_clear2')
//	    && $this->thirdBackend->get('test_cid_clear1')
//	    && $this->thirdBackend->get('test_cid_clear2'),
//	    'Two cache items were created in all backends.');
//
//	  // Invalidate test_tag of value 1. This should invalidate both entries.
//	  $this->chain->invalidateTags(['test_tag:1']);
//	  $this->assertFalse($this->firstBackend->get('test_cid_clear1')
//	    && $this->firstBackend->get('test_cid_clear2')
//	    && $this->secondBackend->get('test_cid_clear1')
//	    && $this->secondBackend->get('test_cid_clear2')
//	    && $this->thirdBackend->get('test_cid_clear1')
//	    && $this->thirdBackend->get('test_cid_clear2'),
//	    'Two caches removed from all backends after clearing a cache tag.');
//
//	  // Create three cache entries with a mix of tags and tag values.
//	  $this->chain->set('test_cid_clear1', 'foo', Cache::PERMANENT, ['test_tag:1']);
//	  $this->chain->set('test_cid_clear2', 'foo', Cache::PERMANENT, ['test_tag:2']);
//	  $this->chain->set('test_cid_clear3', 'foo', Cache::PERMANENT, ['test_tag_foo:3']);
//	  $this->assertNotFalse($this->firstBackend->get('test_cid_clear1')
//	    && $this->firstBackend->get('test_cid_clear2')
//	    && $this->firstBackend->get('test_cid_clear3')
//	    && $this->secondBackend->get('test_cid_clear1')
//	    && $this->secondBackend->get('test_cid_clear2')
//	    && $this->secondBackend->get('test_cid_clear3')
//	    && $this->thirdBackend->get('test_cid_clear1')
//	    && $this->thirdBackend->get('test_cid_clear2')
//	    && $this->thirdBackend->get('test_cid_clear3'),
//	    'Three cached items were created in all backends.');
//
//	  $this->chain->invalidateTags(['test_tag_foo:3']);
//	  $this->assertNotFalse($this->firstBackend->get('test_cid_clear1')
//	    && $this->firstBackend->get('test_cid_clear2')
//	    && $this->secondBackend->get('test_cid_clear1')
//	    && $this->secondBackend->get('test_cid_clear2')
//	    && $this->thirdBackend->get('test_cid_clear1')
//	    && $this->thirdBackend->get('test_cid_clear2'),
//	    'Cached items not matching the tag were not cleared from any of the backends.');
//
//	  $this->assertFalse($this->firstBackend->get('test_cid_clear3')
//	    && $this->secondBackend->get('test_cid_clear3')
//	    && $this->thirdBackend->get('test_cid_clear3'),
//	    'Cached item matching the tag was removed from all backends.');
//	}
func BackendChainImplementationUnitTest_testDeleteTagsPropagation(t *testing.T) {
	ctx := context.Background()
	backends := []cache.Backend{firstBackend, secondBackend, thirdBackend}
	// all is `$first->get(cid1) && … && $third->get(cidN)` over the given cids.
	all := func(bs []cache.Backend, cids ...string) bool {
		for _, b := range bs {
			for _, cid := range cids {
				if cached(t, b, cid) == nil {
					return false
				}
			}
		}
		return true
	}

	// Create two cache entries with the same tag and tag value.
	set(t, chain, "test_cid_clear1", "foo", cache.Permanent, "test_tag:2")
	set(t, chain, "test_cid_clear2", "foo", cache.Permanent, "test_tag:2")
	assert.True(t, all(backends, "test_cid_clear1", "test_cid_clear2"), "Two cache items were created in all backends.")

	// Invalidate test_tag of value 1. This should invalidate both entries.
	assert.NoError(t, chain.InvalidateTags(ctx, []string{"test_tag:2"}))
	assert.False(t, all(backends, "test_cid_clear1", "test_cid_clear2"), "Two caches removed from all backends after clearing a cache tag.")

	// Create two cache entries with the same tag and an array tag value.
	set(t, chain, "test_cid_clear1", "foo", cache.Permanent, "test_tag:1")
	set(t, chain, "test_cid_clear2", "foo", cache.Permanent, "test_tag:1")
	assert.True(t, all(backends, "test_cid_clear1", "test_cid_clear2"), "Two cache items were created in all backends.")

	// Invalidate test_tag of value 1. This should invalidate both entries.
	assert.NoError(t, chain.InvalidateTags(ctx, []string{"test_tag:1"}))
	assert.False(t, all(backends, "test_cid_clear1", "test_cid_clear2"), "Two caches removed from all backends after clearing a cache tag.")

	// Create three cache entries with a mix of tags and tag values.
	set(t, chain, "test_cid_clear1", "foo", cache.Permanent, "test_tag:1")
	set(t, chain, "test_cid_clear2", "foo", cache.Permanent, "test_tag:2")
	set(t, chain, "test_cid_clear3", "foo", cache.Permanent, "test_tag_foo:3")
	assert.True(t, all(backends, "test_cid_clear1", "test_cid_clear2", "test_cid_clear3"), "Three cached items were created in all backends.")

	assert.NoError(t, chain.InvalidateTags(ctx, []string{"test_tag_foo:3"}))
	assert.True(t, all(backends, "test_cid_clear1", "test_cid_clear2"), "Cached items not matching the tag were not cleared from any of the backends.")
	assert.False(t, all(backends, "test_cid_clear3"), "Cached item matching the tag was removed from all backends.")
}

// BackendChainImplementationUnitTest_testRemoveBin ports:
//
//	public function testRemoveBin(): void {
//	  $chain = new BackendChain();
//	  for ($i = 0; $i < 3; $i++) {
//	    $backend = $this->createMock('Drupal\Core\Cache\CacheBackendInterface');
//	    $backend->expects($this->once())->method('removeBin');
//	    $chain->appendBackend($backend);
//	  }
//
//	  $chain->removeBin();
//	}
func BackendChainImplementationUnitTest_testRemoveBin(t *testing.T) {
	c := &cache.BackendChain{}
	var backends []*removeBinCounter
	for i := 0; i < 3; i++ {
		b := &removeBinCounter{}
		backends = append(backends, b)
		c.AppendBackend(b)
	}
	assert.NoError(t, c.RemoveBin(context.Background()))
	for _, b := range backends {
		assert.Equal(t, 1, b.removeBin, "removeBin() called once")
	}
}

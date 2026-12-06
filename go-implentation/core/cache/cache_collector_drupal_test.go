// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/CacheCollectorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

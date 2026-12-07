// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Cache/DatabaseBackendTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DatabaseBackendTest_testSetGet ports:
//
//	public function testSetGet(): void {
//	  parent::testSetGet();
//	  $backend = $this->getCacheBackend();
//
//	  // Set up a cache ID that is not ASCII and longer than 255 characters so we
//	  // can test cache ID normalization.
//	  $cid_long = str_repeat('愛€', 500);
//	  $cached_value_long = $this->randomMachineName();
//	  $backend->set($cid_long, $cached_value_long);
//	  $this->assertSame($cached_value_long, $backend->get($cid_long)->data, "Backend contains the correct value for long, non-ASCII cache id.");
//
//	  $cid_short = '愛1€';
//	  $cached_value_short = $this->randomMachineName();
//	  $backend->set($cid_short, $cached_value_short);
//	  $this->assertSame($cached_value_short, $backend->get($cid_short)->data, "Backend contains the correct value for short, non-ASCII cache id.");
//
//	  // Set multiple items to test exceeding the chunk size.
//	  $backend->deleteAll();
//	  $items = [];
//	  for ($i = 0; $i <= DatabaseBackend::MAX_ITEMS_PER_CACHE_SET; $i++) {
//	    $items["test$i"]['data'] = $i;
//	  }
//	  $backend->setMultiple($items);
//	  $this->assertSame(DatabaseBackend::MAX_ITEMS_PER_CACHE_SET + 1, $this->getNumRows());
//	}
func DatabaseBackendTest_testSetGet(t *testing.T) {
	GenericCacheBackendUnitTestBase_testSetGet(t)
	backend := getCacheBackend(t)

	// Set up a cache ID that is not ASCII and longer than 255 characters so we can test
	// cache ID normalization.
	cidLong := strings.Repeat("愛€", 500)
	cachedValueLong := testkit.RandomMachineName(t, 8)
	backend.set(cidLong, cachedValueLong)
	assert.Same(t, cachedValueLong, data(backend.get(cidLong)), "Backend contains the correct value for long, non-ASCII cache id.")

	cidShort := "愛1€"
	cachedValueShort := testkit.RandomMachineName(t, 8)
	backend.set(cidShort, cachedValueShort)
	assert.Same(t, cachedValueShort, data(backend.get(cidShort)), "Backend contains the correct value for short, non-ASCII cache id.")

	// Set multiple items to test exceeding the chunk size.
	backend.deleteAll()
	var items []cache.SetItem
	for i := 0; i <= cache.DatabaseMaxItemsPerCacheSet; i++ {
		items = append(items, cache.SetItem{CID: fmt.Sprintf("test%d", i), Data: int64(i), Expire: cache.Permanent})
	}
	must(backend.SetMultiple(ctx, items))
	assert.Same(t, int64(cache.DatabaseMaxItemsPerCacheSet+1), DatabaseBackendTest_getNumRows(t))
}

// DatabaseBackendTest_testGarbageCollection ports:
//
//	public function testGarbageCollection(): void {
//	  $backend = $this->getCacheBackend();
//	  $max_rows = static::$maxRows;
//
//	  $this->assertSame(0, (int) $this->getNumRows());
//
//	  // Fill to just the limit.
//	  for ($i = 0; $i < $max_rows; $i++) {
//	    // Ensure that each cache item created happens in a different millisecond,
//	    // by waiting 1 ms (1000 microseconds). The garbage collection might
//	    // otherwise keep less than exactly 100 records (which is acceptable for
//	    // real-world cases, but not for this test).
//	    usleep(1000);
//	    $backend->set("test$i", $i);
//	  }
//	  $this->assertSame($max_rows, $this->getNumRows());
//
//	  // Garbage collection has no effect.
//	  $backend->garbageCollection();
//	  $this->assertSame($max_rows, $this->getNumRows());
//
//	  // Go one row beyond the limit.
//	  $backend->set('test' . ($max_rows + 1), $max_rows + 1);
//	  $this->assertSame($max_rows + 1, $this->getNumRows());
//
//	  // Garbage collection removes one row: the oldest.
//	  $backend->garbageCollection();
//	  $this->assertSame($max_rows, $this->getNumRows());
//	  $this->assertFalse($backend->get('test0'));
//	}
func DatabaseBackendTest_testGarbageCollection(t *testing.T) {
	backend := getCacheBackend(t)
	maxRows := DatabaseBackendTest_maxRows

	assert.Same(t, int64(0), DatabaseBackendTest_getNumRows(t))

	// Fill to just the limit.
	for i := int64(0); i < maxRows; i++ {
		// Ensure that each cache item created happens in a different millisecond, by
		// waiting 1 ms (1000 microseconds). The garbage collection might otherwise keep less
		// than exactly 100 records (which is acceptable for real-world cases, but not for
		// this test).
		time.Sleep(time.Millisecond)
		backend.set(fmt.Sprintf("test%d", i), i)
	}
	assert.Same(t, maxRows, DatabaseBackendTest_getNumRows(t))

	// Garbage collection has no effect.
	backend.garbageCollection()
	assert.Same(t, maxRows, DatabaseBackendTest_getNumRows(t))

	// Go one row beyond the limit.
	backend.set(fmt.Sprintf("test%d", maxRows+1), maxRows+1)
	assert.Same(t, maxRows+1, DatabaseBackendTest_getNumRows(t))

	// Garbage collection removes one row: the oldest.
	backend.garbageCollection()
	assert.Same(t, maxRows, DatabaseBackendTest_getNumRows(t))
	assert.Nil(t, backend.get("test0"))
}

// DatabaseBackendTest_testCacheTagsInvalidatorChecksumIsBackendOverridable ports:
//
//	public function testCacheTagsInvalidatorChecksumIsBackendOverridable(): void {
//	  $definition = $this->container->getDefinition('cache_tags.invalidator.checksum');
//	  $this->assertTrue($definition->hasTag('backend_overridable'));
//	}
func DatabaseBackendTest_testCacheTagsInvalidatorChecksumIsBackendOverridable(t *testing.T) {
	testkit.Skip(t, "adapt: Gopal has no service container definitions with tags (backend_overridable)")
}

// DatabaseBackendTest_testCacheBackendDatabaseIsBackendOverridable ports:
//
//	public function testCacheBackendDatabaseIsBackendOverridable(): void {
//	  $definition = $this->container->getDefinition('cache.backend.database');
//	  $this->assertTrue($definition->hasTag('backend_overridable'));
//	}
func DatabaseBackendTest_testCacheBackendDatabaseIsBackendOverridable(t *testing.T) {
	testkit.Skip(t, "adapt: Gopal has no service container definitions with tags (backend_overridable)")
}

// DatabaseBackendTest_maxRows is DatabaseBackendTest::$maxRows.
const DatabaseBackendTest_maxRows int64 = 100

// DatabaseBackendTest_createCacheBackend ports:
//
//	protected function createCacheBackend($bin): DatabaseBackend {
//	  return new DatabaseBackend(
//	    $this->container->get('database'),
//	    $this->container->get('cache_tags.invalidator.checksum'),
//	    $bin,
//	    $this->container->get('serialization.phpserialize'),
//	    \Drupal::service(TimeInterface::class),
//	    static::$maxRows,
//	  );
//	}
func DatabaseBackendTest_createCacheBackend(bin string) cache.Backend {
	// adapt: the serializer is the backend's default (cache.ValueSerializer).
	maxRows := DatabaseBackendTest_maxRows
	return cache.NewDatabaseBackend(kernel.db, kernel.checksum, bin, kernel, &maxRows)
}

// DatabaseBackendTest_getNumRows ports:
//
//	protected function getNumRows(): int {
//	  $table = 'cache_' . $this->testBin;
//	  $connection = $this->container->get('database');
//	  $query = $connection->select($table);
//	  $query->addExpression('COUNT([cid])', 'cid');
//	  return (int) $query->execute()->fetchField();
//	}
func DatabaseBackendTest_getNumRows(t *testing.T) int64 {
	t.Helper()
	table := "cache_" + generic.testBin
	st, err := kernel.db.Query(ctx, "SELECT COUNT([cid]) AS [cid] FROM {"+table+"}", nil, nil)
	must(err)
	v, _, err := st.FetchField(0)
	must(err)
	return phparray.ToInt(v)
}

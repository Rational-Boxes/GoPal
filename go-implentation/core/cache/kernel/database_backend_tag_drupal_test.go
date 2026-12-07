// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Cache/DatabaseBackendTagTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DatabaseBackendTagTest_testTagInvalidations ports:
//
//	public function testTagInvalidations(): void {
//	  // Create cache entry in multiple bins.
//	  $tags = ['test_tag:1', 'test_tag:2', 'test_tag:3'];
//	  $bins = ['data', 'bootstrap', 'render'];
//	  foreach ($bins as $bin) {
//	    $bin = \Drupal::cache($bin);
//	    $bin->set('test', 'value', Cache::PERMANENT, $tags);
//	    $this->assertNotEmpty($bin->get('test'), 'Cache item was set in bin.');
//	  }
//
//	  $connection = Database::getConnection();
//	  $invalidations_before = intval($connection->select('cachetags')->fields('cachetags', ['invalidations'])->condition('tag', 'test_tag:2')->execute()->fetchField());
//	  Cache::invalidateTags(['test_tag:2']);
//
//	  // Test that cache entry has been invalidated in multiple bins.
//	  foreach ($bins as $bin) {
//	    $bin = \Drupal::cache($bin);
//	    $this->assertFalse($bin->get('test'), 'Tag invalidation affected item in bin.');
//	  }
//
//	  // Test that only one tag invalidation has occurred.
//	  $invalidations_after = intval($connection->select('cachetags')->fields('cachetags', ['invalidations'])->condition('tag', 'test_tag:2')->execute()->fetchField());
//	  $this->assertEquals($invalidations_before + 1, $invalidations_after, 'Only one addition cache tag invalidation has occurred after invalidating a tag used in multiple bins.');
//	}
func DatabaseBackendTagTest_testTagInvalidations(t *testing.T) {
	// Create cache entry in multiple bins.
	tags := []string{"test_tag:1", "test_tag:2", "test_tag:3"}
	bins := []string{"data", "bootstrap", "render"}
	for _, name := range bins {
		bin := backendOps{kernel.cacheBin(name)}
		bin.set("test", "value", int64(cache.Permanent), tags)
		assert.True(t, bin.get("test") != nil, "Cache item was set in bin.")
	}

	invalidationsBefore := DatabaseBackendTagTest_invalidations(t, "test_tag:2")
	invalidateTags([]string{"test_tag:2"})

	// Test that cache entry has been invalidated in multiple bins.
	for _, name := range bins {
		bin := backendOps{kernel.cacheBin(name)}
		assert.Nil(t, bin.get("test"), "Tag invalidation affected item in bin.")
	}

	// Test that only one tag invalidation has occurred.
	invalidationsAfter := DatabaseBackendTagTest_invalidations(t, "test_tag:2")
	assert.Equal(t, invalidationsBefore+1, invalidationsAfter, "Only one addition cache tag invalidation has occurred after invalidating a tag used in multiple bins.")
}

// DatabaseBackendTagTest_testTagsPurge ports:
//
//	public function testTagsPurge(): void {
//	  $tags = ['test_tag:1', 'test_tag:2', 'test_tag:3'];
//	  /** @var \Drupal\Core\Cache\CacheTagsChecksumInterface $checksum_invalidator */
//	  $checksum_invalidator = \Drupal::service('cache_tags.invalidator.checksum');
//	  // Assert that initial current tag checksum is 0. This also ensures that the
//	  // 'cachetags' table is created, which at this point does not exist yet.
//	  $this->assertEquals(0, $checksum_invalidator->getCurrentChecksum($tags));
//
//	  /** @var \Drupal\Core\Cache\CacheTagsInvalidatorInterface $invalidator */
//	  $invalidator = \Drupal::service('cache_tags.invalidator');
//	  $invalidator->invalidateTags($tags);
//	  // Checksum should be incremented by 1 by the invalidation for each tag.
//	  $this->assertEquals(3, $checksum_invalidator->getCurrentChecksum($tags));
//
//	  // After purging, confirm checksum is 0 and the 'cachetags' table is empty.
//	  $this->assertInstanceOf(CacheTagsPurgeInterface::class, $invalidator);
//	  $invalidator->purge();
//	  $this->assertEquals(0, $checksum_invalidator->getCurrentChecksum($tags));
//
//	  $rows = Database::getConnection()->select('cachetags')
//	    ->fields('cachetags')
//	    ->countQuery()
//	    ->execute()
//	    ->fetchField();
//	  $this->assertEmpty($rows, 'cachetags table is empty.');
//	}
func DatabaseBackendTagTest_testTagsPurge(t *testing.T) {
	tags := []string{"test_tag:1", "test_tag:2", "test_tag:3"}
	checksumInvalidator := kernel.checksum
	// Assert that initial current tag checksum is 0. This also ensures that the 'cachetags'
	// table is created, which at this point does not exist yet.
	checksum, err := checksumInvalidator.GetCurrentChecksum(ctx, tags)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), checksum)

	invalidator := kernel.invalidator
	assert.NoError(t, invalidator.InvalidateTags(ctx, tags))
	// Checksum should be incremented by 1 by the invalidation for each tag.
	checksum, err = checksumInvalidator.GetCurrentChecksum(ctx, tags)
	assert.NoError(t, err)
	assert.Equal(t, int64(3), checksum)

	// After purging, confirm checksum is 0 and the 'cachetags' table is empty.
	var _ cache.TagsPurger = invalidator // assertInstanceOf(CacheTagsPurgeInterface)
	assert.NoError(t, invalidator.Purge(ctx))
	checksum, err = checksumInvalidator.GetCurrentChecksum(ctx, tags)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), checksum)

	st, err := kernel.db.Query(ctx, "SELECT COUNT(*) FROM {cachetags}", nil, nil)
	must(err)
	rows, _, err := st.FetchField(0)
	must(err)
	assert.False(t, phparray.ToBool(rows), "cachetags table is empty.")
}

// DatabaseBackendTagTest_invalidations is
// intval($connection->select('cachetags')->fields('cachetags', ['invalidations'])->condition('tag', $tag)->execute()->fetchField()).
func DatabaseBackendTagTest_invalidations(t *testing.T, tag string) int64 {
	t.Helper()
	st, err := kernel.db.Query(ctx, "SELECT [invalidations] FROM {cachetags} WHERE [tag] = :tag", phparray.Of(":tag", tag), nil)
	must(err)
	v, _, err := st.FetchField(0)
	must(err)
	return phparray.ToInt(v)
}

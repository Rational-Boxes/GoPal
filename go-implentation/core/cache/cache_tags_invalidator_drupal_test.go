// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/CacheTagsInvalidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// CacheTagsInvalidatorTest_testInvalidateTagsWithInvalidTags ports:
//
//	public function testInvalidateTagsWithInvalidTags(): void {
//	  $cache_tags_invalidator = new CacheTagsInvalidator();
//	  $this->expectException(\AssertionError::class);
//	  $cache_tags_invalidator->invalidateTags(['node' => [2, 3, 5, 8, 13]]);
//	}
func CacheTagsInvalidatorTest_testInvalidateTagsWithInvalidTags(t *testing.T) {
	testkit.TODO(t)
}

// CacheTagsInvalidatorTest_testInvalidateTags ports:
//
//	public function testInvalidateTags(): void {
//	  $cache_tags_invalidator = new CacheTagsInvalidator();
//
//	  $invalidator_cache_bin = $this->createMock(InvalidatingCacheBackendInterface::class);
//	  $invalidator_cache_bin->expects($this->once())
//	    ->method('invalidateTags')
//	    ->with(['node:1']);
//	  $cache_tags_invalidator->addBin($invalidator_cache_bin);
//
//	  // We do not have to define that invalidateTags() is never called as the
//	  // interface does not define that method, trying to call it would result in
//	  // a fatal error.
//	  $non_invalidator_cache_bin = $this->createMock(CacheBackendInterface::class);
//	  $cache_tags_invalidator->addBin($non_invalidator_cache_bin);
//
//	  $invalidator = $this->createMock(CacheTagsInvalidatorInterface::class);
//	  $invalidator->expects($this->once())
//	    ->method('invalidateTags')
//	    ->with(['node:1']);
//	  $cache_tags_invalidator->addInvalidator($invalidator);
//
//	  $cache_tags_invalidator->invalidateTags(['node:1']);
//	}
func CacheTagsInvalidatorTest_testInvalidateTags(t *testing.T) {
	testkit.TODO(t)
}

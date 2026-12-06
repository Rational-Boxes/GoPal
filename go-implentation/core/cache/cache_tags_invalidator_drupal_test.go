// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/CacheTagsInvalidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// recordingInvalidator is a mocked invalidator (or invalidating bin) recording each
// invalidateTags() call.
type recordingInvalidator struct {
	cache.NullBackend
	calls [][]string
}

func (r *recordingInvalidator) InvalidateTags(_ context.Context, tags []string) error {
	r.calls = append(r.calls, tags)
	return nil
}

// CacheTagsInvalidatorTest_testInvalidateTagsWithInvalidTags ports:
//
//	public function testInvalidateTagsWithInvalidTags(): void {
//	  $cache_tags_invalidator = new CacheTagsInvalidator();
//	  $this->expectException(\AssertionError::class);
//	  $cache_tags_invalidator->invalidateTags(['node' => [2, 3, 5, 8, 13]]);
//	}
func CacheTagsInvalidatorTest_testInvalidateTagsWithInvalidTags(t *testing.T) {
	testkit.Skip(t, "adapt: InvalidateTags takes []string, so non-string tags (PHP's AssertionError) cannot be passed")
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
	cacheTagsInvalidator := &cache.TagsInvalidatorService{}

	invalidatorCacheBin := &recordingInvalidator{}
	cacheTagsInvalidator.AddBin(invalidatorCacheBin)

	// A bin that does not invalidate tags itself is not called (NullBackend has no
	// InvalidateTags).
	nonInvalidatorCacheBin := cache.NewNullBackend("test")
	cacheTagsInvalidator.AddBin(nonInvalidatorCacheBin)

	invalidator := &recordingInvalidator{}
	cacheTagsInvalidator.AddInvalidator(invalidator)

	assert.NoError(t, cacheTagsInvalidator.InvalidateTags(context.Background(), []string{"node:1"}))

	assert.Equal(t, [][]string{{"node:1"}}, invalidatorCacheBin.calls, "bin invalidateTags() once with ['node:1']")
	assert.Equal(t, [][]string{{"node:1"}}, invalidator.calls, "invalidator invalidateTags() once with ['node:1']")
}

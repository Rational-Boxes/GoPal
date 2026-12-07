// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Cache/LruCacheGenericTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// LruCacheGenericTest_testInvalidateTags ports:
//
//	public function testInvalidateTags(): void {
//	  $this->markTestSkipped();
//	}
func LruCacheGenericTest_testInvalidateTags(t *testing.T) {
	t.Skip("markTestSkipped(): the LRU memory cache removes items when invalidateTags is called")
}

// LruCacheGenericTest_createCacheBackend ports:
//
//	protected function createCacheBackend($bin): LruMemoryCache {
//	  $backend = new LruMemoryCache(\Drupal::service(TimeInterface::class), 300);
//	  \Drupal::service('cache_tags.invalidator')->addInvalidator($backend);
//	  return $backend;
//	}
func LruCacheGenericTest_createCacheBackend(bin string) cache.Backend {
	backend := cache.NewLruMemoryCache(kernel, 300)
	kernel.invalidator.AddInvalidator(backend)
	return backend
}

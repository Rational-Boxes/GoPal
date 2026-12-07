// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Cache/MemoryBackendTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// MemoryBackendTest_createCacheBackend ports:
//
//	protected function createCacheBackend($bin): MemoryBackend {
//	  $backend = new MemoryBackend(\Drupal::service(TimeInterface::class));
//	  \Drupal::service('cache_tags.invalidator')->addInvalidator($backend);
//	  return $backend;
//	}
func MemoryBackendTest_createCacheBackend(bin string) cache.Backend {
	backend := cache.NewMemoryBackend(kernel)
	kernel.invalidator.AddInvalidator(backend)
	return backend
}

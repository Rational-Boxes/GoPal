// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Cache/ChainedFastBackendTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// ChainedFastBackendTest_createCacheBackend ports:
//
//	protected function createCacheBackend($bin): ChainedFastBackend {
//	  $consistent_backend = new DatabaseBackend(\Drupal::service('database'), \Drupal::service('cache_tags.invalidator.checksum'), $bin, \Drupal::service('serialization.phpserialize'), \Drupal::service(TimeInterface::class), 100);
//	  $fast_backend = new PhpBackend($bin, \Drupal::service('cache_tags.invalidator.checksum'), \Drupal::service(TimeInterface::class));
//	  $backend = new ChainedFastBackend($consistent_backend, $fast_backend, $bin);
//	  // Explicitly register the cache bin as it can not work through the
//	  // cache bin list in the container.
//	  \Drupal::service('cache_tags.invalidator')->addInvalidator($backend);
//	  return $backend;
//	}
func ChainedFastBackendTest_createCacheBackend(bin string) cache.Backend {
	maxRows := int64(100)
	consistentBackend := cache.NewDatabaseBackend(kernel.db, kernel.checksum, bin, kernel, &maxRows)
	// adapt: Gopal has no PhpBackend (PHP files of serialized data); the fast backend is a
	// MemoryBackend, Gopal's fast, per-process tier (APCu's role).
	fastBackend := cache.NewMemoryBackend(kernel)
	backend := cache.NewChainedFastBackend(consistentBackend, fastBackend, bin)
	// Explicitly register the cache bin as it can not work through the cache bin list in
	// the container.
	kernel.invalidator.AddInvalidator(backend)
	return backend
}

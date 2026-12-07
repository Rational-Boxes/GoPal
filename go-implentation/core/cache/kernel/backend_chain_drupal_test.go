// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Cache/BackendChainTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// BackendChainTest_createCacheBackend ports:
//
//	protected function createCacheBackend($bin): BackendChain {
//	  $chain = new BackendChain();
//
//	  // We need to create some various backends in the chain.
//	  $time = \Drupal::service(TimeInterface::class);
//	  $chain
//	    ->appendBackend(new MemoryBackend($time))
//	    ->prependBackend(new MemoryBackend($time))
//	    ->appendBackend(new MemoryBackend($time));
//
//	  \Drupal::service('cache_tags.invalidator')->addInvalidator($chain);
//
//	  return $chain;
//	}
func BackendChainTest_createCacheBackend(bin string) cache.Backend {
	chain := &cache.BackendChain{}

	// We need to create some various backends in the chain.
	chain.
		AppendBackend(cache.NewMemoryBackend(kernel)).
		PrependBackend(cache.NewMemoryBackend(kernel)).
		AppendBackend(cache.NewMemoryBackend(kernel))

	kernel.invalidator.AddInvalidator(chain)

	return chain
}

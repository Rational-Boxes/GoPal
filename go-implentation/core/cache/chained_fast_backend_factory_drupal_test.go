// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/ChainedFastBackendFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ChainedFastBackendFactoryTest_testIdenticalService ports:
//
//	public function testIdenticalService(): void {
//	  $container = $this->createMock(ContainerInterface::class);
//	  $testCacheFactory = $this->createMock(CacheFactoryInterface::class);
//	  $testCacheBackend = $this->createMock(CacheBackendInterface::class);
//
//	  $container->expects($this->once())
//	    ->method('get')
//	    ->with('cache.backend.test')
//	    ->willReturn($testCacheFactory);
//
//	  $testCacheFactory->expects($this->once())
//	    ->method('get')
//	    ->with('test_bin')
//	    ->willReturn($testCacheBackend);
//
//	  $cacheFactory = new ChainedFastBackendFactory(NULL, 'cache.backend.test', 'cache.backend.test');
//	  $cacheFactory->setContainer($container);
//
//	  $cacheBackend = $cacheFactory->get('test_bin');
//
//	  // The test backend should be returned directly.
//	  $this->assertSame($testCacheBackend, $cacheBackend);
//	}
func ChainedFastBackendFactoryTest_testIdenticalService(t *testing.T) {
	testkit.TODO(t)
}

// ChainedFastBackendFactoryTest_testDifferentServices ports:
//
//	public function testDifferentServices(): void {
//	  $container = $this->createMock(ContainerInterface::class);
//	  $testConsistentCacheFactory = $this->createMock(CacheFactoryInterface::class);
//	  $testFastCacheFactory = $this->createMock(CacheFactoryInterface::class);
//	  $testConsistentCacheBackend = $this->createMock(CacheBackendInterface::class);
//	  $testFastCacheBackend = $this->createMock(CacheBackendInterface::class);
//
//	  $container->expects($this->exactly(2))
//	    ->method('get')
//	    ->willReturnCallback(
//	      function ($service) use ($testFastCacheFactory, $testConsistentCacheFactory) {
//	        return match ($service) {
//	          'cache.backend.test_consistent' => $testConsistentCacheFactory,
//	          'cache.backend.test_fast' => $testFastCacheFactory,
//	        };
//	      }
//	    );
//
//	  // The same bin should be retrieved from both backends.
//	  $testConsistentCacheFactory->expects($this->once())
//	    ->method('get')
//	    ->with('test_bin')
//	    ->willReturn($testConsistentCacheBackend);
//	  $testFastCacheFactory->expects($this->once())
//	    ->method('get')
//	    ->with('test_bin')
//	    ->willReturn($testFastCacheBackend);
//
//	  $cacheFactory = new ChainedFastBackendFactory(NULL, 'cache.backend.test_consistent', 'cache.backend.test_fast');
//	  $cacheFactory->setContainer($container);
//
//	  // A wrapping ChainedFastBackend should be returned.
//	  $cacheBackend = $cacheFactory->get('test_bin');
//	  $this->assertInstanceOf(ChainedFastBackend::class, $cacheBackend);
//	}
func ChainedFastBackendFactoryTest_testDifferentServices(t *testing.T) {
	testkit.TODO(t)
}

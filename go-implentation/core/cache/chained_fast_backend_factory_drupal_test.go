// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/ChainedFastBackendFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// stubFactory is a mocked CacheFactoryInterface for ChainedFastBackendFactoryTest.
type stubFactory struct {
	bin  cache.Backend
	gets []string
}

func (f *stubFactory) Get(bin string) (cache.Backend, error) {
	f.gets = append(f.gets, bin)
	return f.bin, nil
}

// countingContainer is the mocked ContainerInterface, counting get() calls.
type countingContainer struct {
	services map[string]cache.Factory
	gets     []string
}

func (c *countingContainer) lookup(id string) (cache.Factory, error) {
	c.gets = append(c.gets, id)
	if f, ok := c.services[id]; ok {
		return f, nil
	}
	return nil, fmt.Errorf("service %q not found", id)
}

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
	testCacheBackend := &cache.MemoryBackend{}
	testCacheFactory := &stubFactory{bin: testCacheBackend}
	container := &countingContainer{services: map[string]cache.Factory{"cache.backend.test": testCacheFactory}}

	f := cache.NewChainedFastBackendFactory(nil, "cache.backend.test", "cache.backend.test", container.lookup)
	backend, err := f.Get("test_bin")
	assert.NoError(t, err)
	// The test backend should be returned directly.
	assert.True(t, backend == cache.Backend(testCacheBackend), "assertSame($testCacheBackend, $cacheBackend)")
	assert.Equal(t, []string{"cache.backend.test"}, container.gets, "container get() once")
	assert.Equal(t, []string{"test_bin"}, testCacheFactory.gets, "get('test_bin') once")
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
	consistentFactory := &stubFactory{bin: &cache.MemoryBackend{}}
	fastFactory := &stubFactory{bin: &cache.MemoryBackend{}}
	container := &countingContainer{services: map[string]cache.Factory{
		"cache.backend.test_consistent": consistentFactory,
		"cache.backend.test_fast":       fastFactory,
	}}

	f := cache.NewChainedFastBackendFactory(nil, "cache.backend.test_consistent", "cache.backend.test_fast", container.lookup)
	// A wrapping ChainedFastBackend should be returned.
	backend, err := f.Get("test_bin")
	assert.NoError(t, err)
	_, ok := backend.(*cache.ChainedFastBackend)
	assert.True(t, ok, "assertInstanceOf(ChainedFastBackend::class)")
	assert.Equal(t, 2, len(container.gets), "container get() exactly twice")
	// The same bin should be retrieved from both backends.
	assert.Equal(t, []string{"test_bin"}, consistentFactory.gets)
	assert.Equal(t, []string{"test_bin"}, fastFactory.gets)
}

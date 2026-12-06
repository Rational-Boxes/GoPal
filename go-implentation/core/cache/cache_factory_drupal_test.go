// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/CacheFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// mockFactory is a mocked CacheFactoryInterface: get() returns bin and records the bins asked
// for.
type mockFactory struct {
	bin  cache.Backend
	gets []string
}

func (f *mockFactory) Get(bin string) (cache.Backend, error) {
	f.gets = append(f.gets, bin)
	return f.bin, nil
}

// containerWith is a ContainerBuilder holding the given factory services.
func containerWith(services map[string]cache.Factory) cache.FactoryLookup {
	return func(id string) (cache.Factory, error) {
		if f, ok := services[id]; ok {
			return f, nil
		}
		return nil, fmt.Errorf("service %q not found", id)
	}
}

// assertRenderBin checks that the factory returned the mocked render bin from a single get('render').
func assertRenderBin(t *testing.T, f *cache.CacheFactory, backendFactory *mockFactory, renderBin cache.Backend) {
	t.Helper()
	actual, err := f.Get("render")
	assert.NoError(t, err)
	assert.True(t, actual == renderBin, "assertSame($render_bin, $actual_bin)")
	assert.Equal(t, []string{"render"}, backendFactory.gets, "get('render') once")
}

// CacheFactoryTest_testCacheFactoryWithDefaultSettings ports:
//
//	public function testCacheFactoryWithDefaultSettings(): void {
//	  $settings = new Settings([]);
//	  $cache_factory = new CacheFactory($settings);
//
//	  $container = new ContainerBuilder();
//	  $cache_factory->setContainer($container);
//
//	  $builtin_default_backend_factory = $this->createMock('\Drupal\Core\Cache\CacheFactoryInterface');
//	  $container->set('cache.backend.database', $builtin_default_backend_factory);
//
//	  $render_bin = $this->createMock('\Drupal\Core\Cache\CacheBackendInterface');
//	  $builtin_default_backend_factory->expects($this->once())
//	    ->method('get')
//	    ->with('render')
//	    ->willReturn($render_bin);
//
//	  $actual_bin = $cache_factory->get('render');
//	  $this->assertSame($render_bin, $actual_bin);
//	}
func CacheFactoryTest_testCacheFactoryWithDefaultSettings(t *testing.T) {
	renderBin := &cache.MemoryBackend{}
	builtin := &mockFactory{bin: renderBin}
	f := &cache.CacheFactory{Lookup: containerWith(map[string]cache.Factory{"cache.backend.database": builtin})}
	assertRenderBin(t, f, builtin, renderBin)
}

// CacheFactoryTest_testCacheFactoryWithCustomizedDefaultBackend ports:
//
//	public function testCacheFactoryWithCustomizedDefaultBackend(): void {
//	  $settings = new Settings([
//	    'cache' => [
//	      'default' => 'cache.backend.custom',
//	    ],
//	  ]);
//	  $cache_factory = new CacheFactory($settings);
//
//	  $container = new ContainerBuilder();
//	  $cache_factory->setContainer($container);
//
//	  $custom_default_backend_factory = $this->createMock('\Drupal\Core\Cache\CacheFactoryInterface');
//	  $container->set('cache.backend.custom', $custom_default_backend_factory);
//
//	  $render_bin = $this->createMock('\Drupal\Core\Cache\CacheBackendInterface');
//	  $custom_default_backend_factory->expects($this->once())
//	    ->method('get')
//	    ->with('render')
//	    ->willReturn($render_bin);
//
//	  $actual_bin = $cache_factory->get('render');
//	  $this->assertSame($render_bin, $actual_bin);
//	}
func CacheFactoryTest_testCacheFactoryWithCustomizedDefaultBackend(t *testing.T) {
	renderBin := &cache.MemoryBackend{}
	custom := &mockFactory{bin: renderBin}
	f := &cache.CacheFactory{
		Settings: cache.Settings{Default: "cache.backend.custom"},
		Lookup:   containerWith(map[string]cache.Factory{"cache.backend.custom": custom}),
	}
	assertRenderBin(t, f, custom, renderBin)
}

// CacheFactoryTest_testCacheFactoryWithDefaultBinBackend ports:
//
//	public function testCacheFactoryWithDefaultBinBackend(): void {
//	  // Ensure the default bin backends are used before the configured default.
//	  $settings = new Settings([
//	    'cache' => [
//	      'default' => 'cache.backend.unused',
//	    ],
//	  ]);
//
//	  $default_bin_backends = [
//	    'render' => 'cache.backend.custom',
//	  ];
//
//	  $cache_factory = new CacheFactory($settings, $default_bin_backends);
//
//	  $container = new ContainerBuilder();
//	  $cache_factory->setContainer($container);
//
//	  $custom_default_backend_factory = $this->createMock('\Drupal\Core\Cache\CacheFactoryInterface');
//	  $container->set('cache.backend.custom', $custom_default_backend_factory);
//
//	  $render_bin = $this->createMock('\Drupal\Core\Cache\CacheBackendInterface');
//	  $custom_default_backend_factory->expects($this->once())
//	    ->method('get')
//	    ->with('render')
//	    ->willReturn($render_bin);
//
//	  $actual_bin = $cache_factory->get('render');
//	  $this->assertSame($render_bin, $actual_bin);
//	}
func CacheFactoryTest_testCacheFactoryWithDefaultBinBackend(t *testing.T) {
	// The default bin backends are used before the configured default.
	renderBin := &cache.MemoryBackend{}
	custom := &mockFactory{bin: renderBin}
	f := &cache.CacheFactory{
		Settings:           cache.Settings{Default: "cache.backend.unused"},
		DefaultBinBackends: map[string]string{"render": "cache.backend.custom"},
		Lookup:             containerWith(map[string]cache.Factory{"cache.backend.custom": custom}),
	}
	assertRenderBin(t, f, custom, renderBin)
}

// CacheFactoryTest_testCacheFactoryWithSpecifiedPerBinBackend ports:
//
//	public function testCacheFactoryWithSpecifiedPerBinBackend(): void {
//	  // Ensure the per-bin configuration is used before the configured default
//	  // and per-bin defaults.
//	  $settings = new Settings([
//	    'cache' => [
//	      'default' => 'cache.backend.unused',
//	      'bins' => [
//	        'render' => 'cache.backend.custom',
//	      ],
//	    ],
//	  ]);
//
//	  $default_bin_backends = [
//	    'render' => 'cache.backend.unused',
//	  ];
//
//	  $cache_factory = new CacheFactory($settings, $default_bin_backends);
//
//	  $container = new ContainerBuilder();
//	  $cache_factory->setContainer($container);
//
//	  $custom_render_backend_factory = $this->createMock('\Drupal\Core\Cache\CacheFactoryInterface');
//	  $container->set('cache.backend.custom', $custom_render_backend_factory);
//
//	  $render_bin = $this->createMock('\Drupal\Core\Cache\CacheBackendInterface');
//	  $custom_render_backend_factory->expects($this->once())
//	    ->method('get')
//	    ->with('render')
//	    ->willReturn($render_bin);
//
//	  $actual_bin = $cache_factory->get('render');
//	  $this->assertSame($render_bin, $actual_bin);
//	}
func CacheFactoryTest_testCacheFactoryWithSpecifiedPerBinBackend(t *testing.T) {
	// The per-bin configuration is used before the configured default and per-bin defaults.
	renderBin := &cache.MemoryBackend{}
	custom := &mockFactory{bin: renderBin}
	f := &cache.CacheFactory{
		Settings: cache.Settings{
			Default: "cache.backend.unused",
			Bins:    map[string]string{"render": "cache.backend.custom"},
		},
		DefaultBinBackends: map[string]string{"render": "cache.backend.unused"},
		Lookup:             containerWith(map[string]cache.Factory{"cache.backend.custom": custom}),
	}
	assertRenderBin(t, f, custom, renderBin)
}

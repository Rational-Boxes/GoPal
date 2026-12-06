// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/CacheFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/CacheableMetadataTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// CacheableMetadataTest_testMerge ports:
//
//	#[DataProvider('providerTestMerge')]
//	public function testMerge(CacheableMetadata $a, CacheableMetadata $b, CacheableMetadata $expected): void {
//	  $cache_contexts_manager = $this->getMockBuilder('Drupal\Core\Cache\Context\CacheContextsManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $cache_contexts_manager->method('assertValidTokens')->willReturn(TRUE);
//
//	  $container = new ContainerBuilder();
//	  $container->set('cache_contexts_manager', $cache_contexts_manager);
//	  \Drupal::setContainer($container);
//
//	  $this->assertEqualsCanonicalizing($expected, $a->merge($b));
//	}
func CacheableMetadataTest_testMerge(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// CacheableMetadataTest_testAddCacheableDependency ports:
//
//	#[DataProvider('providerTestMerge')]
//	public function testAddCacheableDependency(CacheableMetadata $a, CacheableMetadata $b, CacheableMetadata $expected): void {
//	  $cache_contexts_manager = $this->getMockBuilder('Drupal\Core\Cache\Context\CacheContextsManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $cache_contexts_manager->method('assertValidTokens')->willReturn(TRUE);
//	  $container = new ContainerBuilder();
//	  $container->set('cache_contexts_manager', $cache_contexts_manager);
//	  \Drupal::setContainer($container);
//
//	  $this->assertEqualsCanonicalizing($expected, $a->addCacheableDependency($b));
//	}
func CacheableMetadataTest_testAddCacheableDependency(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// CacheableMetadataTest_testAddCacheTags ports:
//
//	public function testAddCacheTags(): void {
//	  $metadata = new CacheableMetadata();
//	  $add_expected = [
//	    [[], []],
//	    [['foo:bar'], ['foo:bar']],
//	    [['foo:baz'], ['foo:bar', 'foo:baz']],
//	    [['axx:first', 'foo:baz'], ['foo:bar', 'foo:baz', 'axx:first']],
//	    [[], ['foo:bar', 'foo:baz', 'axx:first']],
//	    [['axx:first'], ['foo:bar', 'foo:baz', 'axx:first']],
//	  ];
//
//	  foreach ($add_expected as $row => $data) {
//	    [$add, $expected] = $data;
//	    $metadata->addCacheTags($add);
//	    $this->assertEquals($expected, $metadata->getCacheTags(), sprintf("Dataset in %d row failed on validation.", $row + 1));
//	  }
//	}
func CacheableMetadataTest_testAddCacheTags(t *testing.T) {
	testkit.TODO(t)
}

// CacheableMetadataTest_testSetCacheMaxAge ports:
//
//	#[DataProvider('providerSetCacheMaxAge')]
//	public function testSetCacheMaxAge($data, $expect_exception): void {
//	  $metadata = new CacheableMetadata();
//	  if ($expect_exception) {
//	    $this->expectException('\InvalidArgumentException');
//	  }
//	  $metadata->setCacheMaxAge($data);
//	  $this->assertEquals($data, $metadata->getCacheMaxAge());
//	}
func CacheableMetadataTest_testSetCacheMaxAge(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// CacheableMetadataTest_testCreateFromRenderArray ports:
//
//	#[DataProvider('providerTestCreateFromRenderArray')]
//	public function testCreateFromRenderArray(array $render_array, CacheableMetadata $expected): void {
//	  $this->assertEquals($expected, CacheableMetadata::createFromRenderArray($render_array));
//	}
func CacheableMetadataTest_testCreateFromRenderArray(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// CacheableMetadataTest_testCreateFromObject ports:
//
//	#[DataProvider('providerTestCreateFromObject')]
//	public function testCreateFromObject($object, CacheableMetadata $expected): void {
//	  $this->assertEquals($expected, CacheableMetadata::createFromObject($object));
//	}
func CacheableMetadataTest_testCreateFromObject(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// CacheableMetadataTest_providerTestCreateFromObject_manual ports the data provider:
//
//	public static function providerTestCreateFromObject(): array {
//	  $data = [];
//
//	  $empty_metadata = new CacheableMetadata();
//	  $nonempty_metadata = new CacheableMetadata();
//	  $nonempty_metadata->setCacheContexts(['qux'])
//	    ->setCacheTags(['foo:bar'])
//	    ->setCacheMaxAge(600);
//	  $uncacheable_metadata = new CacheableMetadata();
//	  $uncacheable_metadata->setCacheMaxAge(0);
//
//	  $empty_cacheable_object = new TestCacheableDependency([], [], Cache::PERMANENT);
//	  $nonempty_cacheable_object = new TestCacheableDependency(['qux'], ['foo:bar'], 600);
//	  $uncacheable_object = new \stdClass();
//
//	  $data[] = [$empty_cacheable_object, $empty_metadata];
//	  $data[] = [$nonempty_cacheable_object, $nonempty_metadata];
//	  $data[] = [$uncacheable_object, $uncacheable_metadata];
//
//	  return $data;
//	}
func CacheableMetadataTest_providerTestCreateFromObject_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

// CacheableMetadataTest_providerTestCreateFromRenderArray_manual ports the data provider:
//
//	public static function providerTestCreateFromRenderArray(): array {
//	  $data = [];
//
//	  $empty_metadata = new CacheableMetadata();
//	  $nonempty_metadata = new CacheableMetadata();
//	  $nonempty_metadata->setCacheContexts(['qux'])
//	    ->setCacheTags(['foo:bar']);
//
//	  $empty_render_array = [];
//	  $nonempty_render_array = [
//	    '#cache' => [
//	      'contexts' => ['qux'],
//	      'tags' => ['foo:bar'],
//	      'max-age' => Cache::PERMANENT,
//	    ],
//	  ];
//
//	  $data[] = [$empty_render_array, $empty_metadata];
//	  $data[] = [$nonempty_render_array, $nonempty_metadata];
//
//	  return $data;
//	}
func CacheableMetadataTest_providerTestCreateFromRenderArray_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

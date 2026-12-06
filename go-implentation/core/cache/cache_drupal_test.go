// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/CacheTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// CacheTest_testMergeTags ports:
//
//	#[DataProvider('mergeTagsProvider')]
//	public function testMergeTags(array $expected, ...$cache_tags): void {
//	  $this->assertEqualsCanonicalizing($expected, Cache::mergeTags(...$cache_tags));
//	}
func CacheTest_testMergeTags(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// CacheTest_testMergeMaxAges ports:
//
//	#[DataProvider('mergeMaxAgesProvider')]
//	public function testMergeMaxAges($expected, ...$max_ages): void {
//	  $this->assertSame($expected, Cache::mergeMaxAges(...$max_ages));
//	}
func CacheTest_testMergeMaxAges(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// CacheTest_testMergeCacheContexts ports:
//
//	#[DataProvider('mergeCacheContextsProvide')]
//	public function testMergeCacheContexts(array $expected, ...$contexts): void {
//	  $cache_contexts_manager = $this->prophesize(CacheContextsManager::class);
//	  $cache_contexts_manager->assertValidTokens(Argument::any())->willReturn(TRUE);
//	  $container = $this->prophesize(Container::class);
//	  $container->get('cache_contexts_manager')->willReturn($cache_contexts_manager->reveal());
//	  \Drupal::setContainer($container->reveal());
//	  $this->assertEqualsCanonicalizing($expected, Cache::mergeContexts(...$contexts));
//	}
func CacheTest_testMergeCacheContexts(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// CacheTest_testBuildTags ports:
//
//	#[DataProvider('buildTagsProvider')]
//	public function testBuildTags($prefix, array $suffixes, array $expected, $glue = ':'): void {
//	  $this->assertEquals($expected, Cache::buildTags($prefix, $suffixes, $glue));
//	}
func CacheTest_testBuildTags(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

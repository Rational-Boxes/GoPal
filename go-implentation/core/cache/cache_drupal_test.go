// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/CacheTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// canonical is assertEqualsCanonicalizing's view of a list: sorted.
func canonical(s []string) []string {
	s = append([]string{}, s...)
	slices.Sort(s)
	return s
}

func stringLists(args testkit.Args) [][]string {
	var out [][]string
	for i := range args {
		out = append(out, args.Strings(i))
	}
	return out
}

// CacheTest_testMergeTags ports:
//
//	#[DataProvider('mergeTagsProvider')]
//	public function testMergeTags(array $expected, ...$cache_tags): void {
//	  $this->assertEqualsCanonicalizing($expected, Cache::mergeTags(...$cache_tags));
//	}
func CacheTest_testMergeTags(t *testing.T, a testkit.Args) {
	expected := a.Strings(0)
	assert.Equal(t, canonical(expected), canonical(cache.MergeTags(stringLists(a[1:])...)))
}

// CacheTest_testMergeMaxAges ports:
//
//	#[DataProvider('mergeMaxAgesProvider')]
//	public function testMergeMaxAges($expected, ...$max_ages): void {
//	  $this->assertSame($expected, Cache::mergeMaxAges(...$max_ages));
//	}
func CacheTest_testMergeMaxAges(t *testing.T, a testkit.Args) {
	var maxAges []int
	for i := 1; i < len(a); i++ {
		maxAges = append(maxAges, int(a.Int(i)))
	}
	assert.Same(t, int(a.Int(0)), cache.MergeMaxAges(maxAges...))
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
	// adapt: Drupal asserts the contexts through the cache_contexts_manager service from the
	// container (mocked to accept anything); Go's MergeContexts does not validate, so the mock
	// and container are dropped.
	expected := a.Strings(0)
	assert.Equal(t, canonical(expected), canonical(cache.MergeContexts(stringLists(a[1:])...)))
}

// CacheTest_testBuildTags ports:
//
//	#[DataProvider('buildTagsProvider')]
//	public function testBuildTags($prefix, array $suffixes, array $expected, $glue = ':'): void {
//	  $this->assertEquals($expected, Cache::buildTags($prefix, $suffixes, $glue));
//	}
func CacheTest_testBuildTags(t *testing.T, a testkit.Args) {
	prefix, expected := a.Str(0), a.Strings(2)
	glue := ":"
	if a.Has(3) {
		glue = a.Str(3)
	}
	// adapt: PHP takes an array of any scalars; the values, in order, become a []any.
	var suffixes []any
	switch v := a.Get(1, nil).(type) {
	case testkit.List:
		suffixes = v
	case testkit.Map:
		for _, e := range v {
			suffixes = append(suffixes, e.Value)
		}
	}
	assert.Equal(t, expected, cache.BuildTags(prefix, suffixes, glue))
}

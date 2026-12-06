// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/CacheableMetadataTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// testCacheableDependency is Drupal\Tests\Core\Render\TestCacheableDependency.
type testCacheableDependency struct {
	contexts, tags []string
	maxAge         int
}

func (d testCacheableDependency) CacheContexts() []string { return d.contexts }
func (d testCacheableDependency) CacheTags() []string     { return d.tags }
func (d testCacheableDependency) CacheMaxAge() int        { return d.maxAge }

// object builds a provider's object: CacheableMetadata with its setter calls,
// TestCacheableDependency, or stdClass.
func object(t *testing.T, v any) any {
	t.Helper()
	n, ok := v.(testkit.New)
	if !ok {
		t.Fatalf("not an object: %#v", v)
	}
	switch n.Class {
	case `Drupal\Core\Cache\CacheableMetadata`:
		m := cache.NewCacheableMetadata()
		for _, c := range n.Calls {
			switch c.Method {
			case "setCacheContexts":
				m.SetCacheContexts(c.Args.Strings(0))
			case "setCacheTags":
				m.SetCacheTags(c.Args.Strings(0))
			case "setCacheMaxAge":
				m.SetCacheMaxAge(int(c.Args.Int(0)))
			default:
				t.Fatalf("CacheableMetadata::%s() not handled", c.Method)
			}
		}
		return m
	case `Drupal\Tests\Core\Render\TestCacheableDependency`:
		return testCacheableDependency{n.Args.Strings(0), n.Args.Strings(1), int(n.Args.Int(2))}
	case "stdClass":
		return struct{}{}
	}
	t.Fatalf("class %s not handled", n.Class)
	return nil
}

func metadata(t *testing.T, v any) *cache.CacheableMetadata {
	t.Helper()
	return object(t, v).(*cache.CacheableMetadata)
}

// assertMetadata is assertEquals (or, canonicalizing, assertEqualsCanonicalizing) on two
// CacheableMetadata objects.
func assertMetadata(t *testing.T, want, got *cache.CacheableMetadata, canonicalizing bool) {
	t.Helper()
	norm := func(s []string) []string {
		if canonicalizing {
			s = slices.Clone(s)
			slices.Sort(s)
		}
		return s
	}
	assert.Equal(t, norm(want.CacheContexts()), norm(got.CacheContexts()), "cache contexts")
	assert.Equal(t, norm(want.CacheTags()), norm(got.CacheTags()), "cache tags")
	assert.Equal(t, want.CacheMaxAge(), got.CacheMaxAge(), "max-age")
}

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
	// adapt: the mocked cache_contexts_manager in the container is dropped: Go's merge does
	// not validate contexts.
	ma, mb, expected := metadata(t, a.Get(0, nil)), metadata(t, a.Get(1, nil)), metadata(t, a.Get(2, nil))
	assertMetadata(t, expected, ma.Merge(mb), true)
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
	// adapt: the mocked cache_contexts_manager in the container is dropped: Go's merge does
	// not validate contexts.
	ma, mb, expected := metadata(t, a.Get(0, nil)), metadata(t, a.Get(1, nil)), metadata(t, a.Get(2, nil))
	assertMetadata(t, expected, ma.AddCacheableDependency(mb), true)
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
	m := cache.NewCacheableMetadata()
	addExpected := [][2][]string{
		{{}, {}},
		{{"foo:bar"}, {"foo:bar"}},
		{{"foo:baz"}, {"foo:bar", "foo:baz"}},
		{{"axx:first", "foo:baz"}, {"foo:bar", "foo:baz", "axx:first"}},
		{{}, {"foo:bar", "foo:baz", "axx:first"}},
		{{"axx:first"}, {"foo:bar", "foo:baz", "axx:first"}},
	}
	for row, data := range addExpected {
		add, expected := data[0], data[1]
		m.AddCacheTags(add)
		assert.Equal(t, expected, m.CacheTags(), fmt.Sprintf("Dataset in %d row failed on validation.", row+1))
	}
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
	if a.Bool(1) {
		testkit.Skip(t, "adapt: SetCacheMaxAge takes an int, so a non-integer max-age (PHP's InvalidArgumentException) cannot be passed")
	}
	data := int(a.Int(0))
	m := cache.NewCacheableMetadata()
	m.SetCacheMaxAge(data)
	assert.Equal(t, data, m.CacheMaxAge())
}

// CacheableMetadataTest_testCreateFromRenderArray ports:
//
//	#[DataProvider('providerTestCreateFromRenderArray')]
//	public function testCreateFromRenderArray(array $render_array, CacheableMetadata $expected): void {
//	  $this->assertEquals($expected, CacheableMetadata::createFromRenderArray($render_array));
//	}
func CacheableMetadataTest_testCreateFromRenderArray(t *testing.T, a testkit.Args) {
	// adapt: Go render elements carry #cache as cache.Props; the PHP render array's '#cache'
	// becomes one.
	var props cache.Props
	if c, ok := a.Get(0, nil).(testkit.Map); ok && c.Has("#cache") {
		cp := testkit.ToMap(c.Get("#cache"))
		if cp.Has("contexts") {
			props.Contexts = testkit.ToStrings(cp.Get("contexts"))
		}
		if cp.Has("tags") {
			props.Tags = testkit.ToStrings(cp.Get("tags"))
		}
		if cp.Has("max-age") {
			maxAge := int(testkit.ToInt(cp.Get("max-age")))
			props.MaxAge = &maxAge
		}
	}
	expected := metadata(t, a.Get(1, nil))
	assertMetadata(t, expected, cache.CreateFromRenderArray(props), false)
}

// CacheableMetadataTest_testCreateFromObject ports:
//
//	#[DataProvider('providerTestCreateFromObject')]
//	public function testCreateFromObject($object, CacheableMetadata $expected): void {
//	  $this->assertEquals($expected, CacheableMetadata::createFromObject($object));
//	}
func CacheableMetadataTest_testCreateFromObject(t *testing.T, a testkit.Args) {
	obj, expected := object(t, a.Get(0, nil)), metadata(t, a.Get(1, nil))
	assertMetadata(t, expected, cache.CreateFromObject(obj), false)
}

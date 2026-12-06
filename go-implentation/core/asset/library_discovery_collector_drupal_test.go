// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/LibraryDiscoveryCollectorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// mockLibraryBuilder is the mocked LibraryDiscoveryParser: buildByExtension() returns the
// mapped definitions and counts the calls.
type mockLibraryBuilder struct {
	libraries map[string]*phparray.Array
	calls     map[string]int
}

func (m *mockLibraryBuilder) BuildByExtension(_ context.Context, extension string) (*phparray.Array, error) {
	if m.calls == nil {
		m.calls = map[string]int{}
	}
	m.calls[extension]++
	if l, ok := m.libraries[extension]; ok {
		return l.Copy(), nil
	}
	return nil, nil
}

// collectorLibraryData is LibraryDiscoveryCollectorTest::$libraryData.
func collectorLibraryData() *phparray.Array {
	return testkit.Parse(
		"test_1", testkit.Map{{Key: "js", Value: testkit.List{}}, {Key: "css", Value: testkit.List{}}},
		"test_2", testkit.Map{{Key: "js", Value: testkit.List{}}, {Key: "css", Value: testkit.List{}}},
		"test_3", testkit.Map{{Key: "js", Value: testkit.List{}}, {Key: "css", Value: testkit.Map{{Key: "theme", Value: testkit.Map{{Key: "foo.css", Value: testkit.List{}}}}}}},
		"test_4", testkit.Map{{Key: "js", Value: testkit.List{}}, {Key: "css", Value: testkit.Map{{Key: "theme", Value: testkit.Map{{Key: "bar.css", Value: testkit.List{}}}}}},
			{Key: "deprecated", Value: `The "%library_id%" asset library is deprecated in drupal:X.0.0 and is removed from drupal:Y.0.0. Use the test_3 library instead. See https://www.example.com`}},
	)
}

var collectorFix struct {
	parser       *mockLibraryBuilder
	theme        *asset.ActiveTheme
	deprecations []string
}

func newCollector() *asset.LibraryDiscoveryCollector {
	return &asset.LibraryDiscoveryCollector{
		Parser:     collectorFix.parser,
		Theme:      func(context.Context) *asset.ActiveTheme { return collectorFix.theme },
		Deprecated: func(m string) { collectorFix.deprecations = append(collectorFix.deprecations, m) },
	}
}

func extendFixture(extended string) {
	collectorFix.theme = &asset.ActiveTheme{Name: "kitten_theme", LibrariesExtend: phparray.Of(extended, phparray.List("kitten_theme/extend"))}
	collectorFix.parser.libraries = map[string]*phparray.Array{
		"test":         collectorLibraryData(),
		"kitten_theme": testkit.Parse("extend", testkit.Map{{Key: "css", Value: testkit.Map{{Key: "theme", Value: testkit.Map{{Key: "baz.css", Value: testkit.List{}}}}}}}),
	}
}

// LibraryDiscoveryCollectorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->cache = $this->createMock('Drupal\Core\Cache\CacheBackendInterface');
//	  $this->lock = $this->createMock('Drupal\Core\Lock\LockBackendInterface');
//	  $this->themeManager = $this->getMockBuilder('Drupal\Core\Theme\ThemeManagerInterface')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->libraryDiscoveryParser = $this->getMockBuilder('Drupal\Core\Asset\LibraryDiscoveryParser')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	}
func LibraryDiscoveryCollectorTest_setUp(t *testing.T) {
	// The cache backend and the lock are not ported: the collector keeps its storage in memory.
	collectorFix.parser = &mockLibraryBuilder{}
	collectorFix.theme = nil
	collectorFix.deprecations = nil
}

// LibraryDiscoveryCollectorTest_testResolveCacheMiss ports:
//
//	public function testResolveCacheMiss(): void {
//	  $this->activeTheme = $this->getMockBuilder(ActiveTheme::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->themeManager->expects($this->exactly(5))
//	    ->method('getActiveTheme')
//	    ->willReturn($this->activeTheme);
//	  $this->activeTheme->expects($this->once())
//	    ->method('getName')
//	    ->willReturn('kitten_theme');
//	  $this->libraryDiscoveryCollector = new LibraryDiscoveryCollector($this->cache, $this->lock, $this->libraryDiscoveryParser, $this->themeManager);
//
//	  $this->libraryDiscoveryParser->expects($this->once())
//	    ->method('buildByExtension')
//	    ->with('test')
//	    ->willReturn($this->libraryData);
//
//	  $this->assertSame($this->libraryData, $this->libraryDiscoveryCollector->get('test'));
//	  $this->assertSame($this->libraryData, $this->libraryDiscoveryCollector->get('test'));
//	}
func LibraryDiscoveryCollectorTest_testResolveCacheMiss(t *testing.T) {
	collectorFix.theme = &asset.ActiveTheme{Name: "kitten_theme"}
	collectorFix.parser.libraries = map[string]*phparray.Array{"test": collectorLibraryData()}
	c := newCollector()
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		got, err := c.Get(ctx, "test")
		must(t, err)
		assertSame(t, collectorLibraryData(), got)
	}
	if n := collectorFix.parser.calls["test"]; n != 1 {
		t.Errorf("buildByExtension() called %d times, want 1", n)
	}
}

// LibraryDiscoveryCollectorTest_testDestruct ports:
//
//	public function testDestruct(): void {
//	  $this->activeTheme = $this->getMockBuilder(ActiveTheme::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->themeManager->expects($this->exactly(5))
//	    ->method('getActiveTheme')
//	    ->willReturn($this->activeTheme);
//	  $this->activeTheme->expects($this->once())
//	    ->method('getName')
//	    ->willReturn('kitten_theme');
//	  $this->libraryDiscoveryCollector = new LibraryDiscoveryCollector($this->cache, $this->lock, $this->libraryDiscoveryParser, $this->themeManager);
//
//	  $this->libraryDiscoveryParser->expects($this->once())
//	    ->method('buildByExtension')
//	    ->with('test')
//	    ->willReturn($this->libraryData);
//
//	  $lock_key = 'library_info:kitten_theme:Drupal\Core\Cache\CacheCollector';
//
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with($lock_key)
//	    ->willReturn(TRUE);
//	  $this->cache->expects($this->exactly(2))
//	    ->method('get')
//	    ->with('library_info:kitten_theme')
//	    ->willReturn(FALSE);
//	  $this->cache->expects($this->once())
//	    ->method('set')
//	    ->with('library_info:kitten_theme', ['test' => $this->libraryData], Cache::PERMANENT, ['library_info']);
//	  $this->lock->expects($this->once())
//	    ->method('release')
//	    ->with($lock_key);
//
//	  // This should get data and persist the key.
//	  $this->libraryDiscoveryCollector->get('test');
//	  $this->libraryDiscoveryCollector->destruct();
//	}
func LibraryDiscoveryCollectorTest_testDestruct(t *testing.T) {
	testkit.Skip(t, "destruct() writes the collected definitions to the cache backend under a lock; Gopal's collector has no persistent cache")
}

// LibraryDiscoveryCollectorTest_testLibrariesExtend ports:
//
//	public function testLibrariesExtend(): void {
//	  $this->activeTheme = $this->getMockBuilder(ActiveTheme::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->themeManager->expects($this->any())
//	    ->method('getActiveTheme')
//	    ->willReturn($this->activeTheme);
//	  $this->activeTheme->expects($this->once())
//	    ->method('getName')
//	    ->willReturn('kitten_theme');
//	  $this->activeTheme->expects($this->atLeastOnce())
//	    ->method('getLibrariesExtend')
//	    ->willReturn([
//	      'test/test_3' => [
//	        'kitten_theme/extend',
//	      ],
//	    ]);
//	  $this->libraryDiscoveryParser->expects($this->exactly(2))
//	    ->method('buildByExtension')
//	    ->willReturnMap([
//	      ['test', $this->libraryData],
//	      [
//	        'kitten_theme', [
//	          'extend' => [
//	            'css' => [
//	              'theme' => [
//	                'baz.css' => [],
//	              ],
//	            ],
//	          ],
//	        ],
//	      ],
//	    ]);
//	  $library_discovery_collector = new LibraryDiscoveryCollector($this->cache, $this->lock, $this->libraryDiscoveryParser, $this->themeManager);
//	  $libraries = $library_discovery_collector->get('test');
//	  $this->assertSame(['foo.css', 'baz.css'], array_keys($libraries['test_3']['css']['theme']));
//	}
func LibraryDiscoveryCollectorTest_testLibrariesExtend(t *testing.T) {
	extendFixture("test/test_3")
	libraries, err := newCollector().Get(context.Background(), "test")
	must(t, err)
	assertSame(t, testkit.List{"foo.css", "baz.css"}, phparray.List(at(libraries, "test_3", "css", "theme").(*phparray.Array).Keys()...))
	if n := len(collectorFix.parser.calls); n != 2 {
		t.Errorf("buildByExtension() for %d extensions, want 2", n)
	}
}

// LibraryDiscoveryCollectorTest_testLibrariesExtendDeprecated ports:
//
//	#[IgnoreDeprecations]
//	public function testLibrariesExtendDeprecated(): void {
//	  $this->expectUserDeprecationMessage('Theme "kitten_theme" is extending a deprecated library. The "test/test_4" asset library is deprecated in drupal:X.0.0 and is removed from drupal:Y.0.0. Use the test_3 library instead. See https://www.example.com');
//	  $this->activeTheme = $this->getMockBuilder(ActiveTheme::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->themeManager->expects($this->any())
//	    ->method('getActiveTheme')
//	    ->willReturn($this->activeTheme);
//	  $this->activeTheme->expects($this->atLeastOnce())
//	    ->method('getName')
//	    ->willReturn('kitten_theme');
//	  $this->activeTheme->expects($this->atLeastOnce())
//	    ->method('getLibrariesExtend')
//	    ->willReturn([
//	      'test/test_4' => [
//	        'kitten_theme/extend',
//	      ],
//	    ]);
//	  $this->libraryDiscoveryParser->expects($this->exactly(2))
//	    ->method('buildByExtension')
//	    ->willReturnMap([
//	      ['test', $this->libraryData],
//	      [
//	        'kitten_theme', [
//	          'extend' => [
//	            'css' => [
//	              'theme' => [
//	                'baz.css' => [],
//	              ],
//	            ],
//	          ],
//	        ],
//	      ],
//	    ]);
//	  $library_discovery_collector = new LibraryDiscoveryCollector($this->cache, $this->lock, $this->libraryDiscoveryParser, $this->themeManager);
//	  $library_discovery_collector->get('test');
//	}
func LibraryDiscoveryCollectorTest_testLibrariesExtendDeprecated(t *testing.T) {
	extendFixture("test/test_4")
	_, err := newCollector().Get(context.Background(), "test")
	must(t, err)
	want := `Theme "kitten_theme" is extending a deprecated library. The "test/test_4" asset library is deprecated in drupal:X.0.0 and is removed from drupal:Y.0.0. Use the test_3 library instead. See https://www.example.com`
	if len(collectorFix.deprecations) != 1 || collectorFix.deprecations[0] != want {
		t.Errorf("deprecations %q, want %q", collectorFix.deprecations, want)
	}
}

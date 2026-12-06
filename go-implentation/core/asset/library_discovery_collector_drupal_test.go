// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/LibraryDiscoveryCollectorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

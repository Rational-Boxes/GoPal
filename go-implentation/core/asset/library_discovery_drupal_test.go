// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/LibraryDiscoveryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// LibraryDiscoveryTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->cacheTagsInvalidator = $this->createMock('Drupal\Core\Cache\CacheTagsInvalidatorInterface');
//	  $this->libraryDiscovery = $this->getMockBuilder('Drupal\Core\Asset\LibraryDiscoveryCollector')
//	    ->onlyMethods(['resolveCacheMiss', 'getLibrariesByExtension'])
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->libraryDiscovery->expects($this->any())
//	    ->method('resolveCacheMiss')
//	    ->with('test')
//	    ->willReturn($this->libraryData);
//	  $this->libraryDiscovery->expects($this->any())
//	    ->method('getLibrariesByExtension')
//	    ->with('test')
//	    ->willReturn($this->libraryData);
//	}
func LibraryDiscoveryTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// LibraryDiscoveryTest_testGetLibraryByName ports:
//
//	public function testGetLibraryByName(): void {
//	  $this->assertSame($this->libraryData['test_1'], $this->libraryDiscovery->getLibraryByName('test', 'test_1'));
//	}
func LibraryDiscoveryTest_testGetLibraryByName(t *testing.T) {
	testkit.TODO(t)
}

// LibraryDiscoveryTest_testAssetLibraryDeprecation ports:
//
//	public function testAssetLibraryDeprecation(): void {
//	  $previous_error_handler = get_error_handler();
//	  set_error_handler(function ($severity, $message, $file, $line) use (&$previous_error_handler) {
//	    // Convert deprecation error into a catchable exception.
//	    if ($severity === E_USER_DEPRECATED) {
//	      throw new \ErrorException($message, 0, $severity, $file, $line);
//	    }
//	    if ($previous_error_handler) {
//	      return $previous_error_handler($severity, $message, $file, $line);
//	    }
//	  });
//
//	  try {
//	    $this->libraryDiscovery->getLibraryByName('test', 'test_3');
//	    $this->fail('No deprecation error triggered.');
//	  }
//	  catch (\ErrorException $e) {
//	    $this->assertSame('The "test/test_3" asset library is deprecated in drupal:8.8.0 and is removed from drupal:9.0.0. Use the test_2 library instead. See https://www.example.com', $e->getMessage());
//	  }
//
//	  restore_error_handler();
//	}
func LibraryDiscoveryTest_testAssetLibraryDeprecation(t *testing.T) {
	testkit.TODO(t)
}

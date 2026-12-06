// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/LibraryDiscoveryTest.php.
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

// mockLibrariesGetter is a mocked collector: getLibrariesByExtension() returns the data for
// its one extension.
type mockLibrariesGetter struct {
	extension string
	data      *phparray.Array
}

func (m mockLibrariesGetter) LibrariesByExtension(_ context.Context, extension string) (*phparray.Array, error) {
	if extension != m.extension {
		return phparray.New(), nil
	}
	return m.data, nil
}

var discoveryFix struct {
	d            *asset.LibraryDiscovery
	deprecations []string
}

func discoveryLibraryData() *phparray.Array {
	return testkit.Parse(
		"test_1", testkit.Map{{Key: "js", Value: testkit.List{}}, {Key: "css", Value: testkit.Map{{Key: "foo.css", Value: testkit.List{}}}}},
		"test_2", testkit.Map{{Key: "js", Value: testkit.Map{{Key: "bar.js", Value: testkit.List{}}}}, {Key: "css", Value: testkit.List{}}},
		"test_3", testkit.Map{{Key: "js", Value: testkit.Map{{Key: "baz.js", Value: testkit.List{}}}}, {Key: "css", Value: testkit.List{}},
			{Key: "deprecated", Value: `The "%library_id%" asset library is deprecated in drupal:8.8.0 and is removed from drupal:9.0.0. Use the test_2 library instead. See https://www.example.com`}},
	)
}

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
	discoveryFix.deprecations = nil
	discoveryFix.d = &asset.LibraryDiscovery{
		Collector:  mockLibrariesGetter{"test", discoveryLibraryData()},
		Deprecated: func(m string) { discoveryFix.deprecations = append(discoveryFix.deprecations, m) },
	}
}

// LibraryDiscoveryTest_testGetLibraryByName ports:
//
//	public function testGetLibraryByName(): void {
//	  $this->assertSame($this->libraryData['test_1'], $this->libraryDiscovery->getLibraryByName('test', 'test_1'));
//	}
func LibraryDiscoveryTest_testGetLibraryByName(t *testing.T) {
	got, err := discoveryFix.d.LibraryByName(context.Background(), "test", "test_1")
	must(t, err)
	assertSame(t, discoveryLibraryData().Value("test_1"), got)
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
	_, err := discoveryFix.d.LibraryByName(context.Background(), "test", "test_3")
	must(t, err)
	want := `The "test/test_3" asset library is deprecated in drupal:8.8.0 and is removed from drupal:9.0.0. Use the test_2 library instead. See https://www.example.com`
	if len(discoveryFix.deprecations) != 1 || discoveryFix.deprecations[0] != want {
		t.Errorf("deprecations %q, want %q", discoveryFix.deprecations, want)
	}
}

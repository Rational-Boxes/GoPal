// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/LibraryDependencyResolverTest.php.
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

var depResolver *asset.LibraryDependencyResolver

// dependencyLibraryData is LibraryDependencyResolverTest::$libraryData.
func dependencyLibraryData() *phparray.Array {
	noDeps := testkit.Map{{Key: "js", Value: testkit.List{}}, {Key: "css", Value: testkit.List{}}}
	deps := func(d ...any) testkit.Map {
		return testkit.Map{{Key: "js", Value: testkit.List{}}, {Key: "css", Value: testkit.List{}}, {Key: "dependencies", Value: testkit.List(d)}}
	}
	return testkit.Parse(
		"no_deps_a", noDeps, "no_deps_b", noDeps, "no_deps_c", noDeps, "no_deps_d", noDeps,
		"deps_a", deps("test/no_deps_a"),
		"deps_b", deps("test/no_deps_a", "test/no_deps_b"),
		"deps_c", deps("test/no_deps_b", "test/no_deps_a"),
		"deps_d", deps("test/no_deps_d"),
		"nested_deps_a", deps("test/deps_a"),
		"nested_deps_b", deps("test/nested_deps_a"),
		"nested_deps_c", deps("test/nested_deps_b"),
	)
}

// LibraryDependencyResolverTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->libraryDiscoveryParser = $this->getMockBuilder('Drupal\Core\Asset\LibraryDiscoveryParser')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $this->libraryDiscovery = $this->getMockBuilder(LibraryDiscoveryCollector::class)
//	    ->disableOriginalConstructor()
//	    ->onlyMethods(['getLibrariesByExtension'])
//	    ->getMock();
//	  $this->libraryDiscovery->expects($this->any())
//	    ->method('getLibrariesByExtension')
//	    ->with('test')
//	    ->willReturn($this->libraryData);
//	  $this->libraryDependencyResolver = new LibraryDependencyResolver($this->libraryDiscovery);
//	}
func LibraryDependencyResolverTest_setUp(t *testing.T) {
	discovery := &asset.LibraryDiscovery{Collector: mockLibrariesGetter{"test", dependencyLibraryData()}}
	depResolver = asset.NewLibraryDependencyResolver(discovery)
}

// LibraryDependencyResolverTest_testGetLibrariesWithDependencies ports:
//
//	#[DataProvider('providerTestGetLibrariesWithDependencies')]
//	public function testGetLibrariesWithDependencies(array $libraries, array $expected): void {
//	  $this->assertEquals($expected, $this->libraryDependencyResolver->getLibrariesWithDependencies($libraries));
//	}
func LibraryDependencyResolverTest_testGetLibrariesWithDependencies(t *testing.T, a testkit.Args) {
	libraries, expected := a.Strings(0), a.Strings(1)
	got, err := depResolver.LibrariesWithDependencies(context.Background(), libraries)
	must(t, err)
	assertEquals(t, toList(expected), toList(got))
}

// LibraryDependencyResolverTest_testGetMinimalRepresentativeSubset ports:
//
//	#[DataProvider('providerTestGetMinimalRepresentativeSubset')]
//	public function testGetMinimalRepresentativeSubset(array $libraries, array $expected): void {
//	  $this->assertEquals($expected, $this->libraryDependencyResolver->getMinimalRepresentativeSubset($libraries));
//	}
func LibraryDependencyResolverTest_testGetMinimalRepresentativeSubset(t *testing.T, a testkit.Args) {
	libraries, expected := a.Strings(0), a.Strings(1)
	got, err := depResolver.MinimalRepresentativeSubset(context.Background(), libraries)
	must(t, err)
	assertEquals(t, toList(expected), toList(got))
}

// LibraryDependencyResolverTest_testGetMinimalRepresentativeSubsetInvalidInput ports:
//
//	public function testGetMinimalRepresentativeSubsetInvalidInput(): void {
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('$libraries can\'t contain duplicate items.');
//	  $this->libraryDependencyResolver->getMinimalRepresentativeSubset(['test/no_deps_a', 'test/no_deps_a']);
//	}
func LibraryDependencyResolverTest_testGetMinimalRepresentativeSubsetInvalidInput(t *testing.T) {
	_, err := depResolver.MinimalRepresentativeSubset(context.Background(), []string{"test/no_deps_a", "test/no_deps_a"})
	expectException(t, err, asset.ErrAssertion, "$libraries can't contain duplicate items.")
}

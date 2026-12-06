// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/LibraryDependencyResolverTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
}

// LibraryDependencyResolverTest_testGetLibrariesWithDependencies ports:
//
//	#[DataProvider('providerTestGetLibrariesWithDependencies')]
//	public function testGetLibrariesWithDependencies(array $libraries, array $expected): void {
//	  $this->assertEquals($expected, $this->libraryDependencyResolver->getLibrariesWithDependencies($libraries));
//	}
func LibraryDependencyResolverTest_testGetLibrariesWithDependencies(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// LibraryDependencyResolverTest_testGetMinimalRepresentativeSubset ports:
//
//	#[DataProvider('providerTestGetMinimalRepresentativeSubset')]
//	public function testGetMinimalRepresentativeSubset(array $libraries, array $expected): void {
//	  $this->assertEquals($expected, $this->libraryDependencyResolver->getMinimalRepresentativeSubset($libraries));
//	}
func LibraryDependencyResolverTest_testGetMinimalRepresentativeSubset(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// LibraryDependencyResolverTest_testGetMinimalRepresentativeSubsetInvalidInput ports:
//
//	public function testGetMinimalRepresentativeSubsetInvalidInput(): void {
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage('$libraries can\'t contain duplicate items.');
//	  $this->libraryDependencyResolver->getMinimalRepresentativeSubset(['test/no_deps_a', 'test/no_deps_a']);
//	}
func LibraryDependencyResolverTest_testGetMinimalRepresentativeSubsetInvalidInput(t *testing.T) {
	testkit.TODO(t)
}

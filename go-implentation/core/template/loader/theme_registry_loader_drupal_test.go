// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Template/Loader/ThemeRegistryLoaderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package loader_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ThemeRegistryLoaderTest_testLoaderReturnsFalseForExistsOnNonexistent ports:
//
//	public function testLoaderReturnsFalseForExistsOnNonexistent(): void {
//	  $registry = $this->prophesize('Drupal\Core\Theme\Registry');
//	  $runtime = $this->prophesize('Drupal\Core\Utility\ThemeRegistry');
//	  $runtime->has('foo')
//	    ->shouldBeCalled()
//	    ->willReturn(FALSE);
//	  $registry->getRuntime()->willReturn($runtime);
//
//	  $loader = new ThemeRegistryLoader($registry->reveal());
//	  $this->assertFalse($loader->exists('foo'));
//	}
func ThemeRegistryLoaderTest_testLoaderReturnsFalseForExistsOnNonexistent(t *testing.T) {
	testkit.TODO(t)
}

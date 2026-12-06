// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Template/Loader/ThemeRegistryLoaderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package loader_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/template/loader"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// runtimeRegistry is the prophesized runtime registry: has() records the hooks asked for.
type runtimeRegistry struct{ asked []string }

func (r *runtimeRegistry) Get(hook string) *phparray.Array {
	r.asked = append(r.asked, hook)
	return nil
}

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
	runtime := &runtimeRegistry{}
	l := &loader.ThemeRegistryLoader{Registry: runtime}
	assert.False(t, l.Exists("foo"))
	// ->shouldBeCalled()
	assert.Equal(t, []string{"foo"}, runtime.asked)
}

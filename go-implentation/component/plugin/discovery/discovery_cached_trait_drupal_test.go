// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/Discovery/DiscoveryCachedTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package discovery_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DiscoveryCachedTraitTest_testGetDefinition ports:
//
//	#[DataProvider('providerGetDefinition')]
//	public function testGetDefinition($expected, $cached_definitions, $get_definitions, $plugin_id): void {
//	  $trait = $this->getMockBuilder(DiscoveryCachedTraitMockableClass::class)
//	    ->onlyMethods(['getDefinitions'])
//	    ->getMock();
//	  $reflection_definitions = new \ReflectionProperty($trait, 'definitions');
//	  // getDefinition() needs the ::$definitions property to be set in one of two
//	  // ways: 1) As existing cached data, or 2) as a side-effect of calling
//	  // getDefinitions().
//	  // If there are no cached definitions, then we have to fake the side-effect
//	  // of getDefinitions().
//	  if (count($cached_definitions) < 1) {
//	    $trait->expects($this->once())
//	      ->method('getDefinitions')
//	      // Use a callback method, so we can perform the side-effects.
//	      ->willReturnCallback(function () use ($reflection_definitions, $trait, $get_definitions) {
//	        $reflection_definitions->setValue($trait, $get_definitions);
//	        return $get_definitions;
//	      });
//	  }
//	  else {
//	    $trait->expects($this->never())
//	      ->method('getDefinitions');
//	    // Put $cached_definitions into our mocked ::$definitions.
//	    $reflection_definitions->setValue($trait, $cached_definitions);
//	  }
//	  // Call getDefinition(), with $exception_on_invalid always FALSE.
//	  $this->assertSame(
//	    $expected,
//	    $trait->getDefinition($plugin_id, FALSE)
//	  );
//	}
func DiscoveryCachedTraitTest_testGetDefinition(t *testing.T, a testkit.Args) {
	// adapt: the mocked getDefinitions() side effect is the trait's Defs filling Cached.
	expected, getDefinitions, pluginID := a.Get(0, nil), testkit.ToArray(a.Get(2, nil)), a.Str(3)
	cachedDefinitions := testkit.ToArray(a.Get(1, nil))
	calls := 0
	trait := &discovery.CachedTrait{}
	trait.Defs = func() *phparray.Array {
		calls++
		return getDefinitions
	}
	wantCalls := 1
	if cachedDefinitions.Len() >= 1 {
		trait.Cached = cachedDefinitions
		wantCalls = 0
	}
	got, err := trait.Definition(pluginID, false)
	assert.NoError(t, err)
	assert.Same(t, expected, got)
	assert.Equal(t, wantCalls, calls, "getDefinitions() calls")
}

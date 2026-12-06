// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/Discovery/DiscoveryCachedTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package discovery_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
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
	testkit.TODO(t)
}

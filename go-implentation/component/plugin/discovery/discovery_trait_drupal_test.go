// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/Discovery/DiscoveryTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package discovery_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// DiscoveryTraitTest_testDoGetDefinition ports:
//
//	#[DataProvider('providerDoGetDefinition')]
//	public function testDoGetDefinition($expected, $definitions, $plugin_id): void {
//	  $trait = new DiscoveryTraitMockableClass();
//	  // Un-protect the method using reflection.
//	  $method_ref = new \ReflectionMethod($trait, 'doGetDefinition');
//	  // Call doGetDefinition, with $exception_on_invalid always FALSE.
//	  $this->assertSame(
//	    $expected,
//	    $method_ref->invoke($trait, $definitions, $plugin_id, FALSE)
//	  );
//	}
func DiscoveryTraitTest_testDoGetDefinition(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// DiscoveryTraitTest_testDoGetDefinitionException ports:
//
//	#[DataProvider('providerDoGetDefinitionException')]
//	public function testDoGetDefinitionException($expected, $definitions, $plugin_id): void {
//	  $trait = new DiscoveryTraitMockableClass();
//	  // Un-protect the method using reflection.
//	  $method_ref = new \ReflectionMethod($trait, 'doGetDefinition');
//	  // Call doGetDefinition, with $exception_on_invalid always TRUE.
//	  $this->expectException(PluginNotFoundException::class);
//	  $method_ref->invoke($trait, $definitions, $plugin_id, TRUE);
//	}
func DiscoveryTraitTest_testDoGetDefinitionException(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// DiscoveryTraitTest_testGetDefinition ports:
//
//	#[DataProvider('providerDoGetDefinition')]
//	public function testGetDefinition($expected, $definitions, $plugin_id): void {
//	  // Since getDefinition is a wrapper around doGetDefinition(), we can re-use
//	  // its data provider. We just have to tell abstract method getDefinitions()
//	  // to use the $definitions array.
//	  $trait = $this->getMockBuilder(DiscoveryTraitMockableClass::class)
//	    ->onlyMethods(['getDefinitions'])
//	    ->getMock();
//	  $trait->expects($this->once())
//	    ->method('getDefinitions')
//	    ->willReturn($definitions);
//	  // Call getDefinition(), with $exception_on_invalid always FALSE.
//	  $this->assertSame(
//	    $expected,
//	    $trait->getDefinition($plugin_id, FALSE)
//	  );
//	}
func DiscoveryTraitTest_testGetDefinition(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// DiscoveryTraitTest_testGetDefinitionException ports:
//
//	#[DataProvider('providerDoGetDefinitionException')]
//	public function testGetDefinitionException($expected, $definitions, $plugin_id): void {
//	  // Since getDefinition is a wrapper around doGetDefinition(), we can re-use
//	  // its data provider. We just have to tell abstract method getDefinitions()
//	  // to use the $definitions array.
//	  $trait = $this->getMockBuilder(DiscoveryTraitMockableClass::class)
//	    ->onlyMethods(['getDefinitions'])
//	    ->getMock();
//	  $trait->expects($this->once())
//	    ->method('getDefinitions')
//	    ->willReturn($definitions);
//	  // Call getDefinition(), with $exception_on_invalid always TRUE.
//	  $this->expectException(PluginNotFoundException::class);
//	  $trait->getDefinition($plugin_id, TRUE);
//	}
func DiscoveryTraitTest_testGetDefinitionException(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// DiscoveryTraitTest_testHasDefinition ports:
//
//	#[DataProvider('providerHasDefinition')]
//	public function testHasDefinition($expected, $plugin_id): void {
//	  $trait = $this->getMockBuilder(DiscoveryTraitMockableClass::class)
//	    ->onlyMethods(['getDefinition'])
//	    ->getMock();
//	  // Set up our mocked getDefinition() to return TRUE for 'valid' and FALSE
//	  // for 'not_valid'.
//	  $trait->expects($this->once())
//	    ->method('getDefinition')
//	    ->willReturnMap([
//	      ['valid', FALSE, TRUE],
//	      ['not_valid', FALSE, FALSE],
//	    ]);
//	  // Call hasDefinition().
//	  $this->assertSame(
//	    $expected,
//	    $trait->hasDefinition($plugin_id)
//	  );
//	}
func DiscoveryTraitTest_testHasDefinition(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

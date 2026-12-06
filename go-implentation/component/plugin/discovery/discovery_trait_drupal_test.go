// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/Discovery/DiscoveryTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package discovery_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/exception"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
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
	expected, definitions, pluginID := a.Get(0, nil), testkit.ToArray(a.Get(1, nil)), a.Str(2)
	got, err := discovery.DoGetDefinition(definitions, pluginID, false)
	assert.NoError(t, err)
	assert.Same(t, expected, got)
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
	definitions, pluginID := testkit.ToArray(a.Get(1, nil)), a.Str(2)
	_, err := discovery.DoGetDefinition(definitions, pluginID, true)
	assert.ErrorIs(t, err, exception.ErrPluginNotFound)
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
	expected, definitions, pluginID := a.Get(0, nil), testkit.ToArray(a.Get(1, nil)), a.Str(2)
	calls := 0
	trait := &discovery.Trait{Defs: func() *phparray.Array { calls++; return definitions }}
	got, err := trait.Definition(pluginID, false)
	assert.NoError(t, err)
	assert.Same(t, expected, got)
	assert.Equal(t, 1, calls, "getDefinitions() called once")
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
	definitions, pluginID := testkit.ToArray(a.Get(1, nil)), a.Str(2)
	calls := 0
	trait := &discovery.Trait{Defs: func() *phparray.Array { calls++; return definitions }}
	_, err := trait.Definition(pluginID, true)
	assert.ErrorIs(t, err, exception.ErrPluginNotFound)
	assert.Equal(t, 1, calls, "getDefinitions() called once")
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
	// adapt: PHP mocks getDefinition() to return TRUE for 'valid' and FALSE for 'not_valid';
	// Go cannot override a method, so Defs supplies those definitions instead.
	expected, pluginID := a.Bool(0), a.Str(1)
	trait := &discovery.Trait{Defs: func() *phparray.Array {
		return phparray.Of("valid", true, "not_valid", false)
	}}
	assert.Same(t, expected, trait.HasDefinition(pluginID))
}

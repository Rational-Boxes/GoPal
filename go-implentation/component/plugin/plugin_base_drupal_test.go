// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/PluginBaseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package plugin_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PluginBaseTest_testGetPluginId ports:
//
//	#[DataProvider('providerTestGetPluginId')]
//	public function testGetPluginId($plugin_id, $expected): void {
//	  $plugin_base = new StubPluginBase(
//	    [],
//	    $plugin_id,
//	    [],
//	  );
//
//	  $this->assertEquals($expected, $plugin_base->getPluginId());
//	}
func PluginBaseTest_testGetPluginId(t *testing.T, a testkit.Args) {
	pluginID, expected := a.Str(0), a.Str(1)
	pluginBase := plugin.NewBase(phparray.New(), pluginID, phparray.New())
	assert.Equal(t, expected, pluginBase.PluginID())
}

// PluginBaseTest_testGetBaseId ports:
//
//	#[DataProvider('providerTestGetBaseId')]
//	public function testGetBaseId($plugin_id, $expected): void {
//	  $plugin_base = new StubPluginBase(
//	    [],
//	    $plugin_id,
//	    [],
//	  );
//
//	  $this->assertEquals($expected, $plugin_base->getBaseId());
//	}
func PluginBaseTest_testGetBaseId(t *testing.T, a testkit.Args) {
	pluginID, expected := a.Str(0), a.Str(1)
	pluginBase := plugin.NewBase(phparray.New(), pluginID, phparray.New())
	assert.Equal(t, expected, pluginBase.BaseID())
}

// PluginBaseTest_testGetDerivativeId ports:
//
//	#[DataProvider('providerTestGetDerivativeId')]
//	public function testGetDerivativeId($plugin_id = NULL, $expected = NULL): void {
//	  $plugin_base = new StubPluginBase(
//	    [],
//	    $plugin_id,
//	    [],
//	  );
//
//	  $this->assertEquals($expected, $plugin_base->getDerivativeId());
//	}
func PluginBaseTest_testGetDerivativeId(t *testing.T, a testkit.Args) {
	// adapt: PHP's NULL derivative ID is ok == false.
	pluginID := a.Str(0)
	pluginBase := plugin.NewBase(phparray.New(), pluginID, phparray.New())
	id, ok := pluginBase.DerivativeID()
	if a.IsNull(1) {
		assert.False(t, ok, "derivative ID is NULL")
		return
	}
	assert.True(t, ok)
	assert.Equal(t, a.Str(1), id)
}

// PluginBaseTest_testGetPluginDefinition ports:
//
//	public function testGetPluginDefinition(): void {
//	  $plugin_base = new StubPluginBase(
//	    [],
//	    'plugin_id',
//	    ['value', ['key' => 'value']],
//	  );
//
//	  $this->assertEquals(['value', ['key' => 'value']], $plugin_base->getPluginDefinition());
//	}
func PluginBaseTest_testGetPluginDefinition(t *testing.T) {
	pluginBase := plugin.NewBase(phparray.New(), "plugin_id", phparray.List("value", phparray.Of("key", "value")))
	assert.Equal[any](t, phparray.List("value", phparray.Of("key", "value")), pluginBase.Definition())
}

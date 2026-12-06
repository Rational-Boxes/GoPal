// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/PluginBaseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package plugin_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

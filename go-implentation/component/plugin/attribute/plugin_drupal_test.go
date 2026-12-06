// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/Attribute/PluginTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package attribute_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// PluginTest_testGet ports:
//
//	public function testGet(): void {
//	  $plugin = new PluginStub(id: 'example', deriver: 'test');
//	  $plugin->setClass('foo');
//	  $this->assertEquals([
//	    'id' => 'example',
//	    'class' => 'foo',
//	    'deriver' => 'test',
//	  ], $plugin->get());
//	}
func PluginTest_testGet(t *testing.T) {
	testkit.TODO(t)
}

// PluginTest_testSetProvider ports:
//
//	public function testSetProvider(): void {
//	  $plugin = new Plugin(id: 'example');
//	  $plugin->setProvider('example');
//	  $this->assertEquals('example', $plugin->getProvider());
//	}
func PluginTest_testSetProvider(t *testing.T) {
	testkit.TODO(t)
}

// PluginTest_testGetId ports:
//
//	public function testGetId(): void {
//	  $plugin = new Plugin(id: 'example');
//	  $this->assertEquals('example', $plugin->getId());
//	}
func PluginTest_testGetId(t *testing.T) {
	testkit.TODO(t)
}

// PluginTest_testSetClass ports:
//
//	public function testSetClass(): void {
//	  $plugin = new Plugin(id: 'test');
//	  $plugin->setClass('example');
//	  $this->assertEquals('example', $plugin->getClass());
//	}
func PluginTest_testSetClass(t *testing.T) {
	testkit.TODO(t)
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/Attribute/PluginIdTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package attribute_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// PluginIdTest_testGet ports:
//
//	public function testGet(): void {
//	  // Assert plugin starts with only an ID.
//	  $plugin = new PluginID(id: 'test');
//	  // Plugin's always have a class set by discovery.
//	  $plugin->setClass('bar');
//	  $this->assertEquals([
//	    'id' => 'test',
//	    'class' => 'bar',
//	    'provider' => NULL,
//	  ], $plugin->get());
//
//	  // Set values and ensure we can retrieve them.
//	  $plugin->setClass('bar2');
//	  $plugin->setProvider('baz');
//	  $this->assertEquals([
//	    'id' => 'test',
//	    'class' => 'bar2',
//	    'provider' => 'baz',
//	  ], $plugin->get());
//	}
func PluginIdTest_testGet(t *testing.T) {
	testkit.TODO(t)
}

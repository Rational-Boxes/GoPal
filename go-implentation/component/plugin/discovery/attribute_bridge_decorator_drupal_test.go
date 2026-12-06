// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/Discovery/AttributeBridgeDecoratorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package discovery_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// AttributeBridgeDecoratorTest_testGetDefinitions ports:
//
//	public function testGetDefinitions(): void {
//	  // Normally the attribute classes would be autoloaded.
//	  include_once __DIR__ . '/../../../../../fixtures/plugins/CustomPlugin.php';
//	  include_once __DIR__ . '/../../../../../fixtures/plugins/Plugin/PluginNamespace/AttributeDiscoveryTest1.php';
//
//	  $definitions = [];
//	  $definitions['object'] = new ObjectDefinition(['id' => 'foo']);
//	  $definitions['array'] = [
//	    'id' => 'bar',
//	    'class' => 'com\example\PluginNamespace\AttributeDiscoveryTest1',
//	  ];
//	  $discovery = $this->createStub(DiscoveryInterface::class);
//	  $discovery
//	    ->method('getDefinitions')
//	    ->willReturn($definitions);
//
//	  $decorator = new AttributeBridgeDecorator($discovery, TestAttribute::class);
//
//	  $expected = [
//	    'object' => new ObjectDefinition(['id' => 'foo']),
//	    'array' => (new ObjectDefinition(['id' => 'bar']))->setClass('com\example\PluginNamespace\AttributeDiscoveryTest1'),
//	  ];
//	  $this->assertEquals($expected, $decorator->getDefinitions());
//	}
func AttributeBridgeDecoratorTest_testGetDefinitions(t *testing.T) {
	testkit.TODO(t)
}

// AttributeBridgeDecoratorTest_testOtherMethod ports:
//
//	public function testOtherMethod(): void {
//	  // Normally the attribute classes would be autoloaded.
//	  include_once __DIR__ . '/../../../../../fixtures/plugins/CustomPlugin.php';
//	  include_once __DIR__ . '/../../../../../fixtures/plugins/Plugin/PluginNamespace/AttributeDiscoveryTest1.php';
//
//	  $discovery = $this->createMock(ExtendedDiscoveryInterface::class);
//	  $discovery->expects($this->exactly(2))
//	    ->method('otherMethod')
//	    ->willReturnCallback(fn($id): bool => $id === 'foo');
//
//	  $decorator = new AttributeBridgeDecorator($discovery, TestAttribute::class);
//
//	  $this->assertTrue($decorator->otherMethod('foo'));
//	  $this->assertFalse($decorator->otherMethod('bar'));
//	}
func AttributeBridgeDecoratorTest_testOtherMethod(t *testing.T) {
	testkit.TODO(t)
}

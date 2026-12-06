// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/Discovery/StaticDiscoveryDecoratorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package discovery_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// StaticDiscoveryDecoratorTest_testGetDefinition ports:
//
//	#[DataProvider('providerGetDefinition')]
//	public function testGetDefinition($expected, $has_register_definitions, $exception_on_invalid, $definitions, $base_plugin_id): void {
//	  // Mock our StaticDiscoveryDecorator.
//	  $mock_decorator = new StaticDiscoveryDecorator($this->createStub(DiscoveryInterface::class));
//
//	  // Set up the ::$registerDefinitions property.
//	  $ref_register_definitions = new \ReflectionProperty($mock_decorator, 'registerDefinitions');
//	  if ($has_register_definitions) {
//	    // Set the callback object on the mocked decorator.
//	    $ref_register_definitions->setValue(
//	      $mock_decorator,
//	      [$this->getRegisterDefinitionsCallback(), 'registerDefinitionsCallback']
//	    );
//	  }
//	  else {
//	    // There should be no registerDefinitions callback.
//	    $ref_register_definitions->setValue($mock_decorator, NULL);
//	  }
//
//	  // Set up ::$definitions to an empty array.
//	  $ref_definitions = new \ReflectionProperty($mock_decorator, 'definitions');
//	  $ref_definitions->setValue($mock_decorator, []);
//
//	  // Mock a decorated object.
//	  $mock_decorated = $this->createMock(DiscoveryInterface::class);
//	  // Return our definitions from getDefinitions().
//	  $mock_decorated->expects($this->once())
//	    ->method('getDefinitions')
//	    ->willReturn($definitions);
//
//	  // Set up ::$decorated to our mocked decorated object.
//	  $ref_decorated = new \ReflectionProperty($mock_decorator, 'decorated');
//	  $ref_decorated->setValue($mock_decorator, $mock_decorated);
//
//	  if ($exception_on_invalid) {
//	    $this->expectException('Drupal\Component\Plugin\Exception\PluginNotFoundException');
//	  }
//
//	  // Exercise getDefinition(). It calls parent::getDefinition().
//	  $this->assertEquals(
//	    $expected,
//	    $mock_decorator->getDefinition($base_plugin_id, $exception_on_invalid)
//	  );
//	}
func StaticDiscoveryDecoratorTest_testGetDefinition(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// StaticDiscoveryDecoratorTest_testGetDefinitions ports:
//
//	#[DataProvider('providerGetDefinitions')]
//	public function testGetDefinitions($has_register_definitions, $definitions): void {
//	  // Mock our StaticDiscoveryDecorator.
//	  $mock_decorator = new StaticDiscoveryDecorator($this->createStub(DiscoveryInterface::class));
//
//	  // Set up the ::$registerDefinitions property.
//	  $ref_register_definitions = new \ReflectionProperty($mock_decorator, 'registerDefinitions');
//	  if ($has_register_definitions) {
//	    // Set the callback object on the mocked decorator.
//	    $ref_register_definitions->setValue(
//	      $mock_decorator,
//	      [$this->getRegisterDefinitionsCallback(), 'registerDefinitionsCallback']
//	    );
//	  }
//	  else {
//	    // There should be no registerDefinitions callback.
//	    $ref_register_definitions->setValue($mock_decorator, NULL);
//	  }
//
//	  // Set up ::$definitions to an empty array.
//	  $ref_definitions = new \ReflectionProperty($mock_decorator, 'definitions');
//	  $ref_definitions->setValue($mock_decorator, []);
//
//	  // Mock a decorated object.
//	  $mock_decorated = $this->createMock(DiscoveryInterface::class);
//	  // Our mocked method will return any arguments sent to it.
//	  $mock_decorated->expects($this->once())
//	    ->method('getDefinitions')
//	    ->willReturn($definitions);
//
//	  // Set up ::$decorated to our mocked decorated object.
//	  $ref_decorated = new \ReflectionProperty($mock_decorator, 'decorated');
//	  $ref_decorated->setValue($mock_decorator, $mock_decorated);
//
//	  // Exercise getDefinitions(). It calls parent::getDefinitions() but in this
//	  // case there will be no side-effects.
//	  $this->assertEquals(
//	    $definitions,
//	    $mock_decorator->getDefinitions()
//	  );
//	}
func StaticDiscoveryDecoratorTest_testGetDefinitions(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// StaticDiscoveryDecoratorTest_testCall ports:
//
//	#[DataProvider('providerCall')]
//	public function testCall($method, $args): void {
//	  // Mock a decorated object.
//	  $mock_decorated = $this->getMockBuilder(StaticDiscoveryTestDecoratedClass::class)
//	    ->onlyMethods([$method])
//	    ->getMock();
//	  // Our mocked method will return any arguments sent to it.
//	  $mock_decorated->expects($this->once())
//	    ->method($method)
//	    ->willReturnCallback(
//	      function () {
//	        return \func_get_args();
//	      }
//	    );
//
//	  // Create the decorator.
//	  $decorator = new StaticDiscoveryDecorator($mock_decorated);
//
//	  // Exercise __call on the decorator.
//	  $this->assertEquals(
//	    $args,
//	    \call_user_func_array([$decorator, $method], $args)
//	  );
//	}
func StaticDiscoveryDecoratorTest_testCall(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

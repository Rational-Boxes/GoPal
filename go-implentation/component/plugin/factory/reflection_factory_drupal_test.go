// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/Factory/ReflectionFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package factory_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ReflectionFactoryTest_testCreateInstance ports:
//
//	#[DataProvider('providerGetInstanceArguments')]
//	public function testCreateInstance($expected, $reflector_name, $plugin_id, $plugin_definition, $configuration): void {
//	  // Create a mock DiscoveryInterface which can return our plugin definition.
//	  $mock_discovery = $this->getMockBuilder('Drupal\Component\Plugin\Discovery\DiscoveryInterface')
//	    ->onlyMethods(['getDefinition', 'getDefinitions', 'hasDefinition'])
//	    ->getMock();
//	  $mock_discovery->expects($this->never())->method('getDefinitions');
//	  $mock_discovery->expects($this->never())->method('hasDefinition');
//	  $mock_discovery->expects($this->once())
//	    ->method('getDefinition')
//	    ->willReturn($plugin_definition);
//
//	  // Create a stub ReflectionFactory object. We use StubReflectionFactory
//	  // because createInstance() has a dependency on a static method.
//	  // StubReflectionFactory overrides this static method.
//	  $reflection_factory = new StubReflectionFactory($mock_discovery);
//
//	  // Finally test that createInstance() returns an object of the class we
//	  // want.
//	  $this->assertInstanceOf($reflector_name, $reflection_factory->createInstance($plugin_id));
//	}
func ReflectionFactoryTest_testCreateInstance(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ReflectionFactoryTest_testGetInstanceArguments ports:
//
//	#[DataProvider('providerGetInstanceArguments')]
//	public function testGetInstanceArguments($expected, $reflector_name, $plugin_id, $plugin_definition, $configuration): void {
//	  $reflection_factory = $this->createStub(ReflectionFactory::class);
//	  $get_instance_arguments_ref = new \ReflectionMethod($reflection_factory, 'getInstanceArguments');
//
//	  // Special case for plugin class without a constructor.
//	  // getInstanceArguments() throws an exception if there's no constructor.
//	  // This is not a documented behavior of getInstanceArguments(), but allows
//	  // us to use one data set for this test method as well as
//	  // testCreateInstance().
//	  if ($plugin_id == 'arguments_no_constructor') {
//	    $this->expectException('\ReflectionException');
//	  }
//
//	  // Finally invoke getInstanceArguments() on our mocked factory.
//	  $ref = new \ReflectionClass($reflector_name);
//	  $result = $get_instance_arguments_ref->invoke(
//	    $reflection_factory, $ref, $plugin_id, $plugin_definition, $configuration);
//	  $this->assertEquals($expected, $result);
//	}
func ReflectionFactoryTest_testGetInstanceArguments(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

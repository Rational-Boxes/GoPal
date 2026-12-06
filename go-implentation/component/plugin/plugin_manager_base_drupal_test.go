// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/PluginManagerBaseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package plugin_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// PluginManagerBaseTest_testCreateInstance ports:
//
//	public function testCreateInstance(): void {
//	  $manager = new StubPluginManagerBase();
//	  // PluginManagerBase::createInstance() looks for a factory object and then
//	  // calls createInstance() on it. So we have to mock a factory object.
//	  $factory_ref = new \ReflectionProperty($manager, 'factory');
//	  $factory_ref->setValue($manager, $this->getMockFactoryInterface(1));
//
//	  // Finally the test.
//	  $configuration_array = ['config' => 'something'];
//	  $result = $manager->createInstance('valid', $configuration_array);
//	  $this->assertEquals('valid', $result['plugin_id']);
//	  $this->assertEquals($configuration_array, $result['configuration']);
//	}
func PluginManagerBaseTest_testCreateInstance(t *testing.T) {
	testkit.TODO(t)
}

// PluginManagerBaseTest_testCreateInstanceFallback ports:
//
//	public function testCreateInstanceFallback(): void {
//	  // We use our special stub class which extends PluginManagerBase and also
//	  // implements FallbackPluginManagerInterface.
//	  $manager = new StubFallbackPluginManager();
//	  // Put our stubbed factory on the base object.
//	  $factory_ref = new \ReflectionProperty($manager, 'factory');
//
//	  // Set up the configuration array.
//	  $configuration_array = ['config' => 'something'];
//
//	  // Test with fallback interface and valid plugin_id.
//	  $factory_ref->setValue($manager, $this->getMockFactoryInterface(1));
//	  $no_fallback_result = $manager->createInstance('valid', $configuration_array);
//	  $this->assertEquals('valid', $no_fallback_result['plugin_id']);
//	  $this->assertEquals($configuration_array, $no_fallback_result['configuration']);
//
//	  // Test with fallback interface and invalid plugin_id.
//	  $factory_ref->setValue($manager, $this->getMockFactoryInterface(2));
//	  $fallback_result = $manager->createInstance('invalid', $configuration_array);
//	  $this->assertEquals('invalid_fallback', $fallback_result['plugin_id']);
//	  $this->assertEquals($configuration_array, $fallback_result['configuration']);
//	}
func PluginManagerBaseTest_testCreateInstanceFallback(t *testing.T) {
	testkit.TODO(t)
}

// PluginManagerBaseTest_testGetInstance ports:
//
//	public function testGetInstance(): void {
//	  $options = [
//	    'foo' => 'F00',
//	    'bar' => 'bAr',
//	  ];
//	  $instance = new \stdClass();
//	  $mapper = $this->prophesize(MapperInterface::class);
//	  $mapper->getInstance($options)
//	    ->shouldBeCalledTimes(1)
//	    ->willReturn($instance);
//	  $manager = new StubPluginManagerBaseWithMapper($mapper->reveal());
//	  $this->assertEquals($instance, $manager->getInstance($options));
//	}
func PluginManagerBaseTest_testGetInstance(t *testing.T) {
	testkit.TODO(t)
}

// PluginManagerBaseTest_testGetInstanceWithoutMapperShouldThrowException ports:
//
//	public function testGetInstanceWithoutMapperShouldThrowException(): void {
//	  $options = [
//	    'foo' => 'F00',
//	    'bar' => 'bAr',
//	  ];
//	  $manager = new StubPluginManagerBase();
//	  // Set the expected exception thrown by ::getInstance.
//	  $this->expectException(\BadMethodCallException::class);
//	  $this->expectExceptionMessage(sprintf('%s does not support this method unless %s::$mapper is set.', get_class($manager), get_class($manager)));
//	  $manager->getInstance($options);
//	}
func PluginManagerBaseTest_testGetInstanceWithoutMapperShouldThrowException(t *testing.T) {
	testkit.TODO(t)
}

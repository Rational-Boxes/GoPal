// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Plugin/PluginManagerBaseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package plugin_test

import (
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/plugin/exception"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// mockFactory is getMockFactoryInterface(): createInstance() returns the plugin ID and
// configuration (createInstanceCallback()), failing for the ID 'invalid'.
type mockFactory struct{ calls int }

func (f *mockFactory) CreateInstance(pluginID string, configuration *phparray.Array) (any, error) {
	f.calls++
	if pluginID == "invalid" {
		return nil, fmt.Errorf("%w: %s", exception.ErrPluginNotFound, pluginID)
	}
	return phparray.Of("plugin_id", pluginID, "configuration", configuration), nil
}

// mockMapper is the prophesized MapperInterface.
type mockMapper struct {
	options  []*phparray.Array
	instance any
}

func (m *mockMapper) GetInstance(options *phparray.Array) (any, error) {
	m.options = append(m.options, options)
	return m.instance, nil
}

// stubManagerName is get_class() of StubPluginManagerBase.
const stubManagerName = `Drupal\Tests\Component\Plugin\StubPluginManagerBase`

func result(v any) *phparray.Array {
	r, _ := v.(*phparray.Array)
	return r
}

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
	// adapt: the factory is set on the manager directly instead of through reflection.
	factory := &mockFactory{}
	manager := &plugin.ManagerBase{Factory: factory, Name: stubManagerName}
	configurationArray := phparray.Of("config", "something")
	r, err := manager.CreateInstance("valid", configurationArray)
	assert.NoError(t, err)
	assert.Equal[any](t, "valid", result(r).Value("plugin_id"))
	assert.Equal[any](t, configurationArray, result(r).Value("configuration"))
	assert.Equal(t, 1, factory.calls, "createInstance() called exactly once")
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
	// StubFallbackPluginManager: the fallback ID is the plugin ID plus "_fallback".
	manager := &plugin.ManagerBase{
		Name: `Drupal\Tests\Component\Plugin\StubFallbackPluginManager`,
		Fallback: func(pluginID string, configuration *phparray.Array) string {
			return pluginID + "_fallback"
		},
	}
	configurationArray := phparray.Of("config", "something")

	// Test with fallback interface and valid plugin_id.
	factory := &mockFactory{}
	manager.Factory = factory
	noFallbackResult, err := manager.CreateInstance("valid", configurationArray)
	assert.NoError(t, err)
	assert.Equal[any](t, "valid", result(noFallbackResult).Value("plugin_id"))
	assert.Equal[any](t, configurationArray, result(noFallbackResult).Value("configuration"))
	assert.Equal(t, 1, factory.calls)

	// Test with fallback interface and invalid plugin_id.
	factory = &mockFactory{}
	manager.Factory = factory
	fallbackResult, err := manager.CreateInstance("invalid", configurationArray)
	assert.NoError(t, err)
	assert.Equal[any](t, "invalid_fallback", result(fallbackResult).Value("plugin_id"))
	assert.Equal[any](t, configurationArray, result(fallbackResult).Value("configuration"))
	assert.Equal(t, 2, factory.calls)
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
	options := phparray.Of("foo", "F00", "bar", "bAr")
	instance := &struct{}{}
	mapper := &mockMapper{instance: instance}
	manager := &plugin.ManagerBase{Mapper: mapper, Name: `Drupal\Tests\Component\Plugin\StubPluginManagerBaseWithMapper`}
	got, err := manager.GetInstance(options)
	assert.NoError(t, err)
	assert.Equal[any](t, instance, got)
	if assert.Equal(t, 1, len(mapper.options), "getInstance() called exactly once") {
		assert.Equal(t, options, mapper.options[0])
	}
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
	options := phparray.Of("foo", "F00", "bar", "bAr")
	manager := &plugin.ManagerBase{Name: stubManagerName}
	_, err := manager.GetInstance(options)
	assert.ErrorContains(t, err, fmt.Sprintf("%s does not support this method unless %s::$mapper is set.", stubManagerName, stubManagerName))
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/DependencyInjection/ContainerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package dependencyinjection_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ContainerTest_setUp ports:
//
//	protected function setUp(): void {
//	  $this->machineFormat = TRUE;
//	  $this->containerClass = '\Drupal\Component\DependencyInjection\Container';
//	  $this->containerDefinition = $this->getMockContainerDefinition();
//	  $this->container = new $this->containerClass($this->containerDefinition);
//	}
func ContainerTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testConstruct ports:
//
//	public function testConstruct(): void {
//	  $container_definition = $this->getMockContainerDefinition();
//	  $container_definition['machine_format'] = !$this->machineFormat;
//	  $this->expectException(InvalidArgumentException::class);
//	  new $this->containerClass($container_definition);
//	}
func ContainerTest_testConstruct(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetParameter ports:
//
//	public function testGetParameter(): void {
//	  $this->assertEquals($this->containerDefinition['parameters']['some_config'], $this->container->getParameter('some_config'), 'Container parameter matches for %some_config%.');
//	  $this->assertEquals($this->containerDefinition['parameters']['some_other_config'], $this->container->getParameter('some_other_config'), 'Container parameter matches for %some_other_config%.');
//	}
func ContainerTest_testGetParameter(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetParameterIfNotFound ports:
//
//	public function testGetParameterIfNotFound(): void {
//	  $this->expectException(ParameterNotFoundException::class);
//	  $this->container->getParameter('parameter_that_does_not_exist');
//	}
func ContainerTest_testGetParameterIfNotFound(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testHasParameter ports:
//
//	public function testHasParameter(): void {
//	  $this->assertTrue($this->container->hasParameter('some_config'), 'Container parameters include %some_config%.');
//	  $this->assertFalse($this->container->hasParameter('some_config_not_exists'), 'Container parameters do not include %some_config_not_exists%.');
//	}
func ContainerTest_testHasParameter(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testSetParameterWithUnfrozenContainer ports:
//
//	public function testSetParameterWithUnfrozenContainer(): void {
//	  $container_definition = $this->containerDefinition;
//	  $container_definition['frozen'] = FALSE;
//	  $this->container = new $this->containerClass($container_definition);
//	  $this->container->setParameter('some_config', 'new_value');
//	  $this->assertEquals('new_value', $this->container->getParameter('some_config'), 'Container parameters can be set.');
//	}
func ContainerTest_testSetParameterWithUnfrozenContainer(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testSetParameterWithFrozenContainer ports:
//
//	public function testSetParameterWithFrozenContainer(): void {
//	  $this->container = new $this->containerClass($this->containerDefinition);
//	  $this->expectException(LogicException::class);
//	  $this->container->setParameter('some_config', 'new_value');
//	}
func ContainerTest_testSetParameterWithFrozenContainer(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGet ports:
//
//	public function testGet(): void {
//	  $container = $this->container->get('service_container');
//	  $this->assertSame($this->container, $container, 'Container can be retrieved from itself.');
//
//	  // Retrieve services of the container.
//	  $other_service_class = $this->containerDefinition['services']['other.service']['class'];
//	  $other_service = $this->container->get('other.service');
//	  $this->assertInstanceOf($other_service_class, $other_service);
//
//	  $some_parameter = $this->containerDefinition['parameters']['some_config'];
//	  $some_other_parameter = $this->containerDefinition['parameters']['some_other_config'];
//
//	  $service = $this->container->get('service.provider');
//
//	  $this->assertEquals($other_service, $service->getSomeOtherService(), '@other.service was injected via constructor.');
//	  $this->assertEquals($some_parameter, $service->getSomeParameter(), '%some_config% was injected via constructor.');
//	  $this->assertEquals($this->container, $service->getContainer(), 'Container was injected via setter injection.');
//	  $this->assertEquals($some_other_parameter, $service->getSomeOtherParameter(), '%some_other_config% was injected via setter injection.');
//	  $this->assertEquals('foo', $service->someProperty, 'Service has added properties.');
//	}
func ContainerTest_testGet(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForNonSharedService ports:
//
//	public function testGetForNonSharedService(): void {
//	  $service = $this->container->get('non_shared_service');
//	  $service2 = $this->container->get('non_shared_service');
//
//	  $this->assertNotSame($service, $service2, 'Non shared services are always re-instantiated.');
//	}
func ContainerTest_testGetForNonSharedService(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForClassFromParameter ports:
//
//	public function testGetForClassFromParameter(): void {
//	  $container_definition = $this->containerDefinition;
//	  $container_definition['frozen'] = FALSE;
//	  $container = new $this->containerClass($container_definition);
//
//	  $other_service_class = $this->containerDefinition['parameters']['some_parameter_class'];
//	  $other_service = $container->get('other.service_class_from_parameter');
//	  $this->assertInstanceOf($other_service_class, $other_service);
//	}
func ContainerTest_testGetForClassFromParameter(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testSet ports:
//
//	public function testSet(): void {
//	  $this->assertNull($this->container->get('new_id', ContainerInterface::NULL_ON_INVALID_REFERENCE));
//	  $mock_service = new MockService();
//	  $this->container->set('new_id', $mock_service);
//
//	  $this->assertSame($mock_service, $this->container->get('new_id'), 'A manual set service works as expected.');
//	}
func ContainerTest_testSet(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testHas ports:
//
//	public function testHas(): void {
//	  $this->assertTrue($this->container->has('other.service'));
//	  $this->assertFalse($this->container->has('another.service'));
//
//	  // Set the service manually, ensure that its also respected.
//	  $mock_service = new MockService();
//	  $this->container->set('another.service', $mock_service);
//	  $this->assertTrue($this->container->has('another.service'));
//	}
func ContainerTest_testHas(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testHasForAliasedService ports:
//
//	public function testHasForAliasedService(): void {
//	  $service = $this->container->has('service.provider');
//	  $aliased_service = $this->container->has('service.provider_alias');
//	  $this->assertSame($service, $aliased_service);
//	}
func ContainerTest_testHasForAliasedService(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForCircularServices ports:
//
//	public function testGetForCircularServices(): void {
//	  $this->expectException(ServiceCircularReferenceException::class);
//	  $this->container->get('circular_dependency');
//	}
func ContainerTest_testGetForCircularServices(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForNonExistentService ports:
//
//	public function testGetForNonExistentService(): void {
//	  $this->expectException(ServiceNotFoundException::class);
//	  $this->container->get('service_not_exists');
//	}
func ContainerTest_testGetForNonExistentService(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForSerializedServiceDefinition ports:
//
//	public function testGetForSerializedServiceDefinition(): void {
//	  $container_definition = $this->containerDefinition;
//	  $container_definition['services']['other.service'] = serialize($container_definition['services']['other.service']);
//	  $container = new $this->containerClass($container_definition);
//
//	  // Retrieve services of the container.
//	  $other_service_class = $this->containerDefinition['services']['other.service']['class'];
//	  $other_service = $container->get('other.service');
//	  $this->assertInstanceOf($other_service_class, $other_service);
//
//	  $service = $container->get('service.provider');
//	  $this->assertEquals($other_service, $service->getSomeOtherService(), '@other.service was injected via constructor.');
//	}
func ContainerTest_testGetForSerializedServiceDefinition(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForNonExistentParameterDependency ports:
//
//	public function testGetForNonExistentParameterDependency(): void {
//	  $service = $this->container->get('service_parameter_not_exists', ContainerInterface::NULL_ON_INVALID_REFERENCE);
//	  $this->assertNull($service, 'Service is NULL.');
//	}
func ContainerTest_testGetForNonExistentParameterDependency(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForParameterDependencyWithExceptionOnSecondCall ports:
//
//	public function testGetForParameterDependencyWithExceptionOnSecondCall(): void {
//	  $service = $this->container->get('service_parameter_not_exists', ContainerInterface::NULL_ON_INVALID_REFERENCE);
//	  $this->assertNull($service, 'Service is NULL.');
//
//	  // Reset the service.
//	  $this->container->set('service_parameter_not_exists', NULL);
//	  $this->expectException(InvalidArgumentException::class);
//	  $this->container->get('service_parameter_not_exists');
//	}
func ContainerTest_testGetForParameterDependencyWithExceptionOnSecondCall(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForNonExistentParameterDependencyWithException ports:
//
//	public function testGetForNonExistentParameterDependencyWithException(): void {
//	  $this->expectException(InvalidArgumentException::class);
//	  $this->container->get('service_parameter_not_exists');
//	}
func ContainerTest_testGetForNonExistentParameterDependencyWithException(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForNonExistentServiceDependency ports:
//
//	public function testGetForNonExistentServiceDependency(): void {
//	  $service = $this->container->get('service_dependency_not_exists', ContainerInterface::NULL_ON_INVALID_REFERENCE);
//	  $this->assertNull($service, 'Service is NULL.');
//	}
func ContainerTest_testGetForNonExistentServiceDependency(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForNonExistentServiceDependencyWithException ports:
//
//	public function testGetForNonExistentServiceDependencyWithException(): void {
//	  $this->expectException(ServiceNotFoundException::class);
//	  $this->container->get('service_dependency_not_exists');
//	}
func ContainerTest_testGetForNonExistentServiceDependencyWithException(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForNonExistentServiceWhenUsingNull ports:
//
//	public function testGetForNonExistentServiceWhenUsingNull(): void {
//	  $this->assertNull($this->container->get('service_not_exists', ContainerInterface::NULL_ON_INVALID_REFERENCE), 'Not found service does not throw exception.');
//	}
func ContainerTest_testGetForNonExistentServiceWhenUsingNull(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForNonExistentServiceMultipleTimes ports:
//
//	public function testGetForNonExistentServiceMultipleTimes(): void {
//	  $container = new $this->containerClass();
//
//	  $this->assertNull($container->get('service_not_exists', ContainerInterface::NULL_ON_INVALID_REFERENCE), 'Not found service does not throw exception.');
//	  $this->assertNull($container->get('service_not_exists', ContainerInterface::NULL_ON_INVALID_REFERENCE), 'Not found service does not throw exception on second call.');
//	}
func ContainerTest_testGetForNonExistentServiceMultipleTimes(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForNonExistentServiceWithExceptionOnSecondCall ports:
//
//	public function testGetForNonExistentServiceWithExceptionOnSecondCall(): void {
//	  $this->assertNull($this->container->get('service_not_exists', ContainerInterface::NULL_ON_INVALID_REFERENCE), 'Not found service does nto throw exception.');
//	  $this->expectException(ServiceNotFoundException::class);
//	  $this->container->get('service_not_exists');
//	}
func ContainerTest_testGetForNonExistentServiceWithExceptionOnSecondCall(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForAliasedService ports:
//
//	public function testGetForAliasedService(): void {
//	  $service = $this->container->get('service.provider');
//	  $aliased_service = $this->container->get('service.provider_alias');
//	  $this->assertSame($service, $aliased_service);
//	}
func ContainerTest_testGetForAliasedService(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForSyntheticService ports:
//
//	public function testGetForSyntheticService(): void {
//	  $synthetic_service = new \stdClass();
//	  $this->container->set('synthetic', $synthetic_service);
//	  $test_service = $this->container->get('synthetic');
//	  $this->assertSame($synthetic_service, $test_service);
//	}
func ContainerTest_testGetForSyntheticService(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForSyntheticServiceWithException ports:
//
//	public function testGetForSyntheticServiceWithException(): void {
//	  $this->expectException(RuntimeException::class);
//	  $this->container->get('synthetic');
//	}
func ContainerTest_testGetForSyntheticServiceWithException(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetWithFileInclude ports:
//
//	public function testGetWithFileInclude(): void {
//	  $this->container->get('container_test_file_service_test');
//	  $this->assertTrue(function_exists('container_test_file_service_test_service_function'));
//	  $this->assertEquals('Hello Container', container_test_file_service_test_service_function());
//	}
func ContainerTest_testGetWithFileInclude(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForInstantiationWithVariousArgumentLengths ports:
//
//	public function testGetForInstantiationWithVariousArgumentLengths(): void {
//	  $args = [];
//	  for ($i = 0; $i < 12; $i++) {
//	    $instantiation_service = $this->container->get('service_test_instantiation_' . $i);
//	    $this->assertEquals($args, $instantiation_service->getArguments());
//	    $args[] = 'arg_' . $i;
//	  }
//	}
func ContainerTest_testGetForInstantiationWithVariousArgumentLengths(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForWrongFactory ports:
//
//	public function testGetForWrongFactory(): void {
//	  $this->expectException(RuntimeException::class);
//	  $this->container->get('wrong_factory');
//	}
func ContainerTest_testGetForWrongFactory(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForFactoryService ports:
//
//	public function testGetForFactoryService(): void {
//	  $factory_service = $this->container->get('factory_service');
//	  $factory_service_class = $this->container->getParameter('factory_service_class');
//	  $this->assertInstanceOf($factory_service_class, $factory_service);
//	}
func ContainerTest_testGetForFactoryService(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForFactoryClass ports:
//
//	public function testGetForFactoryClass(): void {
//	  $service = $this->container->get('service.provider');
//	  $factory_service = $this->container->get('factory_class');
//
//	  $this->assertInstanceOf(get_class($service), $factory_service);
//	  $this->assertEquals('bar', $factory_service->getSomeParameter(), 'Correct parameter was passed via the factory class instantiation.');
//	  $this->assertEquals($this->container, $factory_service->getContainer(), 'Container was injected via setter injection.');
//	}
func ContainerTest_testGetForFactoryClass(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForConfiguratorWithException ports:
//
//	public function testGetForConfiguratorWithException(): void {
//	  $this->expectException(InvalidArgumentException::class);
//	  $this->container->get('configurable_service_exception');
//	}
func ContainerTest_testGetForConfiguratorWithException(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetForConfigurator ports:
//
//	public function testGetForConfigurator(): void {
//	  $container = $this->container;
//
//	  // Setup a configurator.
//	  $configurator = $this->prophesize('\Drupal\Tests\Component\DependencyInjection\MockConfiguratorInterface');
//	  $configurator->configureService(Argument::type('object'))
//	    ->shouldBeCalled(1)
//	    ->will(function ($args) use ($container): void {
//	      $args[0]->setContainer($container);
//	    });
//	  $container->set('configurator', $configurator->reveal());
//
//	  // Test that the configurator worked.
//	  $service = $container->get('configurable_service');
//	  $this->assertSame($container, $service->getContainer(), 'Container was injected via configurator.');
//	}
func ContainerTest_testGetForConfigurator(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testResolveServicesAndParametersForPrivateService ports:
//
//	public function testResolveServicesAndParametersForPrivateService(): void {
//	  $service = $this->container->get('service_using_private');
//	  $private_service = $service->getSomeOtherService();
//	  $this->assertEquals('really_private_lama', $private_service->getSomeParameter(), 'Private was found successfully.');
//
//	  // Test that sharing the same private services works.
//	  $service = $this->container->get('another_service_using_private');
//	  $another_private_service = $service->getSomeOtherService();
//	  $this->assertNotSame($private_service, $another_private_service, 'Private service is not shared.');
//	  $this->assertEquals('really_private_lama', $private_service->getSomeParameter(), 'Private was found successfully.');
//	}
func ContainerTest_testResolveServicesAndParametersForPrivateService(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testResolveServicesAndParametersForSharedPrivateService ports:
//
//	public function testResolveServicesAndParametersForSharedPrivateService(): void {
//	  $service = $this->container->get('service_using_shared_private');
//	  $private_service = $service->getSomeOtherService();
//	  $this->assertEquals('really_private_lama', $private_service->getSomeParameter(), 'Private was found successfully.');
//
//	  // Test that sharing the same private services works.
//	  $service = $this->container->get('another_service_using_shared_private');
//	  $same_private_service = $service->getSomeOtherService();
//	  $this->assertSame($private_service, $same_private_service, 'Private service is shared.');
//	  $this->assertEquals('really_private_lama', $private_service->getSomeParameter(), 'Private was found successfully.');
//	}
func ContainerTest_testResolveServicesAndParametersForSharedPrivateService(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testResolveServicesAndParametersForArgumentsUsingDeepArray ports:
//
//	public function testResolveServicesAndParametersForArgumentsUsingDeepArray(): void {
//	  $service = $this->container->get('service_using_array');
//	  $other_service = $this->container->get('other.service');
//	  $this->assertEquals($other_service, $service->getSomeOtherService(), '@other.service was injected via constructor.');
//	}
func ContainerTest_testResolveServicesAndParametersForArgumentsUsingDeepArray(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testResolveServicesAndParametersForOptionalServiceDependencies ports:
//
//	public function testResolveServicesAndParametersForOptionalServiceDependencies(): void {
//	  $service = $this->container->get('service_with_optional_dependency');
//	  $this->assertNull($service->getSomeOtherService(), 'other service was NULL was expected.');
//	}
func ContainerTest_testResolveServicesAndParametersForOptionalServiceDependencies(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testResolveServicesAndParametersForServiceReferencedViaServiceClosure ports:
//
//	public function testResolveServicesAndParametersForServiceReferencedViaServiceClosure(): void {
//	  $service = $this->container->get('service_within_service_closure');
//	  $other_service = $this->container->get('other.service');
//	  $factory_function = $service->getSomeOtherService();
//	  $this->assertInstanceOf(\Closure::class, $factory_function);
//	  $this->assertEquals($other_service, call_user_func($factory_function));
//	}
func ContainerTest_testResolveServicesAndParametersForServiceReferencedViaServiceClosure(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testResolveServicesAndParametersForInvalidArgument ports:
//
//	public function testResolveServicesAndParametersForInvalidArgument(): void {
//	  $this->expectException(InvalidArgumentException::class);
//	  $this->container->get('invalid_argument_service');
//	}
func ContainerTest_testResolveServicesAndParametersForInvalidArgument(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testResolveServicesAndParametersForInvalidArguments ports:
//
//	public function testResolveServicesAndParametersForInvalidArguments(): void {
//	  // In case the machine-optimized format is not used, we need to simulate the
//	  // test failure.
//	  $this->expectException(InvalidArgumentException::class);
//	  if (!$this->machineFormat) {
//	    throw new InvalidArgumentException('Simulating the test failure.');
//	  }
//	  $this->container->get('invalid_arguments_service');
//	}
func ContainerTest_testResolveServicesAndParametersForInvalidArguments(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testResolveServicesAndParametersForServiceInstantiatedFromParameter ports:
//
//	public function testResolveServicesAndParametersForServiceInstantiatedFromParameter(): void {
//	  $service = $this->container->get('service.provider');
//	  $test_service = $this->container->get('service_with_parameter_service');
//	  $this->assertSame($service, $test_service->getSomeOtherService(), 'Service was passed via parameter.');
//	}
func ContainerTest_testResolveServicesAndParametersForServiceInstantiatedFromParameter(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testInitialized ports:
//
//	public function testInitialized(): void {
//	  $this->assertFalse($this->container->initialized('late.service'), 'Late service is not initialized.');
//	  $this->container->get('late.service');
//	  $this->assertTrue($this->container->initialized('late.service'), 'Late service is initialized after it was retrieved once.');
//	}
func ContainerTest_testInitialized(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testInitializedForAliases ports:
//
//	public function testInitializedForAliases(): void {
//	  $this->assertFalse($this->container->initialized('late.service_alias'), 'Late service is not initialized.');
//	  $this->container->get('late.service');
//	  $this->assertTrue($this->container->initialized('late.service_alias'), 'Late service is initialized after it was retrieved once.');
//	}
func ContainerTest_testInitializedForAliases(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testGetServiceIds ports:
//
//	public function testGetServiceIds(): void {
//	  $service_definition_keys = array_merge(['service_container'], array_keys($this->containerDefinition['services']));
//	  $this->assertEquals($service_definition_keys, $this->container->getServiceIds(), 'Retrieved service IDs match definition.');
//
//	  $mock_service = new MockService();
//	  $this->container->set('bar', $mock_service);
//	  $this->container->set('service.provider', $mock_service);
//	  $service_definition_keys[] = 'bar';
//
//	  $this->assertEquals($service_definition_keys, $this->container->getServiceIds(), 'Retrieved service IDs match definition after setting new services.');
//	}
func ContainerTest_testGetServiceIds(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testResolveServicesAndParametersForRawArgument ports:
//
//	public function testResolveServicesAndParametersForRawArgument(): void {
//	  $this->assertEquals(['ccc'], $this->container->get('service_with_raw_argument')->getArguments());
//	}
func ContainerTest_testResolveServicesAndParametersForRawArgument(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testIterator ports:
//
//	public function testIterator(): void {
//	  $iterator = $this->container->get('service_iterator')->getArguments()[0];
//	  $this->assertIsIterable($iterator);
//	  $this->assertFalse($this->container->initialized('other.service'));
//	  foreach ($iterator as $service) {
//	    $this->assertIsObject($service);
//	  }
//	  $this->assertTrue($this->container->initialized('other.service'));
//	}
func ContainerTest_testIterator(t *testing.T) {
	testkit.TODO(t)
}

// ContainerTest_testReset ports:
//
//	public function testReset(): void {
//	  $this->assertFalse($this->container->initialized('late.service'), 'Late service is not initialized.');
//	  $this->container->get('late.service');
//	  $this->assertTrue($this->container->initialized('late.service'), 'Late service is initialized after it was retrieved once.');
//
//	  // Reset the container. All initialized services will be reset.
//	  $this->container->reset();
//
//	  $this->assertFalse($this->container->initialized('late.service'), 'Late service is not initialized.');
//	  $this->container->get('late.service');
//	  $this->assertTrue($this->container->initialized('late.service'), 'Late service is initialized after it was retrieved once.');
//	  $this->assertSame($this->container, $this->container->get('service_container'));
//	}
func ContainerTest_testReset(t *testing.T) {
	testkit.TODO(t)
}

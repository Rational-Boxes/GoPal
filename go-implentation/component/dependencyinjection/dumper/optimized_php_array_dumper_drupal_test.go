// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/DependencyInjection/Dumper/OptimizedPhpArrayDumperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package dumper_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// OptimizedPhpArrayDumperTest_setUp ports:
//
//	protected function setUp(): void {
//	  // Setup a mock container builder.
//	  $this->containerBuilder = $this->prophesize('\Symfony\Component\DependencyInjection\ContainerBuilder');
//	  $this->containerBuilder->getAliases()->willReturn([]);
//	  $this->containerBuilder->getParameterBag()->willReturn(new ParameterBag());
//	  $this->containerBuilder->getDefinitions()->willReturn([]);
//	  $this->containerBuilder->isCompiled()->willReturn(TRUE);
//
//	  $definition = [];
//	  $definition['aliases'] = [];
//	  $definition['parameters'] = [];
//	  $definition['services'] = [];
//	  $definition['frozen'] = TRUE;
//	  $definition['machine_format'] = $this->machineFormat;
//
//	  $this->containerDefinition = $definition;
//
//	  // Create the dumper.
//	  $this->dumper = new $this->dumperClass($this->containerBuilder->reveal());
//	}
func OptimizedPhpArrayDumperTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// OptimizedPhpArrayDumperTest_testDumpForEmptyContainer ports:
//
//	public function testDumpForEmptyContainer(): void {
//	  $serialized_definition = $this->dumper->dump();
//	  $this->assertEquals(serialize($this->containerDefinition), $serialized_definition);
//	}
func OptimizedPhpArrayDumperTest_testDumpForEmptyContainer(t *testing.T) {
	testkit.TODO(t)
}

// OptimizedPhpArrayDumperTest_testGetAliases ports:
//
//	#[DataProvider('getAliasesDataProvider')]
//	public function testGetAliases($aliases, $definition_aliases): void {
//	  $this->containerDefinition['aliases'] = $definition_aliases;
//	  $this->containerBuilder->getAliases()->willReturn($aliases);
//	  $this->assertEquals($this->containerDefinition, $this->dumper->getArray(), 'Expected definition matches dump.');
//	}
func OptimizedPhpArrayDumperTest_testGetAliases(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// OptimizedPhpArrayDumperTest_testGetParameters ports:
//
//	#[DataProvider('getParametersDataProvider')]
//	public function testGetParameters($parameters, $definition_parameters, $is_frozen): void {
//	  $this->containerDefinition['parameters'] = $definition_parameters;
//	  $this->containerDefinition['frozen'] = $is_frozen;
//
//	  $parameter_bag = new ParameterBag($parameters);
//	  $this->containerBuilder->getParameterBag()->willReturn($parameter_bag);
//	  $this->containerBuilder->isCompiled()->willReturn($is_frozen);
//
//	  $this->assertEquals($this->containerDefinition, $this->dumper->getArray(), 'Expected definition matches dump.');
//	}
func OptimizedPhpArrayDumperTest_testGetParameters(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// OptimizedPhpArrayDumperTest_testGetServiceDefinitions ports:
//
//	#[DataProvider('getDefinitionsDataProvider')]
//	public function testGetServiceDefinitions($services, $definition_services): void {
//	  $this->containerDefinition['services'] = $definition_services;
//
//	  $this->containerBuilder->getDefinitions()->willReturn($services);
//
//	  $bar_definition = new Definition('\stdClass');
//	  $bar_definition->setPublic(TRUE);
//	  $this->containerBuilder->getDefinition('bar')->willReturn($bar_definition);
//
//	  $private_definition = new Definition('\stdClass');
//	  $private_definition->setPublic(FALSE);
//
//	  $this->containerBuilder->getDefinition('private_definition')->willReturn($private_definition);
//
//	  $this->assertEquals($this->containerDefinition, $this->dumper->getArray(), 'Expected definition matches dump.');
//	}
func OptimizedPhpArrayDumperTest_testGetServiceDefinitions(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// OptimizedPhpArrayDumperTest_testGetServiceDefinitionWithReferenceToAlias ports:
//
//	#[DataProvider('publicPrivateDataProvider')]
//	public function testGetServiceDefinitionWithReferenceToAlias($public): void {
//	  $bar_definition = new Definition('\stdClass');
//	  $bar_definition_php_array = [
//	    'class' => '\stdClass',
//	  ];
//	  if ($public) {
//	    $bar_definition->setPublic(TRUE);
//	  }
//	  else {
//	    $bar_definition->setPublic(FALSE);
//	    $bar_definition_php_array['public'] = FALSE;
//	  }
//	  $bar_definition_php_array['arguments_count'] = 0;
//
//	  $services['bar'] = $bar_definition;
//
//	  $aliases['bar.alias'] = 'bar';
//
//	  $foo = new Definition('\stdClass');
//	  $foo->setPublic(TRUE);
//	  $foo->addArgument(new Reference('bar.alias'));
//
//	  $services['foo'] = $foo;
//
//	  $this->containerBuilder->getAliases()->willReturn($aliases);
//	  $this->containerBuilder->getDefinitions()->willReturn($services);
//	  $this->containerBuilder->getDefinition('bar')->willReturn($bar_definition);
//	  $dump = $this->dumper->getArray();
//	  if ($public) {
//	    $service_definition = static::getServiceCall('bar');
//	  }
//	  else {
//	    $service_definition = static::getPrivateServiceCall('bar', $bar_definition_php_array, TRUE);
//	  }
//	  $data = [
//	    'class' => '\stdClass',
//	    'arguments' => static::getCollection([
//	      $service_definition,
//	    ]),
//	    'arguments_count' => 1,
//	  ];
//	  $this->assertEquals(static::serializeDefinition($data), $dump['services']['foo'], 'Expected definition matches dump.');
//	}
func OptimizedPhpArrayDumperTest_testGetServiceDefinitionWithReferenceToAlias(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// OptimizedPhpArrayDumperTest_testGetServiceDefinitionForDecoratedService ports:
//
//	public function testGetServiceDefinitionForDecoratedService(): void {
//	  $bar_definition = new Definition('\stdClass');
//	  $bar_definition->setPublic(TRUE);
//	  $bar_definition->setDecoratedService((string) new Reference('foo'));
//	  $services['bar'] = $bar_definition;
//
//	  $this->containerBuilder->getDefinitions()->willReturn($services);
//	  $this->expectException(InvalidArgumentException::class);
//	  $this->dumper->getArray();
//	}
func OptimizedPhpArrayDumperTest_testGetServiceDefinitionForDecoratedService(t *testing.T) {
	testkit.TODO(t)
}

// OptimizedPhpArrayDumperTest_testGetServiceDefinitionForExpression ports:
//
//	public function testGetServiceDefinitionForExpression(): void {
//	  $expression = new Expression('');
//
//	  $bar_definition = new Definition('\stdClass');
//	  $bar_definition->setPublic(TRUE);
//	  $bar_definition->addArgument($expression);
//	  $services['bar'] = $bar_definition;
//
//	  $this->containerBuilder->getDefinitions()->willReturn($services);
//	  $this->expectException(RuntimeException::class);
//	  $this->dumper->getArray();
//	}
func OptimizedPhpArrayDumperTest_testGetServiceDefinitionForExpression(t *testing.T) {
	testkit.TODO(t)
}

// OptimizedPhpArrayDumperTest_testGetServiceDefinitionForObject ports:
//
//	public function testGetServiceDefinitionForObject(): void {
//	  $service = new \stdClass();
//
//	  $bar_definition = new Definition('\stdClass');
//	  $bar_definition->setPublic(TRUE);
//	  $bar_definition->addArgument($service);
//	  $services['bar'] = $bar_definition;
//
//	  $this->containerBuilder->getDefinitions()->willReturn($services);
//	  $this->expectException(RuntimeException::class);
//	  $this->dumper->getArray();
//	}
func OptimizedPhpArrayDumperTest_testGetServiceDefinitionForObject(t *testing.T) {
	testkit.TODO(t)
}

// OptimizedPhpArrayDumperTest_testGetServiceDefinitionForResource ports:
//
//	public function testGetServiceDefinitionForResource(): void {
//	  $resource = fopen('php://memory', 'r');
//
//	  $bar_definition = new Definition('\stdClass');
//	  $bar_definition->setPublic(TRUE);
//	  $bar_definition->addArgument($resource);
//	  $services['bar'] = $bar_definition;
//
//	  $this->containerBuilder->getDefinitions()->willReturn($services);
//	  $this->expectException(RuntimeException::class);
//	  $this->dumper->getArray();
//	}
func OptimizedPhpArrayDumperTest_testGetServiceDefinitionForResource(t *testing.T) {
	testkit.TODO(t)
}

// OptimizedPhpArrayDumperTest_testPercentsEscape ports:
//
//	#[DataProvider('percentsEscapeProvider')]
//	public function testPercentsEscape($expected, $argument): void {
//	  $definition = new Definition('\stdClass', [$argument]);
//	  $definition->setPublic(TRUE);
//	  $this->containerBuilder->getDefinitions()->willReturn([
//	    'test' => $definition,
//	  ]);
//
//	  $dump = $this->dumper->getArray();
//
//	  $this->assertEquals(static::serializeDefinition([
//	    'class' => '\stdClass',
//	    'arguments' => static::getCollection([
//	      $this->getRaw($expected),
//	    ]),
//	    'arguments_count' => 1,
//	  ]), $dump['services']['test']);
//	}
func OptimizedPhpArrayDumperTest_testPercentsEscape(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// OptimizedPhpArrayDumperTest_getDefinitionsDataProvider_manual ports the data provider:
//
//	public static function getDefinitionsDataProvider() {
//	  $base_service_definition = [
//	    'class' => '\stdClass',
//	    'public' => TRUE,
//	    'file' => FALSE,
//	    'synthetic' => FALSE,
//	    'lazy' => FALSE,
//	    'arguments' => [],
//	    'arguments_count' => 0,
//	    'properties' => [],
//	    'calls' => [],
//	    'shared' => TRUE,
//	    'factory' => FALSE,
//	    'configurator' => FALSE,
//	  ];
//
//	  // Test basic flags.
//	  $service_definitions[] = [] + $base_service_definition;
//
//	  $service_definitions[] = [
//	    'public' => FALSE,
//	  ] + $base_service_definition;
//
//	  $service_definitions[] = [
//	    'file' => 'test_include.php',
//	  ] + $base_service_definition;
//
//	  $service_definitions[] = [
//	    'synthetic' => TRUE,
//	  ] + $base_service_definition;
//
//	  $service_definitions[] = [
//	    'shared' => FALSE,
//	  ] + $base_service_definition;
//
//	  $service_definitions[] = [
//	    'lazy' => TRUE,
//	  ] + $base_service_definition;
//
//	  // Test a basic public Reference.
//	  $service_definitions[] = [
//	    'arguments' => ['foo', new Reference('bar')],
//	    'arguments_count' => 2,
//	    'arguments_expected' => static::getCollection(['foo', static::getServiceCall('bar')]),
//	  ] + $base_service_definition;
//
//	  // Test a public reference that should not throw an Exception.
//	  $reference = new Reference('bar', ContainerInterface::NULL_ON_INVALID_REFERENCE);
//	  $service_definitions[] = [
//	    'arguments' => [$reference],
//	    'arguments_count' => 1,
//	    'arguments_expected' => static::getCollection([static::getServiceCall('bar', ContainerInterface::NULL_ON_INVALID_REFERENCE)]),
//	  ] + $base_service_definition;
//
//	  // Test a private shared service, denoted by having a Reference.
//	  $private_definition = [
//	    'class' => '\stdClass',
//	    'public' => FALSE,
//	    'arguments_count' => 0,
//	  ];
//
//	  $service_definitions[] = [
//	    'arguments' => ['foo', new Reference('private_definition')],
//	    'arguments_count' => 2,
//	    'arguments_expected' => static::getCollection([
//	      'foo',
//	      static::getPrivateServiceCall('private_definition', $private_definition, TRUE),
//	    ]),
//	  ] + $base_service_definition;
//
//	  // Test a service closure.
//	  $service_definitions[] = [
//	    'arguments' => [
//	      'foo',
//	      [
//	        'alias-1' => new ServiceClosureArgument(new Reference('bar', ContainerInterface::NULL_ON_INVALID_REFERENCE)),
//	        'alias-2' => new ServiceClosureArgument(new Reference('bar', ContainerInterface::EXCEPTION_ON_INVALID_REFERENCE)),
//	      ],
//	    ],
//	    'arguments_count' => 2,
//	    'arguments_expected' => static::getCollection([
//	      'foo',
//	      static::getCollection([
//	        'alias-1' => static::getServiceClosureCall('bar', ContainerInterface::NULL_ON_INVALID_REFERENCE),
//	        'alias-2' => static::getServiceClosureCall('bar', ContainerInterface::EXCEPTION_ON_INVALID_REFERENCE),
//	      ]),
//	    ]),
//	  ] + $base_service_definition;
//
//	  // Test a private non-shared service, denoted by having a Definition.
//	  $private_definition_object = new Definition('\stdClass');
//	  $private_definition_object->setPublic(FALSE);
//
//	  $service_definitions[] = [
//	    'arguments' => ['foo', $private_definition_object],
//	    'arguments_count' => 2,
//	    'arguments_expected' => static::getCollection([
//	      'foo',
//	      static::getPrivateServiceCall(NULL, $private_definition),
//	    ]),
//	  ] + $base_service_definition;
//
//	  // Test a deep collection without a reference.
//	  $service_definitions[] = [
//	    'arguments' => [[['foo']]],
//	    'arguments_count' => 1,
//	  ] + $base_service_definition;
//
//	  // Test a deep collection with a reference to resolve.
//	  $service_definitions[] = [
//	    'arguments' => [[new Reference('bar')]],
//	    'arguments_count' => 1,
//	    'arguments_expected' => static::getCollection([static::getCollection([static::getServiceCall('bar')])]),
//	  ] + $base_service_definition;
//
//	  // Test an IteratorArgument collection with a reference to resolve.
//	  $service_definitions[] = [
//	    'arguments' => [new IteratorArgument([new Reference('bar')])],
//	    'arguments_count' => 1,
//	    'arguments_expected' => static::getCollection([static::getIterator([static::getServiceCall('bar')])]),
//	  ] + $base_service_definition;
//
//	  // Test a collection with a variable to resolve.
//	  $service_definitions[] = [
//	    'arguments' => [new Parameter('llama_parameter')],
//	    'arguments_count' => 1,
//	    'arguments_expected' => static::getCollection([static::getParameterCall('llama_parameter')]),
//	  ] + $base_service_definition;
//
//	  // Test getMethodCalls.
//	  $calls = [
//	    ['method', static::getCollection([])],
//	    ['method2', static::getCollection([])],
//	  ];
//	  $service_definitions[] = [
//	    'calls' => $calls,
//	  ] + $base_service_definition;
//
//	  $service_definitions[] = [
//	    'shared' => FALSE,
//	  ] + $base_service_definition;
//
//	  // Test factory.
//	  $service_definitions[] = [
//	    'factory' => [new Reference('bar'), 'factoryMethod'],
//	    'factory_expected' => [static::getServiceCall('bar'), 'factoryMethod'],
//	  ] + $base_service_definition;
//
//	  // Test invalid factory - needed to test deep dumpValue().
//	  $service_definitions[] = [
//	    'factory' => [['foo', 'llama'], 'factoryMethod'],
//	  ] + $base_service_definition;
//
//	  // Test properties.
//	  $service_definitions[] = [
//	    'properties' => ['_value' => 'llama'],
//	  ] + $base_service_definition;
//
//	  // Test configurator.
//	  $service_definitions[] = [
//	    'configurator' => [new Reference('bar'), 'configureService'],
//	    'configurator_expected' => [static::getServiceCall('bar'), 'configureService'],
//	  ] + $base_service_definition;
//
//	  $services_provided = [];
//	  $services_provided[] = [
//	    [],
//	    [],
//	  ];
//
//	  foreach ($service_definitions as $service_definition) {
//	    $definition = (new Prophet())->prophesize('\Symfony\Component\DependencyInjection\Definition');
//	    $definition->getClass()->willReturn($service_definition['class']);
//	    $definition->isPublic()->willReturn($service_definition['public']);
//	    $definition->getFile()->willReturn($service_definition['file']);
//	    $definition->isSynthetic()->willReturn($service_definition['synthetic']);
//	    $definition->isLazy()->willReturn($service_definition['lazy']);
//	    $definition->getArguments()->willReturn($service_definition['arguments']);
//	    $definition->getProperties()->willReturn($service_definition['properties']);
//	    $definition->getMethodCalls()->willReturn($service_definition['calls']);
//	    $definition->isShared()->willReturn($service_definition['shared']);
//	    $definition->getDecoratedService()->willReturn(NULL);
//	    $definition->getFactory()->willReturn($service_definition['factory']);
//	    $definition->getConfigurator()->willReturn($service_definition['configurator']);
//
//	    // Preserve order.
//	    $filtered_service_definition = [];
//	    foreach ($base_service_definition as $key => $value) {
//	      $filtered_service_definition[$key] = $service_definition[$key];
//	      unset($service_definition[$key]);
//
//	      if ($key == 'class' || $key == 'arguments_count') {
//	        continue;
//	      }
//
//	      if ($filtered_service_definition[$key] === $base_service_definition[$key]) {
//	        unset($filtered_service_definition[$key]);
//	      }
//	    }
//
//	    // Add remaining properties.
//	    $filtered_service_definition += $service_definition;
//
//	    // Allow to set _expected values.
//	    foreach (['arguments', 'factory', 'configurator'] as $key) {
//	      $expected = $key . '_expected';
//	      if (isset($filtered_service_definition[$expected])) {
//	        $filtered_service_definition[$key] = $filtered_service_definition[$expected];
//	        unset($filtered_service_definition[$expected]);
//	      }
//	    }
//
//	    if (isset($filtered_service_definition['public']) && $filtered_service_definition['public'] === FALSE) {
//	      $services_provided[] = [
//	        ['foo_service' => $definition->reveal()],
//	        [],
//	      ];
//	      continue;
//	    }
//
//	    $services_provided[] = [
//	      ['foo_service' => $definition->reveal()],
//	      ['foo_service' => static::serializeDefinition($filtered_service_definition)],
//	    ];
//	  }
//
//	  return $services_provided;
//	}
func OptimizedPhpArrayDumperTest_getDefinitionsDataProvider_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

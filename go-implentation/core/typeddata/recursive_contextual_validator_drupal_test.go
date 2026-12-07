// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/TypedData/RecursiveContextualValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package typeddata_test

import (
	"fmt"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/validation/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RecursiveContextualValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $cache_backend = new NullBackend('cache');
//	  $namespaces = new \ArrayObject([
//	    'Drupal\\Core\\TypedData' => $this->root . '/core/lib/Drupal/Core/TypedData',
//	    'Drupal\\Core\\Validation' => $this->root . '/core/lib/Drupal/Core/Validation',
//	  ]);
//	  $module_handler = $this->getMockBuilder('Drupal\Core\Extension\ModuleHandlerInterface')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $class_resolver = $this->getMockBuilder('Drupal\Core\DependencyInjection\ClassResolverInterface')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $this->typedDataManager = new TypedDataManager($namespaces, $cache_backend, $module_handler, $class_resolver);
//	  $this->typedDataManager->setValidationConstraintManager(
//	    new ConstraintManager($namespaces, $cache_backend, $module_handler)
//	  );
//	  // Typed data definitions access the manager in the container.
//	  $container = new ContainerBuilder();
//	  $container->set('typed_data_manager', $this->typedDataManager);
//	  \Drupal::setContainer($container);
//
//	  $translator = $this->createMock('Drupal\Core\Validation\TranslatorInterface');
//	  $translator->expects($this->any())
//	    ->method('trans')
//	    ->willReturnCallback(function ($id) {
//	      return $id;
//	    });
//	  $this->contextFactory = new ExecutionContextFactory($translator);
//	  $this->validatorFactory = new ConstraintValidatorFactory();
//	  $this->recursiveValidator = new RecursiveValidator($this->contextFactory, $this->validatorFactory, $this->typedDataManager);
//	}
func RecursiveContextualValidatorTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	s := &recursiveContextualValidatorTest
	// adapt: the namespaces are the registered plugin namespaces; there is no cache
	// backend, module handler or class resolver to pass.
	namespaces := []string{`Drupal\Core\TypedData`, `Drupal\Core\Validation`}
	s.typedDataManager = typeddata.NewTypedDataManager(namespaces, nil)
	s.typedDataManager.SetValidationConstraintManager(validation.NewConstraintManager(namespaces, nil))
	// Typed data definitions access the manager in the container: adapt: the manager
	// sets itself on definitions without one.

	translator := rcvTranslator{}
	s.contextFactory = validation.NewExecutionContextFactory(translator)
	s.validatorFactory = validation.NewConstraintValidatorFactory(nil)
	s.recursiveValidator = typeddata.NewRecursiveValidator(s.contextFactory, s.validatorFactory, s.typedDataManager)
}

// RecursiveContextualValidatorTest_testValidateWithGroups ports:
//
//	public function testValidateWithGroups(): void {
//	  $this->expectException(\LogicException::class);
//	  $this->recursiveValidator->validate('test', NULL, 'test group');
//	}
func RecursiveContextualValidatorTest_testValidateWithGroups(t *testing.T) {
	_, err := recursiveContextualValidatorTest.recursiveValidator.Validate("test", nil, "test group")
	assert.ErrorIs(t, err, typeddata.ErrLogic)
}

// RecursiveContextualValidatorTest_testValidateWithoutTypedData ports:
//
//	public function testValidateWithoutTypedData(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->recursiveValidator->validate('test');
//	}
func RecursiveContextualValidatorTest_testValidateWithoutTypedData(t *testing.T) {
	_, err := recursiveContextualValidatorTest.recursiveValidator.Validate("test", nil, nil)
	assert.ErrorIs(t, err, typeddata.ErrInvalidArgument)
}

// RecursiveContextualValidatorTest_testBasicValidateWithoutConstraints ports:
//
//	public function testBasicValidateWithoutConstraints(): void {
//	  $typed_data = $this->typedDataManager->create(DataDefinition::create('string'));
//	  $violations = $this->recursiveValidator->validate($typed_data);
//	  $this->assertCount(0, $violations);
//	}
func RecursiveContextualValidatorTest_testBasicValidateWithoutConstraints(t *testing.T) {
	s := &recursiveContextualValidatorTest
	typedData, err := s.typedDataManager.Create(typeddata.Create("string"), nil, nil, nil)
	assert.NoError(t, err)
	violations, err := s.recursiveValidator.Validate(typedData, nil, nil)
	assert.NoError(t, err)
	assert.Equal(t, 0, violations.Count())
}

// RecursiveContextualValidatorTest_testBasicValidateWithConstraint ports:
//
//	public function testBasicValidateWithConstraint(): void {
//	  $typed_data = $this->typedDataManager->create(
//	    DataDefinition::create('string')
//	      ->addConstraint('Callback', [
//	        'callback' => function ($value, ExecutionContextInterface $context): void {
//	          $context->addViolation('test violation: ' . $value);
//	        },
//	      ])
//	  );
//	  $typed_data->setValue('foo');
//
//	  $violations = $this->recursiveValidator->validate($typed_data);
//	  $this->assertCount(1, $violations);
//	  // Ensure that the right value is passed into the validator.
//	  $this->assertEquals('test violation: foo', $violations->get(0)->getMessage());
//	}
func RecursiveContextualValidatorTest_testBasicValidateWithConstraint(t *testing.T) {
	s := &recursiveContextualValidatorTest
	definition := typeddata.Create("string")
	definition.AddConstraint("Callback", phparray.Of(
		"callback", validation.CallbackFunc(func(value any, context validation.ExecutionContextInterface, _ any) {
			context.AddViolation("test violation: "+phparray.ScalarString(value), nil)
		}),
	))
	typedData, err := s.typedDataManager.Create(definition, nil, nil, nil)
	assert.NoError(t, err)
	assert.NoError(t, typedData.SetValue("foo", true))

	violations, err := s.recursiveValidator.Validate(typedData, nil, nil)
	assert.NoError(t, err)
	assert.Equal(t, 1, violations.Count())
	// Ensure that the right value is passed into the validator.
	assert.Equal(t, any("test violation: foo"), violations.At(0).Message())
}

// RecursiveContextualValidatorTest_testBasicValidateWithMultipleConstraints ports:
//
//	public function testBasicValidateWithMultipleConstraints(): void {
//	  $options = [
//	    'callback' => function ($value, ExecutionContextInterface $context): void {
//	      $context->addViolation('test violation');
//	    },
//	  ];
//	  $typed_data = $this->typedDataManager->create(
//	    DataDefinition::create('string')
//	      ->addConstraint('Callback', $options)
//	      ->addConstraint('NotNull')
//	  );
//	  $violations = $this->recursiveValidator->validate($typed_data);
//	  $this->assertCount(2, $violations);
//	}
func RecursiveContextualValidatorTest_testBasicValidateWithMultipleConstraints(t *testing.T) {
	s := &recursiveContextualValidatorTest
	options := phparray.Of(
		"callback", validation.CallbackFunc(func(_ any, context validation.ExecutionContextInterface, _ any) {
			context.AddViolation("test violation", nil)
		}),
	)
	definition := typeddata.Create("string")
	definition.AddConstraint("Callback", options)
	definition.AddConstraint("NotNull", nil)
	typedData, err := s.typedDataManager.Create(definition, nil, nil, nil)
	assert.NoError(t, err)
	violations, err := s.recursiveValidator.Validate(typedData, nil, nil)
	assert.NoError(t, err)
	assert.Equal(t, 2, violations.Count())
}

// RecursiveContextualValidatorTest_testPropertiesValidateWithMultipleLevels ports:
//
//	public function testPropertiesValidateWithMultipleLevels(): void {
//
//	  $typed_data = $this->buildExampleTypedDataWithProperties();
//
//	  $violations = $this->recursiveValidator->validate($typed_data);
//	  $this->assertCount(6, $violations);
//
//	  $this->assertEquals('violation: 3', $violations->get(0)->getMessage());
//	  $this->assertEquals('violation: value1', $violations->get(1)->getMessage());
//	  $this->assertEquals('violation: value2', $violations->get(2)->getMessage());
//	  $this->assertEquals('violation: 2', $violations->get(3)->getMessage());
//	  $this->assertEquals('violation: subvalue1', $violations->get(4)->getMessage());
//	  $this->assertEquals('violation: subvalue2', $violations->get(5)->getMessage());
//
//	  $this->assertEquals('', $violations->get(0)->getPropertyPath());
//	  $this->assertEquals('key1', $violations->get(1)->getPropertyPath());
//	  $this->assertEquals('key2', $violations->get(2)->getPropertyPath());
//	  $this->assertEquals('key_with_properties', $violations->get(3)->getPropertyPath());
//	  $this->assertEquals('key_with_properties.subkey1', $violations->get(4)->getPropertyPath());
//	  $this->assertEquals('key_with_properties.subkey2', $violations->get(5)->getPropertyPath());
//	}
func RecursiveContextualValidatorTest_testPropertiesValidateWithMultipleLevels(t *testing.T) {
	s := &recursiveContextualValidatorTest
	typedData := rcvBuildExampleTypedDataWithProperties(t, nil)

	violations, err := s.recursiveValidator.Validate(typedData, nil, nil)
	assert.NoError(t, err)
	assert.Equal(t, 6, violations.Count())

	rcvAssertViolations(t, violations, []string{
		"violation: 3", "violation: value1", "violation: value2",
		"violation: 2", "violation: subvalue1", "violation: subvalue2",
	}, []string{
		"", "key1", "key2",
		"key_with_properties", "key_with_properties.subkey1", "key_with_properties.subkey2",
	})
}

// RecursiveContextualValidatorTest_testValidatePropertyWithCustomGroup ports:
//
//	public function testValidatePropertyWithCustomGroup(): void {
//	  $tree = [
//	    'value' => [],
//	    'properties' => [
//	      'key1' => ['value' => 'value1'],
//	    ],
//	  ];
//	  $typed_data = $this->setupTypedData($tree, 'test_name');
//	  $this->expectException(\LogicException::class);
//	  $this->recursiveValidator->validateProperty($typed_data, 'key1', 'test group');
//	}
func RecursiveContextualValidatorTest_testValidatePropertyWithCustomGroup(t *testing.T) {
	s := &recursiveContextualValidatorTest
	tree := phparray.Of(
		"value", phparray.New(),
		"properties", phparray.Of(
			"key1", phparray.Of("value", "value1"),
		),
	)
	typedData := rcvSetupTypedData(t, tree, "test_name")
	_, err := s.recursiveValidator.ValidateProperty(typedData, "key1", "test group")
	assert.ErrorIs(t, err, typeddata.ErrLogic)
}

// RecursiveContextualValidatorTest_testValidatePropertyWithInvalidObjects ports:
//
//	#[DataProvider('providerTestValidatePropertyWithInvalidObjects')]
//	public function testValidatePropertyWithInvalidObjects($object): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->recursiveValidator->validateProperty($object, 'key1', NULL);
//	}
func RecursiveContextualValidatorTest_testValidatePropertyWithInvalidObjects(t *testing.T, a testkit.Args) {
	s := &recursiveContextualValidatorTest
	_, err := s.recursiveValidator.ValidateProperty(rcvInvalidObject(a[0]), "key1", nil)
	assert.ErrorIs(t, err, typeddata.ErrInvalidArgument)
}

// RecursiveContextualValidatorTest_testValidateProperty ports:
//
//	public function testValidateProperty(): void {
//	  $typed_data = $this->buildExampleTypedDataWithProperties();
//
//	  $violations = $this->recursiveValidator->validateProperty($typed_data, 'key_with_properties');
//	  $this->assertCount(3, $violations);
//
//	  $this->assertEquals('violation: 2', $violations->get(0)->getMessage());
//	  $this->assertEquals('violation: subvalue1', $violations->get(1)->getMessage());
//	  $this->assertEquals('violation: subvalue2', $violations->get(2)->getMessage());
//
//	  $this->assertEquals('', $violations->get(0)->getPropertyPath());
//	  $this->assertEquals('subkey1', $violations->get(1)->getPropertyPath());
//	  $this->assertEquals('subkey2', $violations->get(2)->getPropertyPath());
//	}
func RecursiveContextualValidatorTest_testValidateProperty(t *testing.T) {
	s := &recursiveContextualValidatorTest
	typedData := rcvBuildExampleTypedDataWithProperties(t, nil)

	violations, err := s.recursiveValidator.ValidateProperty(typedData, "key_with_properties", nil)
	assert.NoError(t, err)
	assert.Equal(t, 3, violations.Count())

	rcvAssertViolations(t, violations,
		[]string{"violation: 2", "violation: subvalue1", "violation: subvalue2"},
		[]string{"", "subkey1", "subkey2"})
}

// RecursiveContextualValidatorTest_testValidatePropertyValueWithInvalidObjects ports:
//
//	#[DataProvider('providerTestValidatePropertyWithInvalidObjects')]
//	public function testValidatePropertyValueWithInvalidObjects($object): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->recursiveValidator->validatePropertyValue($object, 'key1', [], NULL);
//	}
func RecursiveContextualValidatorTest_testValidatePropertyValueWithInvalidObjects(t *testing.T, a testkit.Args) {
	s := &recursiveContextualValidatorTest
	_, err := s.recursiveValidator.ValidatePropertyValue(rcvInvalidObject(a[0]), "key1", phparray.New(), nil)
	assert.ErrorIs(t, err, typeddata.ErrInvalidArgument)
}

// RecursiveContextualValidatorTest_testValidatePropertyValue ports:
//
//	public function testValidatePropertyValue(): void {
//	  $typed_data = $this->buildExampleTypedDataWithProperties(['subkey1' => 'subvalue11', 'subkey2' => 'subvalue22']);
//
//	  $violations = $this->recursiveValidator->validatePropertyValue($typed_data, 'key_with_properties', $typed_data->get('key_with_properties'));
//	  $this->assertCount(3, $violations);
//
//	  $this->assertEquals('violation: 2', $violations->get(0)->getMessage());
//	  $this->assertEquals('violation: subvalue11', $violations->get(1)->getMessage());
//	  $this->assertEquals('violation: subvalue22', $violations->get(2)->getMessage());
//
//	  $this->assertEquals('', $violations->get(0)->getPropertyPath());
//	  $this->assertEquals('subkey1', $violations->get(1)->getPropertyPath());
//	  $this->assertEquals('subkey2', $violations->get(2)->getPropertyPath());
//	}
func RecursiveContextualValidatorTest_testValidatePropertyValue(t *testing.T) {
	s := &recursiveContextualValidatorTest
	typedData := rcvBuildExampleTypedDataWithProperties(t, phparray.Of("subkey1", "subvalue11", "subkey2", "subvalue22"))

	property, err := typedData.(typeddata.ComplexDataInterface).Get("key_with_properties")
	assert.NoError(t, err)
	violations, err := s.recursiveValidator.ValidatePropertyValue(typedData, "key_with_properties", property, nil)
	assert.NoError(t, err)
	assert.Equal(t, 3, violations.Count())

	rcvAssertViolations(t, violations,
		[]string{"violation: 2", "violation: subvalue11", "violation: subvalue22"},
		[]string{"", "subkey1", "subkey2"})
}

type rcvState struct {
	typedDataManager   *typeddata.TypedDataManager
	recursiveValidator *typeddata.RecursiveValidator
	validatorFactory   *validation.ConstraintValidatorFactory
	contextFactory     *validation.ExecutionContextFactory
}

var recursiveContextualValidatorTest rcvState

// rcvTranslator is the mocked TranslatorInterface: trans() returns the ID.
type rcvTranslator struct{}

func (rcvTranslator) Trans(id any, _ *phparray.Array, _, _ string) any { return id }

// rcvInvalidObject turns the provider's objects into Go values: \stdClass and the
// anonymous class are plain values, the TypedDataBase subclass is typed data without
// properties.
func rcvInvalidObject(arg any) any {
	if p, ok := arg.(testkit.PHP); ok && p.Source == "new class($dataDefinition) extends TypedDataBase {}" {
		return typeddata.NewAny(typeddata.NewDataDefinition(nil), nil, nil)
	}
	return &struct{}{}
}

func rcvAssertViolations(t *testing.T, violations *validation.ConstraintViolationList, messages, paths []string) {
	t.Helper()
	for i := range messages {
		v := violations.At(i)
		if v == nil {
			t.Fatalf("no violation at %d", i)
		}
		assert.Equal(t, any(messages[i]), v.Message())
		assert.Equal(t, paths[i], v.PropertyPath())
	}
}

// rcvSetupTypedData ports:
//
//	protected function setupTypedData(array $tree, $name = '') {
//	  $callback = function ($value, ExecutionContextInterface $context): void {
//	    $context->addViolation('violation: ' . (is_array($value) ? count($value) : $value));
//	  };
//
//	  $tree += ['constraints' => []];
//
//	  if (isset($tree['properties'])) {
//	    $map_data_definition = MapDataDefinition::create();
//	    $map_data_definition->addConstraint('Callback', ['callback' => $callback]);
//	    foreach ($tree['properties'] as $property_name => $property) {
//	      $sub_typed_data = $this->setupTypedData($property, $property_name);
//	      $map_data_definition->setPropertyDefinition($property_name, $sub_typed_data->getDataDefinition());
//	    }
//	    $typed_data = $this->typedDataManager->create(
//	      $map_data_definition,
//	      $tree['value'],
//	      $name
//	    );
//	  }
//	  else {
//	    $typed_data = $this->typedDataManager->create(
//	      DataDefinition::create('string')
//	        ->addConstraint('Callback', ['callback' => $callback]),
//	      $tree['value'],
//	      $name
//	    );
//	  }
//
//	  return $typed_data;
//	}
func rcvSetupTypedData(t *testing.T, tree *phparray.Array, name string) typeddata.TypedDataInterface {
	t.Helper()
	m := recursiveContextualValidatorTest.typedDataManager
	callback := validation.CallbackFunc(func(value any, context validation.ExecutionContextInterface, _ any) {
		shown := phparray.ScalarString(value)
		if a, ok := value.(*phparray.Array); ok {
			shown = fmt.Sprint(a.Len())
		}
		context.AddViolation("violation: "+shown, nil)
	})

	var definition typeddata.DataDefinitionInterface
	if properties, ok := tree.Value("properties").(*phparray.Array); ok {
		mapDataDefinition := typeddata.CreateMapDataDefinition("")
		mapDataDefinition.AddConstraint("Callback", phparray.Of("callback", callback))
		for propertyName, property := range properties.All() {
			sub := rcvSetupTypedData(t, property.(*phparray.Array), phparray.ScalarString(propertyName))
			mapDataDefinition.SetPropertyDefinition(phparray.ScalarString(propertyName), sub.DataDefinition())
		}
		definition = mapDataDefinition
	} else {
		d := typeddata.Create("string")
		d.AddConstraint("Callback", phparray.Of("callback", callback))
		definition = d
	}
	typedData, err := m.Create(definition, tree.Value("value"), name, nil)
	assert.NoError(t, err)
	return typedData
}

// rcvBuildExampleTypedDataWithProperties ports:
//
//	protected function buildExampleTypedDataWithProperties($subkey_value = NULL) {
//	  $subkey_value = $subkey_value ?: ['subkey1' => 'subvalue1', 'subkey2' => 'subvalue2'];
//	  $tree = [
//	    'value' => [
//	      'key1' => 'value1',
//	      'key2' => 'value2',
//	      'key_with_properties' => $subkey_value,
//	    ],
//	  ];
//	  $tree['properties'] = [
//	    'key1' => [
//	      'value' => 'value1',
//	    ],
//	    'key2' => [
//	      'value' => 'value2',
//	    ],
//	    'key_with_properties' => [
//	      'value' => $subkey_value ?: ['subkey1' => 'subvalue1', 'subkey2' => 'subvalue2'],
//	    ],
//	  ];
//	  $tree['properties']['key_with_properties']['properties']['subkey1'] = ['value' => $tree['properties']['key_with_properties']['value']['subkey1']];
//	  $tree['properties']['key_with_properties']['properties']['subkey2'] = ['value' => $tree['properties']['key_with_properties']['value']['subkey2']];
//
//	  return $this->setupTypedData($tree, 'test_name');
//	}
func rcvBuildExampleTypedDataWithProperties(t *testing.T, subkeyValue *phparray.Array) typeddata.TypedDataInterface {
	if subkeyValue == nil || subkeyValue.Len() == 0 {
		subkeyValue = phparray.Of("subkey1", "subvalue1", "subkey2", "subvalue2")
	}
	tree := phparray.Of(
		"value", phparray.Of(
			"key1", "value1",
			"key2", "value2",
			"key_with_properties", subkeyValue.Copy(),
		),
		"properties", phparray.Of(
			"key1", phparray.Of("value", "value1"),
			"key2", phparray.Of("value", "value2"),
			"key_with_properties", phparray.Of(
				"value", subkeyValue.Copy(),
				"properties", phparray.Of(
					"subkey1", phparray.Of("value", subkeyValue.Value("subkey1")),
					"subkey2", phparray.Of("value", subkeyValue.Value("subkey2")),
				),
			),
		),
	)
	return rcvSetupTypedData(t, tree, "test_name")
}

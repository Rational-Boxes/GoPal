// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/FieldDefinitionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FieldDefinitionTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->fieldType = $this->randomMachineName();
//	  $this->fieldTypeDefinition = [
//	    'id' => $this->fieldType,
//	    'field_settings' => [
//	      'some_instance_setting' => 'value 2',
//	    ],
//	    'storage_settings' => [
//	      'some_storage_setting' => 'some value',
//	    ],
//	  ];
//	  $field_type_manager = $this->prophesize(FieldTypePluginManagerInterface::class);
//	  $field_type_manager->getDefinitions()->willReturn([$this->fieldType => $this->fieldTypeDefinition]);
//	  $field_type_manager->getDefinition()->willReturn($this->fieldTypeDefinition);
//	  $field_type_manager->getDefaultFieldSettings($this->fieldType)->willReturn($this->fieldTypeDefinition['field_settings']);
//	  $field_type_manager->getDefaultStorageSettings($this->fieldType)->willReturn($this->fieldTypeDefinition['storage_settings']);
//
//	  $storage_definition = $this->prophesize(FieldStorageDefinitionInterface::class);
//	  $storage_definition->getMainPropertyName()->willReturn('value');
//	  $storage_definition->getType()->willReturn($this->fieldType);
//	  $storage_definition->getName()->willReturn('test_field_name');
//	  $storage_supports_translation = &$this->storageSupportsTranslation;
//	  $storage_definition->isTranslatable()->will(function () use (&$storage_supports_translation) {
//	    return $storage_supports_translation;
//	  });
//	  $storage_definition->getSettings()->willReturn($this->fieldTypeDefinition['storage_settings']);
//	  $storage_definition->getSetting('some_storage_setting')->willReturn($this->fieldTypeDefinition['storage_settings']['some_storage_setting']);
//
//	  $this->storageDefinition = $storage_definition->reveal();
//
//	  $entity_field_manager = $this->prophesize(EntityFieldManagerInterface::class);
//	  $entity_field_manager->getFieldStorageDefinitions('entity_test')->willReturn([
//	    'foo' => $storage_definition->reveal(),
//	  ]);
//
//	  $typed_data_manager = $this->prophesize(TypedDataManager::class);
//
//	  $container = new ContainerBuilder();
//	  $container->set('plugin.manager.field.field_type', $field_type_manager->reveal());
//	  $container->set('entity_field.manager', $entity_field_manager->reveal());
//	  $container->set('typed_data_manager', $typed_data_manager->reveal());
//	  \Drupal::setContainer($container);
//	}
func FieldDefinitionTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	s := &fieldDefinitionTest
	s.storageSupportsTranslation = true
	s.fieldType = testkit.RandomMachineName(t, 8)
	s.fieldTypeDefinition = phparray.Of(
		"id", s.fieldType,
		"field_settings", phparray.Of("some_instance_setting", "value 2"),
		"storage_settings", phparray.Of("some_storage_setting", "some value"),
	)
	// adapt: the container's field type and typed data managers are passed to the
	// factories explicitly; entity_field.manager is not used by FieldDefinition.
	s.manager = &fdFieldTypeManager{defs: phparray.Of(s.fieldType, s.fieldTypeDefinition)}
	s.storageDefinition = &fdStorageDefinition{
		mainProperty: "value",
		typ:          s.fieldType,
		name:         "test_field_name",
		translatable: &s.storageSupportsTranslation,
		settings:     s.fieldTypeDefinition.Value("storage_settings").(*phparray.Array),
	}
}

// FieldDefinitionTest_testFieldName ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testFieldName($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  $this->assertEquals($this->storageDefinition->getName(), $definition->getName());
//	}
func FieldDefinitionTest_testFieldName(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	assert.Equal(t, fieldDefinitionTest.storageDefinition.Name(), definition.Name())
}

// FieldDefinitionTest_testFieldLabel ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testFieldLabel($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  $label = $this->randomMachineName();
//	  $definition->setLabel($label);
//	  $this->assertEquals($label, $definition->getLabel());
//	}
func FieldDefinitionTest_testFieldLabel(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	label := testkit.RandomMachineName(t, 8)
	definition.SetLabel(label)
	assert.Equal[any](t, label, definition.Label())
}

// FieldDefinitionTest_testBundle ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testBundle($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  $bundle = $this->randomMachineName();
//	  $definition->setTargetBundle($bundle);
//	  $this->assertEquals($bundle, $definition->getTargetBundle());
//	}
func FieldDefinitionTest_testBundle(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	bundle := testkit.RandomMachineName(t, 8)
	definition.SetTargetBundle(bundle)
	assert.Equal(t, bundle, definition.TargetBundle())
}

// FieldDefinitionTest_testFieldDescription ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testFieldDescription($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  $description = $this->randomMachineName();
//	  $definition->setDescription($description);
//	  $this->assertEquals($description, $definition->getDescription());
//	}
func FieldDefinitionTest_testFieldDescription(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	description := testkit.RandomMachineName(t, 8)
	definition.SetDescription(description)
	assert.Equal[any](t, description, definition.Description())
}

// FieldDefinitionTest_testFieldType ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testFieldType($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  $this->assertEquals($this->fieldType, $definition->getType());
//	}
func FieldDefinitionTest_testFieldType(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	assert.Equal(t, fieldDefinitionTest.fieldType, definition.Type())
}

// FieldDefinitionTest_testFieldSettings ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testFieldSettings($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  $setting = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//	  $definition->setSetting($setting, $value);
//	  $this->assertEquals($value, $definition->getSetting($setting));
//	  $default_settings = $this->fieldTypeDefinition['field_settings'] + $this->fieldTypeDefinition['storage_settings'];
//	  $this->assertEquals([$setting => $value] + $default_settings, $definition->getSettings());
//	}
func FieldDefinitionTest_testFieldSettings(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	setting := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)
	definition.SetSetting(setting, value)
	assert.Equal[any](t, value, definition.Setting(setting))
	expected := phparray.Of(setting, value)
	for k, v := range fdDefaultSettings().All() {
		if !expected.Has(k) {
			expected.Set(k, v)
		}
	}
	assert.Equal(t, expected, definition.Settings())
}

// FieldDefinitionTest_testDefaultFieldSettings ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testDefaultFieldSettings($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  $expected_settings = $this->fieldTypeDefinition['field_settings'] + $this->fieldTypeDefinition['storage_settings'];
//	  $this->assertEquals($expected_settings, $definition->getSettings());
//	  foreach ($expected_settings as $setting => $value) {
//	    $this->assertEquals($value, $definition->getSetting($setting));
//	  }
//	}
func FieldDefinitionTest_testDefaultFieldSettings(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	expected := fdDefaultSettings()
	assert.Equal(t, expected, definition.Settings())
	for k, v := range expected.All() {
		assert.Equal(t, v, definition.Setting(phparray.ScalarString(k)))
	}
}

// FieldDefinitionTest_testFieldDefaultValue ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testFieldDefaultValue($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//
//	  $this->assertEquals([], $definition->getDefaultValueLiteral());
//
//	  $default_value = [
//	    'value' => $this->randomMachineName(),
//	  ];
//	  $expected_default_value = [$default_value];
//	  $definition->setDefaultValue($default_value);
//	  $entity = $this->getMockBuilder(ContentEntityBaseMockableClass::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  // Set the field item list class to be used to avoid requiring the typed
//	  // data manager to retrieve it.
//	  $definition->setClass('Drupal\Core\Field\FieldItemList');
//	  $this->assertEquals($expected_default_value, $definition->getDefaultValue($entity));
//
//	  $data_definition = $this->getMockBuilder('Drupal\Core\TypedData\DataDefinition')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $data_definition->expects($this->any())
//	    ->method('getClass')
//	    ->willReturn('Drupal\Core\Field\FieldItemBase');
//	  $definition->setItemDefinition($data_definition);
//
//	  // Set default value only with a literal.
//	  $definition->setDefaultValue($default_value['value']);
//	  $this->assertEquals($expected_default_value, $definition->getDefaultValue($entity));
//
//	  // Set default value with an indexed array.
//	  $definition->setDefaultValue($expected_default_value);
//	  $this->assertEquals($expected_default_value, $definition->getDefaultValue($entity));
//
//	  // Set default value with an empty array.
//	  $definition->setDefaultValue([]);
//	  $this->assertEquals([], $definition->getDefaultValue($entity));
//
//	  // Set default value with NULL.
//	  $definition->setDefaultValue(NULL);
//	  $this->assertEquals([], $definition->getDefaultValue($entity));
//	}
func FieldDefinitionTest_testFieldDefaultValue(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))

	assert.Equal(t, phparray.New(), definition.DefaultValueLiteral())

	defaultValue := phparray.Of("value", testkit.RandomMachineName(t, 8))
	expected := phparray.List(defaultValue)
	_, err := definition.SetDefaultValue(defaultValue)
	assert.NoError(t, err)
	entity := fdEntity{}
	// Set the field item list class to be used to avoid requiring the typed
	// data manager to retrieve it.
	definition.SetClass(field.ClassFieldItemList)
	fdAssertDefault(t, definition, entity, expected)

	definition.SetItemDefinition(newFdClassDefinition(field.ClassFieldItemBase))

	// Set default value only with a literal.
	_, err = definition.SetDefaultValue(defaultValue.Value("value"))
	assert.NoError(t, err)
	fdAssertDefault(t, definition, entity, expected)

	// Set default value with an indexed array.
	_, err = definition.SetDefaultValue(expected)
	assert.NoError(t, err)
	fdAssertDefault(t, definition, entity, expected)

	// Set default value with an empty array.
	_, err = definition.SetDefaultValue(phparray.New())
	assert.NoError(t, err)
	fdAssertDefault(t, definition, entity, phparray.New())

	// Set default value with NULL.
	_, err = definition.SetDefaultValue(nil)
	assert.NoError(t, err)
	fdAssertDefault(t, definition, entity, phparray.New())
}

// FieldDefinitionTest_testFieldTranslatable ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testFieldTranslatable($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  $this->assertFalse($definition->isTranslatable());
//	  $definition->setTranslatable(TRUE);
//	  $this->assertTrue($definition->isTranslatable());
//	  $definition->setTranslatable(FALSE);
//	  $this->assertFalse($definition->isTranslatable());
//
//	  $this->storageSupportsTranslation = FALSE;
//	  $definition->setTranslatable(TRUE);
//	  $this->assertFalse($this->storageDefinition->isTranslatable());
//	  $this->assertFalse($definition->isTranslatable());
//	}
func FieldDefinitionTest_testFieldTranslatable(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	assert.False(t, definition.IsTranslatable())
	definition.SetTranslatable(true)
	assert.True(t, definition.IsTranslatable())
	definition.SetTranslatable(false)
	assert.False(t, definition.IsTranslatable())

	fieldDefinitionTest.storageSupportsTranslation = false
	definition.SetTranslatable(true)
	assert.False(t, fieldDefinitionTest.storageDefinition.IsTranslatable())
	assert.False(t, definition.IsTranslatable())
}

// FieldDefinitionTest_testFieldRequired ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testFieldRequired($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  $this->assertFalse($definition->isRequired());
//	  $definition->setRequired(TRUE);
//	  $this->assertTrue($definition->isRequired());
//	  $definition->setRequired(FALSE);
//	  $this->assertFalse($definition->isRequired());
//	}
func FieldDefinitionTest_testFieldRequired(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	assert.False(t, definition.IsRequired())
	definition.SetRequired(true)
	assert.True(t, definition.IsRequired())
	definition.SetRequired(false)
	assert.False(t, definition.IsRequired())
}

// FieldDefinitionTest_testDefaultValueCallback ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testDefaultValueCallback($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  $callback = static::class . '::mockDefaultValueCallback';
//	  // setDefaultValueCallback returns $this.
//	  $this->assertSame($definition, $definition->setDefaultValueCallback($callback));
//	  $this->assertSame($callback, $definition->getDefaultValueCallback());
//	}
func FieldDefinitionTest_testDefaultValueCallback(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	callback := `Drupal\Tests\Core\Entity\FieldDefinitionTest::mockDefaultValueCallback`
	// setDefaultValueCallback returns $this.
	got, err := definition.SetDefaultValueCallback(callback)
	assert.NoError(t, err)
	assert.Same(t, definition, got)
	assert.Same(t, any(callback), definition.DefaultValueCallback())
}

// FieldDefinitionTest_testInvalidDefaultValueCallback ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testInvalidDefaultValueCallback($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  // setDefaultValueCallback returns $this.
//	  $this->expectException(\InvalidArgumentException::class);
//	  $definition->setDefaultValueCallback([static::class, 'mockDefaultValueCallback']);
//	}
func FieldDefinitionTest_testInvalidDefaultValueCallback(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	// adapt: PHP's callable array [static::class, 'mockDefaultValueCallback'] is a Go
	// list; anything but a string or NULL is refused.
	_, err := definition.SetDefaultValueCallback(phparray.List(`Drupal\Tests\Core\Entity\FieldDefinitionTest`, "mockDefaultValueCallback"))
	assert.ErrorIs(t, err, field.ErrInvalidArgument)
}

// FieldDefinitionTest_testNullDefaultValueCallback ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testNullDefaultValueCallback($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  // setDefaultValueCallback returns $this.
//	  $this->assertSame($definition, $definition->setDefaultValueCallback(NULL));
//	  $this->assertNull($definition->getDefaultValueCallback());
//	}
func FieldDefinitionTest_testNullDefaultValueCallback(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	// setDefaultValueCallback returns $this.
	got, err := definition.SetDefaultValueCallback(nil)
	assert.NoError(t, err)
	assert.Same(t, definition, got)
	assert.Nil(t, definition.DefaultValueCallback())
}

// FieldDefinitionTest_testDisplayConfigurationSettings ports:
//
//	#[DataProvider('factoryTypeProvider')]
//	public function testDisplayConfigurationSettings($factory_name): void {
//	  $definition = $this->initializeFieldUsingFactory($factory_name);
//	  $this->assertEquals(FALSE, $definition->isDisplayConfigurable('foo'));
//	  $this->assertEquals(NULL, $definition->getDisplayOptions('foo'));
//
//	  $definition->setDisplayConfigurable('foo', TRUE);
//	  $this->assertEquals(TRUE, $definition->isDisplayConfigurable('foo'));
//	  $this->assertEquals(['region' => 'hidden'], $definition->getDisplayOptions('foo'));
//
//	  $definition->setDisplayOptions('foo', ['foo' => 'bar']);
//	  $this->assertEquals(['foo' => 'bar'], $definition->getDisplayOptions('foo'));
//	}
func FieldDefinitionTest_testDisplayConfigurationSettings(t *testing.T, a testkit.Args) {
	definition := fdInitializeFieldUsingFactory(t, a.Str(0))
	assert.False(t, definition.IsDisplayConfigurable("foo"))
	assert.True(t, definition.DisplayOptions("foo") == nil)

	definition.SetDisplayConfigurable("foo", true)
	assert.True(t, definition.IsDisplayConfigurable("foo"))
	assert.Equal(t, phparray.Of("region", "hidden"), definition.DisplayOptions("foo"))

	definition.SetDisplayOptions("foo", phparray.Of("foo", "bar"))
	assert.Equal(t, phparray.Of("foo", "bar"), definition.DisplayOptions("foo"))
}

// fieldDefinitionTest holds the state setUp() builds.
var fieldDefinitionTest struct {
	fieldType                  string
	fieldTypeDefinition        *phparray.Array
	storageSupportsTranslation bool
	manager                    *fdFieldTypeManager
	storageDefinition          *fdStorageDefinition
}

// fdInitializeFieldUsingFactory is initializeFieldUsingFactory().
func fdInitializeFieldUsingFactory(t *testing.T, factoryName string) *field.FieldDefinition {
	t.Helper()
	s := &fieldDefinitionTest
	switch factoryName {
	case "createFromFieldStorageDefinition":
		return field.CreateFieldDefinitionFromStorage(s.manager, s.storageDefinition)
	case "create", "createFromItemType":
		// FieldDefinition::create() is createFromItemType().
		definition, err := field.CreateFieldDefinition(s.manager, fdTypedDataManager{}, s.fieldType)
		if err != nil {
			t.Fatal(err)
		}
		return definition.SetFieldStorageDefinition(s.storageDefinition)
	case "createFromDataType":
		return field.CreateFieldDefinitionFromDataType(s.manager, s.fieldType).SetFieldStorageDefinition(s.storageDefinition)
	}
	t.Fatalf("Invalid factory name '%s' passed to initializeFieldUsingFactory", factoryName)
	return nil
}

// fdDefaultSettings is field_settings + storage_settings.
func fdDefaultSettings() *phparray.Array {
	d := fieldDefinitionTest.fieldTypeDefinition
	out := d.Value("field_settings").(*phparray.Array).Copy()
	for k, v := range d.Value("storage_settings").(*phparray.Array).All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	return out
}

func fdAssertDefault(t *testing.T, d *field.FieldDefinition, e field.FieldableEntity, want *phparray.Array) {
	t.Helper()
	got, err := d.DefaultValue(e)
	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

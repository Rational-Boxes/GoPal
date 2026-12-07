// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/BaseFieldDefinitionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// BaseFieldDefinitionTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Mock the field type manager and place it in the container.
//	  $field_type_manager = $this->createMock('Drupal\Core\Field\FieldTypePluginManagerInterface');
//
//	  $this->fieldType = $this->randomMachineName();
//	  $this->fieldTypeDefinition = [
//	    'id' => $this->fieldType,
//	    'storage_settings' => [
//	      'some_setting' => 'value 1',
//	    ],
//	    'field_settings' => [
//	      'some_instance_setting' => 'value 2',
//	    ],
//	  ];
//
//	  $field_type_manager->expects($this->any())
//	    ->method('getDefinitions')
//	    ->willReturn([$this->fieldType => $this->fieldTypeDefinition]);
//	  $field_type_manager->expects($this->any())
//	    ->method('getDefinition')
//	    ->with($this->fieldType)
//	    ->willReturn($this->fieldTypeDefinition);
//	  $field_type_manager->expects($this->any())
//	    ->method('getDefaultStorageSettings')
//	    ->with($this->fieldType)
//	    ->willReturn($this->fieldTypeDefinition['storage_settings']);
//	  $field_type_manager->expects($this->any())
//	    ->method('getDefaultFieldSettings')
//	    ->with($this->fieldType)
//	    ->willReturn($this->fieldTypeDefinition['field_settings']);
//
//	  $container = new ContainerBuilder();
//	  $container->set('plugin.manager.field.field_type', $field_type_manager);
//	  \Drupal::setContainer($container);
//	}
func BaseFieldDefinitionTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	s := &baseFieldDefinitionTest
	s.fieldType = testkit.RandomMachineName(t, 8)
	s.fieldTypeDefinition = phparray.Of(
		"id", s.fieldType,
		"storage_settings", phparray.Of("some_setting", "value 1"),
		"field_settings", phparray.Of("some_instance_setting", "value 2"),
	)
	// adapt: the container's plugin.manager.field.field_type is passed to
	// field.CreateBaseFieldDefinition explicitly.
	s.manager = &fdFieldTypeManager{defs: phparray.Of(s.fieldType, s.fieldTypeDefinition)}
}

// BaseFieldDefinitionTest_testFieldName ports:
//
//	public function testFieldName(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $field_name = $this->randomMachineName();
//	  $definition->setName($field_name);
//	  $this->assertEquals($field_name, $definition->getName());
//	}
func BaseFieldDefinitionTest_testFieldName(t *testing.T) {
	definition := bfdCreate()
	fieldName := testkit.RandomMachineName(t, 8)
	definition.SetName(fieldName)
	assert.Equal(t, fieldName, definition.Name())
}

// BaseFieldDefinitionTest_testFieldLabel ports:
//
//	public function testFieldLabel(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $label = $this->randomMachineName();
//	  $definition->setLabel($label);
//	  $this->assertEquals($label, $definition->getLabel());
//	}
func BaseFieldDefinitionTest_testFieldLabel(t *testing.T) {
	definition := bfdCreate()
	label := testkit.RandomMachineName(t, 8)
	definition.SetLabel(label)
	assert.Equal[any](t, label, definition.Label())
}

// BaseFieldDefinitionTest_testFieldDescription ports:
//
//	public function testFieldDescription(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $description = $this->randomMachineName();
//	  $definition->setDescription($description);
//	  $this->assertEquals($description, $definition->getDescription());
//	}
func BaseFieldDefinitionTest_testFieldDescription(t *testing.T) {
	definition := bfdCreate()
	description := testkit.RandomMachineName(t, 8)
	definition.SetDescription(description)
	assert.Equal[any](t, description, definition.Description())
}

// BaseFieldDefinitionTest_testFieldType ports:
//
//	public function testFieldType(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $this->assertEquals($this->fieldType, $definition->getType());
//	}
func BaseFieldDefinitionTest_testFieldType(t *testing.T) {
	definition := bfdCreate()
	assert.Equal(t, baseFieldDefinitionTest.fieldType, definition.Type())
}

// BaseFieldDefinitionTest_testFieldSettings ports:
//
//	public function testFieldSettings(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $setting = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//	  $definition->setSetting($setting, $value);
//	  $this->assertEquals($value, $definition->getSetting($setting));
//	  $default_settings = $this->fieldTypeDefinition['storage_settings'] + $this->fieldTypeDefinition['field_settings'];
//	  $this->assertEquals([$setting => $value] + $default_settings, $definition->getSettings());
//	}
func BaseFieldDefinitionTest_testFieldSettings(t *testing.T) {
	definition := bfdCreate()
	setting := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)
	definition.SetSetting(setting, value)
	assert.Equal[any](t, value, definition.Setting(setting))
	expected := phparray.Of(setting, value)
	for k, v := range bfdDefaultSettings().All() {
		if !expected.Has(k) {
			expected.Set(k, v)
		}
	}
	assert.Equal(t, expected, definition.Settings())
}

// BaseFieldDefinitionTest_testDefaultFieldSettings ports:
//
//	public function testDefaultFieldSettings(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $expected_settings = $this->fieldTypeDefinition['storage_settings'] + $this->fieldTypeDefinition['field_settings'];
//	  $this->assertEquals($expected_settings, $definition->getSettings());
//	  foreach ($expected_settings as $setting => $value) {
//	    $this->assertEquals($value, $definition->getSetting($setting));
//	  }
//	}
func BaseFieldDefinitionTest_testDefaultFieldSettings(t *testing.T) {
	definition := bfdCreate()
	expected := bfdDefaultSettings()
	assert.Equal(t, expected, definition.Settings())
	for k, v := range expected.All() {
		assert.Equal(t, v, definition.Setting(phparray.ScalarString(k)))
	}
}

// BaseFieldDefinitionTest_testFieldDefaultValue ports:
//
//	public function testFieldDefaultValue(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $default_value = [
//	    'value' => $this->randomMachineName(),
//	  ];
//	  $expected_default_value = [$default_value];
//	  $definition->setDefaultValue($default_value);
//	  $entity = $this->getMockBuilder(ContentEntityBaseMockableClass::class)
//	    ->disableOriginalConstructor()
//	    ->onlyMethods([])
//	    ->getMock();
//	  // Set the field item list class to be used to avoid requiring the typed
//	  // data manager to retrieve it.
//	  $definition->setClass('Drupal\Core\Field\FieldItemList');
//	  $definition->setItemDefinition(DataDefinition::createFromDataType('string')->setClass(FieldItemBase::class));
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
func BaseFieldDefinitionTest_testFieldDefaultValue(t *testing.T) {
	definition := bfdCreate()
	defaultValue := phparray.Of("value", testkit.RandomMachineName(t, 8))
	expected := phparray.List(defaultValue)
	definition.SetDefaultValue(defaultValue)
	entity := fdEntity{}
	// Set the field item list class to be used to avoid requiring the typed
	// data manager to retrieve it.
	definition.SetClass(field.ClassFieldItemList)
	definition.SetItemDefinition(typeddata.Create("string").SetClass(field.ClassFieldItemBase))
	got, err := definition.DefaultValue(entity)
	assert.NoError(t, err)
	assert.Equal(t, expected, got)

	definition.SetItemDefinition(newFdClassDefinition(field.ClassFieldItemBase))

	// Set default value only with a literal.
	definition.SetDefaultValue(defaultValue.Value("value"))
	got, err = definition.DefaultValue(entity)
	assert.NoError(t, err)
	assert.Equal(t, expected, got)

	// Set default value with an indexed array.
	definition.SetDefaultValue(expected)
	got, err = definition.DefaultValue(entity)
	assert.NoError(t, err)
	assert.Equal(t, expected, got)

	// Set default value with an empty array.
	definition.SetDefaultValue(phparray.New())
	got, err = definition.DefaultValue(entity)
	assert.NoError(t, err)
	assert.Equal(t, phparray.New(), got)

	// Set default value with NULL.
	definition.SetDefaultValue(nil)
	got, err = definition.DefaultValue(entity)
	assert.NoError(t, err)
	assert.Equal(t, phparray.New(), got)
}

// BaseFieldDefinitionTest_testFieldInitialValue ports:
//
//	public function testFieldInitialValue(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $definition->setItemDefinition(DataDefinition::createFromDataType('string')->setClass(FieldItemBase::class));
//	  $default_value = [
//	    'value' => $this->randomMachineName(),
//	  ];
//	  $expected_default_value = [$default_value];
//	  $definition->setInitialValue($default_value);
//	  // Set the field item list class to be used to avoid requiring the typed
//	  // data manager to retrieve it.
//	  $definition->setClass('Drupal\Core\Field\FieldItemList');
//	  $this->assertEquals($expected_default_value, $definition->getInitialValue());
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
//	  $definition->setInitialValue($default_value['value']);
//	  $this->assertEquals($expected_default_value, $definition->getInitialValue());
//
//	  // Set default value with an indexed array.
//	  $definition->setInitialValue($expected_default_value);
//	  $this->assertEquals($expected_default_value, $definition->getInitialValue());
//
//	  // Set default value with an empty array.
//	  $definition->setInitialValue([]);
//	  $this->assertEquals([], $definition->getInitialValue());
//
//	  // Set default value with NULL.
//	  $definition->setInitialValue(NULL);
//	  $this->assertEquals([], $definition->getInitialValue());
//	}
func BaseFieldDefinitionTest_testFieldInitialValue(t *testing.T) {
	definition := bfdCreate()
	definition.SetItemDefinition(typeddata.Create("string").SetClass(field.ClassFieldItemBase))
	defaultValue := phparray.Of("value", testkit.RandomMachineName(t, 8))
	expected := phparray.List(defaultValue)
	_, err := definition.SetInitialValue(defaultValue)
	assert.NoError(t, err)
	// Set the field item list class to be used to avoid requiring the typed
	// data manager to retrieve it.
	definition.SetClass(field.ClassFieldItemList)
	bfdAssertInitial(t, definition, expected)

	definition.SetItemDefinition(newFdClassDefinition(field.ClassFieldItemBase))

	// Set default value only with a literal.
	_, err = definition.SetInitialValue(defaultValue.Value("value"))
	assert.NoError(t, err)
	bfdAssertInitial(t, definition, expected)

	// Set default value with an indexed array.
	_, err = definition.SetInitialValue(expected)
	assert.NoError(t, err)
	bfdAssertInitial(t, definition, expected)

	// Set default value with an empty array.
	_, err = definition.SetInitialValue(phparray.New())
	assert.NoError(t, err)
	bfdAssertInitial(t, definition, phparray.New())

	// Set default value with NULL.
	_, err = definition.SetInitialValue(nil)
	assert.NoError(t, err)
	bfdAssertInitial(t, definition, phparray.New())
}

// BaseFieldDefinitionTest_testFieldTranslatable ports:
//
//	public function testFieldTranslatable(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $this->assertFalse($definition->isTranslatable());
//	  $definition->setTranslatable(TRUE);
//	  $this->assertTrue($definition->isTranslatable());
//	  $definition->setTranslatable(FALSE);
//	  $this->assertFalse($definition->isTranslatable());
//	}
func BaseFieldDefinitionTest_testFieldTranslatable(t *testing.T) {
	definition := bfdCreate()
	assert.False(t, definition.IsTranslatable())
	definition.SetTranslatable(true)
	assert.True(t, definition.IsTranslatable())
	definition.SetTranslatable(false)
	assert.False(t, definition.IsTranslatable())
}

// BaseFieldDefinitionTest_testFieldRevisionable ports:
//
//	public function testFieldRevisionable(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $this->assertFalse($definition->isRevisionable());
//	  $definition->setRevisionable(TRUE);
//	  $this->assertTrue($definition->isRevisionable());
//	  $definition->setRevisionable(FALSE);
//	  $this->assertFalse($definition->isRevisionable());
//	}
func BaseFieldDefinitionTest_testFieldRevisionable(t *testing.T) {
	definition := bfdCreate()
	assert.False(t, definition.IsRevisionable())
	definition.SetRevisionable(true)
	assert.True(t, definition.IsRevisionable())
	definition.SetRevisionable(false)
	assert.False(t, definition.IsRevisionable())
}

// BaseFieldDefinitionTest_testFieldCardinality ports:
//
//	public function testFieldCardinality(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $this->assertEquals(1, $definition->getCardinality());
//	  $definition->setCardinality(2);
//	  $this->assertEquals(2, $definition->getCardinality());
//	  $definition->setCardinality(FieldStorageDefinitionInterface::CARDINALITY_UNLIMITED);
//	  $this->assertEquals(FieldStorageDefinitionInterface::CARDINALITY_UNLIMITED, $definition->getCardinality());
//	}
func BaseFieldDefinitionTest_testFieldCardinality(t *testing.T) {
	definition := bfdCreate()
	assert.Equal(t, 1, definition.Cardinality())
	definition.SetCardinality(2)
	assert.Equal(t, 2, definition.Cardinality())
	definition.SetCardinality(field.CardinalityUnlimited)
	assert.Equal(t, field.CardinalityUnlimited, definition.Cardinality())
}

// BaseFieldDefinitionTest_testFieldRequired ports:
//
//	public function testFieldRequired(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $this->assertFalse($definition->isRequired());
//	  $definition->setRequired(TRUE);
//	  $this->assertTrue($definition->isRequired());
//	  $definition->setRequired(FALSE);
//	  $this->assertFalse($definition->isRequired());
//	}
func BaseFieldDefinitionTest_testFieldRequired(t *testing.T) {
	definition := bfdCreate()
	assert.False(t, definition.IsRequired())
	definition.SetRequired(true)
	assert.True(t, definition.IsRequired())
	definition.SetRequired(false)
	assert.False(t, definition.IsRequired())
}

// BaseFieldDefinitionTest_testFieldStorageRequired ports:
//
//	public function testFieldStorageRequired(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $this->assertFalse($definition->isStorageRequired());
//	  $definition->setStorageRequired(TRUE);
//	  $this->assertTrue($definition->isStorageRequired());
//	  $definition->setStorageRequired(FALSE);
//	  $this->assertFalse($definition->isStorageRequired());
//	}
func BaseFieldDefinitionTest_testFieldStorageRequired(t *testing.T) {
	definition := bfdCreate()
	assert.False(t, definition.IsStorageRequired())
	definition.SetStorageRequired(true)
	assert.True(t, definition.IsStorageRequired())
	definition.SetStorageRequired(false)
	assert.False(t, definition.IsStorageRequired())
}

// BaseFieldDefinitionTest_testFieldProvider ports:
//
//	public function testFieldProvider(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $provider = $this->randomMachineName();
//	  $definition->setProvider($provider);
//	  $this->assertEquals($provider, $definition->getProvider());
//	}
func BaseFieldDefinitionTest_testFieldProvider(t *testing.T) {
	definition := bfdCreate()
	provider := testkit.RandomMachineName(t, 8)
	definition.SetProvider(provider)
	assert.Equal(t, provider, definition.Provider())
}

// BaseFieldDefinitionTest_testCustomStorage ports:
//
//	public function testCustomStorage(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $this->assertFalse($definition->hasCustomStorage());
//	  $definition->setCustomStorage(TRUE);
//	  $this->assertTrue($definition->hasCustomStorage());
//	  $definition->setCustomStorage(FALSE);
//	  $this->assertFalse($definition->hasCustomStorage());
//	}
func BaseFieldDefinitionTest_testCustomStorage(t *testing.T) {
	definition := bfdCreate()
	assert.False(t, definition.HasCustomStorage())
	_, err := definition.SetCustomStorage(true)
	assert.NoError(t, err)
	assert.True(t, definition.HasCustomStorage())
	_, err = definition.SetCustomStorage(false)
	assert.NoError(t, err)
	assert.False(t, definition.HasCustomStorage())
}

// BaseFieldDefinitionTest_testDefaultValueCallback ports:
//
//	public function testDefaultValueCallback(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  $callback = static::class . '::mockDefaultValueCallback';
//	  // setDefaultValueCallback returns $this.
//	  $this->assertSame($definition, $definition->setDefaultValueCallback($callback));
//	}
func BaseFieldDefinitionTest_testDefaultValueCallback(t *testing.T) {
	definition := bfdCreate()
	callback := `Drupal\Tests\Core\Entity\BaseFieldDefinitionTest::mockDefaultValueCallback`
	// setDefaultValueCallback returns $this.
	got, err := definition.SetDefaultValueCallback(callback)
	assert.NoError(t, err)
	assert.Same(t, definition, got)
}

// BaseFieldDefinitionTest_testInvalidDefaultValueCallback ports:
//
//	public function testInvalidDefaultValueCallback(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  // setDefaultValueCallback returns $this.
//	  $this->expectException(\InvalidArgumentException::class);
//	  $definition->setDefaultValueCallback([static::class, 'mockDefaultValueCallback']);
//	}
func BaseFieldDefinitionTest_testInvalidDefaultValueCallback(t *testing.T) {
	definition := bfdCreate()
	// adapt: PHP's callable array [static::class, 'mockDefaultValueCallback'] is a Go
	// list; anything but a string or NULL is refused.
	_, err := definition.SetDefaultValueCallback(phparray.List(`Drupal\Tests\Core\Entity\BaseFieldDefinitionTest`, "mockDefaultValueCallback"))
	assert.ErrorIs(t, err, field.ErrInvalidArgument)
}

// BaseFieldDefinitionTest_testNullDefaultValueCallback ports:
//
//	public function testNullDefaultValueCallback(): void {
//	  $definition = BaseFieldDefinition::create($this->fieldType);
//	  // setDefaultValueCallback returns $this.
//	  $this->assertSame($definition, $definition->setDefaultValueCallback(NULL));
//	}
func BaseFieldDefinitionTest_testNullDefaultValueCallback(t *testing.T) {
	definition := bfdCreate()
	// setDefaultValueCallback returns $this.
	got, err := definition.SetDefaultValueCallback(nil)
	assert.NoError(t, err)
	assert.Same(t, definition, got)
}

// baseFieldDefinitionTest holds the state setUp() builds.
var baseFieldDefinitionTest struct {
	fieldType           string
	fieldTypeDefinition *phparray.Array
	manager             *fdFieldTypeManager
}

// bfdCreate is BaseFieldDefinition::create($this->fieldType).
func bfdCreate() *field.BaseFieldDefinition {
	return field.CreateBaseFieldDefinition(baseFieldDefinitionTest.manager, baseFieldDefinitionTest.fieldType)
}

// bfdDefaultSettings is storage_settings + field_settings.
func bfdDefaultSettings() *phparray.Array {
	d := baseFieldDefinitionTest.fieldTypeDefinition
	out := d.Value("storage_settings").(*phparray.Array).Copy()
	for k, v := range d.Value("field_settings").(*phparray.Array).All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	return out
}

func bfdAssertInitial(t *testing.T, d *field.BaseFieldDefinition, want *phparray.Array) {
	t.Helper()
	got, err := d.InitialValue()
	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

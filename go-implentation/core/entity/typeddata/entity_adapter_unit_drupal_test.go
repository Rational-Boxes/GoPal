// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/TypedData/EntityAdapterUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package typeddata_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// EntityAdapterUnitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->id = 1;
//	  $values = [
//	    'id' => $this->id,
//	    'uuid' => '3bb9ee60-bea5-4622-b89b-a63319d10b3a',
//	    'defaultLangcode' => [LanguageInterface::LANGCODE_DEFAULT => 'en'],
//	  ];
//	  $this->entityTypeId = $this->randomMachineName();
//	  $this->bundle = $this->randomMachineName();
//
//	  $this->entityType = $this->createMock('\Drupal\Core\Entity\EntityTypeInterface');
//	  $this->entityType->expects($this->any())
//	    ->method('getKeys')
//	    ->willReturn([
//	      'id' => 'id',
//	      'uuid' => 'uuid',
//	      'langcode' => 'langcode',
//	    ]);
//	  $this->entityType->expects($this->any())
//	    ->method('getKey')
//	    ->willReturnMap([
//	      ['id', 'id'],
//	      ['uuid', 'uuid'],
//	      ['langcode', 'langcode'],
//	    ]);
//
//	  $this->entityTypeManager = $this->createMock(EntityTypeManagerInterface::class);
//	  $this->entityTypeManager->expects($this->any())
//	    ->method('getDefinition')
//	    ->with($this->entityTypeId)
//	    ->willReturn($this->entityType);
//
//	  $this->uuid = $this->createMock('\Drupal\Component\Uuid\UuidInterface');
//
//	  $this->typedDataManager = $this->createMock(TypedDataManagerInterface::class);
//	  $this->typedDataManager->expects($this->any())
//	    ->method('getDefinition')
//	    ->with('entity')
//	    ->willReturn(['class' => '\Drupal\Core\Entity\Plugin\DataType\EntityAdapter']);
//	  $this->typedDataManager->expects($this->any())
//	    ->method('getDefaultConstraints')
//	    ->willReturn([]);
//
//	  $validation_constraint_manager = $this->getMockBuilder('\Drupal\Core\Validation\ConstraintManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $validation_constraint_manager->expects($this->any())
//	    ->method('create')
//	    ->willReturn([]);
//	  $this->typedDataManager->expects($this->any())
//	    ->method('getValidationConstraintManager')
//	    ->willReturn($validation_constraint_manager);
//
//	  $not_specified = new Language(['id' => LanguageInterface::LANGCODE_NOT_SPECIFIED, 'locked' => TRUE]);
//	  $this->languageManager = $this->createMock('\Drupal\Core\Language\LanguageManagerInterface');
//	  $this->languageManager->expects($this->any())
//	    ->method('getLanguages')
//	    ->willReturn([LanguageInterface::LANGCODE_NOT_SPECIFIED => $not_specified]);
//
//	  $this->languageManager->expects($this->any())
//	    ->method('getLanguage')
//	    ->with(LanguageInterface::LANGCODE_NOT_SPECIFIED)
//	    ->willReturn($not_specified);
//
//	  $this->fieldTypePluginManager = $this->getMockBuilder('\Drupal\Core\Field\FieldTypePluginManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->fieldTypePluginManager->expects($this->any())
//	    ->method('getDefaultStorageSettings')
//	    ->willReturn([]);
//	  $this->fieldTypePluginManager->expects($this->any())
//	    ->method('getDefaultFieldSettings')
//	    ->willReturn([]);
//
//	  $this->fieldItemList = $this->createMock('\Drupal\Core\Field\FieldItemListInterface');
//	  $this->fieldTypePluginManager->expects($this->any())
//	    ->method('createFieldItemList')
//	    ->willReturn($this->fieldItemList);
//
//	  $this->entityFieldManager = $this->createMock(EntityFieldManagerInterface::class);
//
//	  $container = new ContainerBuilder();
//	  $container->set('entity_type.manager', $this->entityTypeManager);
//	  $container->set('entity_field.manager', $this->entityFieldManager);
//	  $container->set('uuid', $this->uuid);
//	  $container->set('typed_data_manager', $this->typedDataManager);
//	  $container->set('language_manager', $this->languageManager);
//	  $container->set('plugin.manager.field.field_type', $this->fieldTypePluginManager);
//	  \Drupal::setContainer($container);
//
//	  $this->fieldDefinitions = [
//	    'id' => BaseFieldDefinition::create('integer'),
//	    'revision_id' => BaseFieldDefinition::create('integer'),
//	  ];
//	  $this->entityFieldManager->expects($this->any())
//	    ->method('getFieldDefinitions')
//	    ->with($this->entityTypeId, $this->bundle)
//	    ->willReturn($this->fieldDefinitions);
//
//	  $this->entity = $this->getMockBuilder(ContentEntityBaseMockableClass::class)
//	    ->setConstructorArgs([$values, $this->entityTypeId, $this->bundle])
//	    ->onlyMethods([])
//	    ->getMock();
//
//	  $this->entityAdapter = EntityAdapter::createFromEntity($this->entity);
//	}
func EntityAdapterUnitTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	s := &entityAdapterUnitTest
	*s = eauState{}
	s.id = 1
	values := phparray.Of(
		"id", s.id,
		"uuid", "3bb9ee60-bea5-4622-b89b-a63319d10b3a",
		"defaultLangcode", phparray.Of(language.LangcodeDefault, "en"),
	)
	s.entityTypeID = testkit.RandomMachineName(t, 8)
	s.bundle = testkit.RandomMachineName(t, 8)

	entityType := &eauEntityType{
		keys:   phparray.Of("id", "id", "uuid", "uuid", "langcode", "langcode"),
		keyMap: map[string]string{"id": "id", "uuid": "uuid", "langcode": "langcode"},
	}
	entityTypeManager := &eauEntityTypeManager{id: s.entityTypeID, et: entityType}

	s.typedDataManager = &eauTypedDataManager{}

	notSpecified := language.New(language.Values{ID: language.LangcodeNotSpecified, Locked: true})
	languageManager := &eauLanguageManager{languages: []*language.Language{notSpecified}}

	s.fieldItemList = &eauItems{}
	fieldTypePluginManager := &eauFieldTypeManager{list: s.fieldItemList}

	// adapt: the container is the Services value; uuid is not used.
	fieldDefinitions := phparray.Of(
		"id", field.CreateBaseFieldDefinition(fieldTypePluginManager, "integer"),
		"revision_id", field.CreateBaseFieldDefinition(fieldTypePluginManager, "integer"),
	)
	entityFieldManager := &eauFieldManager{entityTypeID: s.entityTypeID, bundle: s.bundle, defs: fieldDefinitions}
	services := &entity.Services{
		EntityTypeManager: entityTypeManager,
		LanguageManager:   languageManager,
		Extra: map[string]any{
			"entity_field.manager":            entityFieldManager,
			"typed_data_manager":              s.typedDataManager,
			"plugin.manager.field.field_type": fieldTypePluginManager,
		},
	}

	s.entity = newEauMockable(values, s.entityTypeID, s.bundle, services)

	adapter, err := entity.CreateEntityAdapterFromEntity(s.entity)
	assert.NoError(t, err)
	s.entityAdapter = adapter.(*entity.EntityAdapter)
}

// EntityAdapterUnitTest_testGetConstraints ports:
//
//	public function testGetConstraints(): void {
//	  $this->assertIsArray($this->entityAdapter->getConstraints());
//	}
func EntityAdapterUnitTest_testGetConstraints(t *testing.T) {
	// assertIsArray(): the constraints are created without an error. The mocked
	// constraint manager's create() returns [] (nil here) for each.
	constraints, err := entityAdapterUnitTest.entityAdapter.Constraints()
	assert.NoError(t, err)
	assert.True(t, constraints != nil)
}

// EntityAdapterUnitTest_testGetName ports:
//
//	public function testGetName(): void {
//	  $this->assertNull($this->entityAdapter->getName());
//	}
func EntityAdapterUnitTest_testGetName(t *testing.T) {
	assert.Nil(t, entityAdapterUnitTest.entityAdapter.Name())
}

// EntityAdapterUnitTest_testGetRoot ports:
//
//	public function testGetRoot(): void {
//	  $this->assertSame(spl_object_hash($this->entityAdapter), spl_object_hash($this->entityAdapter->getRoot()));
//	}
func EntityAdapterUnitTest_testGetRoot(t *testing.T) {
	a := entityAdapterUnitTest.entityAdapter
	assert.True(t, a.Root() == typeddata.TypedDataInterface(a))
}

// EntityAdapterUnitTest_testGetPropertyPath ports:
//
//	public function testGetPropertyPath(): void {
//	  $this->assertSame('', $this->entityAdapter->getPropertyPath());
//	}
func EntityAdapterUnitTest_testGetPropertyPath(t *testing.T) {
	assert.Same(t, "", entityAdapterUnitTest.entityAdapter.PropertyPath())
}

// EntityAdapterUnitTest_testGetParent ports:
//
//	public function testGetParent(): void {
//	  $this->assertNull($this->entityAdapter->getParent());
//	}
func EntityAdapterUnitTest_testGetParent(t *testing.T) {
	assert.Nil(t, entityAdapterUnitTest.entityAdapter.Parent())
}

// EntityAdapterUnitTest_testSetContext ports:
//
//	public function testSetContext(): void {
//	  $name = $this->randomMachineName();
//	  $parent = $this->createMock('\Drupal\Core\TypedData\TraversableTypedDataInterface');
//	  // Our mocked entity->setContext() returns NULL, so assert that.
//	  $this->assertNull($this->entityAdapter->setContext($name, $parent));
//	  $this->assertEquals($name, $this->entityAdapter->getName());
//	  $this->assertEquals($parent, $this->entityAdapter->getParent());
//	}
func EntityAdapterUnitTest_testSetContext(t *testing.T) {
	a := entityAdapterUnitTest.entityAdapter
	name := testkit.RandomMachineName(t, 8)
	parent := &eauTraversable{}
	// adapt: setContext() has no return value in Go.
	a.SetContext(name, parent)
	assert.Equal(t, any(name), a.Name())
	assert.True(t, a.Parent() == typeddata.TraversableTypedDataInterface(parent))
}

// EntityAdapterUnitTest_testGetValue ports:
//
//	public function testGetValue(): void {
//	  $this->assertEquals($this->entity, $this->entityAdapter->getValue());
//	}
func EntityAdapterUnitTest_testGetValue(t *testing.T) {
	s := &entityAdapterUnitTest
	assert.True(t, s.entityAdapter.Value() == any(s.entity))
}

// EntityAdapterUnitTest_testGetEntity ports:
//
//	public function testGetEntity(): void {
//	  $this->assertSame($this->entity, $this->entityAdapter->getEntity());
//	}
func EntityAdapterUnitTest_testGetEntity(t *testing.T) {
	s := &entityAdapterUnitTest
	assert.True(t, s.entityAdapter.Entity() == entity.EntityInterface(s.entity))
}

// EntityAdapterUnitTest_testSetValue ports:
//
//	public function testSetValue(): void {
//	  $this->entityAdapter->setValue(NULL);
//	  $this->assertNull($this->entityAdapter->getValue());
//	}
func EntityAdapterUnitTest_testSetValue(t *testing.T) {
	a := entityAdapterUnitTest.entityAdapter
	assert.NoError(t, a.SetValue(nil, true))
	assert.Nil(t, a.Value())
}

// EntityAdapterUnitTest_testGet ports:
//
//	public function testGet(): void {
//	  $this->assertInstanceOf('\Drupal\Core\Field\FieldItemListInterface', $this->entityAdapter->get('id'));
//	}
func EntityAdapterUnitTest_testGet(t *testing.T) {
	items, err := entityAdapterUnitTest.entityAdapter.Get("id")
	assert.NoError(t, err)
	_, ok := items.(field.FieldItemListInterface)
	assert.True(t, ok)
}

// EntityAdapterUnitTest_testGetInvalidField ports:
//
//	public function testGetInvalidField(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->entityAdapter->get('invalid');
//	}
func EntityAdapterUnitTest_testGetInvalidField(t *testing.T) {
	_, err := entityAdapterUnitTest.entityAdapter.Get("invalid")
	assert.ErrorIs(t, err, entity.ErrInvalidArgument)
}

// EntityAdapterUnitTest_testGetWithoutData ports:
//
//	public function testGetWithoutData(): void {
//	  $this->entityAdapter->setValue(NULL);
//	  $this->expectException(MissingDataException::class);
//	  $this->entityAdapter->get('id');
//	}
func EntityAdapterUnitTest_testGetWithoutData(t *testing.T) {
	a := entityAdapterUnitTest.entityAdapter
	assert.NoError(t, a.SetValue(nil, true))
	_, err := a.Get("id")
	assert.ErrorIs(t, err, typeddata.ErrMissingData)
}

// EntityAdapterUnitTest_testSet ports:
//
//	public function testSet(): void {
//	  $id_items = [['value' => $this->id + 1]];
//
//	  $this->fieldItemList->expects($this->once())
//	    ->method('setValue')
//	    ->with($id_items);
//
//	  $this->entityAdapter->set('id', $id_items);
//	}
func EntityAdapterUnitTest_testSet(t *testing.T) {
	s := &entityAdapterUnitTest
	idItems := phparray.List(phparray.Of("value", s.id+1))

	assert.NoError(t, s.entityAdapter.Set("id", idItems, true))

	// ->expects($this->once())->method('setValue')->with($id_items)
	assert.Equal(t, 1, len(s.fieldItemList.setValues))
	assert.True(t, phparray.LooseEqual(idItems, s.fieldItemList.setValues[0]))
}

// EntityAdapterUnitTest_testSetWithoutData ports:
//
//	public function testSetWithoutData(): void {
//	  $this->entityAdapter->setValue(NULL);
//	  $id_items = [['value' => $this->id + 1]];
//	  $this->expectException(MissingDataException::class);
//	  $this->entityAdapter->set('id', $id_items);
//	}
func EntityAdapterUnitTest_testSetWithoutData(t *testing.T) {
	s := &entityAdapterUnitTest
	assert.NoError(t, s.entityAdapter.SetValue(nil, true))
	idItems := phparray.List(phparray.Of("value", s.id+1))
	err := s.entityAdapter.Set("id", idItems, true)
	assert.ErrorIs(t, err, typeddata.ErrMissingData)
}

// EntityAdapterUnitTest_testGetProperties ports:
//
//	public function testGetProperties(): void {
//	  $fields = $this->entityAdapter->getProperties();
//	  $this->assertInstanceOf('Drupal\Core\Field\FieldItemListInterface', $fields['id']);
//	  $this->assertInstanceOf('Drupal\Core\Field\FieldItemListInterface', $fields['revision_id']);
//	}
func EntityAdapterUnitTest_testGetProperties(t *testing.T) {
	fields, err := entityAdapterUnitTest.entityAdapter.Properties(false)
	assert.NoError(t, err)
	_, ok := fields.Value("id").(field.FieldItemListInterface)
	assert.True(t, ok)
	_, ok = fields.Value("revision_id").(field.FieldItemListInterface)
	assert.True(t, ok)
}

// EntityAdapterUnitTest_testToArray ports:
//
//	public function testToArray(): void {
//	  $array = $this->entityAdapter->toArray();
//	  // Mock field objects return NULL values, so test keys only.
//	  $this->assertArrayHasKey('id', $array);
//	  $this->assertArrayHasKey('revision_id', $array);
//	  $this->assertCount(2, $array);
//	}
func EntityAdapterUnitTest_testToArray(t *testing.T) {
	array, err := entityAdapterUnitTest.entityAdapter.ToArray()
	assert.NoError(t, err)
	// Mock field objects return NULL values, so test keys only.
	assert.True(t, array.Has("id"))
	assert.True(t, array.Has("revision_id"))
	assert.Equal(t, 2, array.Len())
}

// EntityAdapterUnitTest_testToArrayWithoutData ports:
//
//	public function testToArrayWithoutData(): void {
//	  $this->entityAdapter->setValue(NULL);
//	  $this->expectException(MissingDataException::class);
//	  $this->entityAdapter->toArray();
//	}
func EntityAdapterUnitTest_testToArrayWithoutData(t *testing.T) {
	a := entityAdapterUnitTest.entityAdapter
	assert.NoError(t, a.SetValue(nil, true))
	_, err := a.ToArray()
	assert.ErrorIs(t, err, typeddata.ErrMissingData)
}

// EntityAdapterUnitTest_testIsEmpty ports:
//
//	public function testIsEmpty(): void {
//	  $this->assertFalse($this->entityAdapter->isEmpty());
//	  $this->entityAdapter->setValue(NULL);
//	  $this->assertTrue($this->entityAdapter->isEmpty());
//	}
func EntityAdapterUnitTest_testIsEmpty(t *testing.T) {
	a := entityAdapterUnitTest.entityAdapter
	assert.False(t, a.IsEmpty())
	assert.NoError(t, a.SetValue(nil, true))
	assert.True(t, a.IsEmpty())
}

// EntityAdapterUnitTest_testOnChange ports:
//
//	public function testOnChange(): void {
//	  $entity = $this->createMock('\Drupal\Core\Entity\ContentEntityInterface');
//	  $entity->expects($this->once())
//	    ->method('onChange')
//	    ->with('foo')
//	    ->willReturn(NULL);
//	  $this->entityAdapter->setValue($entity);
//	  $this->entityAdapter->onChange('foo');
//	}
func EntityAdapterUnitTest_testOnChange(t *testing.T) {
	a := entityAdapterUnitTest.entityAdapter
	e := &eauContentEntity{}
	assert.NoError(t, a.SetValue(e, true))
	a.OnChange("foo", true)
	// ->expects($this->once())->method('onChange')->with('foo')
	assert.Equal(t, []string{"foo"}, e.onChange)
}

// EntityAdapterUnitTest_testGetDataDefinition ports:
//
//	public function testGetDataDefinition(): void {
//	  $definition = $this->entityAdapter->getDataDefinition();
//	  $this->assertInstanceOf('\Drupal\Core\Entity\TypedData\EntityDataDefinitionInterface', $definition);
//	  $this->assertEquals($definition->getEntityTypeId(), $this->entityTypeId);
//	  $this->assertEquals($definition->getBundles(), [$this->bundle]);
//	}
func EntityAdapterUnitTest_testGetDataDefinition(t *testing.T) {
	s := &entityAdapterUnitTest
	definition, ok := s.entityAdapter.DataDefinition().(entity.EntityDataDefinitionInterface)
	assert.True(t, ok)
	assert.Equal(t, s.entityTypeID, definition.EntityTypeID())
	assert.Equal(t, []string{s.bundle}, definition.Bundles())
}

// EntityAdapterUnitTest_testGetString ports:
//
//	public function testGetString(): void {
//	  $entity = $this->createMock('\Drupal\Core\Entity\ContentEntityInterface');
//	  $entity->expects($this->once())
//	    ->method('label')
//	    ->willReturn('foo');
//	  $this->entityAdapter->setValue($entity);
//	  $this->assertEquals('foo', $this->entityAdapter->getString());
//	  $this->entityAdapter->setValue(NULL);
//	  $this->assertEquals('', $this->entityAdapter->getString());
//	}
func EntityAdapterUnitTest_testGetString(t *testing.T) {
	a := entityAdapterUnitTest.entityAdapter
	e := &eauContentEntity{label: "foo"}
	assert.NoError(t, a.SetValue(e, true))
	assert.Equal(t, "foo", a.String())
	// ->expects($this->once())->method('label')
	assert.Equal(t, 1, e.labelCalls)
	assert.NoError(t, a.SetValue(nil, true))
	assert.Equal(t, "", a.String())
}

// EntityAdapterUnitTest_testApplyDefaultValue ports:
//
//	public function testApplyDefaultValue(): void {
//	  // For each field on the entity the mock method has to be invoked once.
//	  $this->fieldItemList->expects($this->exactly(2))
//	    ->method('applyDefaultValue');
//	  $this->entityAdapter->applyDefaultValue();
//	}
func EntityAdapterUnitTest_testApplyDefaultValue(t *testing.T) {
	s := &entityAdapterUnitTest
	_, err := s.entityAdapter.ApplyDefaultValue(true)
	assert.NoError(t, err)
	// For each field on the entity the mock method has to be invoked once.
	assert.Equal(t, 2, s.fieldItemList.applyDefaultCalls)
}

// EntityAdapterUnitTest_testGetIterator ports:
//
//	public function testGetIterator(): void {
//	  // Content entity test.
//	  $iterator = $this->entityAdapter->getIterator();
//	  $fields = iterator_to_array($iterator);
//	  $this->assertArrayHasKey('id', $fields);
//	  $this->assertArrayHasKey('revision_id', $fields);
//	  $this->assertCount(2, $fields);
//
//	  $this->entityAdapter->setValue(NULL);
//	  $this->assertEquals(new \ArrayIterator([]), $this->entityAdapter->getIterator());
//	}
func EntityAdapterUnitTest_testGetIterator(t *testing.T) {
	a := entityAdapterUnitTest.entityAdapter
	// Content entity test.
	fields, err := a.Iterator()
	assert.NoError(t, err)
	assert.True(t, fields.Has("id"))
	assert.True(t, fields.Has("revision_id"))
	assert.Equal(t, 2, fields.Len())

	assert.NoError(t, a.SetValue(nil, true))
	empty, err := a.Iterator()
	assert.NoError(t, err)
	assert.Equal(t, 0, empty.Len())
}

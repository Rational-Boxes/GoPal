// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/ContentEntityBaseUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ContentEntityBaseUnitTest_setUp ports:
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
//	    ]);
//	  $this->entityType
//	    ->method('getKey')
//	    ->willReturnMap([
//	      ['default_langcode', 'default_langcode'],
//	      ['id', 'id'],
//	      ['langcode', 'langcode'],
//	      ['revision', 'revision_id'],
//	      ['uuid', 'uuid'],
//	    ]);
//
//	  $this->entityTypeManager = $this->createMock(EntityTypeManagerInterface::class);
//	  $this->entityTypeManager->expects($this->any())
//	    ->method('getDefinition')
//	    ->with($this->entityTypeId)
//	    ->willReturn($this->entityType);
//
//	  $this->entityFieldManager = $this->createMock(EntityFieldManagerInterface::class);
//
//	  $this->entityTypeBundleInfo = $this->createMock(EntityTypeBundleInfoInterface::class);
//
//	  $this->uuid = $this->createMock('\Drupal\Component\Uuid\UuidInterface');
//
//	  $this->typedDataManager = $this->createMock(TypedDataManagerInterface::class);
//	  $this->typedDataManager->expects($this->any())
//	    ->method('getDefinition')
//	    ->willReturn(['class' => '\Drupal\Core\Entity\Plugin\DataType\EntityAdapter']);
//
//	  $english = new Language(['id' => 'en']);
//	  $not_specified = new Language(['id' => LanguageInterface::LANGCODE_NOT_SPECIFIED, 'locked' => TRUE]);
//	  $this->languageManager = $this->createMock('\Drupal\Core\Language\LanguageManagerInterface');
//	  $this->languageManager->expects($this->any())
//	    ->method('getLanguages')
//	    ->willReturn([
//	      'en' => $english,
//	      LanguageInterface::LANGCODE_NOT_SPECIFIED => $not_specified,
//	    ]);
//	  $this->languageManager->expects($this->any())
//	    ->method('getLanguage')
//	    ->with('en')
//	    ->willReturn($english);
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
//	  $this->fieldTypePluginManager->expects($this->any())
//	    ->method('createFieldItemList')
//	    ->willReturn($this->createMock('Drupal\Core\Field\FieldItemListInterface'));
//
//	  $container = new ContainerBuilder();
//	  $container->set('entity_field.manager', $this->entityFieldManager);
//	  $container->set('entity_type.bundle.info', $this->entityTypeBundleInfo);
//	  $container->set('entity_type.manager', $this->entityTypeManager);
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
//
//	  $this->entityFieldManager->expects($this->any())
//	    ->method('getFieldDefinitions')
//	    ->with($this->entityTypeId, $this->bundle)
//	    ->willReturn($this->fieldDefinitions);
//
//	  $this->entity = $this->getMockBuilder(ContentEntityBaseMockableClass::class)
//	    ->setConstructorArgs([$values, $this->entityTypeId, $this->bundle])
//	    ->onlyMethods(['isNew'])
//	    ->getMock();
//	  $values['defaultLangcode'] = [LanguageInterface::LANGCODE_DEFAULT => LanguageInterface::LANGCODE_NOT_SPECIFIED];
//	  $this->entityUnd = $this->getMockBuilder(ContentEntityBaseMockableClass::class)
//	    ->setConstructorArgs([$values, $this->entityTypeId, $this->bundle])
//	    ->onlyMethods([])
//	    ->getMock();
//	}
func ContentEntityBaseUnitTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	s := &contentEntityBaseUnitTest
	*s = cebState{}
	s.id = 1
	values := phparray.Of(
		"id", s.id,
		"uuid", "3bb9ee60-bea5-4622-b89b-a63319d10b3a",
		"defaultLangcode", phparray.Of(language.LangcodeDefault, "en"),
	)
	s.entityTypeID = testkit.RandomMachineName(t, 8)
	s.bundle = testkit.RandomMachineName(t, 8)

	s.entityType = &cebEntityType{
		id:   s.entityTypeID,
		keys: phparray.Of("id", "id", "uuid", "uuid"),
		keyMap: map[string]string{
			"default_langcode": "default_langcode",
			"id":               "id",
			"langcode":         "langcode",
			"revision":         "revision_id",
			"uuid":             "uuid",
		},
	}

	s.entityTypeManager = &cebManager{id: s.entityTypeID, et: s.entityType}
	s.bundleInfo = &cebBundleInfo{bundles: map[string]*phparray.Array{}}

	english := language.New(language.Values{ID: "en"})
	notSpecified := language.New(language.Values{ID: language.LangcodeNotSpecified, Locked: true})
	s.languageManager = &cebLanguageManager{languages: []*language.Language{english, notSpecified}}

	s.fieldTypePluginManager = &cebFieldTypeManager{}

	// adapt: the container is the Services value; uuid is not used by the ported
	// ContentEntityBase methods.
	s.typedDataManager = &cebTypedDataManager{definition: phparray.Of("class", `\Drupal\Core\Entity\Plugin\DataType\EntityAdapter`)}
	s.fieldDefinitions = phparray.Of(
		"id", field.CreateBaseFieldDefinition(s.fieldTypePluginManager, "integer"),
		"revision_id", field.CreateBaseFieldDefinition(s.fieldTypePluginManager, "integer"),
	)
	s.entityFieldManager = &cebFieldManager{entityTypeID: s.entityTypeID, bundle: s.bundle, defs: s.fieldDefinitions}
	s.services = &entity.Services{
		EntityTypeManager: s.entityTypeManager,
		BundleInfo:        s.bundleInfo,
		LanguageManager:   s.languageManager,
		Extra: map[string]any{
			"entity_field.manager":            s.entityFieldManager,
			"plugin.manager.field.field_type": s.fieldTypePluginManager,
			"typed_data_manager":              s.typedDataManager,
		},
	}

	s.entity = newCebMockable(values, s.entityTypeID, s.bundle, true, s.services)
	values.Set("defaultLangcode", phparray.Of(language.LangcodeDefault, language.LangcodeNotSpecified))
	s.entityUnd = newCebMockable(values, s.entityTypeID, s.bundle, false, s.services)
}

// ContentEntityBaseUnitTest_testIsNewRevision ports:
//
//	public function testIsNewRevision(): void {
//	  // Set up the entity type so that on the first call there is no revision key
//	  // and on the second call there is one.
//	  $this->entityType->expects($this->exactly(4))
//	    ->method('hasKey')
//	    ->with('revision')
//	    ->willReturnOnConsecutiveCalls(FALSE, TRUE, TRUE, TRUE);
//
//	  $field_item_list = $this->getMockBuilder('\Drupal\Core\Field\FieldItemList')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $field_item = new StubFieldItemBase();
//
//	  $this->fieldTypePluginManager->expects($this->any())
//	    ->method('createFieldItemList')
//	    ->with($this->entity, 'revision_id', NULL)
//	    ->willReturn($field_item_list);
//
//	  $this->fieldDefinitions['revision_id']->getItemDefinition()->setClass(get_class($field_item));
//
//	  $this->assertFalse($this->entity->isNewRevision());
//	  $this->assertTrue($this->entity->isNewRevision());
//	  $this->entity->setNewRevision(TRUE);
//	  $this->assertTrue($this->entity->isNewRevision());
//	}
func ContentEntityBaseUnitTest_testIsNewRevision(t *testing.T) {
	s := &contentEntityBaseUnitTest
	// Set up the entity type so that on the first call there is no revision key
	// and on the second call there is one.
	answers := []bool{false, true, true, true}
	s.entityType.hasCalls = nil
	s.entityType.hasKey = func(key string) bool {
		n := len(s.entityType.hasCalls) - 1
		if key != "revision" || n >= len(answers) {
			return false
		}
		return answers[n]
	}

	fieldItemList := &cebItems{name: "revision_id"}
	s.fieldTypePluginManager.list = fieldItemList

	s.fieldDefinitions.Value("revision_id").(*field.BaseFieldDefinition).ItemDefinition().(typeddataSettable).SetClass(cebStubFieldItemBase)

	assert.False(t, s.entity.IsNewRevision())
	assert.True(t, s.entity.IsNewRevision())
	assert.NoError(t, s.entity.SetNewRevision(true))
	assert.True(t, s.entity.IsNewRevision())

	// ->expects($this->exactly(4))->method('hasKey')->with('revision')
	assert.Equal(t, []string{"revision", "revision", "revision", "revision"}, s.entityType.hasCalls)
	// createFieldItemList() ->with($this->entity, 'revision_id', NULL)
	for _, c := range s.fieldTypePluginManager.calls {
		assert.True(t, c.entity == field.FieldableEntity(s.entity))
		assert.Equal(t, "revision_id", c.fieldName)
		assert.Nil(t, c.values)
	}
}

// ContentEntityBaseUnitTest_testSetNewRevisionException ports:
//
//	public function testSetNewRevisionException(): void {
//	  $this->entityType->expects($this->once())
//	    ->method('hasKey')
//	    ->with('revision')
//	    ->willReturn(FALSE);
//	  $this->expectException('LogicException');
//	  $this->expectExceptionMessage('Entity type ' . $this->entityTypeId . ' does not support revisions.');
//	  $this->entity->setNewRevision();
//	}
func ContentEntityBaseUnitTest_testSetNewRevisionException(t *testing.T) {
	s := &contentEntityBaseUnitTest
	s.entityType.hasCalls = nil
	err := s.entity.SetNewRevision(true)
	assert.ErrorIs(t, err, entity.ErrLogic)
	assert.ErrorContains(t, err, "Entity type "+s.entityTypeID+" does not support revisions.")
	assert.Equal(t, []string{"revision"}, s.entityType.hasCalls)
}

// ContentEntityBaseUnitTest_testIsDefaultRevision ports:
//
//	public function testIsDefaultRevision(): void {
//	  // The default value is TRUE.
//	  $this->assertTrue($this->entity->isDefaultRevision());
//	  // Change the default revision, verify that the old value is returned.
//	  $this->assertTrue($this->entity->isDefaultRevision(FALSE));
//	  // The last call changed the return value for this call.
//	  $this->assertFalse($this->entity->isDefaultRevision());
//	  // The revision for a new entity should always be the default revision.
//	  $this->entity->isDefaultRevision(TRUE);
//	  $this->entity->expects($this->any())
//	    ->method('isNew')
//	    ->willReturn(TRUE);
//	  $this->entity->isDefaultRevision(FALSE);
//	  $this->assertTrue($this->entity->isDefaultRevision());
//	}
func ContentEntityBaseUnitTest_testIsDefaultRevision(t *testing.T) {
	s := &contentEntityBaseUnitTest
	// The default value is TRUE.
	assert.True(t, s.entity.IsDefaultRevision())
	// Change the default revision, verify that the old value is returned.
	assert.True(t, s.entity.IsDefaultRevision(false))
	// The last call changed the return value for this call.
	assert.False(t, s.entity.IsDefaultRevision())
	// The revision for a new entity should always be the default revision.
	s.entity.IsDefaultRevision(true)
	s.entity.isNew = true
	s.entity.IsDefaultRevision(false)
	assert.True(t, s.entity.IsDefaultRevision())
}

// ContentEntityBaseUnitTest_testGetRevisionId ports:
//
//	public function testGetRevisionId(): void {
//	  // The default getRevisionId() implementation returns NULL.
//	  $this->assertNull($this->entity->getRevisionId());
//	}
func ContentEntityBaseUnitTest_testGetRevisionId(t *testing.T) {
	// The default getRevisionId() implementation returns NULL.
	assert.Nil(t, contentEntityBaseUnitTest.entity.RevisionID())
}

// ContentEntityBaseUnitTest_testIsTranslatable ports:
//
//	public function testIsTranslatable(): void {
//	  $this->entityTypeBundleInfo->expects($this->any())
//	    ->method('getBundleInfo')
//	    ->with($this->entityTypeId)
//	    ->willReturn([
//	      $this->bundle => [
//	        'translatable' => TRUE,
//	      ],
//	    ]);
//	  $this->languageManager->expects($this->any())
//	    ->method('isMultilingual')
//	    ->willReturn(TRUE);
//	  $this->assertSame('en', $this->entity->language()->getId());
//	  $this->assertFalse($this->entity->language()->isLocked());
//	  $this->assertTrue($this->entity->isTranslatable());
//
//	  $this->assertSame(LanguageInterface::LANGCODE_NOT_SPECIFIED, $this->entityUnd->language()->getId());
//	  $this->assertTrue($this->entityUnd->language()->isLocked());
//	  $this->assertFalse($this->entityUnd->isTranslatable());
//	}
func ContentEntityBaseUnitTest_testIsTranslatable(t *testing.T) {
	s := &contentEntityBaseUnitTest
	s.bundleInfo.bundles[s.entityTypeID] = phparray.Of(s.bundle, phparray.Of("translatable", true))
	s.languageManager.multilingual = true
	assert.Same(t, "en", s.entity.Language().ID())
	assert.False(t, s.entity.Language().IsLocked())
	assert.True(t, s.entity.IsTranslatable(context.Background()))

	assert.Same(t, language.LangcodeNotSpecified, s.entityUnd.Language().ID())
	assert.True(t, s.entityUnd.Language().IsLocked())
	assert.False(t, s.entityUnd.IsTranslatable(context.Background()))
}

// ContentEntityBaseUnitTest_testIsTranslatableForMonolingual ports:
//
//	public function testIsTranslatableForMonolingual(): void {
//	  $this->languageManager->expects($this->any())
//	    ->method('isMultilingual')
//	    ->willReturn(FALSE);
//	  $this->assertFalse($this->entity->isTranslatable());
//	}
func ContentEntityBaseUnitTest_testIsTranslatableForMonolingual(t *testing.T) {
	s := &contentEntityBaseUnitTest
	s.languageManager.multilingual = false
	assert.False(t, s.entity.IsTranslatable(context.Background()))
}

// ContentEntityBaseUnitTest_testPreSaveRevision ports:
//
//	public function testPreSaveRevision(): void {
//	  // This method is internal, so check for errors on calling it only.
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//	  $record = new \stdClass();
//	  // Our mocked entity->preSaveRevision() returns NULL, so assert that.
//	  $this->assertNull($this->entity->preSaveRevision($storage, $record));
//	}
func ContentEntityBaseUnitTest_testPreSaveRevision(t *testing.T) {
	// This method is internal, so check for errors on calling it only.
	// adapt: the \stdClass record is any value.
	assert.NoError(t, contentEntityBaseUnitTest.entity.PreSaveRevision(context.Background(), nil, struct{}{}))
}

// ContentEntityBaseUnitTest_testTypedData ports:
//
//	#[DataProvider('providerTestTypedData')]
//	public function testTypedData(bool $bundle_typed_data_definition, bool $entity_type_typed_data_definition): void {
//	  $expected = EntityAdapter::class;
//
//	  $typedDataManager = $this->createMock(TypedDataManagerInterface::class);
//	  $typedDataManager->expects($this->once())
//	    ->method('getDefinition')
//	    ->willReturnMap([
//	      [
//	        "entity:{$this->entityTypeId}:{$this->bundle}", FALSE,
//	        $bundle_typed_data_definition ? ['class' => $expected] : NULL,
//	      ],
//	      [
//	        "entity:{$this->entityTypeId}", FALSE,
//	        $entity_type_typed_data_definition ? ['class' => $expected] : NULL,
//	      ],
//	      [
//	        'entity', TRUE,
//	        ['class' => $expected],
//	      ],
//	    ]);
//
//	  // Temporarily replace the appropriate services in the container.
//	  $container = \Drupal::getContainer();
//	  $container->set('typed_data_manager', $typedDataManager);
//	  \Drupal::setContainer($container);
//
//	  // Create a mock entity used to retrieve typed data.
//	  $entity = $this->getMockBuilder(ContentEntityBaseMockableClass::class)
//	    ->setConstructorArgs([[], $this->entityTypeId, $this->bundle])
//	    ->onlyMethods(['isNew'])
//	    ->getMock();
//
//	  // Assert that the returned data type is an instance of EntityAdapter.
//	  $this->assertInstanceOf($expected, $entity->getTypedData());
//	}
func ContentEntityBaseUnitTest_testTypedData(t *testing.T, a testkit.Args) {
	s := &contentEntityBaseUnitTest
	bundleTypedDataDefinition := a[0].(bool)
	entityTypeTypedDataDefinition := a[1].(bool)
	expected := entity.ClassEntityAdapter

	defOrNil := func(present bool) *phparray.Array {
		if present {
			return phparray.Of("class", expected)
		}
		return nil
	}
	typedDataManager := &cebTypedDataManager{definitions: map[string]*phparray.Array{
		"entity:" + s.entityTypeID + ":" + s.bundle: defOrNil(bundleTypedDataDefinition),
		"entity:" + s.entityTypeID:                  defOrNil(entityTypeTypedDataDefinition),
		"entity":                                    phparray.Of("class", expected),
	}}

	// Temporarily replace the appropriate services in the container.
	s.services.Extra["typed_data_manager"] = typedDataManager

	// Create a mock entity used to retrieve typed data.
	e := newCebMockable(phparray.New(), s.entityTypeID, s.bundle, true, s.services)

	// Assert that the returned data type is an instance of EntityAdapter.
	data, err := e.TypedData()
	assert.NoError(t, err)
	_, ok := data.(*entity.EntityAdapter)
	assert.True(t, ok)
	// ->expects($this->once())->method('getDefinition'): hasDefinition() is not mocked,
	// so only the generic "entity" definition is read.
	assert.Equal(t, []string{"entity"}, typedDataManager.definitionCalls)
}

// ContentEntityBaseUnitTest_testValidate ports:
//
//	public function testValidate(): void {
//	  $validator = $this->createMock(ValidatorInterface::class);
//	  /** @var \Symfony\Component\Validator\ConstraintViolationList $empty_violation_list */
//	  $empty_violation_list = new ConstraintViolationList();
//	  $non_empty_violation_list = clone $empty_violation_list;
//	  $violation = $this->createMock('\Symfony\Component\Validator\ConstraintViolationInterface');
//	  $non_empty_violation_list->add($violation);
//	  $validator->expects($this->exactly(2))
//	    ->method('validate')
//	    ->with($this->entity->getTypedData())
//	    ->willReturnOnConsecutiveCalls($empty_violation_list, $non_empty_violation_list);
//	  $this->typedDataManager->expects($this->exactly(2))
//	    ->method('getValidator')
//	    ->willReturn($validator);
//	  $this->assertCount(0, $this->entity->validate());
//	  $this->assertCount(1, $this->entity->validate());
//	}
func ContentEntityBaseUnitTest_testValidate(t *testing.T) {
	s := &contentEntityBaseUnitTest
	emptyViolationList := validation.NewConstraintViolationList()
	nonEmptyViolationList := emptyViolationList.Clone()
	violation := validation.NewConstraintViolation("", "", nil, nil, "", nil, nil, "", nil, nil)
	nonEmptyViolationList.Add(violation)
	validator := &cebValidator{returns: []*validation.ConstraintViolationList{emptyViolationList, nonEmptyViolationList}}
	s.typedDataManager.validator = validator

	list, err := s.entity.Validate()
	assert.NoError(t, err)
	assert.Equal(t, 0, list.Count())
	list, err = s.entity.Validate()
	assert.NoError(t, err)
	assert.Equal(t, 1, list.Count())

	// ->expects($this->exactly(2))->method('validate')->with($this->entity->getTypedData())
	data, err := s.entity.TypedData()
	assert.NoError(t, err)
	assert.Equal(t, 2, len(validator.values))
	for _, v := range validator.values {
		assert.True(t, v == any(data))
	}
	// ->expects($this->exactly(2))->method('getValidator')
	assert.Equal(t, 2, s.typedDataManager.validatorCalls)
}

// ContentEntityBaseUnitTest_testRequiredValidation ports:
//
//	public function testRequiredValidation(): void {
//	  $validator = $this->createMock(ValidatorInterface::class);
//	  /** @var \Symfony\Component\Validator\ConstraintViolationList $empty_violation_list */
//	  $empty_violation_list = new ConstraintViolationList();
//	  $validator->expects($this->once())
//	    ->method('validate')
//	    ->with($this->entity->getTypedData())
//	    ->willReturn($empty_violation_list);
//	  $this->typedDataManager->expects($this->any())
//	    ->method('getValidator')
//	    ->willReturn($validator);
//
//	  /** @var \Drupal\Core\Entity\EntityStorageInterface|\PHPUnit\Framework\MockObject\MockObject $storage */
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//	  $storage->expects($this->any())
//	    ->method('save')
//	    ->willReturnCallback(function (ContentEntityInterface $entity) use ($storage): void {
//	      $entity->preSave($storage);
//	    });
//
//	  $this->entityTypeManager->expects($this->any())
//	    ->method('getStorage')
//	    ->with($this->entityTypeId)
//	    ->willReturn($storage);
//
//	  // Check that entities can be saved normally when validation is not
//	  // required.
//	  $this->assertFalse($this->entity->isValidationRequired());
//	  $this->entity->save();
//
//	  // Make validation required and check that if the entity is validated, it
//	  // can be saved normally.
//	  $this->entity->setValidationRequired(TRUE);
//	  $this->assertTrue($this->entity->isValidationRequired());
//	  $this->entity->validate();
//	  $this->entity->save();
//
//	  // Check that the "validated" status is reset after saving the entity and
//	  // that trying to save a non-validated entity when validation is required
//	  // results in an exception.
//	  $this->assertTrue($this->entity->isValidationRequired());
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('Entity validation is required, but was skipped.');
//	  $this->entity->save();
//	}
func ContentEntityBaseUnitTest_testRequiredValidation(t *testing.T) {
	s := &contentEntityBaseUnitTest
	ctx := context.Background()
	emptyViolationList := validation.NewConstraintViolationList()
	validator := &cebValidator{returns: []*validation.ConstraintViolationList{emptyViolationList}}
	s.typedDataManager.validator = validator

	s.entityTypeManager.storage = &cebStorage{}

	// Check that entities can be saved normally when validation is not required.
	assert.False(t, s.entity.IsValidationRequired())
	_, err := s.entity.Save(ctx)
	assert.NoError(t, err)

	// Make validation required and check that if the entity is validated, it can be
	// saved normally.
	s.entity.SetValidationRequired(true)
	assert.True(t, s.entity.IsValidationRequired())
	_, err = s.entity.Validate()
	assert.NoError(t, err)
	_, err = s.entity.Save(ctx)
	assert.NoError(t, err)

	// Check that the "validated" status is reset after saving the entity and that trying
	// to save a non-validated entity when validation is required results in an exception.
	assert.True(t, s.entity.IsValidationRequired())
	_, err = s.entity.Save(ctx)
	assert.ErrorIs(t, err, entity.ErrLogic)
	assert.ErrorContains(t, err, "Entity validation is required, but was skipped.")

	// ->expects($this->once())->method('validate')->with($this->entity->getTypedData())
	data, _ := s.entity.TypedData()
	assert.Equal(t, 1, len(validator.values))
	assert.True(t, validator.values[0] == any(data))
}

// ContentEntityBaseUnitTest_testBundle ports:
//
//	public function testBundle(): void {
//	  $this->assertSame($this->bundle, $this->entity->bundle());
//	}
func ContentEntityBaseUnitTest_testBundle(t *testing.T) {
	s := &contentEntityBaseUnitTest
	assert.Same(t, s.bundle, s.entity.Bundle())
}

// ContentEntityBaseUnitTest_testAccess ports:
//
//	public function testAccess(): void {
//	  $access = $this->createMock('\Drupal\Core\Entity\EntityAccessControlHandlerInterface');
//	  $operation = $this->randomMachineName();
//	  $access->expects($this->exactly(2))
//	    ->method('access')
//	    ->with($this->entity, $operation)
//	    ->willReturnOnConsecutiveCalls(TRUE, AccessResult::allowed());
//	  $access->expects($this->exactly(2))
//	    ->method('createAccess')
//	    ->willReturnOnConsecutiveCalls(TRUE, AccessResult::allowed());
//	  $this->entityTypeManager->expects($this->exactly(4))
//	    ->method('getAccessControlHandler')
//	    ->willReturn($access);
//	  $this->assertTrue($this->entity->access($operation));
//	  $this->assertEquals(AccessResult::allowed(), $this->entity->access($operation, NULL, TRUE));
//	  $this->assertTrue($this->entity->access('create'));
//	  $this->assertEquals(AccessResult::allowed(), $this->entity->access('create', NULL, TRUE));
//	}
func ContentEntityBaseUnitTest_testAccess(t *testing.T) {
	s := &contentEntityBaseUnitTest
	accessHandler := &cebAccess{}
	operation := testkit.RandomMachineName(t, 8)
	s.entityTypeManager.access = accessHandler
	// adapt: Gopal's access() always returns the result object ($return_as_object is
	// TRUE); the boolean form is its isAllowed().
	r, err := s.entity.Access(context.Background(), operation, nil)
	assert.NoError(t, err)
	assert.True(t, r.IsAllowed())
	r, err = s.entity.Access(context.Background(), operation, nil)
	assert.NoError(t, err)
	assert.True(t, r.IsAllowed())
	r, err = s.entity.Access(context.Background(), "create", nil)
	assert.NoError(t, err)
	assert.True(t, r.IsAllowed())
	r, err = s.entity.Access(context.Background(), "create", nil)
	assert.NoError(t, err)
	assert.True(t, r.IsAllowed())

	assert.Equal(t, []string{operation, operation}, accessHandler.accessCalls)
	for _, e := range accessHandler.entities {
		assert.True(t, e == entity.EntityInterface(s.entity))
	}
	assert.Equal(t, 2, len(accessHandler.createCalls))
	assert.Equal(t, 4, s.entityTypeManager.accessCalls)
}

// ContentEntityBaseUnitTest_testGet ports:
//
//	#[DataProvider('providerGet')]
//	public function testGet($expected, $field_name, $active_langcode, $fields): void {
//	  // Mock ContentEntityBase.
//	  $mock_base = $this->getMockBuilder(ContentEntityBaseMockableClass::class)
//	    ->disableOriginalConstructor()
//	    ->onlyMethods(['getTranslatedField'])
//	    ->getMock();
//
//	  // Set up expectations for getTranslatedField() method. In get(),
//	  // getTranslatedField() is only called if the field name and language code
//	  // are not present as keys in the fields array.
//	  if (isset($fields[$field_name][$active_langcode])) {
//	    $mock_base->expects($this->never())
//	      ->method('getTranslatedField');
//	  }
//	  else {
//	    $mock_base->expects($this->once())
//	      ->method('getTranslatedField')
//	      ->with(
//	        $this->equalTo($field_name),
//	        $this->equalTo($active_langcode)
//	      )
//	      ->willReturn($expected);
//	  }
//
//	  // Poke in activeLangcode.
//	  $ref_langcode = new \ReflectionProperty($mock_base, 'activeLangcode');
//	  $ref_langcode->setValue($mock_base, $active_langcode);
//
//	  // Poke in fields.
//	  $ref_fields = new \ReflectionProperty($mock_base, 'fields');
//	  $ref_fields->setValue($mock_base, $fields);
//
//	  // Exercise get().
//	  $this->assertEquals($expected, $mock_base->get($field_name));
//	}
func ContentEntityBaseUnitTest_testGet(t *testing.T, a testkit.Args) {
	expected, fieldName, activeLangcode := a.Str(0), a.Str(1), a.Str(2)
	fields := testkit.ToArray(a.Get(3, nil))

	// Mock ContentEntityBase.
	mockBase := newCebUnconstructed()

	// In get(), getTranslatedField() is only called if the field name and language
	// code are not present as keys in the fields array.
	expectedItems := &cebItems{name: expected}
	mockBase.translatedField = func(name, langcode string) (field.FieldItemListInterface, error) {
		assert.Equal(t, fieldName, name)
		assert.Equal(t, activeLangcode, langcode)
		return expectedItems, nil
	}

	// Poke in activeLangcode.
	mockBase.PokeActiveLangcode(activeLangcode)

	// Poke in fields: string values stand for the item lists.
	poked := map[string]map[string]field.FieldItemListInterface{}
	isset := false
	for name, byLang := range fields.All() {
		ba, ok := byLang.(*phparray.Array)
		if !ok {
			// adapt: a field whose value is not an array has no item list per langcode.
			continue
		}
		poked[phparray.ScalarString(name)] = map[string]field.FieldItemListInterface{}
		for lc, v := range ba.All() {
			items := &cebItems{name: phparray.ScalarString(v)}
			poked[phparray.ScalarString(name)][phparray.ScalarString(lc)] = items
			if phparray.ScalarString(name) == fieldName && phparray.ScalarString(lc) == activeLangcode {
				isset = true
			}
		}
	}
	mockBase.PokeFields(poked)

	// Exercise get().
	got, err := mockBase.Get(fieldName)
	assert.NoError(t, err)
	if assert.True(t, got != nil) {
		assert.Equal(t, expected, got.(*cebItems).name)
	}
	if isset {
		assert.Equal(t, 0, mockBase.calls["getTranslatedField"])
	} else {
		assert.Equal(t, 1, mockBase.calls["getTranslatedField"])
	}
}

// ContentEntityBaseUnitTest_testGetFields ports:
//
//	#[DataProvider('providerGetFields')]
//	public function testGetFields($expected, $include_computed, $is_computed, $field_definitions): void {
//	  // Mock ContentEntityBase.
//	  $mock_base = $this->getMockBuilder(ContentEntityBaseMockableClass::class)
//	    ->disableOriginalConstructor()
//	    ->onlyMethods(['getFieldDefinitions', 'get'])
//	    ->getMock();
//
//	  // Mock field definition objects for each element of $field_definitions.
//	  $mocked_field_definitions = [];
//	  foreach ($field_definitions as $name) {
//	    $mock_definition = $this->createMock('Drupal\Core\Field\FieldDefinitionInterface');
//	    // Set expectations for isComputed(). isComputed() gets called whenever
//	    // $include_computed is FALSE, but not otherwise. It returns the value of
//	    // $is_computed.
//	    $mock_definition->expects($this->exactly(
//	      $include_computed ? 0 : 1
//	      ))
//	      ->method('isComputed')
//	      ->willReturn($is_computed);
//	    $mocked_field_definitions[$name] = $mock_definition;
//	  }
//
//	  // Set up expectations for getFieldDefinitions().
//	  $mock_base->expects($this->once())
//	    ->method('getFieldDefinitions')
//	    ->willReturn($mocked_field_definitions);
//
//	  // How many time will we call get()? Since we are rigging all defined fields
//	  // to be computed based on $is_computed, then if $include_computed is FALSE,
//	  // get() will never be called.
//	  $get_count = 0;
//	  if ($include_computed) {
//	    $get_count = count($field_definitions);
//	  }
//
//	  // Set up expectations for get(). It simply returns the name passed in.
//	  $mock_base->expects($this->exactly($get_count))
//	    ->method('get')
//	    ->willReturnArgument(0);
//
//	  // Exercise getFields().
//	  $this->assertEquals(
//	    $expected,
//	    $mock_base->getFields($include_computed)
//	  );
//	}
func ContentEntityBaseUnitTest_testGetFields(t *testing.T, a testkit.Args) {
	expected := testkit.ToArray(a.Get(0, nil))
	includeComputed, isComputed := a.Bool(1), a.Bool(2)
	fieldDefinitions := a.Strings(3)

	// Mock ContentEntityBase.
	mockBase := newCebUnconstructed()

	// Mock field definition objects for each element of $field_definitions.
	mocked := phparray.New()
	var definitions []*cebFieldDefinition
	for _, name := range fieldDefinitions {
		d := &cebFieldDefinition{computed: isComputed}
		definitions = append(definitions, d)
		mocked.Set(name, d)
	}

	mockBase.fieldDefinitions = func() *phparray.Array { return mocked }

	// get() simply returns the name passed in.
	getCount := 0
	if includeComputed {
		getCount = len(fieldDefinitions)
	}
	mockBase.get = func(name string) (field.FieldItemListInterface, error) {
		return &cebItems{name: name}, nil
	}

	got, err := mockBase.Fields(includeComputed)
	assert.NoError(t, err)
	names := phparray.New()
	for k, v := range got.All() {
		names.Set(k, v.(*cebItems).name)
	}
	assert.Equal(t, expected, names)

	for _, d := range definitions {
		want := 1
		if includeComputed {
			want = 0
		}
		assert.Equal(t, want, d.computedCalls)
	}
	assert.Equal(t, 1, mockBase.calls["getFieldDefinitions"])
	assert.Equal(t, getCount, mockBase.calls["get"])
}

// ContentEntityBaseUnitTest_testSet ports:
//
//	public function testSet(): void {
//	  // Exercise set(), check if it returns $this.
//	  $this->assertSame(
//	    $this->entity,
//	    $this->entity->set('id', 0)
//	  );
//	}
func ContentEntityBaseUnitTest_testSet(t *testing.T) {
	s := &contentEntityBaseUnitTest
	// Exercise set(), check if it returns $this.
	got, err := s.entity.Set("id", int64(0), true)
	assert.NoError(t, err)
	assert.True(t, got == entity.ContentEntityInterface(s.entity))
}

// contentEntityBaseUnitTest holds the state setUp() builds.
var contentEntityBaseUnitTest cebState

type cebState struct {
	entity                 *cebMockable
	entityUnd              *cebMockable
	entityTypeID           string
	bundle                 string
	entityType             *cebEntityType
	entityTypeManager      *cebManager
	entityFieldManager     *cebFieldManager
	bundleInfo             *cebBundleInfo
	languageManager        *cebLanguageManager
	fieldTypePluginManager *cebFieldTypeManager
	services               *entity.Services
	id                     int64
	fieldDefinitions       *phparray.Array
	typedDataManager       *cebTypedDataManager
}

// cebStubFieldItemBase is Drupal\Tests\Core\Entity\StubFieldItemBase, a FieldItemBase
// with no properties and an empty schema.
const cebStubFieldItemBase = `Drupal\Tests\Core\Entity\StubFieldItemBase`

type typeddataSettable interface {
	SetClass(class string) typeddataDefinition
}

func init() {
	field.RegisterClass(field.Class{
		Name:                cebStubFieldItemBase,
		Parent:              field.ClassFieldItemBase,
		PropertyDefinitions: func(field.FieldStorageDefinitionInterface) *phparray.Array { return phparray.New() },
		Schema:              func(field.FieldStorageDefinitionInterface) *phparray.Array { return phparray.New() },
	})
}

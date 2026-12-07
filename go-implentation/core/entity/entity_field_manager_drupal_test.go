// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/EntityFieldManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// EntityFieldManagerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->container = $this->prophesize(ContainerInterface::class);
//	  \Drupal::setContainer($this->container->reveal());
//
//	  $this->typedDataManager = $this->prophesize(TypedDataManagerInterface::class);
//	  $this->typedDataManager->getDefinition('field_item:boolean')->willReturn([
//	    'class' => BooleanItem::class,
//	  ]);
//	  $this->container->get('typed_data_manager')->willReturn($this->typedDataManager->reveal());
//
//	  $this->moduleHandler = $this->prophesize(ModuleHandlerInterface::class);
//	  $this->moduleHandler->alter('entity_base_field_info', Argument::type('array'), Argument::any())->willReturn(NULL);
//	  $this->moduleHandler->alter('entity_bundle_field_info', Argument::type('array'), Argument::any(), Argument::type('string'))->willReturn(NULL);
//
//	  $this->cacheBackend = $this->prophesize(CacheBackendInterface::class);
//	  $this->cacheTagsInvalidator = $this->prophesize(CacheTagsInvalidatorInterface::class);
//
//	  $language = new Language(['id' => 'en']);
//	  $this->languageManager = $this->prophesize(LanguageManagerInterface::class);
//	  $this->languageManager->getCurrentLanguage()->willReturn($language);
//	  $this->languageManager->getLanguages()->willReturn(['en' => (object) ['id' => 'en']]);
//
//	  $this->keyValueFactory = $this->prophesize(KeyValueFactoryInterface::class);
//
//	  $this->entityTypeManager = $this->prophesize(EntityTypeManagerInterface::class);
//	  $this->entityTypeRepository = $this->prophesize(EntityTypeRepositoryInterface::class);
//	  $this->entityTypeBundleInfo = $this->prophesize(EntityTypeBundleInfoInterface::class);
//	  $this->entityDisplayRepository = $this->prophesize(EntityDisplayRepositoryInterface::class);
//	  $this->entityLastInstalledSchemaRepository = $this->prophesize(EntityLastInstalledSchemaRepositoryInterface::class);
//
//	  $this->entityFieldManager = new TestEntityFieldManager($this->entityTypeManager->reveal(), $this->entityTypeBundleInfo->reveal(), $this->entityDisplayRepository->reveal(), $this->typedDataManager->reveal(), $this->languageManager->reveal(), $this->keyValueFactory->reveal(), $this->moduleHandler->reveal(), $this->cacheBackend->reveal(), $this->entityLastInstalledSchemaRepository->reveal());
//	}
func EntityFieldManagerTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	s := &entityFieldManagerTest
	*s = efmState{}
	s.typedDataManager = &efmTypedDataManager{defs: map[string]*phparray.Array{
		"field_item:boolean": phparray.Of("class", field.ClassBooleanItem),
	}}
	// The alter() prophecies return NULL; the double records every call.
	s.moduleHandler = &efmModuleHandler{invokeAllWith: map[string]func(func(hookListener, string) error) error{}, invokeAll: map[string]*phparray.Array{}}
	s.cacheBackend = newEfmCache()
	s.invalidator = &efmInvalidator{}
	s.languageManager = &efmLanguageManager{current: language.New(language.Values{ID: "en"})}
	s.entityTypeManager = &efmEntityTypeManager{defs: map[string]entity.EntityTypeInterface{}, storages: map[string]entity.StorageInterface{}}
	s.bundleInfo = &efmBundleInfo{bundles: map[string]*phparray.Array{}, calls: map[string]int{}}
	// adapt: the \Drupal container is the Services value (cache_tags.invalidator);
	// plugin.manager.field.field_type is handed to the manager by
	// setUpEntityWithFieldDefinition().
	s.services = &entity.Services{}
	s.entityFieldManager = entity.NewEntityFieldManager(entity.EntityFieldManagerDeps{
		EntityTypeManager: s.entityTypeManager,
		BundleInfo:        s.bundleInfo,
		TypedDataManager:  s.typedDataManager,
		LanguageManager:   s.languageManager,
		ModuleHandler:     s.moduleHandler,
		CacheBackend:      s.cacheBackend,
		Services:          s.services,
	})
}

// EntityFieldManagerTest_testGetBaseFieldDefinitions ports:
//
//	public function testGetBaseFieldDefinitions(): void {
//	  $field_definition = $this->setUpEntityWithFieldDefinition();
//
//	  $expected = ['id' => $field_definition];
//	  $this->assertSame($expected, $this->entityFieldManager->getBaseFieldDefinitions('test_entity_type'));
//	}
func EntityFieldManagerTest_testGetBaseFieldDefinitions(t *testing.T) {
	fieldDefinition := efmSetUpEntityWithFieldDefinition(false, "id", nil)

	expected := phparray.Of("id", fieldDefinition)
	got, err := entityFieldManagerTest.entityFieldManager.BaseFieldDefinitions(context.Background(), "test_entity_type")
	assert.NoError(t, err)
	assert.Same(t, expected, got)
}

// EntityFieldManagerTest_testGetFieldDefinitions ports:
//
//	public function testGetFieldDefinitions(): void {
//	  $this->entityTypeBundleInfo->getBundleInfo('test_entity_type')->willReturn([
//	    'test_entity_bundle' => 'test_entity_bundle',
//	    'test_entity_bundle_class' => 'test_entity_bundle_class',
//	    'some_other_bundle' => 'some_other_bundle',
//	  ])->shouldBeCalled();
//	  $field_definition = $this->setUpEntityWithFieldDefinition();
//
//	  $bundle_field_definition = $this->prophesize()
//	    ->willImplement(FieldDefinitionInterface::class)
//	    ->willImplement(FieldStorageDefinitionInterface::class);
//
//	  // Define bundle fields to be stored on the default Entity class.
//	  $bundle_fields = [
//	    'the_entity_id' => [
//	      'test_entity_bundle' => [
//	        'id_bundle' => $bundle_field_definition->reveal(),
//	      ],
//	      'test_entity_bundle_class' => [
//	        'some_extra_field' => $bundle_field_definition->reveal(),
//	      ],
//	    ],
//	  ];
//
//	  // Define bundle fields to be stored on the bundle class.
//	  $bundle_class_fields = [
//	    'the_entity_id' => [
//	      'test_entity_bundle_class' => [
//	        'id_bundle_class' => $bundle_field_definition->reveal(),
//	      ],
//	    ],
//	  ];
//
//	  EntityTypeManagerTestEntity::$bundleFieldDefinitions = $bundle_fields;
//	  EntityTypeManagerTestEntityBundle::$bundleClassFieldDefinitions = $bundle_class_fields;
//
//	  // Test that only base fields are retrieved.
//	  $expected = ['id' => $field_definition];
//	  $this->assertSame($expected, $this->entityFieldManager->getFieldDefinitions('test_entity_type', 'some_other_bundle'));
//
//	  // Test that base fields and bundle fields from the default entity class are
//	  // retrieved.
//	  $expected = [
//	    'id' => $field_definition,
//	    'id_bundle' => $bundle_fields['the_entity_id']['test_entity_bundle']['id_bundle'],
//	  ];
//	  $this->assertSame($expected, $this->entityFieldManager->getFieldDefinitions('test_entity_type', 'test_entity_bundle'));
//
//	  // Test that base fields and bundle fields from the bundle class and
//	  // entity class are retrieved.
//	  $expected = [
//	    'id' => $field_definition,
//	    'some_extra_field' => $bundle_fields['the_entity_id']['test_entity_bundle_class']['some_extra_field'],
//	    'id_bundle_class' => $bundle_class_fields['the_entity_id']['test_entity_bundle_class']['id_bundle_class'],
//	  ];
//	  $this->assertSame($expected, $this->entityFieldManager->getFieldDefinitions('test_entity_type', 'test_entity_bundle_class'));
//	}
func EntityFieldManagerTest_testGetFieldDefinitions(t *testing.T) {
	s := &entityFieldManagerTest
	s.bundleInfo.bundles["test_entity_type"] = phparray.Of(
		"test_entity_bundle", "test_entity_bundle",
		"test_entity_bundle_class", "test_entity_bundle_class",
		"some_other_bundle", "some_other_bundle",
	)
	fieldDefinition := efmSetUpEntityWithFieldDefinition(false, "id", nil)

	bundleFieldDefinition := &efmFieldDefinition{name: "bundle"}

	// Define bundle fields to be stored on the default Entity class.
	bundleFields := phparray.Of("the_entity_id", phparray.Of(
		"test_entity_bundle", phparray.Of("id_bundle", bundleFieldDefinition),
		"test_entity_bundle_class", phparray.Of("some_extra_field", bundleFieldDefinition),
	))

	// Define bundle fields to be stored on the bundle class.
	bundleClassFields := phparray.Of("the_entity_id", phparray.Of(
		"test_entity_bundle_class", phparray.Of("id_bundle_class", bundleFieldDefinition),
	))

	efmTestEntityStatics.bundleFieldDefinitions = bundleFields
	efmTestEntityStatics.bundleClassFieldDefinitions = bundleClassFields

	// Test that only base fields are retrieved.
	expected := phparray.Of("id", fieldDefinition)
	got, err := s.entityFieldManager.FieldDefinitions(context.Background(), "test_entity_type", "some_other_bundle")
	assert.NoError(t, err)
	assert.Same(t, expected, got)

	// Test that base fields and bundle fields from the default entity class are
	// retrieved.
	expected = phparray.Of("id", fieldDefinition, "id_bundle", bundleFieldDefinition)
	got, err = s.entityFieldManager.FieldDefinitions(context.Background(), "test_entity_type", "test_entity_bundle")
	assert.NoError(t, err)
	assert.Same(t, expected, got)

	// Test that base fields and bundle fields from the bundle class and
	// entity class are retrieved.
	expected = phparray.Of("id", fieldDefinition, "some_extra_field", bundleFieldDefinition, "id_bundle_class", bundleFieldDefinition)
	got, err = s.entityFieldManager.FieldDefinitions(context.Background(), "test_entity_type", "test_entity_bundle_class")
	assert.NoError(t, err)
	assert.Same(t, expected, got)

	// ->shouldBeCalled()
	assert.True(t, s.bundleInfo.calls["test_entity_type"] > 0)
}

// EntityFieldManagerTest_testGetFieldStorageDefinitions ports:
//
//	public function testGetFieldStorageDefinitions(): void {
//	  $field_definition = $this->setUpEntityWithFieldDefinition(TRUE);
//	  $field_storage_definition = $this->prophesize(FieldStorageDefinitionInterface::class);
//	  $field_storage_definition->getName()->willReturn('field_storage');
//
//	  $base_field_definition = $this->prophesize(BaseFieldDefinition::class);
//	  $base_field_definition->setProvider('example_module')->shouldBeCalled();
//	  $base_field_definition->setName('base_field')->shouldBeCalled();
//	  $base_field_definition->setTargetEntityTypeId('test_entity_type')->shouldBeCalled();
//
//	  $definitions = [
//	    'base_field' => $base_field_definition->reveal(),
//	    'field_storage' => $field_storage_definition->reveal(),
//	  ];
//
//	  $this->moduleHandler->invokeAllWith('entity_base_field_info', Argument::any());
//	  $this->moduleHandler->invokeAllWith('entity_field_storage_info', Argument::any())
//	    ->will(function ($arguments) use ($definitions): void {
//	      [, $callback] = $arguments;
//	      $callback(
//	        function () use ($definitions) {
//	          return $definitions;
//	        },
//	        'example_module',
//	      );
//	    });
//	  $this->moduleHandler->alter('entity_field_storage_info', $definitions, $this->entityType)->willReturn(NULL);
//
//	  $expected = [
//	    'id' => $field_definition,
//	    'base_field' => $base_field_definition->reveal(),
//	    'field_storage' => $field_storage_definition->reveal(),
//	  ];
//	  $this->assertSame($expected, $this->entityFieldManager->getFieldStorageDefinitions('test_entity_type'));
//	}
func EntityFieldManagerTest_testGetFieldStorageDefinitions(t *testing.T) {
	s := &entityFieldManagerTest
	fieldDefinition := efmSetUpEntityWithFieldDefinition(true, "id", nil)
	fieldStorageDefinition := &efmStorageDefinition{name: "field_storage"}

	baseFieldDefinition := newEfmBaseFieldDefinition()

	definitions := phparray.Of("base_field", baseFieldDefinition, "field_storage", fieldStorageDefinition)

	s.moduleHandler.invokeAllWith["entity_base_field_info"] = func(func(hookListener, string) error) error { return nil }
	s.moduleHandler.invokeAllWith["entity_field_storage_info"] = efmReturning(definitions, "example_module")

	expected := phparray.Of("id", fieldDefinition, "base_field", baseFieldDefinition, "field_storage", fieldStorageDefinition)
	got, err := s.entityFieldManager.FieldStorageDefinitions(context.Background(), "test_entity_type")
	assert.NoError(t, err)
	assert.Same(t, expected, got)

	assert.True(t, baseFieldDefinition.count("setProvider(example_module)") > 0)
	assert.True(t, baseFieldDefinition.count("setName(base_field)") > 0)
	assert.True(t, baseFieldDefinition.count("setTargetEntityTypeId(test_entity_type)") > 0)
}

// EntityFieldManagerTest_testGetBaseFieldDefinitionsTranslatableEntityTypeDefaultLangcode ports:
//
//	#[DataProvider('providerTestGetBaseFieldDefinitionsTranslatableEntityTypeDefaultLangcode')]
//	public function testGetBaseFieldDefinitionsTranslatableEntityTypeDefaultLangcode($default_langcode_key): void {
//	  $this->setUpEntityWithFieldDefinition(FALSE, 'id', [
//	    'langcode' => 'langcode',
//	    'default_langcode' => $default_langcode_key,
//	  ]);
//
//	  $field_definition = $this->prophesize()->willImplement(FieldDefinitionInterface::class)->willImplement(FieldStorageDefinitionInterface::class);
//	  $field_definition->isTranslatable()->willReturn(TRUE);
//
//	  $entity_class = EntityTypeManagerTestEntity::class;
//	  $entity_class::$baseFieldDefinitions += ['langcode' => $field_definition];
//
//	  $this->entityType->isTranslatable()->willReturn(TRUE);
//
//	  $definitions = $this->entityFieldManager->getBaseFieldDefinitions('test_entity_type');
//
//	  $this->assertTrue(isset($definitions[$default_langcode_key]));
//	}
func EntityFieldManagerTest_testGetBaseFieldDefinitionsTranslatableEntityTypeDefaultLangcode(t *testing.T, a testkit.Args) {
	s := &entityFieldManagerTest
	defaultLangcodeKey := a.Str(0)
	efmSetUpEntityWithFieldDefinition(false, "id", phparray.Of(
		"langcode", "langcode",
		"default_langcode", defaultLangcodeKey,
	))

	fieldDefinition := &efmFieldDefinition{name: "langcode", translatable: true}

	if !efmTestEntityStatics.baseFieldDefinitions.Has("langcode") {
		efmTestEntityStatics.baseFieldDefinitions.Set("langcode", fieldDefinition)
	}

	s.entityType.translatable = true

	definitions, err := s.entityFieldManager.BaseFieldDefinitions(context.Background(), "test_entity_type")
	assert.NoError(t, err)

	assert.True(t, definitions != nil && definitions.Value(defaultLangcodeKey) != nil)
}

// EntityFieldManagerTest_testGetBaseFieldDefinitionsTranslatableEntityTypeLangcode ports:
//
//	#[DataProvider('providerTestGetBaseFieldDefinitionsTranslatableEntityTypeLangcode')]
//	public function testGetBaseFieldDefinitionsTranslatableEntityTypeLangcode($provide_key, $provide_field, $translatable): void {
//	  $keys = $provide_key ? ['langcode' => 'langcode'] : [];
//	  $this->setUpEntityWithFieldDefinition(FALSE, 'id', $keys);
//
//	  if ($provide_field) {
//	    $field_definition = $this->prophesize()->willImplement(FieldDefinitionInterface::class)->willImplement(FieldStorageDefinitionInterface::class);
//	    $field_definition->isTranslatable()->willReturn($translatable);
//	    if (!$translatable) {
//	      $field_definition->setTranslatable(!$translatable)->shouldBeCalled();
//	    }
//
//	    $entity_class = EntityTypeManagerTestEntity::class;
//	    $entity_class::$baseFieldDefinitions += ['langcode' => $field_definition->reveal()];
//	  }
//
//	  $this->entityType->isTranslatable()->willReturn(TRUE);
//	  $this->entityType->getLabel()->willReturn('Test');
//
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('The Test entity type cannot be translatable as it does not define a translatable "langcode" field.');
//	  $this->entityFieldManager->getBaseFieldDefinitions('test_entity_type');
//	}
func EntityFieldManagerTest_testGetBaseFieldDefinitionsTranslatableEntityTypeLangcode(t *testing.T, a testkit.Args) {
	s := &entityFieldManagerTest
	provideKey, provideField, translatable := a.Bool(0), a.Bool(1), a.Bool(2)
	keys := phparray.New()
	if provideKey {
		keys = phparray.Of("langcode", "langcode")
	}
	efmSetUpEntityWithFieldDefinition(false, "id", keys)

	var fieldDefinition *efmFieldDefinition
	if provideField {
		fieldDefinition = &efmFieldDefinition{name: "langcode", translatable: translatable}
		if !efmTestEntityStatics.baseFieldDefinitions.Has("langcode") {
			efmTestEntityStatics.baseFieldDefinitions.Set("langcode", fieldDefinition)
		}
	}

	s.entityType.translatable = true
	s.entityType.label = "Test"

	_, err := s.entityFieldManager.BaseFieldDefinitions(context.Background(), "test_entity_type")
	assert.ErrorIs(t, err, entity.ErrLogic)
	assert.ErrorContains(t, err, `The Test entity type cannot be translatable as it does not define a translatable "langcode" field.`)

	if provideField && !translatable {
		// $field_definition->setTranslatable(!$translatable)->shouldBeCalled();
		assert.Equal(t, []bool{!translatable}, fieldDefinition.setTranslatable)
	}
}

// EntityFieldManagerTest_testGetBaseFieldDefinitionsWithCaching ports:
//
//	public function testGetBaseFieldDefinitionsWithCaching(): void {
//	  $field_definition = $this->setUpEntityWithFieldDefinition();
//
//	  $expected = ['id' => $field_definition];
//
//	  $cacheBackend = $this->cacheBackend;
//	  $this->cacheBackend->get('entity_base_field_definitions:test_entity_type:en')
//	    ->willReturn(FALSE)
//	    ->shouldBeCalled();
//	  $this->cacheBackend->set('entity_base_field_definitions:test_entity_type:en', Argument::any(), Cache::PERMANENT, [
//	    'entity_types',
//	    'entity_field_info',
//	  ])
//	    ->will(function (array $args) use ($cacheBackend): void {
//	      $data = (object) ['data' => $args[1]];
//	      $cacheBackend->get('entity_base_field_definitions:test_entity_type:en')
//	        ->willReturn($data)
//	        ->shouldBeCalled();
//	    })
//	    ->shouldBeCalled();
//
//	  $this->assertSame($expected, $this->entityFieldManager->getBaseFieldDefinitions('test_entity_type'));
//	  $this->entityFieldManager->testClearEntityFieldInfo();
//	  $this->assertSame($expected, $this->entityFieldManager->getBaseFieldDefinitions('test_entity_type'));
//	}
func EntityFieldManagerTest_testGetBaseFieldDefinitionsWithCaching(t *testing.T) {
	s := &entityFieldManagerTest
	fieldDefinition := efmSetUpEntityWithFieldDefinition(false, "id", nil)

	expected := phparray.Of("id", fieldDefinition)

	const cid = "entity_base_field_definitions:test_entity_type:en"
	s.cacheBackend.get[cid] = func() *cache.Item { return nil }
	s.cacheBackend.onSet[cid] = func(data any) {
		s.cacheBackend.get[cid] = efmData(data)
	}

	got, err := s.entityFieldManager.BaseFieldDefinitions(context.Background(), "test_entity_type")
	assert.NoError(t, err)
	assert.Same(t, expected, got)
	s.entityFieldManager.ClearStaticDefinitions()
	got, err = s.entityFieldManager.BaseFieldDefinitions(context.Background(), "test_entity_type")
	assert.NoError(t, err)
	assert.Same(t, expected, got)

	// The get() and set() prophecies ->shouldBeCalled().
	assert.Equal(t, 2, s.cacheBackend.gets[cid])
	assert.Equal(t, 1, len(s.cacheBackend.sets))
	if len(s.cacheBackend.sets) == 1 {
		set := s.cacheBackend.sets[0]
		assert.Equal(t, cid, set.CID)
		assert.Equal(t, int64(cache.Permanent), set.Expire)
		assert.Equal(t, []string{"entity_types", "entity_field_info"}, set.Tags)
	}
}

// EntityFieldManagerTest_testGetFieldDefinitionsWithCaching ports:
//
//	public function testGetFieldDefinitionsWithCaching(): void {
//	  $this->entityTypeBundleInfo->getBundleInfo('test_entity_type')->willReturn([
//	    'test_bundle' => 'test_bundle',
//	  ])->shouldBeCalled();
//	  $field_definition = $this->setUpEntityWithFieldDefinition(FALSE, 'id');
//
//	  $expected = ['id' => $field_definition];
//
//	  $this->cacheBackend->get('entity_base_field_definitions:test_entity_type:en')
//	    ->willReturn((object) ['data' => $expected])
//	    ->shouldBeCalledTimes(2);
//	  $this->cacheBackend->get('entity_bundle_field_definitions:test_entity_type:test_bundle:en')
//	    ->willReturn(FALSE)
//	    ->shouldBeCalledTimes(2);
//	  $this->cacheBackend->setMultiple([
//	    'entity_bundle_field_definitions:test_entity_type:test_bundle:en' => [
//	      'data' => [],
//	      'tags' => [
//	        'entity_types',
//	        'entity_field_info',
//	      ],
//	    ],
//	  ])->shouldBeCalledTimes(2);
//
//	  $this->assertSame($expected, $this->entityFieldManager->getFieldDefinitions('test_entity_type', 'test_bundle'));
//	  $this->entityFieldManager->testClearEntityFieldInfo();
//	  $this->assertSame($expected, $this->entityFieldManager->getFieldDefinitions('test_entity_type', 'test_bundle'));
//	}
func EntityFieldManagerTest_testGetFieldDefinitionsWithCaching(t *testing.T) {
	s := &entityFieldManagerTest
	s.bundleInfo.bundles["test_entity_type"] = phparray.Of("test_bundle", "test_bundle")
	fieldDefinition := efmSetUpEntityWithFieldDefinition(false, "id", nil)

	expected := phparray.Of("id", fieldDefinition)

	const baseCID = "entity_base_field_definitions:test_entity_type:en"
	const bundleCID = "entity_bundle_field_definitions:test_entity_type:test_bundle:en"
	s.cacheBackend.get[baseCID] = efmData(expected)
	s.cacheBackend.get[bundleCID] = func() *cache.Item { return nil }

	got, err := s.entityFieldManager.FieldDefinitions(context.Background(), "test_entity_type", "test_bundle")
	assert.NoError(t, err)
	assert.Same(t, expected, got)
	s.entityFieldManager.ClearStaticDefinitions()
	got, err = s.entityFieldManager.FieldDefinitions(context.Background(), "test_entity_type", "test_bundle")
	assert.NoError(t, err)
	assert.Same(t, expected, got)

	assert.Equal(t, 2, s.cacheBackend.gets[baseCID])
	assert.Equal(t, 2, s.cacheBackend.gets[bundleCID])
	assert.Equal(t, 2, len(s.cacheBackend.setMultiple))
	for _, items := range s.cacheBackend.setMultiple {
		if assert.Equal(t, 1, len(items)) {
			assert.Equal(t, bundleCID, items[0].CID)
			assert.Same(t, phparray.New(), items[0].Data)
			assert.Equal(t, []string{"entity_types", "entity_field_info"}, items[0].Tags)
		}
	}
	assert.True(t, s.bundleInfo.calls["test_entity_type"] > 0)
}

// EntityFieldManagerTest_testGetFieldStorageDefinitionsWithCaching ports:
//
//	public function testGetFieldStorageDefinitionsWithCaching(): void {
//	  $field_definition = $this->setUpEntityWithFieldDefinition(TRUE, 'id');
//	  $field_storage_definition = $this->prophesize(FieldStorageDefinitionInterface::class);
//	  $field_storage_definition->getName()->willReturn('field_storage');
//
//	  $definitions = ['field_storage' => $field_storage_definition->reveal()];
//
//	  $this->moduleHandler->invokeAllWith('entity_field_storage_info', Argument::any())
//	    ->will(function ($arguments) use ($definitions): void {
//	      [, $callback] = $arguments;
//	      $callback(
//	        function () use ($definitions) {
//	          return $definitions;
//	        },
//	        'example_module',
//	      );
//	    });
//	  $this->moduleHandler->alter('entity_field_storage_info', $definitions, $this->entityType)->willReturn(NULL);
//
//	  $expected = [
//	    'id' => $field_definition,
//	    'field_storage' => $field_storage_definition->reveal(),
//	  ];
//
//	  $cacheBackend = $this->cacheBackend;
//	  $this->cacheBackend->get('entity_base_field_definitions:test_entity_type:en')
//	    ->willReturn((object) ['data' => ['id' => $expected['id']]])
//	    ->shouldBeCalledTimes(2);
//	  $this->cacheBackend->get('entity_field_storage_definitions:test_entity_type:en')->willReturn(FALSE);
//
//	  $this->cacheBackend->set('entity_field_storage_definitions:test_entity_type:en', Argument::any(), Cache::PERMANENT, [
//	    'entity_types',
//	    'entity_field_info',
//	  ])
//	    ->will(function () use ($expected, $cacheBackend): void {
//	      $cacheBackend->get('entity_field_storage_definitions:test_entity_type:en')
//	        ->willReturn((object) ['data' => $expected])
//	        ->shouldBeCalled();
//	    })
//	    ->shouldBeCalled();
//
//	  $this->assertSame($expected, $this->entityFieldManager->getFieldStorageDefinitions('test_entity_type'));
//	  $this->entityFieldManager->testClearEntityFieldInfo();
//	  $this->assertSame($expected, $this->entityFieldManager->getFieldStorageDefinitions('test_entity_type'));
//	}
func EntityFieldManagerTest_testGetFieldStorageDefinitionsWithCaching(t *testing.T) {
	s := &entityFieldManagerTest
	fieldDefinition := efmSetUpEntityWithFieldDefinition(true, "id", nil)
	fieldStorageDefinition := &efmStorageDefinition{name: "field_storage"}

	definitions := phparray.Of("field_storage", fieldStorageDefinition)

	s.moduleHandler.invokeAllWith["entity_field_storage_info"] = efmReturning(definitions, "example_module")

	expected := phparray.Of("id", fieldDefinition, "field_storage", fieldStorageDefinition)

	const baseCID = "entity_base_field_definitions:test_entity_type:en"
	const storageCID = "entity_field_storage_definitions:test_entity_type:en"
	s.cacheBackend.get[baseCID] = efmData(phparray.Of("id", expected.Value("id")))
	s.cacheBackend.get[storageCID] = func() *cache.Item { return nil }
	s.cacheBackend.onSet[storageCID] = func(any) {
		s.cacheBackend.get[storageCID] = efmData(expected)
	}

	got, err := s.entityFieldManager.FieldStorageDefinitions(context.Background(), "test_entity_type")
	assert.NoError(t, err)
	assert.Same(t, expected, got)
	s.entityFieldManager.ClearStaticDefinitions()
	got, err = s.entityFieldManager.FieldStorageDefinitions(context.Background(), "test_entity_type")
	assert.NoError(t, err)
	assert.Same(t, expected, got)

	assert.Equal(t, 2, s.cacheBackend.gets[baseCID])
	assert.Equal(t, 1, len(s.cacheBackend.sets))
	if len(s.cacheBackend.sets) == 1 {
		set := s.cacheBackend.sets[0]
		assert.Equal(t, storageCID, set.CID)
		assert.Equal(t, int64(cache.Permanent), set.Expire)
		assert.Equal(t, []string{"entity_types", "entity_field_info"}, set.Tags)
	}
}

// EntityFieldManagerTest_testGetBaseFieldDefinitionsInvalidDefinition ports:
//
//	public function testGetBaseFieldDefinitionsInvalidDefinition(): void {
//	  $this->setUpEntityWithFieldDefinition(FALSE, 'langcode', ['langcode' => 'langcode']);
//
//	  $this->entityType->isTranslatable()->willReturn(TRUE);
//	  $this->entityType->getLabel()->willReturn('the_label');
//
//	  $this->expectException(\LogicException::class);
//	  $this->entityFieldManager->getBaseFieldDefinitions('test_entity_type');
//	}
func EntityFieldManagerTest_testGetBaseFieldDefinitionsInvalidDefinition(t *testing.T) {
	s := &entityFieldManagerTest
	efmSetUpEntityWithFieldDefinition(false, "langcode", phparray.Of("langcode", "langcode"))

	s.entityType.translatable = true
	s.entityType.label = "the_label"

	_, err := s.entityFieldManager.BaseFieldDefinitions(context.Background(), "test_entity_type")
	assert.ErrorIs(t, err, entity.ErrLogic)
}

// EntityFieldManagerTest_testGetFieldDefinitionsProvider ports:
//
//	public function testGetFieldDefinitionsProvider(): void {
//	  $this->entityTypeBundleInfo->getBundleInfo('test_entity_type')->willReturn([
//	    'test_bundle' => 'test_bundle',
//	  ])->shouldBeCalled();
//	  $this->setUpEntityWithFieldDefinition(TRUE);
//
//	  $module = 'entity_field_manager_test_module';
//
//	  // @todo Mock FieldDefinitionInterface once it exposes a proper provider
//	  //   setter. See https://www.drupal.org/node/2346329.
//	  $field_definition = $this->prophesize(BaseFieldDefinition::class);
//
//	  // We expect two calls as the field definition will be returned from both
//	  // base and bundle entity field info hook implementations.
//	  $field_definition->getProvider()->shouldBeCalled();
//	  $field_definition->setProvider($module)->shouldBeCalledTimes(2);
//	  $field_definition->setName(0)->shouldBeCalledTimes(2);
//	  $field_definition->setTargetEntityTypeId('test_entity_type')->shouldBeCalled();
//	  $field_definition->setTargetBundle(NULL)->shouldBeCalled();
//	  $field_definition->setTargetBundle('test_bundle')->shouldBeCalled();
//
//	  $this->moduleHandler->invokeAllWith(Argument::type('string'), Argument::any())
//	    ->will(function ($arguments) use ($field_definition, $module): void {
//	      [, $callback] = $arguments;
//	      $callback(
//	        function () use ($field_definition) {
//	          return [$field_definition->reveal()];
//	        },
//	        $module,
//	      );
//	    });
//
//	  $this->entityFieldManager->getFieldDefinitions('test_entity_type', 'test_bundle');
//	}
func EntityFieldManagerTest_testGetFieldDefinitionsProvider(t *testing.T) {
	s := &entityFieldManagerTest
	s.bundleInfo.bundles["test_entity_type"] = phparray.Of("test_bundle", "test_bundle")
	efmSetUpEntityWithFieldDefinition(true, "id", nil)

	module := "entity_field_manager_test_module"

	// @todo Mock FieldDefinitionInterface once it exposes a proper provider
	//   setter. See https://www.drupal.org/node/2346329.
	fieldDefinition := newEfmBaseFieldDefinition()

	s.moduleHandler.invokeAllWith["*"] = efmReturning(phparray.List(fieldDefinition), module)

	_, err := s.entityFieldManager.FieldDefinitions(context.Background(), "test_entity_type", "test_bundle")
	assert.NoError(t, err)

	// We expect two calls as the field definition will be returned from both
	// base and bundle entity field info hook implementations.
	assert.True(t, fieldDefinition.count("getProvider()") > 0)
	assert.Equal(t, 2, fieldDefinition.count("setProvider("+module+")"))
	assert.Equal(t, 2, fieldDefinition.count("setName(0)"))
	assert.True(t, fieldDefinition.count("setTargetEntityTypeId(test_entity_type)") > 0)
	assert.True(t, fieldDefinition.count("setTargetBundle(NULL)") > 0)
	assert.True(t, fieldDefinition.count("setTargetBundle(test_bundle)") > 0)
	assert.True(t, s.bundleInfo.calls["test_entity_type"] > 0)
}

// EntityFieldManagerTest_testClearCachedFieldDefinitions ports:
//
//	public function testClearCachedFieldDefinitions(): void {
//	  $this->setUpEntityTypeDefinitions();
//
//	  $this->cacheTagsInvalidator->invalidateTags(['entity_field_info'])->shouldBeCalled();
//	  $this->container->get('cache_tags.invalidator')->willReturn($this->cacheTagsInvalidator->reveal())->shouldBeCalled();
//
//	  $this->typedDataManager->clearCachedDefinitions()->shouldBeCalled();
//
//	  $this->entityFieldManager->clearCachedFieldDefinitions();
//	}
func EntityFieldManagerTest_testClearCachedFieldDefinitions(t *testing.T) {
	s := &entityFieldManagerTest
	efmSetUpEntityTypeDefinitions(nil)

	s.services.CacheTagsInvalidator = s.invalidator

	err := s.entityFieldManager.ClearCachedFieldDefinitions(context.Background())
	assert.NoError(t, err)

	assert.Equal(t, [][]string{{"entity_field_info"}}, s.invalidator.calls)
	assert.Equal(t, 1, s.typedDataManager.cleared)
}

// EntityFieldManagerTest_testGetExtraFields ports:
//
//	public function testGetExtraFields(): void {
//	  $this->setUpEntityTypeDefinitions();
//
//	  $entity_type_id = $this->randomMachineName();
//	  $bundle = $this->randomMachineName();
//	  $language_code = 'en';
//	  $hook_bundle_extra_fields = [
//	    $entity_type_id => [
//	      $bundle => [
//	        'form' => [
//	          'foo_extra_field' => [
//	            'label' => 'Foo',
//	          ],
//	        ],
//	      ],
//	    ],
//	  ];
//	  $processed_hook_bundle_extra_fields = $hook_bundle_extra_fields;
//	  $processed_hook_bundle_extra_fields[$entity_type_id][$bundle] += [
//	    'display' => [],
//	  ];
//	  $cache_id = 'entity_extra_field_info:' . $language_code;
//
//	  $language = new Language(['id' => $language_code]);
//	  $this->languageManager->getCurrentLanguage()
//	    ->willReturn($language)
//	    ->shouldBeCalledTimes(1);
//
//	  $this->cacheBackend->get($cache_id)->shouldBeCalled();
//
//	  $this->moduleHandler->invokeAll('entity_extra_field_info')->willReturn($hook_bundle_extra_fields);
//	  $this->moduleHandler->alter('entity_extra_field_info', $hook_bundle_extra_fields)->shouldBeCalled();
//
//	  $this->cacheBackend->set($cache_id, $processed_hook_bundle_extra_fields, Cache::PERMANENT, ['entity_field_info'])->shouldBeCalled();
//
//	  $this->assertSame($processed_hook_bundle_extra_fields[$entity_type_id][$bundle], $this->entityFieldManager->getExtraFields($entity_type_id, $bundle));
//	}
func EntityFieldManagerTest_testGetExtraFields(t *testing.T) {
	s := &entityFieldManagerTest
	efmSetUpEntityTypeDefinitions(nil)

	entityTypeID := testkit.RandomMachineName(t, 8)
	bundle := testkit.RandomMachineName(t, 8)
	languageCode := "en"
	hookBundleExtraFields := phparray.Of(entityTypeID, phparray.Of(
		bundle, phparray.Of(
			"form", phparray.Of(
				"foo_extra_field", phparray.Of("label", "Foo"),
			),
		),
	))
	processed := hookBundleExtraFields.Copy()
	processed.Value(entityTypeID).(*phparray.Array).Value(bundle).(*phparray.Array).Set("display", phparray.New())
	cacheID := "entity_extra_field_info:" + languageCode

	s.languageManager.current = language.New(language.Values{ID: languageCode})
	s.languageManager.calls = 0

	s.moduleHandler.invokeAll["entity_extra_field_info"] = hookBundleExtraFields

	got, err := s.entityFieldManager.ExtraFields(context.Background(), entityTypeID, bundle)
	assert.NoError(t, err)
	assert.Same(t, processed.Value(entityTypeID).(*phparray.Array).Value(bundle), any(got))

	assert.Equal(t, 1, s.languageManager.calls)
	assert.Equal(t, 1, s.cacheBackend.gets[cacheID])
	alterCalled := false
	for _, al := range s.moduleHandler.alters {
		if al.kind == "entity_extra_field_info" && hookBundleExtraFields.Identical(al.data) {
			alterCalled = true
		}
	}
	assert.True(t, alterCalled)
	if assert.Equal(t, 1, len(s.cacheBackend.sets)) {
		set := s.cacheBackend.sets[0]
		assert.Equal(t, cacheID, set.CID)
		assert.Same(t, processed, set.Data)
		assert.Equal(t, int64(cache.Permanent), set.Expire)
		assert.Equal(t, []string{"entity_field_info"}, set.Tags)
	}
}

// EntityFieldManagerTest_testGetFieldMapFromCache ports:
//
//	public function testGetFieldMapFromCache(): void {
//	  $expected = [
//	    'test_entity_type' => [
//	      'id' => [
//	        'type' => 'integer',
//	        'bundles' => ['first_bundle' => 'first_bundle', 'second_bundle' => 'second_bundle'],
//	      ],
//	      'by_bundle' => [
//	        'type' => 'string',
//	        'bundles' => ['second_bundle' => 'second_bundle'],
//	      ],
//	    ],
//	  ];
//	  $this->setUpEntityTypeDefinitions();
//	  $this->cacheBackend->get('entity_field_map')->willReturn((object) ['data' => $expected]);
//
//	  // Call the field map twice to make sure the static cache works.
//	  $this->assertEquals($expected, $this->entityFieldManager->getFieldMap());
//	  $this->assertEquals($expected, $this->entityFieldManager->getFieldMap());
//	}
func EntityFieldManagerTest_testGetFieldMapFromCache(t *testing.T) {
	s := &entityFieldManagerTest
	expected := phparray.Of("test_entity_type", phparray.Of(
		"id", phparray.Of(
			"type", "integer",
			"bundles", phparray.Of("first_bundle", "first_bundle", "second_bundle", "second_bundle"),
		),
		"by_bundle", phparray.Of(
			"type", "string",
			"bundles", phparray.Of("second_bundle", "second_bundle"),
		),
	))
	efmSetUpEntityTypeDefinitions(nil)
	s.cacheBackend.get["entity_field_map"] = efmData(expected)

	// Call the field map twice to make sure the static cache works.
	got, err := s.entityFieldManager.FieldMap(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, expected, got)
	got, err = s.entityFieldManager.FieldMap(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, expected, got)
}

// entityFieldManagerTest holds the state setUp() builds.
var entityFieldManagerTest efmState

// efmState is the test case's properties.
type efmState struct {
	typedDataManager   *efmTypedDataManager
	moduleHandler      *efmModuleHandler
	cacheBackend       *efmCache
	invalidator        *efmInvalidator
	languageManager    *efmLanguageManager
	entityTypeManager  *efmEntityTypeManager
	bundleInfo         *efmBundleInfo
	services           *entity.Services
	entityFieldManager *entity.EntityFieldManager
	entityType         *efmEntityType
}

// Class names of the PHP fixtures EntityTypeManagerTestEntity and
// EntityTypeManagerTestEntityBundle.
const (
	efmTestEntityClass       = `Drupal\Tests\Core\Entity\EntityTypeManagerTestEntity`
	efmTestEntityBundleClass = `Drupal\Tests\Core\Entity\EntityTypeManagerTestEntityBundle`
)

// efmTestEntityStatics are the fixtures' public static properties.
var efmTestEntityStatics struct {
	baseFieldDefinitions        *phparray.Array
	bundleFieldDefinitions      *phparray.Array
	bundleClassFieldDefinitions *phparray.Array
}

func efmBundleFieldDefinitions(et entity.EntityTypeInterface, bundle string) *phparray.Array {
	if byType, ok := efmTestEntityStatics.bundleFieldDefinitions.Value(et.ID()).(*phparray.Array); ok {
		if d, ok := byType.Value(bundle).(*phparray.Array); ok {
			return d.Copy()
		}
	}
	return phparray.New()
}

func init() {
	efmTestEntityStatics.baseFieldDefinitions = phparray.New()
	efmTestEntityStatics.bundleFieldDefinitions = phparray.New()
	efmTestEntityStatics.bundleClassFieldDefinitions = phparray.New()

	// abstract class EntityTypeManagerTestEntity implements \Iterator, ContentEntityInterface.
	entity.RegisterClass(entity.Class{
		Name:       efmTestEntityClass,
		Interfaces: []string{entity.ClassContentEntityInterface, entity.ClassFieldableEntityInterface},
		Abstract:   true,
	})
	entity.RegisterFieldableClass(efmTestEntityClass, entity.FieldableClassStatics{
		BaseFieldDefinitions: func(entity.EntityTypeInterface) (*phparray.Array, error) {
			return efmTestEntityStatics.baseFieldDefinitions, nil
		},
		BundleFieldDefinitions: func(et entity.EntityTypeInterface, bundle string, _ *phparray.Array) (*phparray.Array, error) {
			return efmBundleFieldDefinitions(et, bundle), nil
		},
	})
	// abstract class EntityTypeManagerTestEntityBundle extends EntityTypeManagerTestEntity.
	entity.RegisterClass(entity.Class{Name: efmTestEntityBundleClass, Parent: efmTestEntityClass, Abstract: true})
	entity.RegisterFieldableClass(efmTestEntityBundleClass, entity.FieldableClassStatics{
		BundleFieldDefinitions: func(et entity.EntityTypeInterface, bundle string, _ *phparray.Array) (*phparray.Array, error) {
			definitions := efmBundleFieldDefinitions(et, bundle)
			if byType, ok := efmTestEntityStatics.bundleClassFieldDefinitions.Value(et.ID()).(*phparray.Array); ok {
				if d, ok := byType.Value(bundle).(*phparray.Array); ok {
					for k, v := range d.All() {
						if !definitions.Has(k) {
							definitions.Set(k, v)
						}
					}
				}
			}
			return definitions, nil
		},
	})
}

// efmSetUpEntityTypeDefinitions is setUpEntityTypeDefinitions().
func efmSetUpEntityTypeDefinitions(definitions map[string]*efmEntityType, order ...string) {
	m := entityFieldManagerTest.entityTypeManager
	m.defs = map[string]entity.EntityTypeInterface{}
	m.order = order
	for id, et := range definitions {
		m.defs[id] = et
	}
}

// efmSetUpEntityWithFieldDefinition is setUpEntityWithFieldDefinition().
func efmSetUpEntityWithFieldDefinition(customInvokeAll bool, fieldDefinitionID string, entityKeys *phparray.Array) *efmFieldDefinition {
	s := &entityFieldManagerTest
	s.entityFieldManager.SetFieldTypeManager(&fdFieldTypeManager{defs: phparray.Of("boolean", phparray.Of(
		"storage_settings", phparray.New(),
		"field_settings", phparray.New(),
	))})

	fieldDefinition := &efmFieldDefinition{name: fieldDefinitionID}
	efmTestEntityStatics.baseFieldDefinitions = phparray.Of(fieldDefinitionID, fieldDefinition)
	efmTestEntityStatics.bundleFieldDefinitions = phparray.New()

	if !customInvokeAll {
		s.moduleHandler.invokeAllWith["*"] = func(func(hookListener, string) error) error { return nil }
	}

	// Mock the base field definition override.
	overrideEntityType := &efmEntityType{}

	s.entityType = &efmEntityType{}
	efmSetUpEntityTypeDefinitions(map[string]*efmEntityType{
		"test_entity_type":    s.entityType,
		"base_field_override": overrideEntityType,
	}, "test_entity_type", "base_field_override")

	// By default, make the storage entity class lookup return the
	// EntityTypeManagerTestEntity class. When using the "test_entity_bundle_class"
	// bundle, return the EntityTypeManagerTestEntityBundle class.
	storage := &efmStorage{def: efmTestEntityClass, classes: map[string]string{
		"test_entity_bundle_class": efmTestEntityBundleClass,
	}}
	s.entityTypeManager.storages["test_entity_type"] = storage
	s.entityTypeManager.storages["base_field_override"] = storage

	keys := phparray.New()
	if entityKeys != nil {
		keys = entityKeys.Copy()
	}
	if !keys.Has("default_langcode") {
		keys.Set("default_langcode", "default_langcode")
	}
	s.entityType.class = efmTestEntityClass
	s.entityType.keys = keys
	s.entityType.fieldable = true
	s.entityType.translatable = false
	s.entityType.revision = false
	s.entityType.provider = "the_provider"
	s.entityType.id = "the_entity_id"

	return fieldDefinition
}

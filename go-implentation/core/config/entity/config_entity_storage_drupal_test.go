// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/ConfigEntityStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// cest holds the test's properties.
var cest struct {
	entityTypeID         string
	entityType           *entity.ConfigEntityType
	moduleHandler        *fakeModuleHandler
	uuidService          *fakeUUID
	languageManager      *fakeLanguageManager
	configFactory        *fakeConfigFactory
	entityQuery          *fakeQuery
	entityStorage        *entity.ConfigEntityStorage
	cacheTagsInvalidator *fakeInvalidator
	configManager        *fakeConfigManager
	// container is \Drupal's container. adapt: entities keep the Services they were created
	// with, so setUp refills one value in place, as \Drupal::setContainer() replaces the
	// container entities from an earlier test (#[Depends]) see.
	container *coreentity.Services
}

// getMockEntity is getMockEntity(): `new StubConfigEntity($values, 'test_entity_type')`.
func getMockEntity(t *testing.T, values *phparray.Array) *entity.StubConfigEntity {
	if values == nil {
		values = phparray.New()
	}
	e, err := coreentity.NewEntity(classStubConfigEntity, values, "test_entity_type", cest.container)
	if err != nil {
		t.Fatal(err)
	}
	return e.(*entity.StubConfigEntity)
}

// expectNoInvalidation is invalidateTags(Argument::cetera())->shouldNotBeCalled().
func expectNoInvalidation(t *testing.T) {
	inv := cest.cacheTagsInvalidator
	t.Cleanup(func() { assert.Equal(t, 0, len(inv.calls), "invalidateTags() shouldNotBeCalled()") })
}

// expectListInvalidation is invalidateTags([$this->entityTypeId . '_list'])->shouldBeCalled().
func expectListInvalidation(t *testing.T) {
	inv, want := cest.cacheTagsInvalidator, []string{cest.entityTypeID + "_list"}
	t.Cleanup(func() {
		assert.True(t, len(inv.calls) > 0, "invalidateTags() shouldBeCalled()")
		for _, c := range inv.calls {
			assert.Equal(t, want, c, "invalidateTags() arguments")
		}
	})
}

// expectHooks is invokeAll(...)->shouldBeCalled() for the hooks of an operation.
func expectHooks(t *testing.T, e coreentity.EntityInterface, ops ...string) {
	mh := cest.moduleHandler
	t.Cleanup(func() {
		for _, op := range ops {
			assert.True(t, mh.called("test_entity_type_"+op, e), "invokeAll('test_entity_type_"+op+"') shouldBeCalled()")
			assert.True(t, mh.called("entity_"+op, e, "test_entity_type"), "invokeAll('entity_"+op+"') shouldBeCalled()")
		}
	})
}

// expectConfigSaved is setData($record)->shouldBeCalled(), save()->shouldBeCalled() and
// get()->shouldBeCalled() on a Config prophecy.
func expectConfigSaved(t *testing.T, c *fakeConfigObject, record *phparray.Array) {
	t.Cleanup(func() {
		assert.True(t, len(c.setDataArgs) > 0, "setData() shouldBeCalled()")
		for _, d := range c.setDataArgs {
			assert.Equal(t, record, d, "setData() arguments")
		}
		assert.True(t, c.saveCalls > 0, "save() shouldBeCalled()")
		assert.True(t, c.getCalls > 0, "get() shouldBeCalled()")
	})
}

// loadedConfig is an ImmutableConfig prophecy loadMultiple() returns.
func loadedConfig(id, name string) *fakeConfigObject {
	return &fakeConfigObject{name: name, data: phparray.Of("id", id), cacheTags: []string{"config:" + id}}
}

// ConfigEntityStorageTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->entityTypeId = 'test_entity_type';
//
//	  $entity_type = new ConfigEntityType([
//	    'id' => $this->entityTypeId,
//	    'class' => get_class($this->getMockEntity()),
//	    'provider' => 'the_provider',
//	    'config_prefix' => 'the_config_prefix',
//	    'entity_keys' => [
//	      'id' => 'id',
//	      'uuid' => 'uuid',
//	      'langcode' => 'langcode',
//	    ],
//	    'config_export' => [
//	      'id',
//	    ],
//	    'list_cache_tags' => [$this->entityTypeId . '_list'],
//	  ]);
//
//	  $this->moduleHandler = $this->prophesize(ModuleHandlerInterface::class);
//
//	  $this->uuidService = $this->prophesize(UuidInterface::class);
//
//	  $this->languageManager = $this->prophesize(LanguageManagerInterface::class);
//	  $this->languageManager->getCurrentLanguage()->willReturn(new Language(['id' => 'hu']));
//
//	  $this->configFactory = $this->prophesize(ConfigFactoryInterface::class);
//
//	  $this->entityQuery = $this->prophesize(QueryInterface::class);
//	  $entity_query_factory = $this->prophesize(QueryFactoryInterface::class);
//	  $entity_query_factory->get($entity_type, 'AND')->willReturn($this->entityQuery->reveal());
//
//	  $this->entityStorage = new ConfigEntityStorage($entity_type, $this->configFactory->reveal(), $this->uuidService->reveal(), $this->languageManager->reveal(), new MemoryCache(new Time()));
//	  $this->entityStorage->setModuleHandler($this->moduleHandler->reveal());
//
//	  $entity_type_manager = $this->prophesize(EntityTypeManagerInterface::class);
//	  $entity_type_manager->getDefinition('test_entity_type')->willReturn($entity_type);
//
//	  $this->cacheTagsInvalidator = $this->prophesize(CacheTagsInvalidatorInterface::class);
//
//	  $typed_config_manager = $this->prophesize(TypedConfigManagerInterface::class);
//	  $typed_config_manager
//	    ->getDefinition(Argument::containingString('the_provider.the_config_prefix.'))
//	    ->willReturn(['mapping' => ['id' => '', 'uuid' => '', 'dependencies' => '']]);
//
//	  $this->configManager = $this->prophesize(ConfigManagerInterface::class);
//
//	  $container = new ContainerBuilder();
//	  $container->set('entity_type.manager', $entity_type_manager->reveal());
//	  $container->set('entity.query.config', $entity_query_factory->reveal());
//	  $container->set('config.typed', $typed_config_manager->reveal());
//	  $container->set('cache_tags.invalidator', $this->cacheTagsInvalidator->reveal());
//	  $container->set('config.manager', $this->configManager->reveal());
//	  $container->set('language_manager', $this->languageManager->reveal());
//	  \Drupal::setContainer($container);
//
//	}
func ConfigEntityStorageTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	c := &cest
	c.entityTypeID = "test_entity_type"

	et, err := entity.NewConfigEntityType(phparray.Of(
		"id", c.entityTypeID,
		"class", classStubConfigEntity,
		"provider", "the_provider",
		"config_prefix", "the_config_prefix",
		"entity_keys", phparray.Of("id", "id", "uuid", "uuid", "langcode", "langcode"),
		"config_export", phparray.List("id"),
		"list_cache_tags", phparray.List(c.entityTypeID+"_list"),
	))
	if err != nil {
		t.Fatal(err)
	}
	c.entityType = et

	c.moduleHandler = &fakeModuleHandler{modules: map[string]bool{}}
	c.uuidService = &fakeUUID{}
	c.languageManager = &fakeLanguageManager{languages: map[string]*language.Language{},
		current: language.New(language.Values{ID: "hu"})}
	c.configFactory = &fakeConfigFactory{get: map[string]entity.ConfigObject{}, editable: map[string]entity.ConfigObject{},
		loadMultiple: map[string][]entity.ConfigObject{}, listAll: map[string][]string{}}
	cf := c.configFactory
	t.Cleanup(func() { assert.Equal(t, []string(nil), cf.unexpected, "unexpected config factory calls") })

	c.entityQuery = &fakeQuery{}
	entityQueryFactory := &fakeQueryFactory{query: c.entityQuery}

	if c.container == nil {
		c.container = &coreentity.Services{}
	}
	c.entityStorage = entity.NewConfigEntityStorage(et, c.configFactory, c.uuidService, c.languageManager,
		cache.NewMemoryCache(requestTime{}), c.container)
	c.entityStorage.SetModuleHandler(c.moduleHandler)

	entityTypeManager := &fakeEntityTypeManager{defs: map[string]coreentity.EntityTypeInterface{"test_entity_type": et}}
	c.cacheTagsInvalidator = &fakeInvalidator{}
	// adapt: config.typed is not set; Gopal's toArray() does not read the typed config
	// definition.
	c.configManager = &fakeConfigManager{}
	*c.container = coreentity.Services{
		EntityTypeManager:    entityTypeManager,
		CacheTagsInvalidator: c.cacheTagsInvalidator,
		LanguageManager:      c.languageManager,
		Extra: map[string]any{
			"entity.query.config": entityQueryFactory,
			"config.manager":      c.configManager,
		},
	}
}

// ConfigEntityStorageTest_testCreateWithPredefinedUuid ports:
//
//	public function testCreateWithPredefinedUuid(): void {
//	  $this->cacheTagsInvalidator->invalidateTags(Argument::cetera())->shouldNotBeCalled();
//	  $this->uuidService->generate()->shouldNotBeCalled();
//
//	  $entity = $this->entityStorage->create(['id' => 'foo', 'uuid' => 'baz']);
//	  $this->assertInstanceOf(EntityInterface::class, $entity);
//	  $this->assertSame('foo', $entity->id());
//	  $this->assertSame('baz', $entity->uuid());
//
//	  $this->moduleHandler->invokeAll('test_entity_type_create', [$entity])
//	    ->shouldBeCalled();
//	  $this->moduleHandler->invokeAll('entity_create', [$entity, 'test_entity_type'])
//	    ->shouldBeCalled();
//	}
func ConfigEntityStorageTest_testCreateWithPredefinedUuid(t *testing.T) {
	expectNoInvalidation(t)
	t.Cleanup(func() { assert.Equal(t, 0, cest.uuidService.calls, "generate() shouldNotBeCalled()") })

	e, err := cest.entityStorage.Create(context.Background(), phparray.Of("id", "foo", "uuid", "baz"))
	if !assert.NoError(t, err) {
		return
	}
	assert.True(t, e != nil, "assertInstanceOf(EntityInterface)")
	assert.Same(t, any("foo"), e.ID())
	assert.Same(t, "baz", e.UUID())

	expectHooks(t, e, "create")
}

// ConfigEntityStorageTest_testCreate ports:
//
//	public function testCreate() {
//	  $this->cacheTagsInvalidator->invalidateTags(Argument::cetera())->shouldNotBeCalled();
//	  $this->uuidService->generate()->willReturn('bar');
//
//	  $entity = $this->entityStorage->create(['id' => 'foo']);
//	  $this->assertInstanceOf(EntityInterface::class, $entity);
//	  $this->assertSame('foo', $entity->id());
//	  $this->assertSame('bar', $entity->uuid());
//
//	  $this->moduleHandler->invokeAll('test_entity_type_create', [$entity])
//	    ->shouldBeCalled();
//	  $this->moduleHandler->invokeAll('entity_create', [$entity, 'test_entity_type'])
//	    ->shouldBeCalled();
//
//	  return $entity;
//	}
func ConfigEntityStorageTest_testCreate(t *testing.T) any {
	expectNoInvalidation(t)
	cest.uuidService.value = "bar"

	e, err := cest.entityStorage.Create(context.Background(), phparray.Of("id", "foo"))
	if !assert.NoError(t, err) {
		return nil
	}
	assert.True(t, e != nil, "assertInstanceOf(EntityInterface)")
	assert.Same(t, any("foo"), e.ID())
	assert.Same(t, "bar", e.UUID())

	expectHooks(t, e, "create")

	return e
}

// ConfigEntityStorageTest_testCreateWithCurrentLanguage ports:
//
//	public function testCreateWithCurrentLanguage(): void {
//	  $this->languageManager->getLanguage('hu')->willReturn(new Language(['id' => 'hu']));
//
//	  $entity = $this->entityStorage->create(['id' => 'foo']);
//	  $this->assertSame('hu', $entity->language()->getId());
//	}
func ConfigEntityStorageTest_testCreateWithCurrentLanguage(t *testing.T) {
	cest.languageManager.languages["hu"] = language.New(language.Values{ID: "hu"})

	e, err := cest.entityStorage.Create(context.Background(), phparray.Of("id", "foo"))
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, "hu", e.Language().ID())
}

// ConfigEntityStorageTest_testCreateWithExplicitLanguage ports:
//
//	public function testCreateWithExplicitLanguage(): void {
//	  $this->languageManager->getLanguage('en')->willReturn(new Language(['id' => 'en']));
//
//	  $entity = $this->entityStorage->create(['id' => 'foo', 'langcode' => 'en']);
//	  $this->assertSame('en', $entity->language()->getId());
//	}
func ConfigEntityStorageTest_testCreateWithExplicitLanguage(t *testing.T) {
	cest.languageManager.languages["en"] = language.New(language.Values{ID: "en"})

	e, err := cest.entityStorage.Create(context.Background(), phparray.Of("id", "foo", "langcode", "en"))
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, "en", e.Language().ID())
}

// ConfigEntityStorageTest_testSaveInsert ports:
//
//	#[\PHPUnit\Framework\Attributes\Depends('testCreate')]
//	public function testSaveInsert(EntityInterface $entity): EntityInterface {
//	  $immutable_config_object = $this->prophesize(ImmutableConfig::class);
//	  $immutable_config_object->isNew()->willReturn(TRUE);
//
//	  $config_object = $this->prophesize(Config::class);
//	  $config_object
//	    ->setData([
//	      'id' => 'foo',
//	      'uuid' => 'bar',
//	      'dependencies' => [],
//	      'langcode' => 'hu',
//	      'status' => TRUE,
//	    ])
//	    ->shouldBeCalled();
//	  $config_object->save()->shouldBeCalled();
//	  $config_object->get()->willReturn([
//	    'id' => 'foo',
//	    'uuid' => 'bar',
//	    'dependencies' => [],
//	    'langcode' => 'hu',
//	    'status' => TRUE,
//	  ])->shouldBeCalled();
//
//	  $this->cacheTagsInvalidator->invalidateTags([$this->entityTypeId . '_list'])
//	    ->shouldBeCalled();
//
//	  $this->configFactory->get('the_provider.the_config_prefix.foo')
//	    ->willReturn($immutable_config_object->reveal());
//	  $this->configFactory->getEditable('the_provider.the_config_prefix.foo')
//	    ->willReturn($config_object->reveal());
//
//	  $this->moduleHandler->invokeAll('test_entity_type_presave', [$entity])
//	    ->shouldBeCalled();
//	  $this->moduleHandler->invokeAll('entity_presave', [$entity, 'test_entity_type'])
//	    ->shouldBeCalled();
//	  $this->moduleHandler->invokeAll('test_entity_type_insert', [$entity])
//	    ->shouldBeCalled();
//	  $this->moduleHandler->invokeAll('entity_insert', [$entity, 'test_entity_type'])
//	    ->shouldBeCalled();
//
//	  $this->entityQuery->condition('uuid', 'bar')->willReturn($this->entityQuery);
//	  $this->entityQuery->execute()->willReturn([]);
//
//	  $return = $this->entityStorage->save($entity);
//	  $this->assertSame(SAVED_NEW, $return);
//	  return $entity;
//	}
func ConfigEntityStorageTest_testSaveInsert(t *testing.T, testCreate any) any {
	e := testCreate.(coreentity.EntityInterface)
	immutableConfigObject := &fakeConfigObject{isNew: true}

	record := phparray.Of("id", "foo", "uuid", "bar", "dependencies", phparray.New(), "langcode", "hu", "status", true)
	configObject := &fakeConfigObject{data: record.Copy()}
	expectConfigSaved(t, configObject, record)

	expectListInvalidation(t)

	cest.configFactory.get["the_provider.the_config_prefix.foo"] = immutableConfigObject
	cest.configFactory.editable["the_provider.the_config_prefix.foo"] = configObject

	expectHooks(t, e, "presave", "insert")

	cest.entityQuery.result = phparray.New()

	ret, err := cest.entityStorage.Save(context.Background(), e)
	assert.NoError(t, err)
	assert.Same(t, coreentity.SavedNew, ret)
	assert.Equal(t, [][2]any{{"uuid", "bar"}}, cest.entityQuery.conditions, "condition('uuid', 'bar')")
	return e
}

// ConfigEntityStorageTest_testSaveUpdate ports:
//
//	#[\PHPUnit\Framework\Attributes\Depends('testSaveInsert')]
//	public function testSaveUpdate(EntityInterface $entity): EntityInterface {
//	  $immutable_config_object = $this->prophesize(ImmutableConfig::class);
//	  $immutable_config_object->isNew()->willReturn(FALSE);
//
//	  $config_object = $this->prophesize(Config::class);
//	  $config_object
//	    ->setData([
//	      'id' => 'foo',
//	      'uuid' => 'bar',
//	      'dependencies' => [],
//	      'langcode' => 'hu',
//	      'status' => TRUE,
//	    ])
//	    ->shouldBeCalled();
//	  $config_object->save()->shouldBeCalled();
//	  $config_object->get()->willReturn([
//	    'id' => 'foo',
//	    'uuid' => 'bar',
//	    'dependencies' => [],
//	    'langcode' => 'hu',
//	    'status' => TRUE,
//	  ])->shouldBeCalled();
//
//	  $this->cacheTagsInvalidator->invalidateTags([$this->entityTypeId . '_list'])
//	    ->shouldBeCalled();
//
//	  $this->configFactory->loadMultiple(['the_provider.the_config_prefix.foo'])
//	    ->willReturn([])
//	    ->shouldBeCalledTimes(2);
//	  $this->configFactory
//	    ->get('the_provider.the_config_prefix.foo')
//	    ->willReturn($immutable_config_object->reveal())
//	    ->shouldBeCalledTimes(1);
//	  $this->configFactory
//	    ->getEditable('the_provider.the_config_prefix.foo')
//	    ->willReturn($config_object->reveal())
//	    ->shouldBeCalledTimes(1);
//
//	  $this->moduleHandler->invokeAll('test_entity_type_presave', [$entity])
//	    ->shouldBeCalled();
//	  $this->moduleHandler->invokeAll('entity_presave', [$entity, 'test_entity_type'])
//	    ->shouldBeCalled();
//	  $this->moduleHandler->invokeAll('test_entity_type_update', [$entity])
//	    ->shouldBeCalled();
//	  $this->moduleHandler->invokeAll('entity_update', [$entity, 'test_entity_type'])
//	    ->shouldBeCalled();
//
//	  $this->entityQuery->condition('uuid', 'bar')->willReturn($this->entityQuery);
//	  $this->entityQuery->execute()->willReturn([$entity->id()]);
//
//	  $return = $this->entityStorage->save($entity);
//	  $this->assertSame(SAVED_UPDATED, $return);
//	  return $entity;
//	}
func ConfigEntityStorageTest_testSaveUpdate(t *testing.T, testSaveInsert any) {
	e := testSaveInsert.(coreentity.EntityInterface)
	immutableConfigObject := &fakeConfigObject{isNew: false}

	record := phparray.Of("id", "foo", "uuid", "bar", "dependencies", phparray.New(), "langcode", "hu", "status", true)
	configObject := &fakeConfigObject{data: record.Copy()}
	expectConfigSaved(t, configObject, record)

	expectListInvalidation(t)

	cf := cest.configFactory
	cf.loadMultiple["the_provider.the_config_prefix.foo"] = []entity.ConfigObject{}
	cf.get["the_provider.the_config_prefix.foo"] = immutableConfigObject
	cf.editable["the_provider.the_config_prefix.foo"] = configObject
	t.Cleanup(func() {
		assert.Equal(t, 2, len(cf.loadCalls), "loadMultiple() shouldBeCalledTimes(2)")
		assert.Equal(t, 1, len(cf.getCalls), "get() shouldBeCalledTimes(1)")
		assert.Equal(t, 1, len(cf.editCalls), "getEditable() shouldBeCalledTimes(1)")
	})

	expectHooks(t, e, "presave", "update")

	cest.entityQuery.result = phparray.List(e.ID())

	ret, err := cest.entityStorage.Save(context.Background(), e)
	assert.NoError(t, err)
	assert.Same(t, coreentity.SavedUpdated, ret)
}

// ConfigEntityStorageTest_testSaveRename ports:
//
//	#[\PHPUnit\Framework\Attributes\Depends('testSaveInsert')]
//	public function testSaveRename(ConfigEntityInterface $entity): void {
//	  $immutable_config_object = $this->prophesize(ImmutableConfig::class);
//	  $immutable_config_object->isNew()->willReturn(FALSE);
//
//	  $config_object = $this->prophesize(Config::class);
//	  $config_object
//	    ->setData([
//	      'id' => 'bar',
//	      'uuid' => 'bar',
//	      'dependencies' => [],
//	      'langcode' => 'hu',
//	      'status' => TRUE,
//	    ])
//	    ->shouldBeCalled();
//	  $config_object->save()
//	    ->shouldBeCalled();
//	  $config_object->get()->willReturn([
//	    'id' => 'bar',
//	    'uuid' => 'bar',
//	    'dependencies' => [],
//	    'langcode' => 'hu',
//	    'status' => TRUE,
//	  ])->shouldBeCalled();
//
//	  $this->cacheTagsInvalidator->invalidateTags([$this->entityTypeId . '_list'])
//	    ->shouldBeCalled();
//
//	  $this->configFactory->get('the_provider.the_config_prefix.foo')
//	    ->willReturn($immutable_config_object->reveal());
//	  $this->configFactory->loadMultiple(['the_provider.the_config_prefix.foo'])
//	    ->willReturn([]);
//	  $this->configFactory->rename('the_provider.the_config_prefix.foo', 'the_provider.the_config_prefix.bar')
//	    ->shouldBeCalled();
//	  $this->configFactory->getEditable('the_provider.the_config_prefix.bar')
//	    ->willReturn($config_object->reveal());
//
//	  // Performing a rename does not change the original ID until saving.
//	  $this->assertSame('foo', $entity->getOriginalId());
//	  $entity->set('id', 'bar');
//	  $this->assertSame('foo', $entity->getOriginalId());
//
//	  $this->entityQuery->condition('uuid', 'bar')->willReturn($this->entityQuery);
//	  $this->entityQuery->execute()->willReturn([$entity->id()]);
//
//	  $return = $this->entityStorage->save($entity);
//	  $this->assertSame(SAVED_UPDATED, $return);
//	  $this->assertSame('bar', $entity->getOriginalId());
//	}
func ConfigEntityStorageTest_testSaveRename(t *testing.T, testSaveInsert any) {
	e := testSaveInsert.(entity.ConfigEntityInterface)
	immutableConfigObject := &fakeConfigObject{isNew: false}

	record := phparray.Of("id", "bar", "uuid", "bar", "dependencies", phparray.New(), "langcode", "hu", "status", true)
	configObject := &fakeConfigObject{data: record.Copy()}
	expectConfigSaved(t, configObject, record)

	expectListInvalidation(t)

	cf := cest.configFactory
	cf.get["the_provider.the_config_prefix.foo"] = immutableConfigObject
	cf.loadMultiple["the_provider.the_config_prefix.foo"] = []entity.ConfigObject{}
	cf.editable["the_provider.the_config_prefix.bar"] = configObject
	t.Cleanup(func() {
		assert.Equal(t, [][2]string{{"the_provider.the_config_prefix.foo", "the_provider.the_config_prefix.bar"}}, cf.renameCalls, "rename() shouldBeCalled()")
	})

	// Performing a rename does not change the original ID until saving.
	assert.Same(t, any("foo"), e.OriginalID())
	_, err := e.Set("id", "bar")
	assert.NoError(t, err)
	assert.Same(t, any("foo"), e.OriginalID())

	cest.entityQuery.result = phparray.List(e.ID())

	ret, err := cest.entityStorage.Save(context.Background(), e)
	assert.NoError(t, err)
	assert.Same(t, coreentity.SavedUpdated, ret)
	assert.Same(t, any("bar"), e.OriginalID())
}

// ConfigEntityStorageTest_testSaveInvalid ports:
//
//	public function testSaveInvalid(): void {
//	  $this->cacheTagsInvalidator->invalidateTags(Argument::cetera())
//	    ->shouldNotBeCalled();
//
//	  $entity = $this->getMockEntity();
//	  $this->expectException(EntityMalformedException::class);
//	  $this->expectExceptionMessage('The entity does not have an ID.');
//	  $this->entityStorage->save($entity);
//	}
func ConfigEntityStorageTest_testSaveInvalid(t *testing.T) {
	expectNoInvalidation(t)

	e := getMockEntity(t, nil)
	_, err := cest.entityStorage.Save(context.Background(), e)
	assert.ErrorIs(t, err, coreentity.ErrEntityMalformed)
	assert.ErrorContains(t, err, "The entity does not have an ID.")
}

// ConfigEntityStorageTest_testSaveDuplicate ports:
//
//	public function testSaveDuplicate(): void {
//	  $config_object = $this->prophesize(ImmutableConfig::class);
//	  $config_object->isNew()->willReturn(FALSE);
//
//	  $this->cacheTagsInvalidator->invalidateTags(Argument::cetera())
//	    ->shouldNotBeCalled();
//
//	  $this->configFactory->get('the_provider.the_config_prefix.foo')
//	    ->willReturn($config_object->reveal());
//
//	  $entity = $this->getMockEntity(['id' => 'foo']);
//	  $entity->enforceIsNew();
//
//	  $this->expectException(EntityStorageException::class);
//	  $this->entityStorage->save($entity);
//	}
func ConfigEntityStorageTest_testSaveDuplicate(t *testing.T) {
	configObject := &fakeConfigObject{isNew: false}

	expectNoInvalidation(t)

	cest.configFactory.get["the_provider.the_config_prefix.foo"] = configObject

	e := getMockEntity(t, phparray.Of("id", "foo"))
	e.EnforceIsNew(true)

	_, err := cest.entityStorage.Save(context.Background(), e)
	assert.ErrorIs(t, err, coreentity.ErrEntityStorage)
}

// ConfigEntityStorageTest_testSaveMismatch ports:
//
//	public function testSaveMismatch(): void {
//	  $config_object = $this->prophesize(ImmutableConfig::class);
//	  $config_object->isNew()->willReturn(TRUE);
//
//	  $this->cacheTagsInvalidator->invalidateTags(Argument::cetera())
//	    ->shouldNotBeCalled();
//
//	  $this->configFactory->get('the_provider.the_config_prefix.foo')
//	    ->willReturn($config_object->reveal());
//
//	  $this->entityQuery->condition('uuid', NULL)->willReturn($this->entityQuery);
//	  $this->entityQuery->execute()->willReturn(['baz']);
//
//	  $entity = $this->getMockEntity(['id' => 'foo']);
//	  $this->expectException(ConfigDuplicateUUIDException::class);
//	  $this->expectExceptionMessage('when this UUID is already used for');
//	  $this->entityStorage->save($entity);
//	}
func ConfigEntityStorageTest_testSaveMismatch(t *testing.T) {
	configObject := &fakeConfigObject{isNew: true}

	expectNoInvalidation(t)

	cest.configFactory.get["the_provider.the_config_prefix.foo"] = configObject

	cest.entityQuery.result = phparray.List("baz")

	e := getMockEntity(t, phparray.Of("id", "foo"))
	_, err := cest.entityStorage.Save(context.Background(), e)
	assert.ErrorIs(t, err, config.ErrConfigDuplicateUUID)
	assert.ErrorContains(t, err, "when this UUID is already used for")
	assert.Equal(t, [][2]any{{"uuid", nil}}, cest.entityQuery.conditions, "condition('uuid', NULL)")
}

// ConfigEntityStorageTest_testSaveNoMismatch ports:
//
//	public function testSaveNoMismatch(): void {
//	  $immutable_config_object = $this->prophesize(ImmutableConfig::class);
//	  $immutable_config_object->isNew()->willReturn(TRUE);
//
//	  $config_object = $this->prophesize(Config::class);
//	  $config_object->get()->willReturn([
//	    'id' => 'foo',
//	    'uuid' => NULL,
//	    'dependencies' => [],
//	    'langcode' => 'en',
//	    'status' => TRUE,
//	  ])->shouldBeCalled();
//	  $config_object
//	    ->setData([
//	      'id' => 'foo',
//	      'uuid' => NULL,
//	      'dependencies' => [],
//	      'langcode' => 'en',
//	      'status' => TRUE,
//	    ])
//	    ->shouldBeCalled();
//	  $config_object->save()->shouldBeCalled();
//
//	  $this->cacheTagsInvalidator->invalidateTags([$this->entityTypeId . '_list'])
//	    ->shouldBeCalled();
//
//	  $this->configFactory->get('the_provider.the_config_prefix.baz')
//	    ->willReturn($immutable_config_object->reveal())
//	    ->shouldBeCalled();
//	  $this->configFactory->rename('the_provider.the_config_prefix.baz', 'the_provider.the_config_prefix.foo')
//	    ->shouldBeCalled();
//	  $this->configFactory->getEditable('the_provider.the_config_prefix.foo')
//	    ->willReturn($config_object->reveal())
//	    ->shouldBeCalled();
//
//	  $this->entityQuery->condition('uuid', NULL)->willReturn($this->entityQuery);
//	  $this->entityQuery->execute()->willReturn(['baz']);
//
//	  $entity = $this->getMockEntity(['id' => 'foo']);
//	  $entity->setOriginalId('baz');
//	  $entity->enforceIsNew();
//	  $this->entityStorage->save($entity);
//	}
func ConfigEntityStorageTest_testSaveNoMismatch(t *testing.T) {
	immutableConfigObject := &fakeConfigObject{isNew: true}

	record := phparray.Of("id", "foo", "uuid", nil, "dependencies", phparray.New(), "langcode", "en", "status", true)
	configObject := &fakeConfigObject{data: record.Copy()}
	expectConfigSaved(t, configObject, record)

	expectListInvalidation(t)

	cf := cest.configFactory
	cf.get["the_provider.the_config_prefix.baz"] = immutableConfigObject
	cf.editable["the_provider.the_config_prefix.foo"] = configObject
	t.Cleanup(func() {
		assert.True(t, slices.Contains(cf.getCalls, "the_provider.the_config_prefix.baz"), "get() shouldBeCalled()")
		assert.Equal(t, [][2]string{{"the_provider.the_config_prefix.baz", "the_provider.the_config_prefix.foo"}}, cf.renameCalls, "rename() shouldBeCalled()")
		assert.True(t, slices.Contains(cf.editCalls, "the_provider.the_config_prefix.foo"), "getEditable() shouldBeCalled()")
	})

	cest.entityQuery.result = phparray.List("baz")

	e := getMockEntity(t, phparray.Of("id", "foo"))
	e.SetOriginalID("baz")
	e.EnforceIsNew(true)
	_, err := cest.entityStorage.Save(context.Background(), e)
	assert.NoError(t, err)
	assert.Equal(t, [][2]any{{"uuid", nil}}, cest.entityQuery.conditions, "condition('uuid', NULL)")
}

// ConfigEntityStorageTest_testSaveChangedUuid ports:
//
//	public function testSaveChangedUuid(): void {
//	  $config_object = $this->prophesize(ImmutableConfig::class);
//	  $config_object->get()->willReturn(['id' => 'foo']);
//	  $config_object->get('id')->willReturn('foo');
//	  $config_object->isNew()->willReturn(FALSE);
//	  $config_object->getName()->willReturn('foo');
//	  $config_object->getCacheContexts()->willReturn([]);
//	  $config_object->getCacheTags()->willReturn(['config:foo']);
//	  $config_object->getCacheMaxAge()->willReturn(Cache::PERMANENT);
//
//	  $this->cacheTagsInvalidator->invalidateTags(Argument::cetera())
//	    ->shouldNotBeCalled();
//
//	  $this->configFactory->loadMultiple(['the_provider.the_config_prefix.foo'])
//	    ->willReturn([$config_object->reveal()]);
//	  $this->configFactory->get('the_provider.the_config_prefix.foo')
//	    ->willReturn($config_object->reveal());
//	  $this->configFactory->rename(Argument::cetera())->shouldNotBeCalled();
//
//	  $this->entityQuery->condition('uuid', 'baz')->willReturn($this->entityQuery);
//	  $this->entityQuery->execute()->willReturn(['foo']);
//
//	  $entity = $this->getMockEntity(['id' => 'foo']);
//
//	  $entity->set('uuid', 'baz');
//	  $this->expectException(ConfigDuplicateUUIDException::class);
//	  $this->expectExceptionMessage('when this entity already exists with UUID');
//	  $this->entityStorage->save($entity);
//	}
func ConfigEntityStorageTest_testSaveChangedUuid(t *testing.T) {
	configObject := &fakeConfigObject{name: "foo", data: phparray.Of("id", "foo"), isNew: false, cacheTags: []string{"config:foo"}}

	expectNoInvalidation(t)

	cf := cest.configFactory
	cf.loadMultiple["the_provider.the_config_prefix.foo"] = []entity.ConfigObject{configObject}
	cf.get["the_provider.the_config_prefix.foo"] = configObject
	t.Cleanup(func() { assert.Equal(t, 0, len(cf.renameCalls), "rename() shouldNotBeCalled()") })

	cest.entityQuery.result = phparray.List("foo")

	e := getMockEntity(t, phparray.Of("id", "foo"))

	_, err := e.Set("uuid", "baz")
	assert.NoError(t, err)
	_, err = cest.entityStorage.Save(context.Background(), e)
	assert.ErrorIs(t, err, config.ErrConfigDuplicateUUID)
	assert.ErrorContains(t, err, "when this entity already exists with UUID")
	assert.Equal(t, [][2]any{{"uuid", "baz"}}, cest.entityQuery.conditions, "condition('uuid', 'baz')")
}

// ConfigEntityStorageTest_testLoad ports:
//
//	public function testLoad(): void {
//	  $config_object = $this->prophesize(ImmutableConfig::class);
//	  $config_object->get()->willReturn(['id' => 'foo']);
//	  $config_object->get('id')->willReturn('foo');
//	  $config_object->getCacheContexts()->willReturn([]);
//	  $config_object->getCacheTags()->willReturn(['config:foo']);
//	  $config_object->getCacheMaxAge()->willReturn(Cache::PERMANENT);
//	  $config_object->getName()->willReturn('foo');
//
//	  $this->configFactory->loadMultiple(['the_provider.the_config_prefix.foo'])
//	    ->willReturn([$config_object->reveal()]);
//
//	  $entity = $this->entityStorage->load('foo');
//	  $this->assertInstanceOf(EntityInterface::class, $entity);
//	  $this->assertSame('foo', $entity->id());
//
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage(sprintf('Cannot load the "%s" entity with NULL ID.', $this->entityTypeId));
//	  $this->entityStorage->load(NULL);
//	}
func ConfigEntityStorageTest_testLoad(t *testing.T) {
	cest.configFactory.loadMultiple["the_provider.the_config_prefix.foo"] = []entity.ConfigObject{loadedConfig("foo", "foo")}

	ctx := context.Background()
	e, err := cest.entityStorage.Load(ctx, "foo")
	if !assert.NoError(t, err) {
		return
	}
	assert.True(t, e != nil, "assertInstanceOf(EntityInterface)")
	if e != nil {
		assert.Same(t, any("foo"), e.ID())
	}

	// adapt: \AssertionError is the LogicException Gopal's load() returns for a NULL ID.
	_, err = cest.entityStorage.Load(ctx, nil)
	assert.ErrorIs(t, err, coreentity.ErrLogic)
	assert.ErrorContains(t, err, fmt.Sprintf(`Cannot load the "%s" entity with NULL ID.`, cest.entityTypeID))
}

// ConfigEntityStorageTest_testLoadMultipleAll ports:
//
//	public function testLoadMultipleAll(): void {
//	  $foo_config_object = $this->prophesize(ImmutableConfig::class);
//	  $foo_config_object->get()->willReturn(['id' => 'foo']);
//	  $foo_config_object->get('id')->willReturn('foo');
//	  $foo_config_object->getCacheContexts()->willReturn([]);
//	  $foo_config_object->getCacheTags()->willReturn(['config:foo']);
//	  $foo_config_object->getCacheMaxAge()->willReturn(Cache::PERMANENT);
//	  $foo_config_object->getName()->willReturn('foo');
//
//	  $bar_config_object = $this->prophesize(ImmutableConfig::class);
//	  $bar_config_object->get()->willReturn(['id' => 'bar']);
//	  $bar_config_object->get('id')->willReturn('bar');
//	  $bar_config_object->getCacheContexts()->willReturn([]);
//	  $bar_config_object->getCacheTags()->willReturn(['config:bar']);
//	  $bar_config_object->getCacheMaxAge()->willReturn(Cache::PERMANENT);
//	  $bar_config_object->getName()->willReturn('foo');
//
//	  $this->configFactory->listAll('the_provider.the_config_prefix.')
//	    ->willReturn(['the_provider.the_config_prefix.foo', 'the_provider.the_config_prefix.bar']);
//	  $this->configFactory->loadMultiple(['the_provider.the_config_prefix.foo', 'the_provider.the_config_prefix.bar'])
//	    ->willReturn([$foo_config_object->reveal(), $bar_config_object->reveal()]);
//
//	  $entities = $this->entityStorage->loadMultiple();
//	  $expected['foo'] = 'foo';
//	  $expected['bar'] = 'bar';
//	  $this->assertContainsOnlyInstancesOf(EntityInterface::class, $entities);
//	  foreach ($entities as $id => $entity) {
//	    $this->assertSame($id, $entity->id());
//	    $this->assertSame($expected[$id], $entity->id());
//	  }
//	}
func ConfigEntityStorageTest_testLoadMultipleAll(t *testing.T) {
	fooConfigObject := loadedConfig("foo", "foo")
	barConfigObject := loadedConfig("bar", "foo")

	cf := cest.configFactory
	cf.listAll["the_provider.the_config_prefix."] = []string{"the_provider.the_config_prefix.foo", "the_provider.the_config_prefix.bar"}
	cf.loadMultiple["the_provider.the_config_prefix.foo,the_provider.the_config_prefix.bar"] = []entity.ConfigObject{fooConfigObject, barConfigObject}

	entities, err := cest.entityStorage.LoadMultiple(context.Background(), nil)
	if !assert.NoError(t, err) {
		return
	}
	// adapt: loadMultiple() returns a list; PHP's keys are the entity IDs, so the
	// "$id => $entity" check becomes the IDs in load order.
	expected := []any{"foo", "bar"}
	var ids []any
	for _, e := range entities {
		ids = append(ids, e.ID())
	}
	assert.Equal(t, expected, ids)
}

// ConfigEntityStorageTest_testLoadMultipleIds ports:
//
//	public function testLoadMultipleIds(): void {
//	  $config_object = $this->prophesize(ImmutableConfig::class);
//	  $config_object->get()->willReturn(['id' => 'foo']);
//	  $config_object->get('id')->willReturn('foo');
//	  $config_object->getCacheContexts()->willReturn([]);
//	  $config_object->getCacheTags()->willReturn(['config:foo']);
//	  $config_object->getCacheMaxAge()->willReturn(Cache::PERMANENT);
//	  $config_object->getName()->willReturn('foo');
//
//	  $this->configFactory->loadMultiple(['the_provider.the_config_prefix.foo'])
//	    ->willReturn([$config_object->reveal()]);
//
//	  $entities = $this->entityStorage->loadMultiple(['foo']);
//	  $this->assertContainsOnlyInstancesOf(EntityInterface::class, $entities);
//	  foreach ($entities as $id => $entity) {
//	    $this->assertSame($id, $entity->id());
//	  }
//	}
func ConfigEntityStorageTest_testLoadMultipleIds(t *testing.T) {
	cest.configFactory.loadMultiple["the_provider.the_config_prefix.foo"] = []entity.ConfigObject{loadedConfig("foo", "foo")}

	entities, err := cest.entityStorage.LoadMultiple(context.Background(), []any{"foo"})
	if !assert.NoError(t, err) {
		return
	}
	// adapt: the list's entities stand for PHP's $id => $entity.
	assert.Equal(t, 1, len(entities))
	for _, e := range entities {
		assert.Same(t, any("foo"), e.ID())
	}
}

// ConfigEntityStorageTest_testDelete ports:
//
//	public function testDelete(): void {
//	  // Dependencies are tested in
//	  // \Drupal\Tests\config\Kernel\ConfigDependencyTest.
//	  $this->configManager
//	    ->getConfigEntitiesToChangeOnDependencyRemoval('config', ['the_provider.the_config_prefix.foo'], FALSE)
//	    ->willReturn(['update' => [], 'delete' => [], 'unchanged' => []]);
//	  $this->configManager
//	    ->getConfigEntitiesToChangeOnDependencyRemoval('config', ['the_provider.the_config_prefix.bar'], FALSE)
//	    ->willReturn(['update' => [], 'delete' => [], 'unchanged' => []]);
//
//	  $entities = [];
//	  foreach (['foo', 'bar'] as $id) {
//	    $entity = $this->getMockEntity(['id' => $id]);
//	    $entities[] = $entity;
//
//	    $config_object = $this->prophesize(Config::class);
//	    $config_object->delete()->shouldBeCalled();
//
//	    $this->configFactory->getEditable("the_provider.the_config_prefix.$id")
//	      ->willReturn($config_object->reveal());
//
//	    $this->moduleHandler->invokeAll('test_entity_type_predelete', [$entity])
//	      ->shouldBeCalled();
//	    $this->moduleHandler->invokeAll('entity_predelete', [$entity, 'test_entity_type'])
//	      ->shouldBeCalled();
//
//	    $this->moduleHandler->invokeAll('test_entity_type_delete', [$entity])
//	      ->shouldBeCalled();
//	    $this->moduleHandler->invokeAll('entity_delete', [$entity, 'test_entity_type'])
//	      ->shouldBeCalled();
//	  }
//
//	  $this->cacheTagsInvalidator->invalidateTags([$this->entityTypeId . '_list'])
//	    ->shouldBeCalled();
//
//	  $this->entityStorage->delete($entities);
//	}
func ConfigEntityStorageTest_testDelete(t *testing.T) {
	// Dependencies are tested in
	// \Drupal\Tests\config\Kernel\ConfigDependencyTest.
	cest.configManager.names = []string{"the_provider.the_config_prefix.foo", "the_provider.the_config_prefix.bar"}

	var entities []coreentity.EntityInterface
	for _, id := range []string{"foo", "bar"} {
		e := getMockEntity(t, phparray.Of("id", id))
		entities = append(entities, e)

		configObject := &fakeConfigObject{}
		t.Cleanup(func() { assert.True(t, configObject.deleteCalls > 0, "delete() shouldBeCalled()") })

		cest.configFactory.editable["the_provider.the_config_prefix."+id] = configObject

		expectHooks(t, e, "predelete", "delete")
	}

	expectListInvalidation(t)

	assert.NoError(t, cest.entityStorage.Delete(context.Background(), entities))
}

// ConfigEntityStorageTest_testDeleteNothing ports:
//
//	public function testDeleteNothing(): void {
//	  $this->moduleHandler->invokeAll(Argument::cetera())->shouldNotBeCalled();
//
//	  $this->configFactory->get(Argument::cetera())->shouldNotBeCalled();
//	  $this->configFactory->getEditable(Argument::cetera())->shouldNotBeCalled();
//
//	  $this->cacheTagsInvalidator->invalidateTags(Argument::cetera())->shouldNotBeCalled();
//
//	  $this->entityStorage->delete([]);
//	}
func ConfigEntityStorageTest_testDeleteNothing(t *testing.T) {
	mh, cf := cest.moduleHandler, cest.configFactory
	t.Cleanup(func() {
		assert.Equal(t, 0, len(mh.invocations), "invokeAll() shouldNotBeCalled()")
		assert.Equal(t, 0, len(cf.getCalls), "get() shouldNotBeCalled()")
		assert.Equal(t, 0, len(cf.editCalls), "getEditable() shouldNotBeCalled()")
	})
	expectNoInvalidation(t)

	assert.NoError(t, cest.entityStorage.Delete(context.Background(), nil))
}

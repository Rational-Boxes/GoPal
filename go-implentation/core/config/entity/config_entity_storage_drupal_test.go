// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/ConfigEntityStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
	return nil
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
	return nil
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

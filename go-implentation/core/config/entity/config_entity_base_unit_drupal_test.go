// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/ConfigEntityBaseUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ConfigEntityBaseUnitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->id = $this->randomMachineName();
//	  $values = [
//	    'id' => $this->id,
//	    'langcode' => 'en',
//	    'uuid' => '3bb9ee60-bea5-4622-b89b-a63319d10b3a',
//	  ];
//	  $this->entityTypeId = $this->randomMachineName();
//	  $this->entityType = $this->createMock('\Drupal\Core\Config\Entity\ConfigEntityTypeInterface');
//	  $this->entityType->expects($this->any())
//	    ->method('getProvider')
//	    ->willReturn(static::PROVIDER);
//	  $this->entityType->expects($this->any())
//	    ->method('getConfigPrefix')
//	    ->willReturn('test_provider.' . $this->entityTypeId);
//
//	  $this->entityTypeManager = $this->createMock(EntityTypeManagerInterface::class);
//	  $this->entityTypeManager->expects($this->any())
//	    ->method('getDefinition')
//	    ->with($this->entityTypeId)
//	    ->willReturn($this->entityType);
//
//	  $this->uuid = $this->createMock('\Drupal\Component\Uuid\UuidInterface');
//
//	  $this->languageManager = $this->createMock('\Drupal\Core\Language\LanguageManagerInterface');
//	  $this->languageManager->expects($this->any())
//	    ->method('getLanguage')
//	    ->with('en')
//	    ->willReturn(new Language(['id' => 'en']));
//
//	  $this->cacheTagsInvalidator = $this->createMock('Drupal\Core\Cache\CacheTagsInvalidatorInterface');
//
//	  $this->typedConfigManager = $this->createMock('Drupal\Core\Config\TypedConfigManagerInterface');
//
//	  $this->moduleHandler = $this->prophesize(ModuleHandlerInterface::class);
//	  $this->themeHandler = $this->prophesize(ThemeHandlerInterface::class);
//
//	  $container = new ContainerBuilder();
//	  $container->set('entity_type.manager', $this->entityTypeManager);
//	  $container->set('uuid', $this->uuid);
//	  $container->set('language_manager', $this->languageManager);
//	  $container->set('cache_tags.invalidator', $this->cacheTagsInvalidator);
//	  $container->set('config.typed', $this->typedConfigManager);
//	  $container->set('module_handler', $this->moduleHandler->reveal());
//	  $container->set('theme_handler', $this->themeHandler->reveal());
//	  \Drupal::setContainer($container);
//
//	  $this->entity = $this->getMockBuilder(StubConfigEntity::class)
//	    ->setConstructorArgs([$values, $this->entityTypeId])
//	    ->onlyMethods([])
//	    ->getMock();
//	}
func ConfigEntityBaseUnitTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testCalculateDependencies ports:
//
//	public function testCalculateDependencies(): void {
//	  // Calculating dependencies will reset the dependencies array.
//	  $this->entity->set('dependencies', ['module' => ['node']]);
//	  $this->assertEmpty($this->entity->calculateDependencies()->getDependencies());
//
//	  // Calculating dependencies will reset the dependencies array using enforced
//	  // dependencies.
//	  $this->entity->set('dependencies', ['module' => ['node'], 'enforced' => ['module' => 'views']]);
//	  $dependencies = $this->entity->calculateDependencies()->getDependencies();
//	  $this->assertStringContainsString('views', $dependencies['module']);
//	  $this->assertStringNotContainsString('node', $dependencies['module']);
//	}
func ConfigEntityBaseUnitTest_testCalculateDependencies(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testPreSaveDuringSync ports:
//
//	public function testPreSaveDuringSync(): void {
//	  $this->moduleHandler->moduleExists('node')->willReturn(TRUE);
//
//	  $query = $this->createMock('\Drupal\Core\Entity\Query\QueryInterface');
//	  $storage = $this->createMock('\Drupal\Core\Config\Entity\ConfigEntityStorageInterface');
//
//	  $query->expects($this->any())
//	    ->method('execute')
//	    ->willReturn([]);
//	  $query->expects($this->any())
//	    ->method('condition')
//	    ->willReturn($query);
//	  $storage->expects($this->any())
//	    ->method('getQuery')
//	    ->willReturn($query);
//	  $storage->expects($this->any())
//	    ->method('loadUnchanged')
//	    ->willReturn($this->entity);
//
//	  // Saving an entity will not reset the dependencies array during config
//	  // synchronization.
//	  $this->entity->set('dependencies', ['module' => ['node']]);
//	  $this->entity->preSave($storage);
//	  $this->assertEmpty($this->entity->getDependencies());
//
//	  $this->entity->setSyncing(TRUE);
//	  $this->entity->set('dependencies', ['module' => ['node']]);
//	  $this->entity->preSave($storage);
//	  $dependencies = $this->entity->getDependencies();
//	  $this->assertContains('node', $dependencies['module']);
//	}
func ConfigEntityBaseUnitTest_testPreSaveDuringSync(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testAddDependency ports:
//
//	public function testAddDependency(): void {
//	  $method = new \ReflectionMethod('\Drupal\Core\Config\Entity\ConfigEntityBase', 'addDependency');
//	  $method->invoke($this->entity, 'module', static::PROVIDER);
//	  $method->invoke($this->entity, 'module', 'core');
//	  $method->invoke($this->entity, 'module', 'node');
//	  $dependencies = $this->entity->getDependencies();
//	  $this->assertNotContains(static::PROVIDER, $dependencies['module']);
//	  $this->assertNotContains('core', $dependencies['module']);
//	  $this->assertContains('node', $dependencies['module']);
//
//	  // Test sorting of dependencies.
//	  $method->invoke($this->entity, 'module', 'action');
//	  $dependencies = $this->entity->getDependencies();
//	  $this->assertEquals(['action', 'node'], $dependencies['module']);
//
//	  // Test sorting of dependency types.
//	  $method->invoke($this->entity, 'entity', 'system.action.id');
//	  $dependencies = $this->entity->getDependencies();
//	  $this->assertEquals(['entity', 'module'], array_keys($dependencies));
//	}
func ConfigEntityBaseUnitTest_testAddDependency(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testCalculateDependenciesWithPluginCollections ports:
//
//	#[DataProvider('providerCalculateDependenciesWithPluginCollections')]
//	public function testCalculateDependenciesWithPluginCollections(array $definition, array $expected_dependencies): void {
//	  $this->moduleHandler->moduleExists('the_provider_of_the_entity_type')->willReturn(TRUE);
//	  $this->moduleHandler->moduleExists('test')->willReturn(TRUE);
//	  $this->moduleHandler->moduleExists('test_theme')->willReturn(FALSE);
//
//	  $this->themeHandler->themeExists('test_theme')->willReturn(TRUE);
//
//	  $values = [];
//	  $this->entity = $this->getMockBuilder('\Drupal\Tests\Core\Config\Entity\Fixtures\ConfigEntityBaseWithPluginCollections')
//	    ->setConstructorArgs([$values, $this->entityTypeId])
//	    ->onlyMethods(['getPluginCollections'])
//	    ->getMock();
//
//	  // Create a configurable plugin that would add a dependency.
//	  $instance_id = $this->randomMachineName();
//	  $instance = new TestConfigurablePlugin([], $instance_id, $definition);
//
//	  // Create a plugin collection to contain the instance.
//	  $pluginCollection = $this->getMockBuilder('\Drupal\Core\Plugin\DefaultLazyPluginCollection')
//	    ->disableOriginalConstructor()
//	    ->onlyMethods(['get'])
//	    ->getMock();
//	  $pluginCollection->expects($this->atLeastOnce())
//	    ->method('get')
//	    ->with($instance_id)
//	    ->willReturn($instance);
//	  $pluginCollection->addInstanceId($instance_id);
//
//	  // Return the mocked plugin collection.
//	  $this->entity->expects($this->once())
//	    ->method('getPluginCollections')
//	    ->willReturn([$pluginCollection]);
//
//	  $this->assertEquals($expected_dependencies, $this->entity->calculateDependencies()->getDependencies());
//	}
func ConfigEntityBaseUnitTest_testCalculateDependenciesWithPluginCollections(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testOnDependencyRemovalWithPluginCollections ports:
//
//	#[DataProvider('providerOnDependencyRemovalWithPluginCollections')]
//	public function testOnDependencyRemovalWithPluginCollections(
//	  RemovableDependentPluginReturn $on_dependency_removal_status,
//	  array $dependencies_after_removal,
//	  bool $expectation,
//	): void {
//	  $dependencies = ['config' => ['bar', 'baz']];
//	  // Create an entity with a plugin to test.
//	  $instance = $this->getMockBuilder('Drupal\Tests\Core\Plugin\Fixtures\TestConfigurablePlugin')
//	    ->setConstructorArgs([[], $this->randomMachineName(), ['provider' => 'foo']])
//	    ->onlyMethods(['calculateDependencies', 'onCollectionDependencyRemoval'])
//	    ->getMock();
//
//	  // Make sure the plugin's onCollectionDependencyRemoval() method is invoked
//	  // from $entity->onDependencyRemoval().
//	  $instance
//	    ->expects($this->exactly(1))
//	    ->method('onCollectionDependencyRemoval')
//	    ->willReturnCallback(
//	      static fn (array $dependencies): RemovableDependentPluginReturn => $on_dependency_removal_status
//	    );
//
//	  // The calculateDependencies() method will be called before and after
//	  // onCollectionDependencyRemoval(), so determine what
//	  // calculateDependencies() should return based on when the call is made.
//	  $before_on_dependency_removal = TRUE;
//
//	  // If the plugin should be removed from the collection, then
//	  // the plugin's calculateDependencies() should be called only once, when the
//	  // entity's dependencies are calculated before the call to
//	  // $entity->onDependencyRemoval(). Otherwise, if the plugin is not removed,
//	  // the plugin's calculateDependencies() should be called before and after
//	  // $entity->onDependencyRemoval().
//	  $instance
//	    ->expects($on_dependency_removal_status == RemovableDependentPluginReturn::Remove ? $this->once() : $this->exactly(2))
//	    ->method('calculateDependencies')
//	    ->willReturnCallback(static function () use (&$before_on_dependency_removal, $dependencies, $dependencies_after_removal): array {
//	      return $before_on_dependency_removal ? $dependencies : $dependencies_after_removal;
//	    });
//
//	  // Confirm the calculated entity dependencies before removing dependencies.
//	  $entity = $this->getMockEntityWithPluginCollection($instance);
//	  $collections = $entity->getPluginCollections();
//	  $collection = reset($collections);
//	  $this->assertEquals(1, count($collection));
//	  $entity->calculateDependencies();
//	  $calculated_dependencies = $entity->getDependencies();
//	  $this->assertEquals($dependencies, $calculated_dependencies);
//
//	  // Confirm the calculated entity dependencies after removing dependencies.
//	  $before_on_dependency_removal = FALSE;
//	  $changed = $entity->onDependencyRemoval($dependencies);
//	  $entity->calculateDependencies();
//	  $recalculated_dependencies = $entity->getDependencies();
//	  // If the plugin has been removed from the collection, then the collection
//	  // should be empty. Otherwise, there should be one plugin instance in the
//	  // collection.
//	  $this->assertEquals($on_dependency_removal_status == RemovableDependentPluginReturn::Remove ? 0 : 1, count($collection));
//	  $this->assertEquals($dependencies_after_removal, $recalculated_dependencies);
//	  $this->assertEquals($expectation, $changed);
//	}
func ConfigEntityBaseUnitTest_testOnDependencyRemovalWithPluginCollections(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testCalculateDependenciesWithThirdPartySettings ports:
//
//	public function testCalculateDependenciesWithThirdPartySettings(): void {
//	  $this->entity = $this->getMockBuilder(StubConfigEntity::class)
//	    ->setConstructorArgs([[], $this->entityTypeId])
//	    ->onlyMethods([])
//	    ->getMock();
//	  $this->entity->setThirdPartySetting('test_provider', 'test', 'test');
//	  $this->entity->setThirdPartySetting('test_provider2', 'test', 'test');
//	  $this->entity->setThirdPartySetting(static::PROVIDER, 'test', 'test');
//
//	  $this->assertEquals(['test_provider', 'test_provider2'], $this->entity->calculateDependencies()->getDependencies()['module']);
//	  $changed = $this->entity->onDependencyRemoval(['module' => ['test_provider2']]);
//	  $this->assertTrue($changed, 'Calling onDependencyRemoval with an existing third party dependency provider returns TRUE.');
//	  $changed = $this->entity->onDependencyRemoval(['module' => ['test_provider3']]);
//	  $this->assertFalse($changed, 'Calling onDependencyRemoval with a non-existing third party dependency provider returns FALSE.');
//	  $this->assertEquals(['test_provider'], $this->entity->calculateDependencies()->getDependencies()['module']);
//	}
func ConfigEntityBaseUnitTest_testCalculateDependenciesWithThirdPartySettings(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testSleepWithPluginCollections ports:
//
//	public function testSleepWithPluginCollections(): void {
//	  $instance_id = 'the_instance_id';
//	  $instance = new TestConfigurablePlugin([], $instance_id, []);
//
//	  $plugin_manager = $this->prophesize(PluginManagerInterface::class);
//	  $plugin_manager->createInstance($instance_id, Argument::any())->willReturn($instance);
//
//	  // Also set up a container with the plugin manager so that we can assert
//	  // that the plugin manager itself is also not serialized.
//	  $container = TestKernel::setContainerWithKernel();
//	  $container->set('plugin.manager.foo', $plugin_manager->reveal());
//
//	  $entity_values = [
//	    'the_plugin_collection_config' => [
//	      $instance_id => [
//	        'id' => $instance_id,
//	        'foo' => 'original_value',
//	      ],
//	    ],
//	  ];
//	  $entity = new TestConfigEntityWithPluginCollections($entity_values, $this->entityTypeId);
//	  $entity->setPluginManager($plugin_manager->reveal());
//
//	  // After creating the entity, change the plugin configuration.
//	  $instance->setConfiguration(['id' => $instance_id, 'foo' => 'new_value']);
//
//	  // After changing the plugin configuration, the entity still has the
//	  // original value.
//	  $expected_plugin_config = [$instance_id => ['id' => $instance_id, 'foo' => 'original_value']];
//	  $this->assertSame($expected_plugin_config, $entity->get('the_plugin_collection_config'));
//
//	  // Ensure the plugin collection and manager is not stored.
//	  $vars = $entity->__sleep();
//	  $this->assertNotContains('pluginCollection', $vars);
//	  $this->assertNotContains('pluginManager', $vars);
//	  $this->assertSame(['pluginManager' => 'plugin.manager.foo'], $entity->get('_serviceIds'));
//
//	  $expected_plugin_config = [$instance_id => ['id' => $instance_id, 'foo' => 'new_value']];
//	  // Ensure the updated values are stored in the entity.
//	  $this->assertSame($expected_plugin_config, $entity->get('the_plugin_collection_config'));
//	}
func ConfigEntityBaseUnitTest_testSleepWithPluginCollections(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testGetOriginalId ports:
//
//	public function testGetOriginalId(): void {
//	  $new_id = $this->randomMachineName();
//	  $this->entity->set('id', $new_id);
//	  $this->assertSame($this->id, $this->entity->getOriginalId());
//	  $this->assertSame($this->entity, $this->entity->setOriginalId($new_id));
//	  $this->assertSame($new_id, $this->entity->getOriginalId());
//
//	  // Check that setOriginalId() does not change the entity "isNew" status.
//	  $this->assertFalse($this->entity->isNew());
//	  $this->entity->setOriginalId($this->randomMachineName());
//	  $this->assertFalse($this->entity->isNew());
//	  $this->entity->enforceIsNew();
//	  $this->assertTrue($this->entity->isNew());
//	  $this->entity->setOriginalId($this->randomMachineName());
//	  $this->assertTrue($this->entity->isNew());
//	}
func ConfigEntityBaseUnitTest_testGetOriginalId(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testIsNew ports:
//
//	public function testIsNew(): void {
//	  $this->assertFalse($this->entity->isNew());
//	  $this->assertSame($this->entity, $this->entity->enforceIsNew());
//	  $this->assertTrue($this->entity->isNew());
//	  $this->entity->enforceIsNew(FALSE);
//	  $this->assertFalse($this->entity->isNew());
//	}
func ConfigEntityBaseUnitTest_testIsNew(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testGet ports:
//
//	public function testGet(): void {
//	  $name = 'id';
//	  $value = $this->randomMachineName();
//	  $this->assertSame($this->id, $this->entity->get($name));
//	  $this->assertSame($this->entity, $this->entity->set($name, $value));
//	  $this->assertSame($value, $this->entity->get($name));
//	}
func ConfigEntityBaseUnitTest_testGet(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testSetStatus ports:
//
//	public function testSetStatus(): void {
//	  $this->assertTrue($this->entity->status());
//	  $this->assertSame($this->entity, $this->entity->setStatus(FALSE));
//	  $this->assertFalse($this->entity->status());
//	  $this->entity->setStatus(TRUE);
//	  $this->assertTrue($this->entity->status());
//	}
func ConfigEntityBaseUnitTest_testSetStatus(t *testing.T) any {
	testkit.TODO(t)
	return nil
}

// ConfigEntityBaseUnitTest_testEnable ports:
//
//	#[Depends('testSetStatus')]
//	public function testEnable(): void {
//	  $this->entity->setStatus(FALSE);
//	  $this->assertSame($this->entity, $this->entity->enable());
//	  $this->assertTrue($this->entity->status());
//	}
func ConfigEntityBaseUnitTest_testEnable(t *testing.T, testSetStatus any) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testDisable ports:
//
//	#[Depends('testSetStatus')]
//	public function testDisable(): void {
//	  $this->entity->setStatus(TRUE);
//	  $this->assertSame($this->entity, $this->entity->disable());
//	  $this->assertFalse($this->entity->status());
//	}
func ConfigEntityBaseUnitTest_testDisable(t *testing.T, testSetStatus any) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testIsSyncing ports:
//
//	public function testIsSyncing(): void {
//	  $this->assertFalse($this->entity->isSyncing());
//	  $this->assertSame($this->entity, $this->entity->setSyncing(TRUE));
//	  $this->assertTrue($this->entity->isSyncing());
//	  $this->entity->setSyncing(FALSE);
//	  $this->assertFalse($this->entity->isSyncing());
//	}
func ConfigEntityBaseUnitTest_testIsSyncing(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testCreateDuplicate ports:
//
//	public function testCreateDuplicate(): void {
//	  $this->entityType->expects($this->exactly(2))
//	    ->method('getKey')
//	    ->willReturnMap([
//	      ['id', 'id'],
//	      ['uuid', 'uuid'],
//	    ]);
//
//	  $this->entityType->expects($this->once())
//	    ->method('hasKey')
//	    ->with('uuid')
//	    ->willReturn(TRUE);
//
//	  $new_uuid = '8607ef21-42bc-4913-978f-8c06207b0395';
//	  $this->uuid->expects($this->once())
//	    ->method('generate')
//	    ->willReturn($new_uuid);
//
//	  $duplicate = $this->entity->createDuplicate();
//	  $this->assertInstanceOf('\Drupal\Core\Entity\EntityBase', $duplicate);
//	  $this->assertNotSame($this->entity, $duplicate);
//	  $this->assertFalse($this->entity->isNew());
//	  $this->assertTrue($duplicate->isNew());
//	  $this->assertNull($duplicate->id());
//	  $this->assertNull($duplicate->getOriginalId());
//	  $this->assertNotEquals($this->entity->uuid(), $duplicate->uuid());
//	  $this->assertSame($new_uuid, $duplicate->uuid());
//
//	  $this->moduleHandler->invokeAll($this->entityTypeId . '_duplicate', [$duplicate, $this->entity])
//	    ->shouldHaveBeenCalled();
//	  $this->moduleHandler->invokeAll('entity_duplicate', [$duplicate, $this->entity])
//	    ->shouldHaveBeenCalled();
//	}
func ConfigEntityBaseUnitTest_testCreateDuplicate(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testSort ports:
//
//	public function testSort(): void {
//	  $this->entityType->expects($this->atLeastOnce())
//	    ->method('getKey')
//	    ->with('label')
//	    ->willReturn('label');
//
//	  $entity_a = new SortTestConfigEntityWithWeight(['label' => 'foo'], $this->entityTypeId);
//	  $entity_b = new SortTestConfigEntityWithWeight(['label' => 'bar'], $this->entityTypeId);
//
//	  // Test sorting by label.
//	  $list = [$entity_a, $entity_b];
//	  usort($list, '\Drupal\Core\Config\Entity\ConfigEntityBase::sort');
//	  $this->assertSame($entity_b, $list[0]);
//
//	  $list = [$entity_b, $entity_a];
//	  usort($list, '\Drupal\Core\Config\Entity\ConfigEntityBase::sort');
//	  $this->assertSame($entity_b, $list[0]);
//
//	  // Test sorting by weight.
//	  $entity_a->weight = 0;
//	  $entity_b->weight = 1;
//	  $list = [$entity_b, $entity_a];
//	  usort($list, '\Drupal\Core\Config\Entity\ConfigEntityBase::sort');
//	  $this->assertSame($entity_a, $list[0]);
//
//	  $list = [$entity_a, $entity_b];
//	  usort($list, '\Drupal\Core\Config\Entity\ConfigEntityBase::sort');
//	  $this->assertSame($entity_a, $list[0]);
//	}
func ConfigEntityBaseUnitTest_testSort(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testToArray ports:
//
//	public function testToArray(): void {
//	  $this->typedConfigManager->expects($this->never())
//	    ->method('getDefinition');
//	  $this->entityType->expects($this->any())
//	    ->method('getPropertiesToExport')
//	    ->willReturn(['id' => 'configId', 'dependencies' => 'dependencies']);
//	  $properties = $this->entity->toArray();
//	  $this->assertIsArray($properties);
//	  $this->assertEquals(['configId' => $this->entity->id(), 'dependencies' => []], $properties);
//	}
func ConfigEntityBaseUnitTest_testToArray(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testToArrayIdKey ports:
//
//	public function testToArrayIdKey(): void {
//	  $entity = $this->getMockBuilder(StubConfigEntity::class)
//	    ->setConstructorArgs([[], $this->entityTypeId])
//	    ->onlyMethods(['id', 'get'])
//	    ->getMock();
//	  $entity->expects($this->atLeastOnce())
//	    ->method('id')
//	    ->willReturn($this->id);
//	  $entity->expects($this->once())
//	    ->method('get')
//	    ->with('dependencies')
//	    ->willReturn([]);
//	  $this->typedConfigManager->expects($this->never())
//	    ->method('getDefinition');
//	  $this->entityType->expects($this->any())
//	    ->method('getPropertiesToExport')
//	    ->willReturn(['id' => 'configId', 'dependencies' => 'dependencies']);
//	  $this->entityType->expects($this->once())
//	    ->method('getKey')
//	    ->with('id')
//	    ->willReturn('id');
//	  $properties = $entity->toArray();
//	  $this->assertIsArray($properties);
//	  $this->assertEquals(['configId' => $entity->id(), 'dependencies' => []], $properties);
//	}
func ConfigEntityBaseUnitTest_testToArrayIdKey(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testThirdPartySettings ports:
//
//	public function testThirdPartySettings(): void {
//	  $key = 'test';
//	  $third_party = 'test_provider';
//	  $value = $this->getRandomGenerator()->string();
//
//	  // Test getThirdPartySetting() with no settings.
//	  $this->assertEquals($value, $this->entity->getThirdPartySetting($third_party, $key, $value));
//	  $this->assertNull($this->entity->getThirdPartySetting($third_party, $key));
//
//	  // Test setThirdPartySetting().
//	  $this->entity->setThirdPartySetting($third_party, $key, $value);
//	  $this->assertEquals($value, $this->entity->getThirdPartySetting($third_party, $key));
//	  $this->assertEquals($value, $this->entity->getThirdPartySetting($third_party, $key, $this->getRandomGenerator()->string()));
//
//	  // Test getThirdPartySettings().
//	  $this->entity->setThirdPartySetting($third_party, 'test2', 'value2');
//	  $this->assertEquals([$key => $value, 'test2' => 'value2'], $this->entity->getThirdPartySettings($third_party));
//
//	  // Test getThirdPartyProviders().
//	  $this->entity->setThirdPartySetting('test_provider2', $key, $value);
//	  $this->assertEquals([$third_party, 'test_provider2'], $this->entity->getThirdPartyProviders());
//
//	  // Test unsetThirdPartyProviders().
//	  $this->entity->unsetThirdPartySetting('test_provider2', $key);
//	  $this->assertEquals([$third_party], $this->entity->getThirdPartyProviders());
//	}
func ConfigEntityBaseUnitTest_testThirdPartySettings(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testToArraySchemaException ports:
//
//	public function testToArraySchemaException(): void {
//	  $this->entityType->expects($this->any())
//	    ->method('getPropertiesToExport')
//	    ->willReturn(NULL);
//	  $this->entityType->expects($this->any())
//	    ->method('getClass')
//	    ->willReturn("FooConfigEntity");
//	  $this->expectException(SchemaIncompleteException::class);
//	  $this->expectExceptionMessage("Entity type 'FooConfigEntity' is missing 'config_export' definition in its annotation");
//	  $this->entity->toArray();
//	}
func ConfigEntityBaseUnitTest_testToArraySchemaException(t *testing.T) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testSetWithPluginCollections ports:
//
//	#[DataProvider('providerTestSetAndPreSaveWithPluginCollections')]
//	public function testSetWithPluginCollections(bool $syncing, string $expected_value): void {
//	  $instance_id = 'the_instance_id';
//	  $instance = new TestConfigurablePlugin(['foo' => 'original_value'], $instance_id, []);
//
//	  $plugin_manager = $this->prophesize(PluginManagerInterface::class);
//	  if ($syncing) {
//	    $plugin_manager->createInstance(Argument::cetera())->shouldNotBeCalled();
//	  }
//	  else {
//	    $plugin_manager->createInstance($instance_id, Argument::any())->willReturn($instance);
//	  }
//
//	  $entity_values = [
//	    'the_plugin_collection_config' => [
//	      $instance_id => [
//	        'id' => $instance_id,
//	        'foo' => 'original_value',
//	      ],
//	    ],
//	  ];
//	  $entity = new TestConfigEntityWithPluginCollections($entity_values, $this->entityTypeId);
//	  $entity->setSyncing($syncing);
//	  $entity->setPluginManager($plugin_manager->reveal());
//
//	  // After creating the entity, change the configuration using the entity.
//	  $entity->set('the_plugin_collection_config', [$instance_id => ['id' => $instance_id, 'foo' => 'new_value']]);
//
//	  $this->assertSame($expected_value, $instance->getConfiguration()['foo']);
//	}
func ConfigEntityBaseUnitTest_testSetWithPluginCollections(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testPreSaveWithPluginCollections ports:
//
//	#[DataProvider('providerTestSetAndPreSaveWithPluginCollections')]
//	public function testPreSaveWithPluginCollections(bool $syncing, string $expected_value): void {
//	  $instance_id = 'the_instance_id';
//	  $instance = new TestConfigurablePlugin(['foo' => 'original_value'], $instance_id, ['provider' => 'core']);
//
//	  $plugin_manager = $this->prophesize(PluginManagerInterface::class);
//	  if ($syncing) {
//	    $plugin_manager->createInstance(Argument::cetera())->shouldNotBeCalled();
//	  }
//	  else {
//	    $plugin_manager->createInstance($instance_id, Argument::any())->willReturn($instance);
//	  }
//
//	  $entity_values = [
//	    'the_plugin_collection_config' => [
//	      $instance_id => [
//	        'id' => $instance_id,
//	        'foo' => 'original_value',
//	      ],
//	    ],
//	  ];
//	  $entity = new TestConfigEntityWithPluginCollections($entity_values, $this->entityTypeId);
//	  $entity->setSyncing($syncing);
//	  $entity->setPluginManager($plugin_manager->reveal());
//
//	  // After creating the entity, change the plugin configuration.
//	  $instance->setConfiguration(['foo' => 'new_value']);
//
//	  $query = $this->createMock('\Drupal\Core\Entity\Query\QueryInterface');
//	  $storage = $this->createMock('\Drupal\Core\Config\Entity\ConfigEntityStorageInterface');
//
//	  $query->expects($this->any())
//	    ->method('execute')
//	    ->willReturn([]);
//	  $query->expects($this->any())
//	    ->method('condition')
//	    ->willReturn($query);
//	  $storage->expects($this->any())
//	    ->method('getQuery')
//	    ->willReturn($query);
//	  $storage->expects($this->any())
//	    ->method('loadUnchanged')
//	    ->willReturn($entity);
//
//	  $entity->preSave($storage);
//
//	  $this->assertSame($expected_value, $entity->get('the_plugin_collection_config')[$instance_id]['foo']);
//	}
func ConfigEntityBaseUnitTest_testPreSaveWithPluginCollections(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// ConfigEntityBaseUnitTest_testTrustDataDeprecations ports:
//
//	#[IgnoreDeprecations]
//	public function testTrustDataDeprecations(): void {
//	  $this->expectUserDeprecationMessage('Drupal\\Core\\Config\\Entity\\ConfigEntityBase::trustData() is deprecated in drupal:11.4.0 and is removed from drupal:13.0.0. There is no replacement. See https://www.drupal.org/node/3348180');
//	  $this->assertFalse($this->entity->hasTrustedData());
//	  $this->entity->trustData();
//	  $this->assertTrue($this->entity->hasTrustedData());
//	}
func ConfigEntityBaseUnitTest_testTrustDataDeprecations(t *testing.T) {
	testkit.TODO(t)
}

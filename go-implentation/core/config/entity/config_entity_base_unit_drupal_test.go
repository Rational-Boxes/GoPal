// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Entity/ConfigEntityBaseUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"context"
	"slices"
	"sort"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	coreentity "github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/plugin"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// provider is ConfigEntityBaseUnitTest::PROVIDER.
const provider = "the_provider_of_the_entity_type"

// cebt holds the test's properties.
var cebt struct {
	entity            *entity.StubConfigEntity
	entityType        *mockConfigEntityType
	entityTypeManager *fakeEntityTypeManager
	entityTypeID      string
	uuid              *fakeUUID
	languageManager   *fakeLanguageManager
	id                string
	invalidator       *fakeInvalidator
	moduleHandler     *fakeModuleHandler
	themeHandler      *fakeThemeHandler
	services          *coreentity.Services
}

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
	testkit.UnitTestCaseSetUp(t)
	c := &cebt
	c.id = testkit.RandomMachineName(t, 8)
	values := phparray.Of("id", c.id, "langcode", "en", "uuid", "3bb9ee60-bea5-4622-b89b-a63319d10b3a")
	c.entityTypeID = testkit.RandomMachineName(t, 8)
	base, err := entity.NewConfigEntityType(phparray.Of("id", c.entityTypeID))
	if err != nil {
		t.Fatal(err)
	}
	c.entityType = &mockConfigEntityType{ConfigEntityType: base, provider: provider,
		configPrefix: "test_provider." + c.entityTypeID, keys: map[string]string{}, hasKeys: map[string]bool{}}
	c.entityTypeManager = &fakeEntityTypeManager{defs: map[string]coreentity.EntityTypeInterface{c.entityTypeID: c.entityType}}
	c.uuid = &fakeUUID{}
	c.languageManager = &fakeLanguageManager{languages: map[string]*language.Language{"en": language.New(language.Values{ID: "en"})}}
	c.invalidator = &fakeInvalidator{}
	c.moduleHandler = &fakeModuleHandler{modules: map[string]bool{}}
	c.themeHandler = &fakeThemeHandler{themes: map[string]bool{}}
	// adapt: the container becomes the entities' Services; the typed config manager is not
	// used by ConfigEntityBase in Gopal (testToArray checks it is never called in PHP).
	c.services = &coreentity.Services{EntityTypeManager: c.entityTypeManager, UUID: c.uuid,
		LanguageManager: c.languageManager, CacheTagsInvalidator: c.invalidator,
		ModuleHandler: c.moduleHandler, ThemeHandler: c.themeHandler}
	c.entity = entity.NewStubConfigEntity(values, c.entityTypeID, c.services)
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
	ctx := context.Background()
	e := cebt.entity
	// Calculating dependencies will reset the dependencies array.
	e.Set("dependencies", phparray.Of("module", phparray.List("node")))
	_, err := e.CalculateDependencies(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 0, e.Dependencies().Len(), "assertEmpty")

	// Calculating dependencies will reset the dependencies array using enforced
	// dependencies.
	e.Set("dependencies", phparray.Of("module", phparray.List("node"), "enforced", phparray.Of("module", "views")))
	_, err = e.CalculateDependencies(ctx)
	assert.NoError(t, err)
	dependencies := e.Dependencies()
	assert.Contains(t, "views", phparray.ScalarString(dependencies.Value("module")))
	assert.NotContains(t, "node", phparray.ScalarString(dependencies.Value("module")))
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
	ctx := context.Background()
	cebt.moduleHandler.modules["node"] = true
	query := &fakeQuery{}
	storage := &fakeStorage{query: query, unchanged: cebt.entity}

	// Saving an entity will not reset the dependencies array during config
	// synchronization.
	cebt.entity.Set("dependencies", phparray.Of("module", phparray.List("node")))
	assert.NoError(t, cebt.entity.PreSave(ctx, storage))
	assert.Equal(t, 0, cebt.entity.Dependencies().Len(), "assertEmpty")

	cebt.entity.SetSyncing(true)
	cebt.entity.Set("dependencies", phparray.Of("module", phparray.List("node")))
	assert.NoError(t, cebt.entity.PreSave(ctx, storage))
	dependencies := cebt.entity.Dependencies()
	assert.True(t, listContains(dependencies.Value("module"), "node"), "assertContains('node', $dependencies['module'])")
}

// listContains is assertContains() on a PHP list.
func listContains(list any, needle any) bool {
	a, ok := list.(*phparray.Array)
	if !ok {
		return false
	}
	return slices.ContainsFunc(a.Values(), func(v any) bool { return phparray.Identical(v, needle) })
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
	// adapt: the protected addDependency(), called by reflection, is exported.
	e := cebt.entity
	e.AddDependency("module", provider)
	e.AddDependency("module", "core")
	e.AddDependency("module", "node")
	dependencies := e.Dependencies()
	assert.False(t, listContains(dependencies.Value("module"), provider))
	assert.False(t, listContains(dependencies.Value("module"), "core"))
	assert.True(t, listContains(dependencies.Value("module"), "node"))

	// Test sorting of dependencies.
	e.AddDependency("module", "action")
	dependencies = e.Dependencies()
	assert.Equal(t, phparray.List("action", "node"), dependencies.Value("module").(*phparray.Array))

	// Test sorting of dependency types.
	e.AddDependency("entity", "system.action.id")
	dependencies = e.Dependencies()
	assert.Equal(t, []any{"entity", "module"}, dependencies.Keys())
}

// randomProviderValues replaces the provider's `'a' . Random::machineName(n)` values: each
// source gets one random value per data set, as PHP evaluates each variable once.
func randomProviderValues(t *testing.T, v any, seen map[string]string) any {
	switch x := v.(type) {
	case testkit.PHP:
		if r, ok := seen[x.Source]; ok {
			return r
		}
		var r string
		switch x.Source {
		case "'a' . Random::machineName(10)":
			r = "a" + testkit.RandomMachineName(t, 10)
		case "'a' . Random::machineName(11)":
			r = "a" + testkit.RandomMachineName(t, 11)
		default:
			t.Fatalf("untranslated provider value %s", x.Source)
		}
		seen[x.Source] = r
		return r
	case testkit.List:
		out := testkit.List{}
		for _, e := range x {
			out = append(out, randomProviderValues(t, e, seen))
		}
		return out
	case testkit.Map:
		out := testkit.Map{}
		for _, p := range x {
			p.Value = randomProviderValues(t, p.Value, seen)
			out = append(out, p)
		}
		return out
	}
	return v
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
	seen := map[string]string{}
	definition := testkit.ToArray(randomProviderValues(t, a.Get(0, nil), seen))
	expectedDependencies := testkit.ToArray(randomProviderValues(t, a.Get(1, nil), seen))
	cebt.moduleHandler.modules["the_provider_of_the_entity_type"] = true
	cebt.moduleHandler.modules["test"] = true
	cebt.moduleHandler.modules["test_theme"] = false
	cebt.themeHandler.themes["test_theme"] = true

	e := newConfigEntityBaseWithPluginCollections(phparray.New(), cebt.entityTypeID, cebt.services)

	// Create a configurable plugin that would add a dependency.
	instanceID := testkit.RandomMachineName(t, 8)
	instance := newTestConfigurablePlugin(phparray.New(), instanceID, definition)

	// Create a plugin collection to contain the instance.
	pluginCollection := newMockPluginCollection(instanceID, instance)
	assert.NoError(t, pluginCollection.AddInstanceID(instanceID, nil))

	// Return the mocked plugin collection.
	e.collections = []entity.PluginCollection{{Key: int64(0), Collection: pluginCollection}}
	t.Cleanup(func() {
		assert.True(t, pluginCollection.getCalls >= 1, "get() expects atLeastOnce()")
		assert.Equal(t, 1, e.calls, "getPluginCollections() expects once()")
	})

	_, err := e.CalculateDependencies(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, expectedDependencies, e.Dependencies())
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
	statuses := map[string]plugin.RemovableDependentPluginReturn{
		"RemovableDependentPluginReturn::Changed":   plugin.Changed,
		"RemovableDependentPluginReturn::Remove":    plugin.Remove,
		"RemovableDependentPluginReturn::Unchanged": plugin.Unchanged,
	}
	status := statuses[a.Get(0, nil).(testkit.PHP).Source]
	dependenciesAfterRemoval := testkit.ToArray(a.Get(1, nil))
	expectation := a.Bool(2)

	dependencies := phparray.Of("config", phparray.List("bar", "baz"))
	// Create an entity with a plugin to test.
	instance := newTestConfigurablePlugin(phparray.New(), testkit.RandomMachineName(t, 8), phparray.Of("provider", "foo"))

	// Make sure the plugin's onCollectionDependencyRemoval() method is invoked
	// from $entity->onDependencyRemoval().
	instance.onRemoval = func(*phparray.Array) plugin.RemovableDependentPluginReturn { return status }

	// The calculateDependencies() method will be called before and after
	// onCollectionDependencyRemoval(), so determine what
	// calculateDependencies() should return based on when the call is made.
	beforeOnDependencyRemoval := true
	instance.calc = func() *phparray.Array {
		if beforeOnDependencyRemoval {
			return dependencies.Copy()
		}
		return dependenciesAfterRemoval.Copy()
	}
	wantCalc := 2
	if status == plugin.Remove {
		wantCalc = 1
	}
	t.Cleanup(func() {
		assert.Equal(t, 1, instance.onRemovalCalls, "onCollectionDependencyRemoval() expects exactly(1)")
		assert.Equal(t, wantCalc, instance.calcCalls, "calculateDependencies() call count")
	})

	// Confirm the calculated entity dependencies before removing dependencies.
	e := getMockEntityWithPluginCollection(t, instance)
	collections := e.PluginCollections()
	collection := collections[0].Collection
	assert.Equal(t, 1, collection.Count())
	ctx := context.Background()
	_, err := e.CalculateDependencies(ctx)
	assert.NoError(t, err)
	calculatedDependencies := e.Dependencies()
	assert.Equal(t, dependencies, calculatedDependencies)

	// Confirm the calculated entity dependencies after removing dependencies.
	beforeOnDependencyRemoval = false
	changed, err := e.OnDependencyRemoval(ctx, dependencies)
	assert.NoError(t, err)
	_, err = e.CalculateDependencies(ctx)
	assert.NoError(t, err)
	recalculatedDependencies := e.Dependencies()
	// If the plugin has been removed from the collection, then the collection
	// should be empty. Otherwise, there should be one plugin instance in the
	// collection.
	wantCount := 1
	if status == plugin.Remove {
		wantCount = 0
	}
	assert.Equal(t, wantCount, collection.Count())
	assert.Equal(t, dependenciesAfterRemoval, recalculatedDependencies)
	assert.Equal(t, expectation, changed)
}

// getMockEntityWithPluginCollection is getMockEntityWithPluginCollection().
func getMockEntityWithPluginCollection(t *testing.T, p *testConfigurablePlugin) *configEntityBaseWithPluginCollections {
	e := newConfigEntityBaseWithPluginCollections(phparray.New(), cebt.entityTypeID, cebt.services)
	pluginCollection := newMockPluginCollection(p.PluginID(), p)
	assert.NoError(t, pluginCollection.AddInstanceID(p.PluginID(), nil))
	e.collections = []entity.PluginCollection{{Key: int64(0), Collection: pluginCollection}}
	t.Cleanup(func() {
		assert.True(t, pluginCollection.getCalls >= 1, "get() expects atLeastOnce()")
		assert.True(t, e.calls >= 1, "getPluginCollections() expects atLeastOnce()")
	})
	return e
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
	ctx := context.Background()
	e := entity.NewStubConfigEntity(phparray.New(), cebt.entityTypeID, cebt.services)
	e.SetThirdPartySetting("test_provider", "test", "test")
	e.SetThirdPartySetting("test_provider2", "test", "test")
	e.SetThirdPartySetting(provider, "test", "test")

	_, err := e.CalculateDependencies(ctx)
	assert.NoError(t, err)
	assert.Equal(t, phparray.List("test_provider", "test_provider2"), e.Dependencies().Value("module").(*phparray.Array))
	changed, err := e.OnDependencyRemoval(ctx, phparray.Of("module", phparray.List("test_provider2")))
	assert.NoError(t, err)
	assert.True(t, changed, "Calling onDependencyRemoval with an existing third party dependency provider returns TRUE.")
	changed, err = e.OnDependencyRemoval(ctx, phparray.Of("module", phparray.List("test_provider3")))
	assert.NoError(t, err)
	assert.False(t, changed, "Calling onDependencyRemoval with a non-existing third party dependency provider returns FALSE.")
	_, err = e.CalculateDependencies(ctx)
	assert.NoError(t, err)
	assert.Equal(t, phparray.List("test_provider"), e.Dependencies().Value("module").(*phparray.Array))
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
	testkit.Skip(t, "__sleep() and DependencySerializationTrait's _serviceIds are PHP serialization; Gopal entities are not serialized with PHP's serialize()")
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
	e := cebt.entity
	newID := testkit.RandomMachineName(t, 8)
	e.Set("id", newID)
	assert.Same(t, any(cebt.id), e.OriginalID())
	assert.True(t, e.SetOriginalID(newID) == coreentity.EntityInterface(e), "assertSame($this->entity, setOriginalId())")
	assert.Same(t, any(newID), e.OriginalID())

	// Check that setOriginalId() does not change the entity "isNew" status.
	assert.False(t, e.IsNew())
	e.SetOriginalID(testkit.RandomMachineName(t, 8))
	assert.False(t, e.IsNew())
	e.EnforceIsNew(true)
	assert.True(t, e.IsNew())
	e.SetOriginalID(testkit.RandomMachineName(t, 8))
	assert.True(t, e.IsNew())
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
	e := cebt.entity
	assert.False(t, e.IsNew())
	assert.True(t, e.EnforceIsNew(true) == coreentity.EntityInterface(e), "assertSame($this->entity, enforceIsNew())")
	assert.True(t, e.IsNew())
	e.EnforceIsNew(false)
	assert.False(t, e.IsNew())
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
	e := cebt.entity
	name := "id"
	value := testkit.RandomMachineName(t, 8)
	assert.Same(t, any(cebt.id), e.Get(name))
	ret, err := e.Set(name, value)
	assert.NoError(t, err)
	assert.True(t, ret == entity.ConfigEntityInterface(e), "assertSame($this->entity, set())")
	assert.Same(t, any(value), e.Get(name))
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
	e := cebt.entity
	assert.True(t, e.Status())
	assert.True(t, e.SetStatus(false) == entity.ConfigEntityInterface(e), "assertSame($this->entity, setStatus())")
	assert.False(t, e.Status())
	e.SetStatus(true)
	assert.True(t, e.Status())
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
	e := cebt.entity
	e.SetStatus(false)
	assert.True(t, e.Enable() == entity.ConfigEntityInterface(e), "assertSame($this->entity, enable())")
	assert.True(t, e.Status())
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
	e := cebt.entity
	e.SetStatus(true)
	assert.True(t, e.Disable() == entity.ConfigEntityInterface(e), "assertSame($this->entity, disable())")
	assert.False(t, e.Status())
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
	e := cebt.entity
	assert.False(t, e.IsSyncing())
	assert.True(t, e.SetSyncing(true) == entity.ConfigEntityInterface(e), "assertSame($this->entity, setSyncing())")
	assert.True(t, e.IsSyncing())
	e.SetSyncing(false)
	assert.False(t, e.IsSyncing())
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
	cebt.entityType.keys["id"] = "id"
	cebt.entityType.keys["uuid"] = "uuid"
	cebt.entityType.hasKeys["uuid"] = true
	newUUID := "8607ef21-42bc-4913-978f-8c06207b0395"
	cebt.uuid.value = newUUID
	t.Cleanup(func() {
		assert.Equal(t, 2, len(cebt.entityType.keyCalls), "getKey() expects exactly(2)")
		assert.Equal(t, []string{"uuid"}, cebt.entityType.hasKeyCalls, "hasKey('uuid') expects once()")
		assert.Equal(t, 1, cebt.uuid.calls, "generate() expects once()")
	})

	e := cebt.entity
	duplicate, err := e.CreateDuplicate(context.Background())
	if !assert.NoError(t, err) {
		return
	}
	// adapt: assertInstanceOf(EntityBase) is "embeds coreentity.Base".
	assert.True(t, duplicate.EntityBase() != nil)
	assert.True(t, duplicate != coreentity.EntityInterface(e), "assertNotSame")
	assert.False(t, e.IsNew())
	assert.True(t, duplicate.IsNew())
	assert.Nil(t, duplicate.ID())
	assert.Nil(t, duplicate.OriginalID())
	assert.NotEqual(t, e.UUID(), duplicate.UUID())
	assert.Same(t, newUUID, duplicate.UUID())

	assert.True(t, cebt.moduleHandler.called(cebt.entityTypeID+"_duplicate", duplicate, coreentity.EntityInterface(e)), "hook_ENTITY_TYPE_duplicate invoked")
	assert.True(t, cebt.moduleHandler.called("entity_duplicate", duplicate, coreentity.EntityInterface(e)), "hook_entity_duplicate invoked")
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
	cebt.entityType.keys["label"] = "label"
	t.Cleanup(func() {
		assert.True(t, slices.Contains(cebt.entityType.keyCalls, "label"), "getKey('label') expects atLeastOnce()")
	})

	entityA := newSortTestConfigEntityWithWeight(phparray.Of("label", "foo"), cebt.entityTypeID, cebt.services)
	entityB := newSortTestConfigEntityWithWeight(phparray.Of("label", "bar"), cebt.entityTypeID, cebt.services)
	usort := func(list []entity.ConfigEntityInterface) {
		sort.SliceStable(list, func(i, j int) bool { return entity.Sort(list[i], list[j]) < 0 })
	}

	// Test sorting by label.
	list := []entity.ConfigEntityInterface{entityA, entityB}
	usort(list)
	assert.True(t, list[0] == entity.ConfigEntityInterface(entityB), "assertSame($entity_b, $list[0])")

	list = []entity.ConfigEntityInterface{entityB, entityA}
	usort(list)
	assert.True(t, list[0] == entity.ConfigEntityInterface(entityB), "assertSame($entity_b, $list[0])")

	// Test sorting by weight.
	entityA.Set("weight", int64(0))
	entityB.Set("weight", int64(1))
	list = []entity.ConfigEntityInterface{entityB, entityA}
	usort(list)
	assert.True(t, list[0] == entity.ConfigEntityInterface(entityA), "assertSame($entity_a, $list[0])")

	list = []entity.ConfigEntityInterface{entityA, entityB}
	usort(list)
	assert.True(t, list[0] == entity.ConfigEntityInterface(entityA), "assertSame($entity_a, $list[0])")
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
	// adapt: the typed config manager's getDefinition() is never called; Gopal's
	// ConfigEntityBase has no typed config manager to call.
	cebt.entityType.propertiesToExport = phparray.Of("id", "configId", "dependencies", "dependencies")
	properties, err := cebt.entity.ToArray()
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, phparray.Of("configId", cebt.entity.ID(), "dependencies", phparray.New()), properties)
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
	e := &stubConfigEntityIDGet{id: cebt.id}
	e.InitConfig(e, nil, phparray.New(), cebt.entityTypeID, cebt.services)
	cebt.entityType.propertiesToExport = phparray.Of("id", "configId", "dependencies", "dependencies")
	cebt.entityType.keys["id"] = "id"
	t.Cleanup(func() {
		assert.True(t, e.idCalls >= 1, "id() expects atLeastOnce()")
		assert.Equal(t, []string{"dependencies"}, e.getCalls, "get('dependencies') expects once()")
		assert.Equal(t, []string{"id"}, cebt.entityType.keyCalls, "getKey('id') expects once()")
	})
	properties, err := e.ToArray()
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, phparray.Of("configId", e.ID(), "dependencies", phparray.New()), properties)
}

// stubConfigEntityIDGet is StubConfigEntity mocked with onlyMethods(['id', 'get']).
type stubConfigEntityIDGet struct {
	entity.StubConfigEntity
	id       string
	idCalls  int
	getCalls []string
}

func (e *stubConfigEntityIDGet) ID() any {
	e.idCalls++
	return e.id
}

func (e *stubConfigEntityIDGet) Get(property string) any {
	e.getCalls = append(e.getCalls, property)
	if property == "dependencies" {
		return phparray.New()
	}
	return nil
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
	e := cebt.entity
	key := "test"
	thirdParty := "test_provider"
	value := testkit.RandomString(t, 8)

	// Test getThirdPartySetting() with no settings.
	assert.Equal(t, any(value), e.ThirdPartySetting(thirdParty, key, value))
	assert.Nil(t, e.ThirdPartySetting(thirdParty, key, nil))

	// Test setThirdPartySetting().
	e.SetThirdPartySetting(thirdParty, key, value)
	assert.Equal(t, any(value), e.ThirdPartySetting(thirdParty, key, nil))
	assert.Equal(t, any(value), e.ThirdPartySetting(thirdParty, key, testkit.RandomString(t, 8)))

	// Test getThirdPartySettings().
	e.SetThirdPartySetting(thirdParty, "test2", "value2")
	assert.Equal(t, phparray.Of(key, value, "test2", "value2"), e.ThirdPartySettings(thirdParty))

	// Test getThirdPartyProviders().
	e.SetThirdPartySetting("test_provider2", key, value)
	assert.Equal(t, []string{thirdParty, "test_provider2"}, e.ThirdPartyProviders())

	// Test unsetThirdPartyProviders().
	e.UnsetThirdPartySetting("test_provider2", key)
	assert.Equal(t, []string{thirdParty}, e.ThirdPartyProviders())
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
	cebt.entityType.propertiesToExport = nil
	cebt.entityType.class = "FooConfigEntity"
	_, err := cebt.entity.ToArray()
	assert.ErrorIs(t, err, schema.ErrSchemaIncomplete)
	assert.ErrorContains(t, err, "Entity type 'FooConfigEntity' is missing 'config_export' definition in its annotation")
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
	syncing, expectedValue := a.Bool(0), a.Str(1)
	instanceID := "the_instance_id"
	instance := newTestConfigurablePlugin(phparray.Of("foo", "original_value"), instanceID, phparray.New())

	pluginManager := &fakePluginManager{instanceID: instanceID, instance: instance}
	if syncing {
		t.Cleanup(func() { assert.Equal(t, 0, pluginManager.calls, "createInstance() shouldNotBeCalled()") })
	}

	entityValues := phparray.Of("the_plugin_collection_config", phparray.Of(
		instanceID, phparray.Of("id", instanceID, "foo", "original_value"),
	))
	e := newTestConfigEntityWithPluginCollections(entityValues, cebt.entityTypeID, cebt.services)
	e.SetSyncing(syncing)
	e.SetPluginManager(pluginManager)

	// After creating the entity, change the configuration using the entity.
	_, err := e.Set("the_plugin_collection_config", phparray.Of(instanceID, phparray.Of("id", instanceID, "foo", "new_value")))
	assert.NoError(t, err)

	assert.Same(t, any(expectedValue), instance.Configuration().Value("foo"))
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
	syncing, expectedValue := a.Bool(0), a.Str(1)
	instanceID := "the_instance_id"
	instance := newTestConfigurablePlugin(phparray.Of("foo", "original_value"), instanceID, phparray.Of("provider", "core"))

	pluginManager := &fakePluginManager{instanceID: instanceID, instance: instance}
	if syncing {
		t.Cleanup(func() { assert.Equal(t, 0, pluginManager.calls, "createInstance() shouldNotBeCalled()") })
	}

	entityValues := phparray.Of("the_plugin_collection_config", phparray.Of(
		instanceID, phparray.Of("id", instanceID, "foo", "original_value"),
	))
	e := newTestConfigEntityWithPluginCollections(entityValues, cebt.entityTypeID, cebt.services)
	e.SetSyncing(syncing)
	e.SetPluginManager(pluginManager)

	// After creating the entity, change the plugin configuration.
	instance.SetConfiguration(phparray.Of("foo", "new_value"))

	storage := &fakeStorage{query: &fakeQuery{}, unchanged: e}
	assert.NoError(t, e.PreSave(context.Background(), storage))

	conf, _ := e.Get("the_plugin_collection_config").(*phparray.Array)
	var foo any
	if conf != nil {
		if c, ok := conf.Value(instanceID).(*phparray.Array); ok {
			foo = c.Value("foo")
		}
	}
	assert.Same(t, any(expectedValue), foo)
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
	// adapt: expectUserDeprecationMessage() checks PHP's E_USER_DEPRECATED; Gopal has no
	// deprecation channel, so only the behaviour of the deprecated methods is checked.
	assert.False(t, cebt.entity.HasTrustedData())
	cebt.entity.TrustData()
	assert.True(t, cebt.entity.HasTrustedData())
}

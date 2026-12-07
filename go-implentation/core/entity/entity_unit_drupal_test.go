// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/EntityUnitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package entity_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// euFixture holds EntityUnitTest's properties, set by setUp.
type euFixture struct {
	entity               entity.EntityInterface
	entityType           *fbEntityType
	entityTypeManager    *fbManager
	entityTypeID         string
	uuid                 *fbUUID
	languageManager      *fbLanguageManager
	cacheTagsInvalidator *fbInvalidator
	values               *phparray.Array
	services             *entity.Services
}

var eu *euFixture

// entityTestMulClass is Drupal\entity_test\Entity\EntityTestMul, a test module entity class.
const entityTestMulClass = `Drupal\entity_test\Entity\EntityTestMul`

func init() {
	entity.RegisterClass(entity.Class{Name: entityTestMulClass, Parent: entity.ClassContentEntityBase})
}

// sorted is assertEqualsCanonicalizing's view of a list.
func sorted(l []string) []string {
	out := slices.Clone(l)
	if out == nil {
		out = []string{}
	}
	slices.Sort(out)
	return out
}

// EntityUnitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->values = [
//	    'id' => 1,
//	    'langcode' => 'en',
//	    'uuid' => '3bb9ee60-bea5-4622-b89b-a63319d10b3a',
//	  ];
//	  $this->entityTypeId = $this->randomMachineName();
//
//	  $this->entityType = $this->createMock('\Drupal\Core\Entity\EntityTypeInterface');
//	  $this->entityType->expects($this->any())
//	    ->method('getListCacheTags')
//	    ->willReturn([$this->entityTypeId . '_list']);
//	  $this->entityType->expects($this->any())
//	    ->method('getBundleListCacheTags')
//	    ->with($this->entityTypeId)
//	    ->willReturn([$this->entityTypeId . '_list:' . $this->entityTypeId]);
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
//	  $this->cacheTagsInvalidator = $this->prophesize('Drupal\Core\Cache\CacheTagsInvalidator');
//
//	  $container = new ContainerBuilder();
//	  $container->set('entity_type.manager', $this->entityTypeManager);
//	  $container->set('uuid', $this->uuid);
//	  $container->set('language_manager', $this->languageManager);
//	  $container->set('cache_tags.invalidator', $this->cacheTagsInvalidator->reveal());
//	  \Drupal::setContainer($container);
//
//	  $this->entity = new StubEntityBase($this->values, $this->entityTypeId);
//	}
func EntityUnitTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	f := &euFixture{}
	eu = f
	f.values = phparray.Of("id", 1, "langcode", "en", "uuid", "3bb9ee60-bea5-4622-b89b-a63319d10b3a")
	f.entityTypeID = testkit.RandomMachineName(t, 8)
	f.entityType = newFbEntityType(t)
	f.entityType.listCacheTags = []string{f.entityTypeID + "_list"}
	f.entityType.bundleListCacheTags[f.entityTypeID] = []string{f.entityTypeID + "_list:" + f.entityTypeID}
	f.entityTypeManager = &fbManager{definitions: map[string]entity.EntityTypeInterface{f.entityTypeID: f.entityType}}
	f.uuid = &fbUUID{}
	f.languageManager = &fbLanguageManager{languages: map[string]*language.Language{"en": language.New(language.Values{ID: "en"})}}
	f.cacheTagsInvalidator = &fbInvalidator{}
	f.services = &entity.Services{
		EntityTypeManager:    f.entityTypeManager,
		UUID:                 f.uuid,
		LanguageManager:      f.languageManager,
		CacheTagsInvalidator: f.cacheTagsInvalidator,
	}
	f.entity = newStubEntityBase(f.values, f.entityTypeID, f.services)
}

// EntityUnitTest_testId ports:
//
//	public function testId(): void {
//	  $this->assertSame($this->values['id'], $this->entity->id());
//	}
func EntityUnitTest_testId(t *testing.T) {
	assert.Same(t, eu.values.Value("id"), eu.entity.ID())
}

// EntityUnitTest_testUuid ports:
//
//	public function testUuid(): void {
//	  $this->assertSame($this->values['uuid'], $this->entity->uuid());
//	}
func EntityUnitTest_testUuid(t *testing.T) {
	assert.Same(t, eu.values.Value("uuid"), eu.entity.UUID())
}

// EntityUnitTest_testIsNew ports:
//
//	public function testIsNew(): void {
//	  // We provided an ID, so the entity is not new.
//	  $this->assertFalse($this->entity->isNew());
//	  // Force it to be new.
//	  $this->assertSame($this->entity, $this->entity->enforceIsNew());
//	  $this->assertTrue($this->entity->isNew());
//	}
func EntityUnitTest_testIsNew(t *testing.T) {
	assert.False(t, eu.entity.IsNew())
	assert.True(t, eu.entity.EnforceIsNew(true) == eu.entity, "assertSame($this->entity, enforceIsNew())")
	assert.True(t, eu.entity.IsNew())
}

// EntityUnitTest_testGetEntityType ports:
//
//	public function testGetEntityType(): void {
//	  $this->assertSame($this->entityType, $this->entity->getEntityType());
//	}
func EntityUnitTest_testGetEntityType(t *testing.T) {
	assert.True(t, eu.entity.EntityType() == entity.EntityTypeInterface(eu.entityType), "assertSame($this->entityType, getEntityType())")
}

// EntityUnitTest_testBundle ports:
//
//	public function testBundle(): void {
//	  $this->assertSame($this->entityTypeId, $this->entity->bundle());
//	}
func EntityUnitTest_testBundle(t *testing.T) {
	assert.Same(t, eu.entityTypeID, eu.entity.Bundle())
}

// EntityUnitTest_testLabel ports:
//
//	public function testLabel(): void {
//	  $property_label = $this->randomMachineName();
//	  $this->entityType->expects($this->atLeastOnce())
//	    ->method('getKey')
//	    ->with('label')
//	    ->willReturn('label');
//
//	  // Set a dummy property on the entity under test to test that the label can
//	  // be returned form a property if there is no callback.
//	  $this->entityTypeManager->expects($this->atLeastOnce())
//	    ->method('getDefinition')
//	    ->with($this->entityTypeId)
//	    ->willReturn([
//	      'entity_keys' => [
//	        'label' => 'label',
//	      ],
//	    ]);
//	  $this->entity->label = $property_label;
//
//	  $this->assertSame($property_label, $this->entity->label());
//	}
func EntityUnitTest_testLabel(t *testing.T) {
	propertyLabel := testkit.RandomMachineName(t, 8)
	eu.entityType.keys["label"] = "label"
	eu.entity.EntityBase().SetProperty("label", propertyLabel)
	assert.Same(t, propertyLabel, eu.entity.Label())
	assert.True(t, slices.Contains(eu.entityType.keyCalls, "label"), "getKey('label') expected at least once")
	assert.True(t, len(eu.entityTypeManager.definitionCalls) >= 1, "getDefinition() expected at least once")
}

// EntityUnitTest_testAccess ports:
//
//	public function testAccess(): void {
//	  $access = $this->createMock('\Drupal\Core\Entity\EntityAccessControlHandlerInterface');
//	  $operation = $this->randomMachineName();
//	  $access->expects($this->once())
//	    ->method('access')
//	    ->with($this->entity, $operation)
//	    ->willReturn(AccessResult::allowed());
//	  $access->expects($this->once())
//	    ->method('createAccess')
//	    ->willReturn(AccessResult::allowed());
//	  $this->entityTypeManager->expects($this->exactly(2))
//	    ->method('getAccessControlHandler')
//	    ->willReturn($access);
//
//	  $this->assertEquals(AccessResult::allowed(), $this->entity->access($operation));
//	  $this->assertEquals(AccessResult::allowed(), $this->entity->access('create'));
//	}
func EntityUnitTest_testAccess(t *testing.T) {
	accessHandler := &fbAccessHandler{}
	operation := testkit.RandomMachineName(t, 8)
	eu.entityTypeManager.accessHandler = accessHandler
	got, err := eu.entity.Access(context.Background(), operation, nil)
	assert.NoError(t, err)
	assert.Equal(t, access.Result(access.Allowed()), got)
	got, err = eu.entity.Access(context.Background(), "create", nil)
	assert.NoError(t, err)
	assert.Equal(t, access.Result(access.Allowed()), got)
	assert.Equal(t, []string{operation}, accessHandler.accessCalls, "access() expected once with the operation")
	if len(accessHandler.accessEntities) == 1 {
		assert.True(t, accessHandler.accessEntities[0] == eu.entity, "access() expected with the entity")
	}
	assert.Equal(t, 1, accessHandler.createAccessCalls, "createAccess() expected once")
	assert.Equal(t, 2, eu.entityTypeManager.accessHandlerCalls, "getAccessControlHandler() expected twice")
}

// EntityUnitTest_testLanguage ports:
//
//	public function testLanguage(): void {
//	  $this->entityType->expects($this->any())
//	    ->method('getKey')
//	    ->willReturnMap([
//	      ['langcode', 'langcode'],
//	    ]);
//	  $this->assertSame('en', $this->entity->language()->getId());
//	}
func EntityUnitTest_testLanguage(t *testing.T) {
	eu.entityType.keys["langcode"] = "langcode"
	assert.Same(t, "en", eu.entity.Language().ID())
}

// EntityUnitTest_testLoad ports:
//
//	public function testLoad(): void {
//	  $this->setupTestLoad();
//
//	  $class_name = get_class($this->entity);
//
//	  $entity_type_repository = $this->createMock(EntityTypeRepositoryInterface::class);
//	  $entity_type_repository->expects($this->once())
//	    ->method('getEntityTypeFromClass')
//	    ->with($class_name)
//	    ->willReturn($this->entityTypeId);
//
//	  $storage = $this->createMock(EntityStorageInterface::class);
//	  $storage->expects($this->once())
//	    ->method('load')
//	    ->with(1)
//	    ->willReturn($this->entity);
//
//	  $this->entityTypeManager->expects($this->once())
//	    ->method('getStorage')
//	    ->with($this->entityTypeId)
//	    ->willReturn($storage);
//
//	  \Drupal::getContainer()->set('entity_type.repository', $entity_type_repository);
//
//	  // Call EntityBase::load statically and check that it returns the mock
//	  // entity.
//	  $this->assertSame($this->entity, $class_name::load(1));
//	}
func EntityUnitTest_testLoad(t *testing.T) {
	// setupTestLoad(): the entity is a mock of EntityTestMul, whose static methods run.
	// adapt: the mocked class only needs a class name; a stub entity of that class stands in.
	eu.entityTypeID = "entity_test_mul"
	eu.entity = newStubEntityBase(phparray.New(), eu.entityTypeID, eu.services)
	eu.entity.EntityBase().SetClass(entityTestMulClass)
	className := entity.ClassOf(eu.entity)
	repository := &fbRepository{fromClass: map[string]string{className: eu.entityTypeID}}
	storage := &fbStorage{}
	eu.entityTypeManager.storage = storage
	eu.services.EntityTypeRepository = repository
	storage.loadResult = eu.entity
	got, err := entity.LoadByClass(context.Background(), eu.services, className, int64(1))
	assert.NoError(t, err)
	assert.True(t, got == eu.entity, "assertSame($this->entity, $class_name::load(1))")
	assert.Equal(t, []any{int64(1)}, storage.loadCalls, "load() expected once with 1")
	assert.Equal(t, []string{className}, repository.calls, "getEntityTypeFromClass() expected once with the class")
	assert.Equal(t, []string{eu.entityTypeID}, eu.entityTypeManager.storageCalls, "getStorage() expected once")
}

// EntityUnitTest_testLoadMultiple ports:
//
//	public function testLoadMultiple(): void {
//	  $this->setupTestLoad();
//
//	  $class_name = get_class($this->entity);
//
//	  $entity_type_repository = $this->createMock(EntityTypeRepositoryInterface::class);
//	  $entity_type_repository->expects($this->once())
//	    ->method('getEntityTypeFromClass')
//	    ->with($class_name)
//	    ->willReturn($this->entityTypeId);
//
//	  $storage = $this->createMock(EntityStorageInterface::class);
//	  $storage->expects($this->once())
//	    ->method('loadMultiple')
//	    ->with([1])
//	    ->willReturn([1 => $this->entity]);
//
//	  $this->entityTypeManager->expects($this->once())
//	    ->method('getStorage')
//	    ->with($this->entityTypeId)
//	    ->willReturn($storage);
//
//	  \Drupal::getContainer()->set('entity_type.repository', $entity_type_repository);
//
//	  // Call EntityBase::loadMultiple() statically and check that it returns the
//	  // mock entity.
//	  $this->assertSame([1 => $this->entity], $class_name::loadMultiple([1]));
//	}
func EntityUnitTest_testLoadMultiple(t *testing.T) {
	// setupTestLoad(): the entity is a mock of EntityTestMul, whose static methods run.
	// adapt: the mocked class only needs a class name; a stub entity of that class stands in.
	eu.entityTypeID = "entity_test_mul"
	eu.entity = newStubEntityBase(phparray.New(), eu.entityTypeID, eu.services)
	eu.entity.EntityBase().SetClass(entityTestMulClass)
	className := entity.ClassOf(eu.entity)
	repository := &fbRepository{fromClass: map[string]string{className: eu.entityTypeID}}
	storage := &fbStorage{}
	eu.entityTypeManager.storage = storage
	eu.services.EntityTypeRepository = repository
	storage.loadMultiple = []entity.EntityInterface{eu.entity}
	got, err := entity.LoadMultipleByClass(context.Background(), eu.services, className, []any{int64(1)})
	assert.NoError(t, err)
	assert.True(t, len(got) == 1 && got[0] == eu.entity, "assertSame([1 => $this->entity], $class_name::loadMultiple([1]))")
	assert.Equal(t, [][]any{{int64(1)}}, storage.loadMultipleCalls, "loadMultiple() expected once with [1]")
	assert.Equal(t, []string{className}, repository.calls, "getEntityTypeFromClass() expected once with the class")
	assert.Equal(t, []string{eu.entityTypeID}, eu.entityTypeManager.storageCalls, "getStorage() expected once")
}

// EntityUnitTest_testCreate ports:
//
//	public function testCreate(): void {
//	  $this->setupTestLoad();
//
//	  $class_name = get_class($this->entity);
//
//	  $entity_type_repository = $this->createMock(EntityTypeRepositoryInterface::class);
//	  $entity_type_repository->expects($this->once())
//	    ->method('getEntityTypeFromClass')
//	    ->with($class_name)
//	    ->willReturn($this->entityTypeId);
//
//	  $storage = $this->createMock(EntityStorageInterface::class);
//	  $storage->expects($this->once())
//	    ->method('create')
//	    ->with([])
//	    ->willReturn($this->entity);
//
//	  $this->entityTypeManager->expects($this->once())
//	    ->method('getStorage')
//	    ->with($this->entityTypeId)
//	    ->willReturn($storage);
//
//	  \Drupal::getContainer()->set('entity_type.repository', $entity_type_repository);
//
//	  // Call EntityBase::create() statically and check that it returns the mock
//	  // entity.
//	  $this->assertSame($this->entity, $class_name::create([]));
//	}
func EntityUnitTest_testCreate(t *testing.T) {
	// setupTestLoad(): the entity is a mock of EntityTestMul, whose static methods run.
	// adapt: the mocked class only needs a class name; a stub entity of that class stands in.
	eu.entityTypeID = "entity_test_mul"
	eu.entity = newStubEntityBase(phparray.New(), eu.entityTypeID, eu.services)
	eu.entity.EntityBase().SetClass(entityTestMulClass)
	className := entity.ClassOf(eu.entity)
	repository := &fbRepository{fromClass: map[string]string{className: eu.entityTypeID}}
	storage := &fbStorage{}
	eu.entityTypeManager.storage = storage
	eu.services.EntityTypeRepository = repository
	storage.created = eu.entity
	got, err := entity.CreateByClass(context.Background(), eu.services, className, phparray.New())
	assert.NoError(t, err)
	assert.True(t, got == eu.entity, "assertSame($this->entity, $class_name::create([]))")
	if assert.Equal(t, 1, len(storage.createCalls), "create() expected once") {
		assert.Same(t, phparray.New(), storage.createCalls[0])
	}
	assert.Equal(t, []string{className}, repository.calls, "getEntityTypeFromClass() expected once with the class")
	assert.Equal(t, []string{eu.entityTypeID}, eu.entityTypeManager.storageCalls, "getStorage() expected once")
}

// EntityUnitTest_testSave ports:
//
//	public function testSave(): void {
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//	  $storage->expects($this->once())
//	    ->method('save')
//	    ->with($this->entity);
//
//	  $this->entityTypeManager->expects($this->once())
//	    ->method('getStorage')
//	    ->with($this->entityTypeId)
//	    ->willReturn($storage);
//
//	  $this->entity->save();
//	}
func EntityUnitTest_testSave(t *testing.T) {
	storage := &fbStorage{}
	eu.entityTypeManager.storage = storage
	_, err := eu.entity.Save(context.Background())
	assert.NoError(t, err)
	assert.True(t, len(storage.saved) == 1 && storage.saved[0] == eu.entity, "save() expected once with the entity")
	assert.Equal(t, []string{eu.entityTypeID}, eu.entityTypeManager.storageCalls, "getStorage() expected once")
}

// EntityUnitTest_testDelete ports:
//
//	public function testDelete(): void {
//	  $this->entity->id = $this->randomMachineName();
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//	  // Testing the argument of the delete() method consumes too much memory.
//	  $storage->expects($this->once())
//	    ->method('delete');
//
//	  $this->entityTypeManager->expects($this->once())
//	    ->method('getStorage')
//	    ->with($this->entityTypeId)
//	    ->willReturn($storage);
//
//	  $this->entity->delete();
//	}
func EntityUnitTest_testDelete(t *testing.T) {
	eu.entity.EntityBase().SetProperty("id", testkit.RandomMachineName(t, 8))
	storage := &fbStorage{}
	eu.entityTypeManager.storage = storage
	assert.NoError(t, eu.entity.Delete(context.Background()))
	assert.Equal(t, 1, len(storage.deleted), "delete() expected once")
	assert.Equal(t, []string{eu.entityTypeID}, eu.entityTypeManager.storageCalls, "getStorage() expected once")
}

// EntityUnitTest_testGetEntityTypeId ports:
//
//	public function testGetEntityTypeId(): void {
//	  $this->assertSame($this->entityTypeId, $this->entity->getEntityTypeId());
//	}
func EntityUnitTest_testGetEntityTypeId(t *testing.T) {
	assert.Same(t, eu.entityTypeID, eu.entity.EntityTypeID())
}

// EntityUnitTest_testPreSave ports:
//
//	public function testPreSave(): void {
//	  // This method is internal, so check for errors on calling it only.
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//	  // Our mocked entity->preSave() returns NULL, so assert that.
//	  $this->assertNull($this->entity->preSave($storage));
//	}
func EntityUnitTest_testPreSave(t *testing.T) {
	// adapt: preSave() returns nothing in PHP; in Go it returns no error.
	assert.NoError(t, eu.entity.PreSave(context.Background(), &fbStorage{}))
}

// EntityUnitTest_testPostSave ports:
//
//	public function testPostSave(): void {
//	  // This method is internal, so check for errors on calling it only.
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//
//	  // A creation should trigger the invalidation of the "list" cache tag.
//	  $this->entity->postSave($storage, FALSE);
//	  $this->cacheTagsInvalidator->invalidateTags([
//	    $this->entityTypeId . '_list',
//	  ])->shouldHaveBeenCalledOnce();
//
//	  // An update should trigger the invalidation of both the "list" and the
//	  // "own" cache tags.
//	  $this->entity->postSave($storage, TRUE);
//	  $this->cacheTagsInvalidator->invalidateTags([
//	    $this->entityTypeId . '_list',
//	    $this->entityTypeId . ':' . $this->values['id'],
//	  ])->shouldHaveBeenCalledOnce();
//	}
func EntityUnitTest_testPostSave(t *testing.T) {
	storage := &fbStorage{}
	assert.NoError(t, eu.entity.PostSave(context.Background(), storage, false))
	assert.True(t, eu.cacheTagsInvalidator.calledOnceWith([]string{eu.entityTypeID + "_list"}), "invalidateTags([list]) once", eu.cacheTagsInvalidator.calls)
	assert.NoError(t, eu.entity.PostSave(context.Background(), storage, true))
	assert.True(t, eu.cacheTagsInvalidator.calledOnceWith([]string{eu.entityTypeID + "_list", eu.entityTypeID + ":" + fmt.Sprint(eu.values.Value("id"))}), "invalidateTags([list, entity]) once", eu.cacheTagsInvalidator.calls)
}

// EntityUnitTest_testPostSaveBundle ports:
//
//	public function testPostSaveBundle(): void {
//	  $this->entityType->expects($this->atLeastOnce())
//	    ->method('hasKey')
//	    ->with('bundle')
//	    ->willReturn(TRUE);
//
//	  // This method is internal, so check for errors on calling it only.
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//
//	  // A creation should trigger the invalidation of the global list cache tag
//	  // and the one for the bundle.
//	  $this->entity->postSave($storage, FALSE);
//	  $this->cacheTagsInvalidator->invalidateTags([
//	    $this->entityTypeId . '_list',
//	    $this->entityTypeId . '_list:' . $this->entity->bundle(),
//	  ])->shouldHaveBeenCalledOnce();
//
//	  // An update should trigger the invalidation of the "list", bundle list and
//	  // the "own" cache tags.
//	  $this->entity->postSave($storage, TRUE);
//	  $this->cacheTagsInvalidator->invalidateTags([
//	    $this->entityTypeId . '_list',
//	    $this->entityTypeId . '_list:' . $this->entity->bundle(),
//	    $this->entityTypeId . ':' . $this->values['id'],
//	  ])->shouldHaveBeenCalledOnce();
//	}
func EntityUnitTest_testPostSaveBundle(t *testing.T) {
	eu.entityType.hasKeys["bundle"] = true
	storage := &fbStorage{}
	assert.NoError(t, eu.entity.PostSave(context.Background(), storage, false))
	assert.True(t, eu.cacheTagsInvalidator.calledOnceWith([]string{eu.entityTypeID + "_list", eu.entityTypeID + "_list:" + eu.entity.Bundle()}), "invalidateTags() once", eu.cacheTagsInvalidator.calls)
	assert.NoError(t, eu.entity.PostSave(context.Background(), storage, true))
	assert.True(t, eu.cacheTagsInvalidator.calledOnceWith([]string{eu.entityTypeID + "_list", eu.entityTypeID + "_list:" + eu.entity.Bundle(), eu.entityTypeID + ":" + fmt.Sprint(eu.values.Value("id"))}), "invalidateTags() once", eu.cacheTagsInvalidator.calls)
	assert.True(t, len(eu.entityType.hasKeyCalls) >= 1, "hasKey() expected at least once")
	for _, k := range eu.entityType.hasKeyCalls {
		assert.Same(t, "bundle", k, "hasKey() expected with 'bundle' only")
	}
}

// EntityUnitTest_testPreCreate ports:
//
//	public function testPreCreate(): void {
//	  // This method is internal, so check for errors on calling it only.
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//	  $values = [];
//	  // Our mocked entity->preCreate() returns NULL, so assert that.
//	  $this->assertNull($this->entity->preCreate($storage, $values));
//	}
func EntityUnitTest_testPreCreate(t *testing.T) {
	// adapt: the static preCreate() returns nothing in PHP; in Go it returns no error.
	values := phparray.New()
	assert.NoError(t, entity.Static(entity.ClassOf(eu.entity)).PreCreate(&fbStorage{}, values))
}

// EntityUnitTest_testPostCreate ports:
//
//	public function testPostCreate(): void {
//	  // This method is internal, so check for errors on calling it only.
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//	  // Our mocked entity->postCreate() returns NULL, so assert that.
//	  $this->assertNull($this->entity->postCreate($storage));
//	}
func EntityUnitTest_testPostCreate(t *testing.T) {
	// adapt: postCreate() returns nothing in PHP; in Go it returns no error.
	assert.NoError(t, eu.entity.PostCreate(context.Background(), &fbStorage{}))
}

// EntityUnitTest_testPreDelete ports:
//
//	public function testPreDelete(): void {
//	  // This method is internal, so check for errors on calling it only.
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//	  // Our mocked entity->preDelete() returns NULL, so assert that.
//	  $this->assertNull($this->entity->preDelete($storage, [$this->entity]));
//	}
func EntityUnitTest_testPreDelete(t *testing.T) {
	// adapt: the static preDelete() returns nothing in PHP; in Go it returns no error.
	assert.NoError(t, entity.Static(entity.ClassOf(eu.entity)).PreDelete(&fbStorage{}, []entity.EntityInterface{eu.entity}))
}

// EntityUnitTest_testPostDelete ports:
//
//	public function testPostDelete(): void {
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//	  $storage->expects($this->once())
//	    ->method('getEntityType')
//	    ->willReturn($this->entityType);
//
//	  $entities = [$this->values['id'] => $this->entity];
//	  $this->entity->postDelete($storage, $entities);
//
//	  $this->cacheTagsInvalidator->invalidateTags([
//	    $this->entityTypeId . '_list',
//	    $this->entityTypeId . ':' . $this->values['id'],
//	  ])->shouldHaveBeenCalledOnce();
//	}
func EntityUnitTest_testPostDelete(t *testing.T) {
	storage := &fbStorage{entityType: eu.entityType}
	assert.NoError(t, entity.Static(entity.ClassOf(eu.entity)).PostDelete(storage, []entity.EntityInterface{eu.entity}))
	assert.True(t, eu.cacheTagsInvalidator.calledOnceWith([]string{eu.entityTypeID + "_list", eu.entityTypeID + ":" + fmt.Sprint(eu.values.Value("id"))}), "invalidateTags() once", eu.cacheTagsInvalidator.calls)
	assert.Equal(t, 1, storage.entityTypeCalls, "getEntityType() expected once")
}

// EntityUnitTest_testPostDeleteBundle ports:
//
//	public function testPostDeleteBundle(): void {
//	  $this->entityType->expects($this->atLeastOnce())
//	    ->method('hasKey')
//	    ->with('bundle')
//	    ->willReturn(TRUE);
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//	  $storage->expects($this->once())
//	    ->method('getEntityType')
//	    ->willReturn($this->entityType);
//
//	  $entities = [$this->values['id'] => $this->entity];
//	  $this->entity->postDelete($storage, $entities);
//
//	  // We avoid asserting on the order of array values, just that the values
//	  // all exist.
//	  $this->cacheTagsInvalidator->invalidateTags(Argument::allOf(
//	    Argument::containing($this->entityTypeId . '_list'),
//	    Argument::containing($this->entityTypeId . ':' . $this->values['id']),
//	    Argument::containing($this->entityTypeId . '_list:' . $this->entity->bundle()),
//	  ))->shouldHaveBeenCalledOnce();
//	}
func EntityUnitTest_testPostDeleteBundle(t *testing.T) {
	eu.entityType.hasKeys["bundle"] = true
	storage := &fbStorage{entityType: eu.entityType}
	assert.NoError(t, entity.Static(entity.ClassOf(eu.entity)).PostDelete(storage, []entity.EntityInterface{eu.entity}))
	want := []string{eu.entityTypeID + "_list", eu.entityTypeID + ":" + fmt.Sprint(eu.values.Value("id")), eu.entityTypeID + "_list:" + eu.entity.Bundle()}
	n := 0
	for _, c := range eu.cacheTagsInvalidator.calls {
		all := true
		for _, w := range want {
			all = all && slices.Contains(c, w)
		}
		if all {
			n++
		}
	}
	assert.Equal(t, 1, n, "invalidateTags() containing every tag expected once", eu.cacheTagsInvalidator.calls)
	assert.Equal(t, 1, storage.entityTypeCalls, "getEntityType() expected once")
	assert.True(t, len(eu.entityType.hasKeyCalls) >= 1, "hasKey('bundle') expected at least once")
}

// EntityUnitTest_testPostLoad ports:
//
//	public function testPostLoad(): void {
//	  // This method is internal, so check for errors on calling it only.
//	  $storage = $this->createMock('\Drupal\Core\Entity\EntityStorageInterface');
//	  $entities = [$this->entity];
//	  // Our mocked entity->postLoad() returns NULL, so assert that.
//	  $this->assertNull($this->entity->postLoad($storage, $entities));
//	}
func EntityUnitTest_testPostLoad(t *testing.T) {
	// adapt: the static postLoad() returns nothing in PHP; in Go it returns no error.
	assert.NoError(t, entity.Static(entity.ClassOf(eu.entity)).PostLoad(&fbStorage{}, []entity.EntityInterface{eu.entity}))
}

// EntityUnitTest_testReferencedEntities ports:
//
//	public function testReferencedEntities(): void {
//	  $this->assertSame([], $this->entity->referencedEntities());
//	}
func EntityUnitTest_testReferencedEntities(t *testing.T) {
	assert.Equal(t, []entity.EntityInterface{}, eu.entity.ReferencedEntities())
}

// EntityUnitTest_testCacheTags ports:
//
//	public function testCacheTags(): void {
//	  // Ensure that both methods return the same by default.
//	  $this->assertEqualsCanonicalizing([$this->entityTypeId . ':' . 1], $this->entity->getCacheTags());
//	  $this->assertEqualsCanonicalizing([$this->entityTypeId . ':' . 1], $this->entity->getCacheTagsToInvalidate());
//
//	  // Add an additional cache tag and make sure only getCacheTags() returns
//	  // that.
//	  $this->entity->addCacheTags(['additional_cache_tag']);
//
//	  // EntityTypeId is random so it can shift order. We need to duplicate the
//	  // sort from \Drupal\Core\Cache\Cache::mergeTags().
//	  $tags = [$this->entityTypeId . ':' . 1, 'additional_cache_tag'];
//	  $this->assertEqualsCanonicalizing($tags, $this->entity->getCacheTags());
//	  $this->assertEqualsCanonicalizing([$this->entityTypeId . ':' . 1], $this->entity->getCacheTagsToInvalidate());
//	}
func EntityUnitTest_testCacheTags(t *testing.T) {
	tag := eu.entityTypeID + ":1"
	assert.Equal(t, []string{tag}, sorted(eu.entity.CacheTags()))
	assert.Equal(t, []string{tag}, sorted(eu.entity.CacheTagsToInvalidate()))
	eu.entity.EntityBase().AddCacheTags([]string{"additional_cache_tag"})
	assert.Equal(t, sorted([]string{tag, "additional_cache_tag"}), sorted(eu.entity.CacheTags()))
	assert.Equal(t, []string{tag}, sorted(eu.entity.CacheTagsToInvalidate()))
}

// EntityUnitTest_testCacheContexts ports:
//
//	public function testCacheContexts(): void {
//	  $cache_contexts_manager = $this->getMockBuilder('Drupal\Core\Cache\Context\CacheContextsManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $cache_contexts_manager->method('assertValidTokens')->willReturn(TRUE);
//
//	  $container = new ContainerBuilder();
//	  $container->set('cache_contexts_manager', $cache_contexts_manager);
//	  \Drupal::setContainer($container);
//
//	  // There are no cache contexts by default.
//	  $this->assertEqualsCanonicalizing([], $this->entity->getCacheContexts());
//
//	  // Add an additional cache context.
//	  $this->entity->addCacheContexts(['user']);
//	  $this->assertEqualsCanonicalizing(['user'], $this->entity->getCacheContexts());
//	}
func EntityUnitTest_testCacheContexts(t *testing.T) {
	// adapt: the cache contexts manager mock only validates tokens, which Go's
	// CacheableMetadata does not do.
	assert.Equal(t, []string{}, sorted(eu.entity.CacheContexts()))
	eu.entity.EntityBase().AddCacheContexts([]string{"user"})
	assert.Equal(t, []string{"user"}, sorted(eu.entity.CacheContexts()))
}

// EntityUnitTest_testCacheMaxAge ports:
//
//	public function testCacheMaxAge(): void {
//	  // Cache max age is permanent by default.
//	  $this->assertEquals(Cache::PERMANENT, $this->entity->getCacheMaxAge());
//
//	  // Set two cache max ages, the lower value is the one that needs to be
//	  // returned.
//	  $this->entity->mergeCacheMaxAge(600);
//	  $this->entity->mergeCacheMaxAge(1800);
//	  $this->assertEquals(600, $this->entity->getCacheMaxAge());
//	}
func EntityUnitTest_testCacheMaxAge(t *testing.T) {
	assert.Equal(t, cache.Permanent, eu.entity.CacheMaxAge())
	eu.entity.EntityBase().MergeCacheMaxAge(600)
	eu.entity.EntityBase().MergeCacheMaxAge(1800)
	assert.Equal(t, 600, eu.entity.CacheMaxAge())
}

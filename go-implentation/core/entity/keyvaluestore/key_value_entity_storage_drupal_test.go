// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Entity/KeyValueStore/KeyValueEntityStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package keyvaluestore_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity/keyvaluestore"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/language"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// kvFixture holds the test case's properties.
type kvFixture struct {
	entityType           *kvEntityType
	keyValueStore        *kvStore
	moduleHandler        *kvModuleHandler
	uuidService          *kvUUID
	languageManager      *kvLanguageManager
	entityStorage        *keyvaluestore.KeyValueEntityStorage
	entityTypeManager    *kvManager
	cacheTagsInvalidator *kvInvalidator
	// services stands for the \Drupal container setUpKeyValueEntityStorage() sets; the
	// same value is given to every entity, so entities built before the container is set
	// see it.
	services *entity.Services
}

var kvf *kvFixture

var ctx = context.Background()

// kvTimer is `new Time()` for the memory cache.
type kvTimer struct{}

func (kvTimer) RequestTime() int64 { return 0 }

// setUpKeyValueEntityStorage ports setUpKeyValueEntityStorage($uuid_key).
// adapt: a NULL uuid key is "".
func setUpKeyValueEntityStorage(t *testing.T, uuidKey string) {
	t.Helper()
	et := kvf.entityType
	et.keys = map[string]string{"id": "id", "uuid": uuidKey, "langcode": "langcode"}
	kvf.entityTypeManager = &kvManager{entityType: et}
	kvf.cacheTagsInvalidator = &kvInvalidator{}
	kvf.keyValueStore = &kvStore{}
	kvf.moduleHandler = &kvModuleHandler{}
	kvf.uuidService = &kvUUID{}
	lang := language.New(language.Values{ID: "en"})
	kvf.languageManager = &kvLanguageManager{language: lang}
	// adapt: entity_field.manager is not set; nothing the test reaches uses it.
	*kvf.services = entity.Services{
		EntityTypeManager:    kvf.entityTypeManager,
		LanguageManager:      kvf.languageManager,
		CacheTagsInvalidator: kvf.cacheTagsInvalidator,
	}
	kvf.entityStorage = keyvaluestore.New(et, kvf.keyValueStore, kvf.uuidService, kvf.languageManager, cache.NewMemoryCache(kvTimer{}), kvf.services)
	kvf.entityStorage.SetModuleHandler(kvf.moduleHandler)
	t.Cleanup(func() {
		assert.True(t, et.keyCalls > 0, "getKey() is called at least once")
		assert.True(t, et.idCalls > 0, "id() is called at least once")
	})
}

// expectHooks is the invokeAll() expectation: exactly these hooks, in this order.
func expectHooks(t *testing.T, hooks ...string) {
	t.Helper()
	mh := kvf.moduleHandler
	t.Cleanup(func() { assert.Equal(t, hooks, mh.invokeAllCalls, "invokeAll() hooks") })
}

// getMockEntity ports getMockEntity(): the entity of a (mock) class, constructed with
// values and 'test_entity_type'.
func getMockEntity(t *testing.T, class string, values *phparray.Array) entity.EntityInterface {
	t.Helper()
	if values == nil {
		values = phparray.New()
	}
	e, err := entity.NewEntity(class, values, "test_entity_type", kvf.services)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// assertSetOnce is ->expects($this->once())->method('set')->with($key, $expected).
func assertSetOnce(t *testing.T, key string, expected *phparray.Array) {
	t.Helper()
	calls := kvf.keyValueStore.setCalls
	if !assert.Len(t, 1, calls, "set() is called once") {
		return
	}
	assert.Same(t, key, calls[0].key)
	assert.True(t, phparray.LooseEqual(expected, calls[0].value), "set() value", calls[0].value)
}

// KeyValueEntityStorageTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->entityType = $this->createMock('Drupal\Core\Entity\EntityTypeInterface');
//	}
func KeyValueEntityStorageTest_setUp(t *testing.T) {
	kvf = &kvFixture{entityType: newKvEntityType(t), services: &entity.Services{}}
}

// KeyValueEntityStorageTest_testCreateWithPredefinedUuid ports:
//
//	public function testCreateWithPredefinedUuid(): void {
//	  $this->entityType->expects($this->once())
//	    ->method('getClass')
//	    ->willReturn(get_class($this->getMockEntity()));
//	  $this->setUpKeyValueEntityStorage();
//
//	  $hooks = ['test_entity_type_create', 'entity_create'];
//	  $this->moduleHandler->expects($this->exactly(count($hooks)))
//	    ->method('invokeAll')
//	    ->with($this->callback(function (string $hook) use (&$hooks): bool {
//	      return array_shift($hooks) === $hook;
//	    }));
//	  $this->uuidService->expects($this->never())
//	    ->method('generate');
//
//	  $entity = $this->entityStorage->create(['id' => 'foo', 'uuid' => 'baz']);
//	  $this->assertInstanceOf('Drupal\Core\Entity\EntityInterface', $entity);
//	  $this->assertSame('foo', $entity->id());
//	  $this->assertSame('baz', $entity->uuid());
//	}
func KeyValueEntityStorageTest_testCreateWithPredefinedUuid(t *testing.T) {
	// adapt: get_class() of the mock entity is the mock's registered class name.
	kvf.entityType.class = classEntityBaseTest
	setUpKeyValueEntityStorage(t, "uuid")

	expectHooks(t, "test_entity_type_create", "entity_create")

	e, err := kvf.entityStorage.Create(ctx, phparray.Of("id", "foo", "uuid", "baz"))
	assert.NoError(t, err)
	assert.True(t, e != nil, "an EntityInterface")
	assert.Same(t, "foo", e.ID())
	assert.Same(t, "baz", e.UUID())
	assert.Equal(t, 0, kvf.uuidService.generateCalls, "generate() calls")
	assert.Equal(t, 1, kvf.entityType.classCalls, "getClass() is called once")
}

// KeyValueEntityStorageTest_testCreateWithoutUuidKey ports:
//
//	public function testCreateWithoutUuidKey(): void {
//	  // Set up the entity storage to expect no UUID key.
//	  $this->entityType->expects($this->once())
//	    ->method('getClass')
//	    ->willReturn(get_class($this->getMockEntity()));
//	  $this->setUpKeyValueEntityStorage(NULL);
//
//	  $hooks = ['test_entity_type_create', 'entity_create'];
//	  $this->moduleHandler->expects($this->exactly(count($hooks)))
//	    ->method('invokeAll')
//	    ->with($this->callback(function (string $hook) use (&$hooks): bool {
//	      return array_shift($hooks) === $hook;
//	    }));
//	  $this->uuidService->expects($this->never())
//	    ->method('generate');
//
//	  $entity = $this->entityStorage->create(['id' => 'foo', 'uuid' => 'baz']);
//	  $this->assertInstanceOf('Drupal\Core\Entity\EntityInterface', $entity);
//	  $this->assertSame('foo', $entity->id());
//	  $this->assertSame('baz', $entity->uuid());
//	}
func KeyValueEntityStorageTest_testCreateWithoutUuidKey(t *testing.T) {
	// adapt: get_class() of the mock entity is the mock's registered class name.
	kvf.entityType.class = classEntityBaseTest
	setUpKeyValueEntityStorage(t, "")

	expectHooks(t, "test_entity_type_create", "entity_create")

	e, err := kvf.entityStorage.Create(ctx, phparray.Of("id", "foo", "uuid", "baz"))
	assert.NoError(t, err)
	assert.True(t, e != nil, "an EntityInterface")
	assert.Same(t, "foo", e.ID())
	assert.Same(t, "baz", e.UUID())
	assert.Equal(t, 0, kvf.uuidService.generateCalls, "generate() calls")
	assert.Equal(t, 1, kvf.entityType.classCalls, "getClass() is called once")
}

// KeyValueEntityStorageTest_testCreate ports:
//
//	public function testCreate(): void {
//	  $entity = $this->getMockEntity(EntityBaseTest::class, [], ['toArray']);
//	  $this->entityType->expects($this->once())
//	    ->method('getClass')
//	    ->willReturn(get_class($entity));
//	  $this->setUpKeyValueEntityStorage();
//
//	  $hooks = ['test_entity_type_create', 'entity_create'];
//	  $this->moduleHandler->expects($this->exactly(count($hooks)))
//	    ->method('invokeAll')
//	    ->with($this->callback(function (string $hook) use (&$hooks): bool {
//	      return array_shift($hooks) === $hook;
//	    }));
//	  $this->uuidService->expects($this->once())
//	    ->method('generate')
//	    ->willReturn('bar');
//
//	  $entity = $this->entityStorage->create(['id' => 'foo']);
//	  $this->assertInstanceOf('Drupal\Core\Entity\EntityInterface', $entity);
//	  $this->assertSame('foo', $entity->id());
//	  $this->assertSame('bar', $entity->uuid());
//	}
func KeyValueEntityStorageTest_testCreate(t *testing.T) {
	// adapt: get_class() of the mock entity is the mock's registered class name.
	kvf.entityType.class = classEntityBaseTest
	setUpKeyValueEntityStorage(t, "uuid")

	expectHooks(t, "test_entity_type_create", "entity_create")
	kvf.uuidService.generate = "bar"

	e, err := kvf.entityStorage.Create(ctx, phparray.Of("id", "foo"))
	assert.NoError(t, err)
	assert.True(t, e != nil, "an EntityInterface")
	assert.Same(t, "foo", e.ID())
	assert.Same(t, "bar", e.UUID())
	assert.Equal(t, 1, kvf.uuidService.generateCalls, "generate() calls")
	assert.Equal(t, 1, kvf.entityType.classCalls, "getClass() is called once")
}

// KeyValueEntityStorageTest_testSaveInsert ports:
//
//	public function testSaveInsert(): EntityInterface&MockObject {
//	  $this->setUpKeyValueEntityStorage();
//
//	  $entity = $this->getMockEntity(EntityBaseTest::class, [['id' => 'foo']], ['toArray']);
//	  $entity->enforceIsNew();
//
//	  $expected = ['id' => 'foo'];
//	  $this->keyValueStore->expects($this->exactly(2))
//	    ->method('has')
//	    ->with('foo')
//	    ->willReturn(FALSE);
//	  $this->keyValueStore->expects($this->never())
//	    ->method('getMultiple');
//	  $this->keyValueStore->expects($this->never())
//	    ->method('delete');
//
//	  $entity->expects($this->atLeastOnce())
//	    ->method('toArray')
//	    ->willReturn($expected);
//
//	  $hooks = ['test_entity_type_presave', 'entity_presave', 'test_entity_type_insert', 'entity_insert'];
//	  $this->moduleHandler->expects($this->exactly(count($hooks)))
//	    ->method('invokeAll')
//	    ->with($this->callback(function (string $hook) use (&$hooks): bool {
//	      return array_shift($hooks) === $hook;
//	    }));
//
//	  $this->keyValueStore->expects($this->once())
//	    ->method('set')
//	    ->with('foo', $expected);
//	  $return = $this->entityStorage->save($entity);
//	  $this->assertSame(SAVED_NEW, $return);
//	  return $entity;
//	}
func KeyValueEntityStorageTest_testSaveInsert(t *testing.T) any {
	setUpKeyValueEntityStorage(t, "uuid")
	e := getMockEntity(t, classEntityBaseTest, phparray.Of("id", "foo")).(*entityBaseTest)
	e.EnforceIsNew(true)

	expected := phparray.Of("id", "foo")
	store := kvf.keyValueStore
	store.hasReturn = false
	e.mockToArray(expected)
	expectHooks(t, "test_entity_type_presave", "entity_presave", "test_entity_type_insert", "entity_insert")

	ret, err := kvf.entityStorage.Save(ctx, e)
	assert.NoError(t, err)
	assert.Same(t, entity.SavedNew, ret)
	assert.Equal(t, []string{"foo", "foo"}, store.hasCalls, "has('foo') is called twice")
	assert.Len(t, 0, store.getMultipleCalls, "getMultiple() is never called")
	assert.Len(t, 0, store.deleteCalls, "delete() is never called")
	assert.True(t, e.toArrayCalls > 0, "toArray() is called at least once")
	assertSetOnce(t, "foo", expected)
	return e
}

// KeyValueEntityStorageTest_testSaveUpdate ports:
//
//	#[\PHPUnit\Framework\Attributes\Depends('testSaveInsert')]
//	public function testSaveUpdate(EntityInterface $entity): void {
//	  $this->entityType->expects($this->once())
//	    ->method('getClass')
//	    ->willReturn(get_class($entity));
//	  $this->setUpKeyValueEntityStorage();
//
//	  $expected = ['id' => 'foo'];
//	  $this->keyValueStore->expects($this->exactly(2))
//	    ->method('has')
//	    ->with('foo')
//	    ->willReturn(TRUE);
//	  $this->keyValueStore->expects($this->once())
//	    ->method('getMultiple')
//	    ->with(['foo'])
//	    ->willReturn([['id' => 'foo']]);
//	  $this->keyValueStore->expects($this->never())
//	    ->method('delete');
//
//	  $hooks = ['test_entity_type_presave', 'entity_presave', 'test_entity_type_update', 'entity_update'];
//	  $this->moduleHandler->expects($this->exactly(count($hooks)))
//	    ->method('invokeAll')
//	    ->with($this->callback(function (string $hook) use (&$hooks): bool {
//	      return array_shift($hooks) === $hook;
//	    }));
//
//	  $this->keyValueStore->expects($this->once())
//	    ->method('set')
//	    ->with('foo', $expected);
//	  $return = $this->entityStorage->save($entity);
//	  $this->assertSame(SAVED_UPDATED, $return);
//	}
func KeyValueEntityStorageTest_testSaveUpdate(t *testing.T, testSaveInsert any) {
	e := testSaveInsert.(*entityBaseTest)
	kvf.entityType.class = entity.ClassOf(e)
	setUpKeyValueEntityStorage(t, "uuid")

	expected := phparray.Of("id", "foo")
	store := kvf.keyValueStore
	store.hasReturn = true
	store.getMultipleReturn = map[string]any{"foo": phparray.Of("id", "foo")}
	expectHooks(t, "test_entity_type_presave", "entity_presave", "test_entity_type_update", "entity_update")

	ret, err := kvf.entityStorage.Save(ctx, e)
	assert.NoError(t, err)
	assert.Same(t, entity.SavedUpdated, ret)
	assert.Equal(t, []string{"foo", "foo"}, store.hasCalls, "has('foo') is called twice")
	assert.Equal(t, [][]string{{"foo"}}, store.getMultipleCalls, "getMultiple(['foo']) is called once")
	assert.Len(t, 0, store.deleteCalls, "delete() is never called")
	assertSetOnce(t, "foo", expected)
	assert.Equal(t, 1, kvf.entityType.classCalls, "getClass() is called once")
}

// KeyValueEntityStorageTest_testSaveConfigEntity ports:
//
//	public function testSaveConfigEntity() {
//	  $this->setUpKeyValueEntityStorage();
//
//	  $entity = $this->getMockEntity('Drupal\Core\Config\Entity\ConfigEntityBase', [['id' => 'foo']], [
//	    'toArray',
//	    'preSave',
//	  ]);
//	  $entity->enforceIsNew();
//	  // When creating a new entity, the ID is tracked as the original ID.
//	  $this->assertSame('foo', $entity->getOriginalId());
//
//	  $expected = ['id' => 'foo'];
//	  $entity->expects($this->atLeastOnce())
//	    ->method('toArray')
//	    ->willReturn($expected);
//
//	  $this->keyValueStore->expects($this->exactly(2))
//	    ->method('has')
//	    ->with('foo')
//	    ->willReturn(FALSE);
//	  $this->keyValueStore->expects($this->once())
//	    ->method('set')
//	    ->with('foo', $expected);
//	  $this->keyValueStore->expects($this->never())
//	    ->method('delete');
//
//	  $return = $this->entityStorage->save($entity);
//	  $this->assertSame(SAVED_NEW, $return);
//	  return $entity;
//	}
func KeyValueEntityStorageTest_testSaveConfigEntity(t *testing.T) any {
	setUpKeyValueEntityStorage(t, "uuid")
	e := getMockEntity(t, classMockConfigEntity, phparray.Of("id", "foo")).(*mockConfigEntity)
	e.preSaveMocked = true
	e.EnforceIsNew(true)
	assert.Same(t, "foo", e.OriginalID())

	expected := phparray.Of("id", "foo")
	e.mockToArray(expected)
	store := kvf.keyValueStore
	store.hasReturn = false

	ret, err := kvf.entityStorage.Save(ctx, e)
	assert.NoError(t, err)
	assert.Same(t, entity.SavedNew, ret)
	assert.True(t, e.toArrayCalls > 0, "toArray() is called at least once")
	assert.Equal(t, []string{"foo", "foo"}, store.hasCalls, "has('foo') is called twice")
	assertSetOnce(t, "foo", expected)
	assert.Len(t, 0, store.deleteCalls, "delete() is never called")
	return e
}

// KeyValueEntityStorageTest_testSaveRenameConfigEntity ports:
//
//	#[\PHPUnit\Framework\Attributes\Depends('testSaveConfigEntity')]
//	public function testSaveRenameConfigEntity(ConfigEntityInterface $entity): void {
//	  $this->entityType->expects($this->once())
//	    ->method('getClass')
//	    ->willReturn(get_class($entity));
//	  $this->setUpKeyValueEntityStorage();
//
//	  $expected = ['id' => 'foo'];
//	  $entity->expects($this->once())
//	    ->method('toArray')
//	    ->willReturn($expected);
//	  $this->keyValueStore->expects($this->exactly(2))
//	    ->method('has')
//	    ->with('foo')
//	    ->willReturn(TRUE);
//	  $this->keyValueStore->expects($this->once())
//	    ->method('getMultiple')
//	    ->with(['foo'])
//	    ->willReturn([['id' => 'foo']]);
//	  $this->keyValueStore->expects($this->once())
//	    ->method('delete')
//	    ->with('foo');
//	  $this->keyValueStore->expects($this->once())
//	    ->method('set')
//	    ->with('bar', $expected);
//
//	  // Performing a rename does not change the original ID until saving.
//	  $this->assertSame('foo', $entity->getOriginalId());
//	  $entity->set('id', 'bar');
//	  $this->assertSame('foo', $entity->getOriginalId());
//
//	  $return = $this->entityStorage->save($entity);
//	  $this->assertSame(SAVED_UPDATED, $return);
//	  $this->assertSame('bar', $entity->getOriginalId());
//	}
func KeyValueEntityStorageTest_testSaveRenameConfigEntity(t *testing.T, testSaveConfigEntity any) {
	e := testSaveConfigEntity.(*mockConfigEntity)
	kvf.entityType.class = entity.ClassOf(e)
	setUpKeyValueEntityStorage(t, "uuid")

	expected := phparray.Of("id", "foo")
	// The once() expectation counts this test's calls.
	e.mockToArray(expected)
	e.toArrayCalls = 0
	store := kvf.keyValueStore
	store.hasReturn = true
	store.getMultipleReturn = map[string]any{"foo": phparray.Of("id", "foo")}

	assert.Same(t, "foo", e.OriginalID())
	_, err := e.Set("id", "bar")
	assert.NoError(t, err)
	assert.Same(t, "foo", e.OriginalID())
	ret, err := kvf.entityStorage.Save(ctx, e)
	assert.NoError(t, err)
	assert.Same(t, entity.SavedUpdated, ret)
	assert.Same(t, "bar", e.OriginalID())

	assert.Equal(t, 1, e.toArrayCalls, "toArray() is called once")
	assert.Equal(t, []string{"foo", "foo"}, store.hasCalls, "has('foo') is called twice")
	assert.Equal(t, [][]string{{"foo"}}, store.getMultipleCalls, "getMultiple(['foo']) is called once")
	assert.Equal(t, []string{"foo"}, store.deleteCalls, "delete('foo') is called once")
	assertSetOnce(t, "bar", expected)
	assert.Equal(t, 1, kvf.entityType.classCalls, "getClass() is called once")
}

// KeyValueEntityStorageTest_testSaveContentEntity ports:
//
//	public function testSaveContentEntity(): void {
//	  $this->entityType->expects($this->any())
//	    ->method('getKeys')
//	    ->willReturn([
//	      'id' => 'id',
//	    ]);
//	  $this->setUpKeyValueEntityStorage();
//
//	  $expected = ['id' => 'foo'];
//	  $this->keyValueStore->expects($this->exactly(2))
//	    ->method('has')
//	    ->with('foo')
//	    ->willReturn(FALSE);
//	  $this->keyValueStore->expects($this->once())
//	    ->method('set')
//	    ->with('foo', $expected);
//	  $this->keyValueStore->expects($this->never())
//	    ->method('delete');
//	  $entity = $this->getMockEntity('Drupal\Core\Entity\ContentEntityBase', [], [
//	    'toArray',
//	    'id',
//	  ]);
//	  $entity->expects($this->atLeastOnce())
//	    ->method('id')
//	    ->willReturn('foo');
//	  $entity->expects($this->once())
//	    ->method('toArray')
//	    ->willReturn($expected);
//	  $this->entityStorage->save($entity);
//	}
func KeyValueEntityStorageTest_testSaveContentEntity(t *testing.T) {
	kvf.entityType.entityKeys = phparray.Of("id", "id")
	setUpKeyValueEntityStorage(t, "uuid")

	expected := phparray.Of("id", "foo")
	store := kvf.keyValueStore
	store.hasReturn = false
	e := getMockEntity(t, classMockContentBase, nil).(*mockContentEntity)
	e.id = "foo"
	e.mockToArray(expected)

	_, err := kvf.entityStorage.Save(ctx, e)
	assert.NoError(t, err)
	assert.Equal(t, []string{"foo", "foo"}, store.hasCalls, "has('foo') is called twice")
	assertSetOnce(t, "foo", expected)
	assert.Len(t, 0, store.deleteCalls, "delete() is never called")
	assert.True(t, e.idCalls > 0, "id() is called at least once")
	assert.Equal(t, 1, e.toArrayCalls, "toArray() is called once")
}

// KeyValueEntityStorageTest_testSaveInvalid ports:
//
//	public function testSaveInvalid(): void {
//	  $this->setUpKeyValueEntityStorage();
//
//	  $entity = $this->getMockEntity('Drupal\Core\Config\Entity\ConfigEntityBase');
//	  $this->keyValueStore->expects($this->never())
//	    ->method('has');
//	  $this->keyValueStore->expects($this->never())
//	    ->method('set');
//	  $this->keyValueStore->expects($this->never())
//	    ->method('delete');
//	  $this->expectException(EntityMalformedException::class);
//	  $this->expectExceptionMessage('The entity does not have an ID.');
//	  $this->entityStorage->save($entity);
//	}
func KeyValueEntityStorageTest_testSaveInvalid(t *testing.T) {
	setUpKeyValueEntityStorage(t, "uuid")
	e := getMockEntity(t, classMockConfigEntity, nil)

	_, err := kvf.entityStorage.Save(ctx, e)
	assert.ErrorIs(t, err, entity.ErrEntityMalformed)
	assert.ErrorContains(t, err, "The entity does not have an ID.")
	store := kvf.keyValueStore
	assert.Len(t, 0, store.hasCalls, "has() is never called")
	assert.Len(t, 0, store.setCalls, "set() is never called")
	assert.Len(t, 0, store.deleteCalls, "delete() is never called")
}

// KeyValueEntityStorageTest_testSaveDuplicate ports:
//
//	public function testSaveDuplicate(): void {
//	  $this->setUpKeyValueEntityStorage();
//
//	  $entity = $this->getMockEntity(EntityBaseTest::class, [['id' => 'foo']]);
//	  $entity->enforceIsNew();
//	  $this->keyValueStore->expects($this->once())
//	    ->method('has')
//	    ->willReturn(TRUE);
//	  $this->keyValueStore->expects($this->never())
//	    ->method('set');
//	  $this->keyValueStore->expects($this->never())
//	    ->method('delete');
//	  $this->expectException(EntityStorageException::class);
//	  $this->expectExceptionMessage("'test_entity_type' entity with ID 'foo' already exists");
//	  $this->entityStorage->save($entity);
//	}
func KeyValueEntityStorageTest_testSaveDuplicate(t *testing.T) {
	setUpKeyValueEntityStorage(t, "uuid")
	e := getMockEntity(t, classEntityBaseTest, phparray.Of("id", "foo"))
	e.EnforceIsNew(true)
	store := kvf.keyValueStore
	store.hasReturn = true

	_, err := kvf.entityStorage.Save(ctx, e)
	assert.ErrorIs(t, err, entity.ErrEntityStorage)
	assert.ErrorContains(t, err, "'test_entity_type' entity with ID 'foo' already exists")
	assert.Len(t, 1, store.hasCalls, "has() is called once")
	assert.Len(t, 0, store.setCalls, "set() is never called")
	assert.Len(t, 0, store.deleteCalls, "delete() is never called")
}

// KeyValueEntityStorageTest_testLoad ports:
//
//	public function testLoad(): void {
//	  $entity = $this->getMockEntity();
//	  $this->entityType->expects($this->once())
//	    ->method('getClass')
//	    ->willReturn(get_class($entity));
//	  $this->setUpKeyValueEntityStorage();
//
//	  $this->keyValueStore->expects($this->once())
//	    ->method('getMultiple')
//	    ->with(['foo'])
//	    ->willReturn([['id' => 'foo']]);
//	  $entity = $this->entityStorage->load('foo');
//	  $this->assertInstanceOf('Drupal\Core\Entity\EntityInterface', $entity);
//	  $this->assertSame('foo', $entity->id());
//	}
func KeyValueEntityStorageTest_testLoad(t *testing.T) {
	kvf.entityType.class = classEntityBaseTest
	setUpKeyValueEntityStorage(t, "uuid")
	store := kvf.keyValueStore
	store.getMultipleReturn = map[string]any{"foo": phparray.Of("id", "foo")}

	e, err := kvf.entityStorage.Load(ctx, "foo")
	assert.NoError(t, err)
	if assert.True(t, e != nil, "an EntityInterface") {
		assert.Same(t, "foo", e.ID())
	}
	assert.Equal(t, [][]string{{"foo"}}, store.getMultipleCalls, "getMultiple(['foo']) is called once")
	assert.Equal(t, 1, kvf.entityType.classCalls, "getClass() is called once")
}

// KeyValueEntityStorageTest_testLoadMissingEntity ports:
//
//	public function testLoadMissingEntity(): void {
//	  $this->setUpKeyValueEntityStorage();
//
//	  $this->keyValueStore->expects($this->once())
//	    ->method('getMultiple')
//	    ->with(['foo'])
//	    ->willReturn([]);
//	  $entity = $this->entityStorage->load('foo');
//	  $this->assertNull($entity);
//	}
func KeyValueEntityStorageTest_testLoadMissingEntity(t *testing.T) {
	setUpKeyValueEntityStorage(t, "uuid")
	store := kvf.keyValueStore
	store.getMultipleReturn = map[string]any{}

	e, err := kvf.entityStorage.Load(ctx, "foo")
	assert.NoError(t, err)
	assert.Nil(t, e)
	assert.Equal(t, [][]string{{"foo"}}, store.getMultipleCalls, "getMultiple(['foo']) is called once")
}

// KeyValueEntityStorageTest_testLoadMultipleAll ports:
//
//	public function testLoadMultipleAll(): void {
//	  $expected['foo'] = $this->getMockEntity(EntityBaseTest::class, [['id' => 'foo']]);
//	  $expected['bar'] = $this->getMockEntity(EntityBaseTest::class, [['id' => 'bar']]);
//	  $this->entityType->expects($this->once())
//	    ->method('getClass')
//	    ->willReturn(get_class(reset($expected)));
//	  $this->setUpKeyValueEntityStorage();
//
//	  $this->keyValueStore->expects($this->once())
//	    ->method('getAll')
//	    ->willReturn([['id' => 'foo'], ['id' => 'bar']]);
//	  $entities = $this->entityStorage->loadMultiple();
//	  foreach ($entities as $id => $entity) {
//	    $this->assertInstanceOf('Drupal\Core\Entity\EntityInterface', $entity);
//	    $this->assertSame($id, $entity->id());
//	    $this->assertSame($id, $expected[$id]->id());
//	  }
//	}
func KeyValueEntityStorageTest_testLoadMultipleAll(t *testing.T) {
	expected := map[string]entity.EntityInterface{
		"foo": getMockEntity(t, classEntityBaseTest, phparray.Of("id", "foo")),
		"bar": getMockEntity(t, classEntityBaseTest, phparray.Of("id", "bar")),
	}
	kvf.entityType.class = entity.ClassOf(expected["foo"])
	setUpKeyValueEntityStorage(t, "uuid")
	store := kvf.keyValueStore
	store.getAllReturn = map[string]any{"foo": phparray.Of("id", "foo"), "bar": phparray.Of("id", "bar")}
	store.getAllOrder = []string{"foo", "bar"}

	entities, err := kvf.entityStorage.LoadMultiple(ctx, nil)
	assert.NoError(t, err)
	// adapt: the storage list is keyed by entity ID; the key is the entity's ID.
	for _, e := range entities {
		assert.True(t, e != nil, "an EntityInterface")
		id := entity.ToString(e.ID())
		assert.Same(t, id, e.ID())
		assert.Same(t, id, expected[id].ID())
	}
	assert.Equal(t, 1, store.getAllCalls, "getAll() is called once")
	assert.Equal(t, 1, kvf.entityType.classCalls, "getClass() is called once")
}

// KeyValueEntityStorageTest_testLoadMultipleIds ports:
//
//	public function testLoadMultipleIds(): void {
//	  $entity = $this->getMockEntity(EntityBaseTest::class, [['id' => 'foo']]);
//	  $this->entityType->expects($this->once())
//	    ->method('getClass')
//	    ->willReturn(get_class($entity));
//	  $this->setUpKeyValueEntityStorage();
//
//	  $expected[] = $entity;
//	  $this->keyValueStore->expects($this->once())
//	    ->method('getMultiple')
//	    ->with(['foo'])
//	    ->willReturn([['id' => 'foo']]);
//	  $entities = $this->entityStorage->loadMultiple(['foo']);
//	  foreach ($entities as $id => $entity) {
//	    $this->assertInstanceOf('Drupal\Core\Entity\EntityInterface', $entity);
//	    $this->assertSame($id, $entity->id());
//	  }
//	}
func KeyValueEntityStorageTest_testLoadMultipleIds(t *testing.T) {
	e := getMockEntity(t, classEntityBaseTest, phparray.Of("id", "foo"))
	kvf.entityType.class = entity.ClassOf(e)
	setUpKeyValueEntityStorage(t, "uuid")
	store := kvf.keyValueStore
	store.getMultipleReturn = map[string]any{"foo": phparray.Of("id", "foo")}

	entities, err := kvf.entityStorage.LoadMultiple(ctx, []any{"foo"})
	assert.NoError(t, err)
	for _, e := range entities {
		assert.True(t, e != nil, "an EntityInterface")
		assert.Same(t, entity.ToString(e.ID()), e.ID())
	}
	assert.Equal(t, [][]string{{"foo"}}, store.getMultipleCalls, "getMultiple(['foo']) is called once")
	assert.Equal(t, 1, kvf.entityType.classCalls, "getClass() is called once")
}

// KeyValueEntityStorageTest_testDelete ports:
//
//	public function testDelete(): void {
//	  $entities['foo'] = $this->getMockEntity(EntityBaseTest::class, [['id' => 'foo']]);
//	  $entities['bar'] = $this->getMockEntity(EntityBaseTest::class, [['id' => 'bar']]);
//	  $this->setUpKeyValueEntityStorage();
//
//	  $hooks = [
//	    'test_entity_type_predelete',
//	    'entity_predelete',
//	    'test_entity_type_predelete',
//	    'entity_predelete',
//	    'test_entity_type_delete',
//	    'entity_delete',
//	    'test_entity_type_delete',
//	    'entity_delete',
//	  ];
//	  $this->moduleHandler->expects($this->exactly(count($hooks)))
//	    ->method('invokeAll')
//	    ->with($this->callback(function (string $hook) use (&$hooks): bool {
//	      return array_shift($hooks) === $hook;
//	    }));
//
//	  $this->keyValueStore->expects($this->once())
//	    ->method('deleteMultiple')
//	    ->with(['foo', 'bar']);
//	  $this->entityStorage->delete($entities);
//	}
func KeyValueEntityStorageTest_testDelete(t *testing.T) {
	entities := []entity.EntityInterface{
		getMockEntity(t, classEntityBaseTest, phparray.Of("id", "foo")),
		getMockEntity(t, classEntityBaseTest, phparray.Of("id", "bar")),
	}
	setUpKeyValueEntityStorage(t, "uuid")
	expectHooks(t,
		"test_entity_type_predelete",
		"entity_predelete",
		"test_entity_type_predelete",
		"entity_predelete",
		"test_entity_type_delete",
		"entity_delete",
		"test_entity_type_delete",
		"entity_delete",
	)

	assert.NoError(t, kvf.entityStorage.Delete(ctx, entities))
	assert.Equal(t, [][]string{{"foo", "bar"}}, kvf.keyValueStore.deleteMultipleCalls, "deleteMultiple(['foo', 'bar']) is called once")
}

// KeyValueEntityStorageTest_testDeleteNothing ports:
//
//	public function testDeleteNothing(): void {
//	  $this->setUpKeyValueEntityStorage();
//
//	  $this->moduleHandler->expects($this->never())
//	    ->method($this->anything());
//	  $this->keyValueStore->expects($this->never())
//	    ->method('delete');
//	  $this->keyValueStore->expects($this->never())
//	    ->method('deleteMultiple');
//
//	  $this->entityStorage->delete([]);
//	}
func KeyValueEntityStorageTest_testDeleteNothing(t *testing.T) {
	setUpKeyValueEntityStorage(t, "uuid")

	assert.NoError(t, kvf.entityStorage.Delete(ctx, []entity.EntityInterface{}))
	assert.Len(t, 0, kvf.moduleHandler.invokeAllCalls, "the module handler is never called")
	assert.Equal(t, 0, kvf.moduleHandler.moduleExistsCalls, "the module handler is never called")
	assert.Len(t, 0, kvf.keyValueStore.deleteCalls, "delete() is never called")
	assert.Len(t, 0, kvf.keyValueStore.deleteMultipleCalls, "deleteMultiple() is never called")
}

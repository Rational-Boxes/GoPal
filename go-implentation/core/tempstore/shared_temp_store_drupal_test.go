// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/TempStore/SharedTempStoreTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package tempstore_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/tempstore"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// SharedTempStoreTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->keyValue = $this->createMock('Drupal\Core\KeyValueStore\KeyValueStoreExpirableInterface');
//	  $this->lock = $this->createMock('Drupal\Core\Lock\LockBackendInterface');
//	  $this->requestStack = new RequestStack();
//	  $request = Request::createFromGlobals();
//	  $session = $this->createMock(SessionInterface::class);
//	  $request->setSession($session);
//	  $this->requestStack->push($request);
//	  $current_user = $this->createMock(AccountProxyInterface::class);
//
//	  $this->tempStore = new SharedTempStore($this->keyValue, $this->lock, $this->owner, $this->requestStack, $current_user, 604800);
//
//	  $this->ownObject = (object) [
//	    'data' => 'test_data',
//	    'owner' => $this->owner,
//	    'updated' => (int) $request->server->get('REQUEST_TIME'),
//	  ];
//
//	  // Clone the object but change the owner.
//	  $this->otherObject = clone $this->ownObject;
//	  $this->otherObject->owner = 2;
//	}
func SharedTempStoreTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	shared = sharedFixture{}
	shared.keyValue = &fakeKV{t: t}
	shared.lock = &fakeLock{}
	// adapt: the request stack (a request with a mocked session) and the current user are a
	// Scope; REQUEST_TIME is a fixed value.
	shared.tempStore = tempstore.NewShared(shared.keyValue, shared.lock, shared.owner(), fakeScope{user: fakeAccount{}}, 604800)
	shared.ownObject = &tempstore.Item{Data: "test_data", Owner: shared.owner(), Updated: requestTime}
	// Clone the object but change the owner.
	other := *shared.ownObject
	other.Owner = int64(2)
	shared.otherObject = &other
}

// SharedTempStoreTest_testGet ports:
//
//	public function testGet(): void {
//	  $calls = ['test_2', 'test'];
//	  $this->keyValue->expects($this->exactly(count($calls)))
//	    ->method('get')
//	    ->with($this->callback(function (string $key) use (&$calls): bool {
//	      return array_shift($calls) == $key;
//	    }))
//	    ->willReturnOnConsecutiveCalls(
//	      FALSE,
//	      $this->ownObject,
//	    );
//
//	  $this->assertNull($this->tempStore->get('test_2'));
//	  $this->assertSame($this->ownObject->data, $this->tempStore->get('test'));
//	}
func SharedTempStoreTest_testGet(t *testing.T) {
	ctx := context.Background()
	shared.keyValue.getKeys = []string{"test_2", "test"}
	shared.keyValue.getReturns = []any{nil, shared.ownObject}
	expectCount(t, "get", &shared.keyValue.getCalls, 2)
	v, err := shared.tempStore.Get(ctx, "test_2")
	assert.NoError(t, err)
	assert.Nil(t, v)
	v, err = shared.tempStore.Get(ctx, "test")
	assert.NoError(t, err)
	assert.Same(t, shared.ownObject.Data, v)
}

// SharedTempStoreTest_testGetIfOwner ports:
//
//	public function testGetIfOwner(): void {
//	  $calls = ['test_2', 'test', 'test'];
//	  $this->keyValue->expects($this->exactly(count($calls)))
//	    ->method('get')
//	    ->with($this->callback(function (string $key) use (&$calls): bool {
//	      return array_shift($calls) == $key;
//	    }))
//	    ->willReturnOnConsecutiveCalls(
//	      FALSE,
//	      $this->ownObject,
//	      $this->otherObject,
//	    );
//
//	  $this->assertNull($this->tempStore->getIfOwner('test_2'));
//	  $this->assertSame($this->ownObject->data, $this->tempStore->getIfOwner('test'));
//	  $this->assertNull($this->tempStore->getIfOwner('test'));
//	}
func SharedTempStoreTest_testGetIfOwner(t *testing.T) {
	ctx := context.Background()
	shared.keyValue.getKeys = []string{"test_2", "test", "test"}
	shared.keyValue.getReturns = []any{nil, shared.ownObject, shared.otherObject}
	expectCount(t, "get", &shared.keyValue.getCalls, 3)
	v, _ := shared.tempStore.GetIfOwner(ctx, "test_2")
	assert.Nil(t, v)
	v, _ = shared.tempStore.GetIfOwner(ctx, "test")
	assert.Same(t, shared.ownObject.Data, v)
	v, _ = shared.tempStore.GetIfOwner(ctx, "test")
	assert.Nil(t, v)
}

// SharedTempStoreTest_testSetWithNoLockAvailable ports:
//
//	public function testSetWithNoLockAvailable(): void {
//	  $this->lock->expects($this->exactly(2))
//	    ->method('acquire')
//	    ->with('test')
//	    ->willReturn(FALSE);
//	  $this->lock->expects($this->once())
//	    ->method('wait')
//	    ->with('test');
//
//	  $this->keyValue->expects($this->once())
//	    ->method('getCollectionName');
//
//	  $this->expectException(TempStoreException::class);
//	  $this->tempStore->set('test', 'value');
//	}
func SharedTempStoreTest_testSetWithNoLockAvailable(t *testing.T) {
	shared.lock.acquireReturn = false
	expectStrings(t, "acquire", &shared.lock.acquired, "test", "test")
	expectStrings(t, "wait", &shared.lock.waited, "test")
	expectCount(t, "getCollectionName", &shared.keyValue.collectionCalls, 1)
	err := shared.tempStore.Set(context.Background(), "test", "value")
	var tsErr *tempstore.Error
	assert.True(t, errors.As(err, &tsErr))
}

// SharedTempStoreTest_testSet ports:
//
//	public function testSet(): void {
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('test')
//	    ->willReturn(TRUE);
//	  $this->lock->expects($this->never())
//	    ->method('wait');
//	  $this->lock->expects($this->once())
//	    ->method('release')
//	    ->with('test');
//
//	  $this->keyValue->expects($this->once())
//	    ->method('setWithExpire')
//	    ->with('test', $this->ownObject, 604800);
//
//	  $this->tempStore->set('test', 'test_data');
//	}
func SharedTempStoreTest_testSet(t *testing.T) {
	shared.lock.acquireReturn = true
	expectStrings(t, "acquire", &shared.lock.acquired, "test")
	expectStrings(t, "wait", &shared.lock.waited)
	expectStrings(t, "release", &shared.lock.released, "test")
	assert.NoError(t, shared.tempStore.Set(context.Background(), "test", "test_data"))
	assert.Equal(t, []setCall{{"test", shared.ownObject, 604800}}, shared.keyValue.setWithExpireCalls)
}

// SharedTempStoreTest_testSetIfNotExists ports:
//
//	public function testSetIfNotExists(): void {
//	  $this->keyValue->expects($this->once())
//	    ->method('setWithExpireIfNotExists')
//	    ->with('test', $this->ownObject, 604800)
//	    ->willReturn(TRUE);
//
//	  $this->assertTrue($this->tempStore->setIfNotExists('test', 'test_data'));
//	}
func SharedTempStoreTest_testSetIfNotExists(t *testing.T) {
	shared.keyValue.ifNotExistsReturns = []bool{true}
	ok, err := shared.tempStore.SetIfNotExists(context.Background(), "test", "test_data")
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, []setCall{{"test", shared.ownObject, 604800}}, shared.keyValue.ifNotExistsCalls)
}

// SharedTempStoreTest_testSetIfOwnerWhenNotExists ports:
//
//	public function testSetIfOwnerWhenNotExists(): void {
//	  $this->keyValue->expects($this->once())
//	    ->method('setWithExpireIfNotExists')
//	    ->willReturn(TRUE);
//
//	  $this->assertTrue($this->tempStore->setIfOwner('test', 'test_data'));
//	}
func SharedTempStoreTest_testSetIfOwnerWhenNotExists(t *testing.T) {
	shared.keyValue.ifNotExistsReturns = []bool{true}
	ok, err := shared.tempStore.SetIfOwner(context.Background(), "test", "test_data")
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, 1, len(shared.keyValue.ifNotExistsCalls))
}

// SharedTempStoreTest_testSetIfOwnerNoObject ports:
//
//	public function testSetIfOwnerNoObject(): void {
//	  $this->keyValue->expects($this->once())
//	    ->method('setWithExpireIfNotExists')
//	    ->willReturn(FALSE);
//
//	  $this->keyValue->expects($this->once())
//	    ->method('get')
//	    ->with('test')
//	    ->willReturn(FALSE);
//
//	  $this->assertFalse($this->tempStore->setIfOwner('test', 'test_data'));
//	}
func SharedTempStoreTest_testSetIfOwnerNoObject(t *testing.T) {
	shared.keyValue.ifNotExistsReturns = []bool{false}
	shared.keyValue.getKeys = []string{"test"}
	shared.keyValue.getReturns = []any{nil}
	expectCount(t, "get", &shared.keyValue.getCalls, 1)
	ok, err := shared.tempStore.SetIfOwner(context.Background(), "test", "test_data")
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, 1, len(shared.keyValue.ifNotExistsCalls))
}

// SharedTempStoreTest_testSetIfOwner ports:
//
//	public function testSetIfOwner(): void {
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('test')
//	    ->willReturn(TRUE);
//
//	  $this->keyValue->expects($this->exactly(2))
//	    ->method('setWithExpireIfNotExists')
//	    ->willReturn(FALSE);
//
//	  $this->keyValue->expects($this->exactly(2))
//	    ->method('get')
//	    ->with('test')
//	    ->willReturn($this->ownObject, $this->otherObject);
//
//	  $this->assertTrue($this->tempStore->setIfOwner('test', 'test_data'));
//	  $this->assertFalse($this->tempStore->setIfOwner('test', 'test_data'));
//	}
func SharedTempStoreTest_testSetIfOwner(t *testing.T) {
	ctx := context.Background()
	shared.lock.acquireReturn = true
	expectStrings(t, "acquire", &shared.lock.acquired, "test")
	shared.keyValue.ifNotExistsReturns = []bool{false}
	shared.keyValue.getKeys = []string{"test", "test"}
	shared.keyValue.getReturns = []any{shared.ownObject, shared.otherObject}
	expectCount(t, "get", &shared.keyValue.getCalls, 2)
	ok, err := shared.tempStore.SetIfOwner(ctx, "test", "test_data")
	assert.NoError(t, err)
	assert.True(t, ok)
	ok, err = shared.tempStore.SetIfOwner(ctx, "test", "test_data")
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, 2, len(shared.keyValue.ifNotExistsCalls))
}

// SharedTempStoreTest_testGetMetadata ports:
//
//	public function testGetMetadata(): void {
//	  $this->keyValue->expects($this->exactly(2))
//	    ->method('get')
//	    ->with('test')
//	    ->willReturnOnConsecutiveCalls($this->ownObject, FALSE);
//
//	  $metadata = $this->tempStore->getMetadata('test');
//	  $this->assertInstanceOf(Lock::class, $metadata);
//	  $this->assertObjectHasProperty('updated', $metadata);
//	  // Data should get removed.
//	  $this->assertObjectNotHasProperty('data', $metadata);
//
//	  $this->assertNull($this->tempStore->getMetadata('test'));
//	}
func SharedTempStoreTest_testGetMetadata(t *testing.T) {
	ctx := context.Background()
	shared.keyValue.getKeys = []string{"test", "test"}
	shared.keyValue.getReturns = []any{shared.ownObject, nil}
	expectCount(t, "get", &shared.keyValue.getCalls, 2)
	metadata, err := shared.tempStore.Metadata(ctx, "test")
	assert.NoError(t, err)
	// adapt: assertObjectHasProperty('updated') and assertObjectNotHasProperty('data') hold
	// by the Lock type, which has an updated time and no data.
	if assert.True(t, metadata != nil) {
		assert.Same(t, requestTime, metadata.Updated())
	}
	metadata, err = shared.tempStore.Metadata(ctx, "test")
	assert.NoError(t, err)
	assert.True(t, metadata == nil)
}

// SharedTempStoreTest_testDelete ports:
//
//	public function testDelete(): void {
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('test')
//	    ->willReturn(TRUE);
//	  $this->lock->expects($this->never())
//	    ->method('wait');
//	  $this->lock->expects($this->once())
//	    ->method('release')
//	    ->with('test');
//
//	  $this->keyValue->expects($this->once())
//	    ->method('delete')
//	    ->with('test');
//
//	  $this->tempStore->delete('test');
//	}
func SharedTempStoreTest_testDelete(t *testing.T) {
	shared.lock.acquireReturn = true
	expectStrings(t, "acquire", &shared.lock.acquired, "test")
	expectStrings(t, "wait", &shared.lock.waited)
	expectStrings(t, "release", &shared.lock.released, "test")
	expectStrings(t, "delete", &shared.keyValue.deleteCalls, "test")
	assert.NoError(t, shared.tempStore.Delete(context.Background(), "test"))
}

// SharedTempStoreTest_testDeleteWithNoLockAvailable ports:
//
//	public function testDeleteWithNoLockAvailable(): void {
//	  $this->lock->expects($this->exactly(2))
//	    ->method('acquire')
//	    ->with('test')
//	    ->willReturn(FALSE);
//	  $this->lock->expects($this->once())
//	    ->method('wait')
//	    ->with('test');
//
//	  $this->keyValue->expects($this->once())
//	    ->method('getCollectionName');
//
//	  $this->expectException(TempStoreException::class);
//	  $this->tempStore->delete('test');
//	}
func SharedTempStoreTest_testDeleteWithNoLockAvailable(t *testing.T) {
	shared.lock.acquireReturn = false
	expectStrings(t, "acquire", &shared.lock.acquired, "test", "test")
	expectStrings(t, "wait", &shared.lock.waited, "test")
	expectCount(t, "getCollectionName", &shared.keyValue.collectionCalls, 1)
	err := shared.tempStore.Delete(context.Background(), "test")
	var tsErr *tempstore.Error
	assert.True(t, errors.As(err, &tsErr))
}

// SharedTempStoreTest_testDeleteIfOwner ports:
//
//	public function testDeleteIfOwner(): void {
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('test_2')
//	    ->willReturn(TRUE);
//
//	  $calls = ['test_1', 'test_2', 'test_3'];
//	  $this->keyValue->expects($this->exactly(count($calls)))
//	    ->method('get')
//	    ->with($this->callback(function (string $key) use (&$calls): bool {
//	      return array_shift($calls) == $key;
//	    }))
//	    ->willReturnOnConsecutiveCalls(
//	      FALSE,
//	      $this->ownObject,
//	      $this->otherObject,
//	    );
//	  $this->keyValue->expects($this->once())
//	    ->method('delete')
//	    ->with('test_2');
//
//	  $this->assertTrue($this->tempStore->deleteIfOwner('test_1'));
//	  $this->assertTrue($this->tempStore->deleteIfOwner('test_2'));
//	  $this->assertFalse($this->tempStore->deleteIfOwner('test_3'));
//	}
func SharedTempStoreTest_testDeleteIfOwner(t *testing.T) {
	ctx := context.Background()
	shared.lock.acquireReturn = true
	expectStrings(t, "acquire", &shared.lock.acquired, "test_2")
	shared.keyValue.getKeys = []string{"test_1", "test_2", "test_3"}
	shared.keyValue.getReturns = []any{nil, shared.ownObject, shared.otherObject}
	expectCount(t, "get", &shared.keyValue.getCalls, 3)
	expectStrings(t, "delete", &shared.keyValue.deleteCalls, "test_2")
	ok, _ := shared.tempStore.DeleteIfOwner(ctx, "test_1")
	assert.True(t, ok)
	ok, _ = shared.tempStore.DeleteIfOwner(ctx, "test_2")
	assert.True(t, ok)
	ok, _ = shared.tempStore.DeleteIfOwner(ctx, "test_3")
	assert.False(t, ok)
}

// SharedTempStoreTest_testSerialization ports:
//
//	public function testSerialization(): void {
//	  // Add an unserializable request to the request stack. If the tempstore
//	  // didn't use DependencySerializationTrait, an exception would be thrown
//	  // when we try to serialize the tempstore.
//	  $unserializable_request = new UnserializableRequest();
//
//	  $this->requestStack->push($unserializable_request);
//
//	  $container = TestKernel::setContainerWithKernel();
//	  $container->set('request_stack', $this->requestStack);
//	  \Drupal::setContainer($container);
//
//	  $store = unserialize(serialize($this->tempStore));
//	  $this->assertInstanceOf(SharedTempStore::class, $store);
//
//	  $reflected_request_stack = (new \ReflectionObject($store))->getProperty('requestStack');
//	  $request_stack = $reflected_request_stack->getValue($store);
//	  $this->assertEquals($this->requestStack, $request_stack);
//	  $this->assertSame($unserializable_request, $request_stack->pop());
//	}
func SharedTempStoreTest_testSerialization(t *testing.T) {
	testkit.Skip(t, "PHP serialization with DependencySerializationTrait has no Go counterpart: a Go temp store is never serialized")
}

// sharedFixture is SharedTempStoreTest's properties.
type sharedFixture struct {
	keyValue    *fakeKV
	lock        *fakeLock
	tempStore   *tempstore.Shared
	ownObject   *tempstore.Item
	otherObject *tempstore.Item
}

// owner is $this->owner.
func (sharedFixture) owner() any { return int64(1) }

var shared sharedFixture

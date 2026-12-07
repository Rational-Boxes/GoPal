// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/TempStore/PrivateTempStoreTest.php.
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

// PrivateTempStoreTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->keyValue = $this->createMock('Drupal\Core\KeyValueStore\KeyValueStoreExpirableInterface');
//	  $this->lock = $this->createMock('Drupal\Core\Lock\LockBackendInterface');
//	  $this->currentUser = $this->createMock('Drupal\Core\Session\AccountProxyInterface');
//	  $this->currentUser->expects($this->any())
//	    ->method('id')
//	    ->willReturn(1);
//
//	  $this->requestStack = new RequestStack();
//	  $request = Request::createFromGlobals();
//	  $this->requestStack->push($request);
//
//	  $this->tempStore = new PrivateTempStore($this->keyValue, $this->lock, $this->currentUser, $this->requestStack, 604800);
//
//	  $this->ownObject = (object) [
//	    'data' => 'test_data',
//	    'owner' => $this->currentUser->id(),
//	    'updated' => (int) $request->server->get('REQUEST_TIME'),
//	  ];
//
//	  // Clone the object but change the owner.
//	  $this->otherObject = clone $this->ownObject;
//	  $this->otherObject->owner = 2;
//	}
func PrivateTempStoreTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	priv = privateFixture{}
	priv.keyValue = &fakeKV{t: t}
	priv.lock = &fakeLock{}
	// adapt: the current user (id() 1) and the request stack are a Scope; REQUEST_TIME is a
	// fixed value.
	currentUser := fakeAccount{id: 1}
	priv.tempStore = tempstore.NewPrivate(priv.keyValue, priv.lock, fakeScope{user: currentUser}, 604800)
	priv.ownObject = &tempstore.Item{Data: "test_data", Owner: currentUser.ID(), Updated: requestTime}
	// Clone the object but change the owner.
	other := *priv.ownObject
	other.Owner = int64(2)
	priv.otherObject = &other
}

// PrivateTempStoreTest_testGet ports:
//
//	public function testGet(): void {
//	  $calls = ['1:test_2', '1:test', '1:test'];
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
//	  $this->assertNull($this->tempStore->get('test_2'));
//	  $this->assertSame($this->ownObject->data, $this->tempStore->get('test'));
//	  $this->assertNull($this->tempStore->get('test'));
//	}
func PrivateTempStoreTest_testGet(t *testing.T) {
	ctx := context.Background()
	priv.keyValue.getKeys = []string{"1:test_2", "1:test", "1:test"}
	priv.keyValue.getReturns = []any{nil, priv.ownObject, priv.otherObject}
	expectCount(t, "get", &priv.keyValue.getCalls, 3)
	v, _ := priv.tempStore.Get(ctx, "test_2")
	assert.Nil(t, v)
	v, _ = priv.tempStore.Get(ctx, "test")
	assert.Same(t, priv.ownObject.Data, v)
	v, _ = priv.tempStore.Get(ctx, "test")
	assert.Nil(t, v)
}

// PrivateTempStoreTest_testSetWithNoLockAvailable ports:
//
//	public function testSetWithNoLockAvailable(): void {
//	  $this->lock->expects($this->exactly(2))
//	    ->method('acquire')
//	    ->with('1:test')
//	    ->willReturn(FALSE);
//	  $this->lock->expects($this->once())
//	    ->method('wait')
//	    ->with('1:test');
//
//	  $this->keyValue->expects($this->once())
//	    ->method('getCollectionName');
//
//	  $this->expectException(TempStoreException::class);
//	  $this->tempStore->set('test', 'value');
//	}
func PrivateTempStoreTest_testSetWithNoLockAvailable(t *testing.T) {
	priv.lock.acquireReturn = false
	expectStrings(t, "acquire", &priv.lock.acquired, "1:test", "1:test")
	expectStrings(t, "wait", &priv.lock.waited, "1:test")
	expectCount(t, "getCollectionName", &priv.keyValue.collectionCalls, 1)
	err := priv.tempStore.Set(context.Background(), "test", "value")
	var tsErr *tempstore.Error
	assert.True(t, errors.As(err, &tsErr))
}

// PrivateTempStoreTest_testSet ports:
//
//	public function testSet(): void {
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('1:test')
//	    ->willReturn(TRUE);
//	  $this->lock->expects($this->never())
//	    ->method('wait');
//	  $this->lock->expects($this->once())
//	    ->method('release')
//	    ->with('1:test');
//
//	  $this->keyValue->expects($this->once())
//	    ->method('setWithExpire')
//	    ->with('1:test', $this->ownObject, 604800);
//
//	  $this->tempStore->set('test', 'test_data');
//	}
func PrivateTempStoreTest_testSet(t *testing.T) {
	priv.lock.acquireReturn = true
	expectStrings(t, "acquire", &priv.lock.acquired, "1:test")
	expectStrings(t, "wait", &priv.lock.waited)
	expectStrings(t, "release", &priv.lock.released, "1:test")
	assert.NoError(t, priv.tempStore.Set(context.Background(), "test", "test_data"))
	assert.Equal(t, []setCall{{"1:test", priv.ownObject, 604800}}, priv.keyValue.setWithExpireCalls)
}

// PrivateTempStoreTest_testGetMetadata ports:
//
//	public function testGetMetadata(): void {
//	  $this->keyValue->expects($this->exactly(2))
//	    ->method('get')
//	    ->with('1:test')
//	    ->willReturnOnConsecutiveCalls($this->ownObject, FALSE);
//
//	  $metadata = $this->tempStore->getMetadata('test');
//	  $this->assertInstanceOf(Lock::class, $metadata);
//	  $this->assertObjectHasProperty('ownerId', $metadata);
//	  $this->assertObjectHasProperty('updated', $metadata);
//	  // Data should get removed.
//	  $this->assertObjectNotHasProperty('data', $metadata);
//
//	  $this->assertNull($this->tempStore->getMetadata('test'));
//	}
func PrivateTempStoreTest_testGetMetadata(t *testing.T) {
	ctx := context.Background()
	priv.keyValue.getKeys = []string{"1:test", "1:test"}
	priv.keyValue.getReturns = []any{priv.ownObject, nil}
	expectCount(t, "get", &priv.keyValue.getCalls, 2)
	metadata, err := priv.tempStore.Metadata(ctx, "test")
	assert.NoError(t, err)
	// adapt: the property assertions hold by the Lock type (an owner ID and an updated time,
	// no data).
	if assert.True(t, metadata != nil) {
		assert.Same(t, int64(1), metadata.OwnerID())
		assert.Same(t, requestTime, metadata.Updated())
	}
	metadata, err = priv.tempStore.Metadata(ctx, "test")
	assert.NoError(t, err)
	assert.True(t, metadata == nil)
}

// PrivateTempStoreTest_testDeleteLocking ports:
//
//	public function testDeleteLocking(): void {
//	  $this->keyValue->expects($this->once())
//	    ->method('get')
//	    ->with('1:test')
//	    ->willReturn($this->ownObject);
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('1:test')
//	    ->willReturn(TRUE);
//	  $this->lock->expects($this->never())
//	    ->method('wait');
//	  $this->lock->expects($this->once())
//	    ->method('release')
//	    ->with('1:test');
//
//	  $this->keyValue->expects($this->once())
//	    ->method('delete')
//	    ->with('1:test');
//
//	  $this->assertTrue($this->tempStore->delete('test'));
//	}
func PrivateTempStoreTest_testDeleteLocking(t *testing.T) {
	priv.keyValue.getKeys = []string{"1:test"}
	priv.keyValue.getReturns = []any{priv.ownObject}
	expectCount(t, "get", &priv.keyValue.getCalls, 1)
	priv.lock.acquireReturn = true
	expectStrings(t, "acquire", &priv.lock.acquired, "1:test")
	expectStrings(t, "wait", &priv.lock.waited)
	expectStrings(t, "release", &priv.lock.released, "1:test")
	expectStrings(t, "delete", &priv.keyValue.deleteCalls, "1:test")
	ok, err := priv.tempStore.Delete(context.Background(), "test")
	assert.NoError(t, err)
	assert.True(t, ok)
}

// PrivateTempStoreTest_testDeleteWithNoLockAvailable ports:
//
//	public function testDeleteWithNoLockAvailable(): void {
//	  $this->keyValue->expects($this->once())
//	    ->method('get')
//	    ->with('1:test')
//	    ->willReturn($this->ownObject);
//	  $this->lock->expects($this->exactly(2))
//	    ->method('acquire')
//	    ->with('1:test')
//	    ->willReturn(FALSE);
//	  $this->lock->expects($this->once())
//	    ->method('wait')
//	    ->with('1:test');
//
//	  $this->keyValue->expects($this->once())
//	    ->method('getCollectionName');
//
//	  $this->expectException(TempStoreException::class);
//	  $this->tempStore->delete('test');
//	}
func PrivateTempStoreTest_testDeleteWithNoLockAvailable(t *testing.T) {
	priv.keyValue.getKeys = []string{"1:test"}
	priv.keyValue.getReturns = []any{priv.ownObject}
	expectCount(t, "get", &priv.keyValue.getCalls, 1)
	priv.lock.acquireReturn = false
	expectStrings(t, "acquire", &priv.lock.acquired, "1:test", "1:test")
	expectStrings(t, "wait", &priv.lock.waited, "1:test")
	expectCount(t, "getCollectionName", &priv.keyValue.collectionCalls, 1)
	_, err := priv.tempStore.Delete(context.Background(), "test")
	var tsErr *tempstore.Error
	assert.True(t, errors.As(err, &tsErr))
}

// PrivateTempStoreTest_testDelete ports:
//
//	public function testDelete(): void {
//	  $this->lock->expects($this->once())
//	    ->method('acquire')
//	    ->with('1:test_2')
//	    ->willReturn(TRUE);
//
//	  $calls = ['1:test_1', '1:test_2', '1:test_3'];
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
//	    ->with('1:test_2');
//
//	  $this->assertTrue($this->tempStore->delete('test_1'));
//	  $this->assertTrue($this->tempStore->delete('test_2'));
//	  $this->assertFalse($this->tempStore->delete('test_3'));
//	}
func PrivateTempStoreTest_testDelete(t *testing.T) {
	ctx := context.Background()
	priv.lock.acquireReturn = true
	expectStrings(t, "acquire", &priv.lock.acquired, "1:test_2")
	priv.keyValue.getKeys = []string{"1:test_1", "1:test_2", "1:test_3"}
	priv.keyValue.getReturns = []any{nil, priv.ownObject, priv.otherObject}
	expectCount(t, "get", &priv.keyValue.getCalls, 3)
	expectStrings(t, "delete", &priv.keyValue.deleteCalls, "1:test_2")
	ok, _ := priv.tempStore.Delete(ctx, "test_1")
	assert.True(t, ok)
	ok, _ = priv.tempStore.Delete(ctx, "test_2")
	assert.True(t, ok)
	ok, _ = priv.tempStore.Delete(ctx, "test_3")
	assert.False(t, ok)
}

// privateFixture is PrivateTempStoreTest's properties.
type privateFixture struct {
	keyValue    *fakeKV
	lock        *fakeLock
	tempStore   *tempstore.Private
	ownObject   *tempstore.Item
	otherObject *tempstore.Item
}

var priv privateFixture

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/State/StateTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package state_test

import (
	"context"
	"maps"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/state"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// mockStore stands in for StateTest's mocked KeyValueStoreInterface: reads return the preset
// values (nil otherwise, as the PHPUnit mock returns NULL), writes are only recorded.
type mockStore struct {
	values      map[string]any
	gets        []string
	getMultiple int
	setMultiple []map[string]any
	sets        [][2]any
}

func (m *mockStore) CollectionName() string                         { return "state" }
func (m *mockStore) Has(context.Context, string) (bool, error)      { return false, nil }
func (m *mockStore) GetAll(context.Context) (map[string]any, error) { return nil, nil }
func (m *mockStore) Get(_ context.Context, key string) (any, error) {
	m.gets = append(m.gets, key)
	return m.values[key], nil
}
func (m *mockStore) GetMultiple(context.Context, []string) (map[string]any, error) {
	m.getMultiple++
	return nil, nil
}
func (m *mockStore) Set(_ context.Context, key string, value any) error {
	m.sets = append(m.sets, [2]any{key, value})
	return nil
}
func (m *mockStore) SetIfNotExists(context.Context, string, any) (bool, error) { return false, nil }
func (m *mockStore) SetMultiple(_ context.Context, data map[string]any) error {
	m.setMultiple = append(m.setMultiple, maps.Clone(data))
	return nil
}
func (m *mockStore) Rename(context.Context, string, string) error   { return nil }
func (m *mockStore) Delete(context.Context, string) error           { return nil }
func (m *mockStore) DeleteMultiple(context.Context, []string) error { return nil }
func (m *mockStore) DeleteAll(context.Context) error                { return nil }

// mockFactory is the mocked KeyValueFactoryInterface: get('state') is expected once.
type mockFactory struct {
	t     *testing.T
	store kv.Store
	calls int
}

func (f *mockFactory) Get(collection string) kv.Store {
	f.calls++
	if collection != "state" {
		f.t.Errorf("KeyValueFactory::get(%q), want state", collection)
	}
	return f.store
}

// newState is `new State($factory, $cache, $lock)` with the factory expecting one get().
func newState(t *testing.T, store *mockStore) *state.State {
	f := &mockFactory{t: t, store: store}
	s := state.New(f, cache.NewNullBackend("state"), &mockLock{})
	assert.Equal(t, 1, f.calls, "KeyValueFactory::get() called once")
	return s
}

// mockLock is the mocked LockBackendInterface: acquire() returns FALSE (PHPUnit's default),
// so the collector never writes the cache item.
type mockLock struct{}

func (mockLock) Acquire(context.Context, string, float64) (bool, error)   { return false, nil }
func (mockLock) LockMayBeAvailable(context.Context, string) (bool, error) { return false, nil }
func (mockLock) Wait(context.Context, string, int) (bool, error)          { return false, nil }
func (mockLock) Release(context.Context, string) error                    { return nil }
func (mockLock) ReleaseAll(context.Context, string) error                 { return nil }
func (mockLock) LockID() string                                           { return "" }

// StateTest's fields, set by setUp().
var (
	keyValueStorage *mockStore
	st              *state.State
)

// expectSetMultipleOnce is ->expects($this->once())->method('setMultiple')->with($values).
func expectSetMultipleOnce(t *testing.T, values map[string]any) {
	store := keyValueStorage
	t.Cleanup(func() {
		if assert.Equal(t, 1, len(store.setMultiple), "setMultiple() called once") {
			assert.Equal(t, values, store.setMultiple[0])
		}
	})
}

// expectNoGetMultiple is ->expects($this->never())->method('getMultiple').
func expectNoGetMultiple(t *testing.T) {
	store := keyValueStorage
	t.Cleanup(func() { assert.Equal(t, 0, store.getMultiple, "getMultiple() never called") })
}

func get(t *testing.T, s *state.State, key string, def any) any {
	t.Helper()
	v, err := s.Get(context.Background(), key, def)
	assert.NoError(t, err)
	return v
}

func getMultiple(t *testing.T, s *state.State, keys ...string) map[string]any {
	t.Helper()
	v, err := s.GetMultiple(context.Background(), keys)
	assert.NoError(t, err)
	return v
}

func setMultiple(t *testing.T, s *state.State, values map[string]any) {
	t.Helper()
	assert.NoError(t, s.SetMultiple(context.Background(), values))
}

// StateTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->keyValueStorage = $this->getMockBuilder(KeyValueStoreInterface::class)
//	    ->getMock();
//	  $factory = $this->getMockBuilder(KeyValueFactoryInterface::class)
//	    ->getMock();
//	  $factory->expects($this->once())
//	    ->method('get')
//	    ->with('state')
//	    ->willReturn($this->keyValueStorage);
//	  $lock = $this->getMockBuilder(LockBackendInterface::class)->getMock();
//	  $cache = $this->getMockBuilder(CacheBackendInterface::class)
//	    ->getMock();
//	  $this->state = new State($factory, $cache, $lock);
//	}
func StateTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: the cache mock (get() returns NULL) is a NullBackend.
	keyValueStorage = &mockStore{}
	st = newState(t, keyValueStorage)
}

// StateTest_testGetEmpty ports:
//
//	public function testGetEmpty(): void {
//	  $values = ['key1' => 'value1', 'key2' => 'value2', 'not-existing-value'];
//	  $this->keyValueStorage->expects($this->once())
//	    ->method('setMultiple')
//	    ->with($values);
//
//	  $this->state->setMultiple($values);
//
//	  $this->assertNull($this->state->get('not-existing-value'));
//	  $this->assertEquals(["not-existing-value" => NULL], $this->state->getMultiple(['not-existing-value']));
//
//	  $this->assertNull($this->state->get('not-existing'));
//	  $this->assertEquals(["not-existing" => NULL], $this->state->getMultiple(['not-existing']));
//
//	  $this->assertEquals('default', $this->state->get('default-value', 'default'));
//	  $this->assertEquals(["default-value" => NULL], $this->state->getMultiple(['default-value']));
//	}
func StateTest_testGetEmpty(t *testing.T) {
	// adapt: PHP's list entry 'not-existing-value' has the integer key 0; Go keys are strings.
	values := map[string]any{"key1": "value1", "key2": "value2", "0": "not-existing-value"}
	expectSetMultipleOnce(t, values)
	setMultiple(t, st, values)

	assert.Nil(t, get(t, st, "not-existing-value", nil))
	assert.Equal(t, map[string]any{"not-existing-value": nil}, getMultiple(t, st, "not-existing-value"))
	assert.Nil(t, get(t, st, "not-existing", nil))
	assert.Equal(t, map[string]any{"not-existing": nil}, getMultiple(t, st, "not-existing"))

	assert.Equal(t, any("default"), get(t, st, "default-value", "default"))
	assert.Equal(t, map[string]any{"default-value": nil}, getMultiple(t, st, "default-value"))
}

// StateTest_testGet ports:
//
//	public function testGet(): State {
//	  $values = ['existing' => 'the-value', 'default-value' => 'the-value-2'];
//	  $this->keyValueStorage->expects($this->once())
//	    ->method('setMultiple')
//	    ->with($values);
//
//	  $this->state->setMultiple($values);
//
//	  $this->assertEquals('the-value', $this->state->get('existing'));
//	  $this->assertEquals('the-value-2', $this->state->get('default-value', 'default'));
//
//	  $this->assertEquals(["existing" => "the-value"], $this->state->getMultiple(['existing']));
//	  $this->assertEquals([
//	    "default-value" => "the-value-2",
//	    "default" => NULL,
//	  ], $this->state->getMultiple(['default-value', 'default']));
//	  return $this->state;
//	}
func StateTest_testGet(t *testing.T) any {
	values := map[string]any{"existing": "the-value", "default-value": "the-value-2"}
	expectSetMultipleOnce(t, values)
	setMultiple(t, st, values)

	assert.Equal(t, any("the-value"), get(t, st, "existing", nil))
	assert.Equal(t, any("the-value-2"), get(t, st, "default-value", "default"))
	assert.Equal(t, map[string]any{"existing": "the-value"}, getMultiple(t, st, "existing"))
	assert.Equal(t, map[string]any{
		"default-value": "the-value-2",
		"default":       nil,
	}, getMultiple(t, st, "default-value", "default"))
	return st
}

// StateTest_testGetStaticCache ports:
//
//	#[Depends('testGet')]
//	public function testGetStaticCache(State $state): void {
//	  $this->keyValueStorage->expects($this->never())
//	    ->method('getMultiple');
//
//	  $this->assertEquals('the-value', $state->get('existing'));
//	  $this->assertEquals('the-value-2', $state->get('default-value', 'default'));
//
//	  $this->assertEquals(["existing" => "the-value"], $state->getMultiple(['existing']));
//	  $this->assertEquals([
//	    "default-value" => "the-value-2",
//	    "default" => NULL,
//	  ], $state->getMultiple(['default-value', 'default']));
//	}
func StateTest_testGetStaticCache(t *testing.T, testGet any) {
	s := testGet.(*state.State)
	expectNoGetMultiple(t)

	assert.Equal(t, any("the-value"), get(t, s, "existing", nil))
	assert.Equal(t, any("the-value-2"), get(t, s, "default-value", "default"))
	assert.Equal(t, map[string]any{"existing": "the-value"}, getMultiple(t, s, "existing"))
	assert.Equal(t, map[string]any{
		"default-value": "the-value-2",
		"default":       nil,
	}, getMultiple(t, s, "default-value", "default"))
}

// StateTest_testGetMultiple ports:
//
//	public function testGetMultiple(): State {
//	  $keys = ['key1', 'key2', 'key3'];
//	  $values = ['key1' => 'value1', 'key2' => 'value2', 'key3' => 'value3'];
//	  $this->keyValueStorage->expects($this->once())
//	    ->method('setMultiple')
//	    ->with($values);
//
//	  $this->state->setMultiple($values);
//
//	  $this->assertEquals($values, $this->state->getMultiple($keys));
//	  return $this->state;
//	}
func StateTest_testGetMultiple(t *testing.T) any {
	keys := []string{"key1", "key2", "key3"}
	values := map[string]any{"key1": "value1", "key2": "value2", "key3": "value3"}
	expectSetMultipleOnce(t, values)
	setMultiple(t, st, values)

	assert.Equal(t, values, getMultiple(t, st, keys...))
	return st
}

// StateTest_testGetMultipleWithMissingValues ports:
//
//	public function testGetMultipleWithMissingValues(): void {
//	  $keys = ['key1', 'key2', 'key3'];
//	  $values = ['key1' => 'value1', 'key2' => NULL, 'key3' => NULL];
//	  $this->keyValueStorage->expects($this->once())
//	    ->method('setMultiple')
//	    ->with($values);
//
//	  $this->state->setMultiple($values);
//
//	  $this->assertEquals($values, $this->state->getMultiple($keys));
//	}
func StateTest_testGetMultipleWithMissingValues(t *testing.T) {
	keys := []string{"key1", "key2", "key3"}
	values := map[string]any{"key1": "value1", "key2": nil, "key3": nil}
	expectSetMultipleOnce(t, values)
	setMultiple(t, st, values)

	assert.Equal(t, values, getMultiple(t, st, keys...))
}

// StateTest_testGetMultipleStaticCache ports:
//
//	#[Depends('testGetMultiple')]
//	public function testGetMultipleStaticCache(State $state): void {
//	  $keys = ['key1', 'key2', 'key3'];
//	  $values = ['key1' => 'value1', 'key2' => 'value2', 'key3' => 'value3'];
//	  $this->keyValueStorage->expects($this->never())
//	    ->method('getMultiple');
//
//	  $this->assertEquals($values, $state->getMultiple($keys));
//	}
func StateTest_testGetMultipleStaticCache(t *testing.T, testGetMultiple any) {
	s := testGetMultiple.(*state.State)
	keys := []string{"key1", "key2", "key3"}
	values := map[string]any{"key1": "value1", "key2": "value2", "key3": "value3"}
	expectNoGetMultiple(t)

	assert.Equal(t, values, getMultiple(t, s, keys...))
}

// StateTest_testGetMultiplePartiallyFilledStaticCache ports:
//
//	public function testGetMultiplePartiallyFilledStaticCache(): void {
//	  $keys = ['key1', 'key2', 'key3'];
//	  $values = ['key1' => 'value1', 'key2' => 'value2', 'key3' => 'value3'];
//
//	  $this->keyValueStorage->expects($this->once())
//	    ->method('setMultiple')
//	    ->with($values + ['key4' => 'value4']);
//
//	  $this->state->setMultiple($values + ['key4' => 'value4']);
//
//	  $new_keys = array_merge($keys, ['key4']);
//	  $new_values = array_merge($values, ['key4' => 'value4']);
//
//	  $this->assertEquals($values, $this->state->getMultiple($keys));
//	  $this->assertEquals($new_values, $this->state->getMultiple($new_keys));
//	}
func StateTest_testGetMultiplePartiallyFilledStaticCache(t *testing.T) {
	keys := []string{"key1", "key2", "key3"}
	values := map[string]any{"key1": "value1", "key2": "value2", "key3": "value3"}
	withKey4 := maps.Clone(values)
	withKey4["key4"] = "value4"
	expectSetMultipleOnce(t, withKey4)
	setMultiple(t, st, withKey4)

	newKeys := append(slices.Clone(keys), "key4")
	newValues := withKey4

	assert.Equal(t, values, getMultiple(t, st, keys...))
	assert.Equal(t, newValues, getMultiple(t, st, newKeys...))
}

// StateTest_testSet ports:
//
//	public function testSet(): State {
//	  $this->keyValueStorage->expects($this->once())
//	    ->method('set')
//	    ->with('key', 'value');
//
//	  $this->state->set('key', 'value');
//	  return $this->state;
//	}
func StateTest_testSet(t *testing.T) any {
	assert.NoError(t, st.Set(context.Background(), "key", "value"))
	store := keyValueStorage
	t.Cleanup(func() {
		assert.Equal(t, [][2]any{{"key", "value"}}, store.sets, "set('key', 'value') called once")
	})
	return st
}

// StateTest_testSetBeforeGet ports:
//
//	#[Depends('testSet')]
//	public function testSetBeforeGet(State $state): void {
//	  $this->assertEquals('value', $state->get('key'));
//	}
func StateTest_testSetBeforeGet(t *testing.T, testSet any) {
	s := testSet.(*state.State)
	assert.Equal(t, any("value"), get(t, s, "key", nil))
}

// StateTest_testSetMultiple ports:
//
//	public function testSetMultiple(): State {
//	  $values = ['key1' => 'value1', 'key2' => 'value2', 'key3' => 'value3'];
//	  $this->keyValueStorage->expects($this->once())
//	    ->method('setMultiple')
//	    ->with($values);
//
//	  $this->state->setMultiple($values);
//	  return $this->state;
//	}
func StateTest_testSetMultiple(t *testing.T) any {
	values := map[string]any{"key1": "value1", "key2": "value2", "key3": "value3"}
	expectSetMultipleOnce(t, values)
	setMultiple(t, st, values)
	return st
}

// StateTest_testSetMultipleBeforeGetMultiple ports:
//
//	#[Depends('testSetMultiple')]
//	public function testSetMultipleBeforeGetMultiple(State $state): void {
//	  $this->assertEquals([
//	    'key1' => 'value1',
//	    'key2' => 'value2',
//	  ], $state->getMultiple(['key1', 'key2']));
//	}
func StateTest_testSetMultipleBeforeGetMultiple(t *testing.T, testSetMultiple any) {
	s := testSetMultiple.(*state.State)
	assert.Equal(t, map[string]any{
		"key1": "value1",
		"key2": "value2",
	}, getMultiple(t, s, "key1", "key2"))
}

// StateTest_testDelete ports:
//
//	#[Depends('testSetMultiple')]
//	public function testDelete(State $state): void {
//	  $state->delete('key1');
//
//	  $this->assertEquals(NULL, $state->get('key1'));
//	  $this->assertEquals(['key1' => NULL], $state->getMultiple(['key1']));
//
//	  $this->assertEquals('value2', $state->get('key2'));
//	  $this->assertEquals(['key2' => 'value2', 'key3' => 'value3'], $state->getMultiple(['key2', 'key3']));
//
//	  $state->deleteMultiple(['key2', 'key3']);
//	  $this->assertEquals(NULL, $state->get('key2'));
//	  $this->assertEquals(NULL, $state->get('key3'));
//	  $this->assertEquals(['key2' => NULL, 'key3' => NULL], $state->getMultiple(['key2', 'key3']));
//	}
func StateTest_testDelete(t *testing.T, testSetMultiple any) {
	s := testSetMultiple.(*state.State)
	ctx := context.Background()
	assert.NoError(t, s.Delete(ctx, "key1"))
	assert.Nil(t, get(t, s, "key1", nil))
	assert.Equal(t, map[string]any{"key1": nil}, getMultiple(t, s, "key1"))
	assert.Equal(t, any("value2"), get(t, s, "key2", nil))
	assert.Equal(t, map[string]any{"key2": "value2", "key3": "value3"}, getMultiple(t, s, "key2", "key3"))

	assert.NoError(t, s.DeleteMultiple(ctx, []string{"key2", "key3"}))
	assert.Nil(t, get(t, s, "key2", nil))
	assert.Nil(t, get(t, s, "key3", nil))
	assert.Equal(t, map[string]any{"key2": nil, "key3": nil}, getMultiple(t, s, "key2", "key3"))
}

// StateTest_testDeleteAfterGet ports:
//
//	public function testDeleteAfterGet(): void {
//	  $values = ['key' => 'value'];
//	  $this->keyValueStorage->expects($this->once())
//	    ->method('setMultiple')
//	    ->with($values);
//
//	  $this->state->setMultiple($values);
//
//	  $this->assertEquals('value', $this->state->get('key'));
//	  $this->state->delete('key');
//	  $this->assertEquals(NULL, $this->state->get('key'));
//	}
func StateTest_testDeleteAfterGet(t *testing.T) {
	values := map[string]any{"key": "value"}
	expectSetMultipleOnce(t, values)
	setMultiple(t, st, values)

	assert.Equal(t, any("value"), get(t, st, "key", nil))
	assert.NoError(t, st.Delete(context.Background(), "key"))
	assert.Nil(t, get(t, st, "key", nil))
}

// StateTest_testDeleteMultiple ports:
//
//	public function testDeleteMultiple(): void {
//	  $values = ['key1' => 'value1', 'key2' => 'value2'];
//	  $this->keyValueStorage->expects($this->once())
//	    ->method('setMultiple')
//	    ->with($values);
//
//	  $this->state->setMultiple($values);
//
//	  $this->state->deleteMultiple(['key1', 'key2']);
//
//	  $this->assertEquals(['key1' => NULL, 'key2' => NULL], $this->state->getMultiple(['key1', 'key2']));
//	}
func StateTest_testDeleteMultiple(t *testing.T) {
	values := map[string]any{"key1": "value1", "key2": "value2"}
	expectSetMultipleOnce(t, values)
	setMultiple(t, st, values)

	assert.NoError(t, st.DeleteMultiple(context.Background(), []string{"key1", "key2"}))
	assert.Equal(t, map[string]any{"key1": nil, "key2": nil}, getMultiple(t, st, "key1", "key2"))
}

// StateTest_testResetCache ports:
//
//	#[Depends('testSet')]
//	public function testResetCache(State $state): void {
//	  $this->assertEquals('value', $state->get('key'));
//	  $this->state->resetCache();
//	  $this->assertEquals('value', $state->get('key'));
//
//	  $this->assertEquals(['key' => 'value'], $state->getMultiple(['key']));
//	  $this->state->resetCache();
//	  $this->assertEquals(['key' => 'value'], $state->getMultiple(['key']));
//	}
func StateTest_testResetCache(t *testing.T, testSet any) {
	// As in PHP, resetCache() is called on this test's fresh $this->state, not on the $state
	// testSet() returned.
	s := testSet.(*state.State)
	assert.Equal(t, any("value"), get(t, s, "key", nil))
	assert.NoError(t, st.ResetCache(context.Background()))
	assert.Equal(t, any("value"), get(t, s, "key", nil))
	assert.Equal(t, map[string]any{"key": "value"}, getMultiple(t, s, "key"))
	assert.NoError(t, st.ResetCache(context.Background()))
	assert.Equal(t, map[string]any{"key": "value"}, getMultiple(t, s, "key"))
}

// StateTest_testGetValuesSetDuringRequest ports:
//
//	public function testGetValuesSetDuringRequest(): void {
//	  // Confirm getValuesSetDuringRequest() returns the correct values for
//	  // new keys set in state by setMultiple() during the request.
//	  $values = ['key1' => 'value1', 'key2' => 'value2', 'key3' => 'value3'];
//	  $this->state->setMultiple($values);
//	  $this->assertSame(['value' => 'value1', 'original' => NULL], $this->state->getValuesSetDuringRequest('key1'));
//	  $this->assertSame(['value' => 'value2', 'original' => NULL], $this->state->getValuesSetDuringRequest('key2'));
//	  $this->assertSame(['value' => 'value3', 'original' => NULL], $this->state->getValuesSetDuringRequest('key3'));
//	  // Confirm that getValuesSetDuringRequest() returns NULL for key not set in
//	  // state during the request.
//	  $this->assertNull($this->state->getValuesSetDuringRequest('key4'));
//
//	  // Confirm that getValuesSetDuringRequest() returns the correct values for
//	  // new keys set in state by setMultiple() during the request and that
//	  // values for keys previously set during the request are not overwritten.
//	  $nonOverwritingValues = ['key4' => 'value4', 'key5' => 'value5', 'key6' => 'value6'];
//	  $this->state->setMultiple($nonOverwritingValues);
//	  $this->assertSame(['value' => 'value1', 'original' => NULL], $this->state->getValuesSetDuringRequest('key1'));
//	  $this->assertSame(['value' => 'value2', 'original' => NULL], $this->state->getValuesSetDuringRequest('key2'));
//	  $this->assertSame(['value' => 'value3', 'original' => NULL], $this->state->getValuesSetDuringRequest('key3'));
//	  $this->assertSame(['value' => 'value4', 'original' => NULL], $this->state->getValuesSetDuringRequest('key4'));
//	  $this->assertSame(['value' => 'value5', 'original' => NULL], $this->state->getValuesSetDuringRequest('key5'));
//	  $this->assertSame(['value' => 'value6', 'original' => NULL], $this->state->getValuesSetDuringRequest('key6'));
//
//	  // Confirm getValuesSetDuringRequest() returns the correct new values for
//	  // keys set by setMultiple() again in state during the request.
//	  $overwritingValues = ['key5' => 'new-value-5', 'key6' => 'new-value-6'];
//	  $this->state->setMultiple($overwritingValues);
//	  $this->assertSame(['value' => 'new-value-5', 'original' => NULL], $this->state->getValuesSetDuringRequest('key5'));
//	  $this->assertSame(['value' => 'new-value-6', 'original' => NULL], $this->state->getValuesSetDuringRequest('key6'));
//
//	  // Confirm getValuesSetDuringRequest() returns the correct new value for
//	  // a key set in state by set() during the request.
//	  $this->state->set('key4', 'new-value-4');
//	  $this->assertSame(['value' => 'new-value-4', 'original' => NULL], $this->state->getValuesSetDuringRequest('key4'));
//	}
func StateTest_testGetValuesSetDuringRequest(t *testing.T) {
	// Confirm ValuesSetDuringRequest() returns the correct values for new keys set in state
	// by SetMultiple() during the request.
	values := map[string]any{"key1": "value1", "key2": "value2", "key3": "value3"}
	setMultiple(t, st, values)
	assert.Equal(t, &state.Change{Value: "value1", Original: nil}, st.ValuesSetDuringRequest("key1"))
	assert.Equal(t, &state.Change{Value: "value2", Original: nil}, st.ValuesSetDuringRequest("key2"))
	assert.Equal(t, &state.Change{Value: "value3", Original: nil}, st.ValuesSetDuringRequest("key3"))

	// Confirm that ValuesSetDuringRequest() returns nil for a key not set in state during
	// the request.
	assert.Nil(t, st.ValuesSetDuringRequest("key4"))

	// New keys set by SetMultiple(), without overwriting earlier ones.
	nonOverwritingValues := map[string]any{"key4": "value4", "key5": "value5", "key6": "value6"}
	setMultiple(t, st, nonOverwritingValues)
	assert.Equal(t, &state.Change{Value: "value1", Original: nil}, st.ValuesSetDuringRequest("key1"))
	assert.Equal(t, &state.Change{Value: "value2", Original: nil}, st.ValuesSetDuringRequest("key2"))
	assert.Equal(t, &state.Change{Value: "value3", Original: nil}, st.ValuesSetDuringRequest("key3"))
	assert.Equal(t, &state.Change{Value: "value4", Original: nil}, st.ValuesSetDuringRequest("key4"))
	assert.Equal(t, &state.Change{Value: "value5", Original: nil}, st.ValuesSetDuringRequest("key5"))
	assert.Equal(t, &state.Change{Value: "value6", Original: nil}, st.ValuesSetDuringRequest("key6"))

	// Keys set again by SetMultiple().
	overwritingValues := map[string]any{"key5": "new-value-5", "key6": "new-value-6"}
	setMultiple(t, st, overwritingValues)
	assert.Equal(t, &state.Change{Value: "new-value-5", Original: nil}, st.ValuesSetDuringRequest("key5"))
	assert.Equal(t, &state.Change{Value: "new-value-6", Original: nil}, st.ValuesSetDuringRequest("key6"))

	// A key set by Set().
	assert.NoError(t, st.Set(context.Background(), "key4", "new-value-4"))
	assert.Equal(t, &state.Change{Value: "new-value-4", Original: nil}, st.ValuesSetDuringRequest("key4"))
}

// StateTest_testExistingGetValuesSetDuringRequest ports:
//
//	public function testExistingGetValuesSetDuringRequest(): void {
//	  // Mock the state system in order to set "value" as the value for the key
//	  // "existing". This simulates this value already being set before the
//	  // request.
//	  $keyValueStorage = $this->getMockBuilder(KeyValueStoreInterface::class)->getMock();
//	  $keyValueStorage->expects($this->once())->method('get')->with('existing')->willReturn('value');
//	  $factory = $this->getMockBuilder(KeyValueFactoryInterface::class)->getMock();
//	  $factory->expects($this->once())
//	    ->method('get')
//	    ->with('state')
//	    ->willReturn($keyValueStorage);
//	  $lock = $this->getMockBuilder(LockBackendInterface::class)->getMock();
//	  $cache = $this->getMockBuilder(CacheBackendInterface::class)
//	    ->getMock();
//	  $state = new State($factory, $cache, $lock);
//	  // Confirm that the 'original' property returned by
//	  // getValuesSetDuringRequest() has the value set before the current request,
//	  // and that the 'value' property has the new value.
//	  $state->set('existing', 'new-value');
//	  $this->assertSame(['value' => 'new-value', 'original' => 'value'], $state->getValuesSetDuringRequest('existing'));
//	  // Confirm that setting the value again in the same request correctly
//	  // updates the 'value' property returned by getValuesSetDuringRequest(), but
//	  // the value for the 'original' property remains the same as what it was
//	  // set to before the request.
//	  $state->set('existing', 'newer-value');
//	  $this->assertSame(['value' => 'newer-value', 'original' => 'value'], $state->getValuesSetDuringRequest('existing'));
//	}
func StateTest_testExistingGetValuesSetDuringRequest(t *testing.T) {
	// The store already holds "value" for "existing", as if set before the request.
	store := &mockStore{values: map[string]any{"existing": "value"}}
	s := newState(t, store)

	// 'Original' is the value from before the request, 'Value' the new one.
	assert.NoError(t, s.Set(context.Background(), "existing", "new-value"))
	assert.Equal(t, &state.Change{Value: "new-value", Original: "value"}, s.ValuesSetDuringRequest("existing"))
	assert.Equal(t, []string{"existing"}, store.gets, "get('existing') called once")
}

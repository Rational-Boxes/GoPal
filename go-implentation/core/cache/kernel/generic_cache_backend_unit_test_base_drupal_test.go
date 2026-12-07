// Ported from Drupal 11.4.14 the base class GenericCacheBackendUnitTestBase (inherited by core/tests/Drupal/KernelTests/Core/Cache/DatabaseBackendTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// GenericCacheBackendUnitTestBase_setUp ports:
//
//	protected function setUp(): void {
//	  $this->cacheBackends = [];
//	  $this->defaultValue = $this->randomMachineName(10);
//
//	  parent::setUp();
//
//	  $this->setUpCacheBackend();
//	}
func GenericCacheBackendUnitTestBase_setUp(t *testing.T) {
	t.Helper()
	generic = &genericState{backends: map[string]backendOps{}}
	generic.defaultValue = testkit.RandomMachineName(t, 10)

	KernelTestBase_setUp(t)

	// setUpCacheBackend() is empty.
	t.Cleanup(func() { GenericCacheBackendUnitTestBase_tearDown(t) })
}

// GenericCacheBackendUnitTestBase_testDelete ports:
//
//	public function testDelete(): void {
//	  $backend = $this->getCacheBackend();
//
//	  $backend->set('test1', 7);
//	  $this->assertIsObject($backend->get('test1'));
//
//	  $backend->set('test2', 3);
//	  $this->assertIsObject($backend->get('test2'));
//
//	  $backend->delete('test1');
//	  $this->assertFalse($backend->get('test1'), "Backend does not contain data for cache id test1 after deletion.");
//
//	  $this->assertIsObject($backend->get('test2'));
//
//	  $backend->delete('test2');
//	  $this->assertFalse($backend->get('test2'), "Backend does not contain data for cache id test2 after deletion.");
//
//	  $long_cid = str_repeat('a', 300);
//	  $backend->set($long_cid, 'test');
//	  $backend->delete($long_cid);
//	  $this->assertFalse($backend->get($long_cid), "Backend does not contain data for long cache id after deletion.");
//	}
func GenericCacheBackendUnitTestBase_testDelete(t *testing.T) {
	backend := getCacheBackend(t)

	backend.set("test1", int64(7))
	assert.True(t, backend.get("test1") != nil, "assertIsObject")

	backend.set("test2", int64(3))
	assert.True(t, backend.get("test2") != nil, "assertIsObject")

	backend.delete("test1")
	assert.Nil(t, backend.get("test1"), "Backend does not contain data for cache id test1 after deletion.")

	assert.True(t, backend.get("test2") != nil, "assertIsObject")

	backend.delete("test2")
	assert.Nil(t, backend.get("test2"), "Backend does not contain data for cache id test2 after deletion.")

	longCid := strings.Repeat("a", 300)
	backend.set(longCid, "test")
	backend.delete(longCid)
	assert.Nil(t, backend.get(longCid), "Backend does not contain data for long cache id after deletion.")
}

// GenericCacheBackendUnitTestBase_testValueTypeIsKept ports:
//
//	public function testValueTypeIsKept(): void {
//	  $backend = $this->getCacheBackend();
//
//	  $variables = [
//	    'test1' => 1,
//	    'test2' => '0',
//	    'test3' => '',
//	    'test4' => 12.64,
//	    'test5' => FALSE,
//	    'test6' => [1, 2, 3],
//	  ];
//
//	  // Create cache entries.
//	  foreach ($variables as $cid => $data) {
//	    $backend->set($cid, $data);
//	  }
//
//	  // Retrieve and test cache objects.
//	  foreach ($variables as $cid => $value) {
//	    $object = $backend->get($cid);
//	    $this->assertIsObject($object, sprintf("Backend returned an object for cache id %s.", $cid));
//	    $this->assertSame($value, $object->data, sprintf("Data of cached id %s kept is identical in type and value", $cid));
//	  }
//	}
func GenericCacheBackendUnitTestBase_testValueTypeIsKept(t *testing.T) {
	backend := getCacheBackend(t)

	variables := []struct {
		cid  string
		data any
	}{
		{"test1", int64(1)},
		{"test2", "0"},
		{"test3", ""},
		{"test4", 12.64},
		{"test5", false},
		{"test6", phparray.List(int64(1), int64(2), int64(3))},
	}

	// Create cache entries.
	for _, v := range variables {
		backend.set(v.cid, v.data)
	}

	// Retrieve and test cache objects.
	for _, v := range variables {
		object := backend.get(v.cid)
		assert.True(t, object != nil, "Backend returned an object for cache id "+v.cid+".")
		assert.Same(t, v.data, data(object), "Data of cached id "+v.cid+" kept is identical in type and value")
	}
}

// GenericCacheBackendUnitTestBase_testGetMultiple ports:
//
//	public function testGetMultiple(): void {
//	  $backend = $this->getCacheBackend();
//
//	  // Set numerous testing keys.
//	  $long_cid = str_repeat('a', 300);
//	  $backend->set('test1', 1);
//	  $backend->set('test2', 3);
//	  $backend->set('test3', 5);
//	  $backend->set('test4', 7);
//	  $backend->set('test5', 11);
//	  $backend->set('test6', 13);
//	  $backend->set('test7', 17);
//	  $backend->set($long_cid, 300);
//
//	  // Mismatch order for harder testing.
//	  $reference = [
//	    'test3',
//	    'test7',
//	    // Cid does not exist.
//	    'test21',
//	    'test6',
//	    // Cid does not exist until added before second getMultiple().
//	    'test19',
//	    'test2',
//	  ];
//
//	  $cids = $reference;
//	  $ret = $backend->getMultiple($cids);
//	  // Test return - ensure it contains existing cache ids.
//	  $this->assertArrayHasKey('test2', $ret, "Existing cache id test2 is set.");
//	  $this->assertArrayHasKey('test3', $ret, "Existing cache id test3 is set.");
//	  $this->assertArrayHasKey('test6', $ret, "Existing cache id test6 is set.");
//	  $this->assertArrayHasKey('test7', $ret, "Existing cache id test7 is set.");
//	  // Test return - ensure that objects has expected properties.
//	  $this->assertTrue($ret['test2']->valid, 'Item is marked as valid.');
//	  $this->assertGreaterThanOrEqual(\Drupal::time()->getRequestTime(), $ret['test2']->created);
//	  $this->assertLessThanOrEqual(round(microtime(TRUE), 3), $ret['test2']->created);
//	  $this->assertEquals(Cache::PERMANENT, $ret['test2']->expire, 'Expire time is correct.');
//	  // Test return - ensure it does not contain nonexistent cache ids.
//	  $this->assertFalse(isset($ret['test19']), "Nonexistent cache id test19 is not set.");
//	  $this->assertFalse(isset($ret['test21']), "Nonexistent cache id test21 is not set.");
//	  // Test values.
//	  $this->assertSame(3, $ret['test2']->data, "Existing cache id test2 has the correct value.");
//	  $this->assertSame(5, $ret['test3']->data, "Existing cache id test3 has the correct value.");
//	  $this->assertSame(13, $ret['test6']->data, "Existing cache id test6 has the correct value.");
//	  $this->assertSame(17, $ret['test7']->data, "Existing cache id test7 has the correct value.");
//	  // Test $cids array - ensure it contains cache id's that do not exist.
//	  $this->assertContains('test19', $cids, "Nonexistent cache id test19 is in cids array.");
//	  $this->assertContains('test21', $cids, "Nonexistent cache id test21 is in cids array.");
//	  // Test $cids array - ensure it does not contain cache id's that exist.
//	  $this->assertNotContains('test2', $cids, "Existing cache id test2 is not in cids array.");
//	  $this->assertNotContains('test3', $cids, "Existing cache id test3 is not in cids array.");
//	  $this->assertNotContains('test6', $cids, "Existing cache id test6 is not in cids array.");
//	  $this->assertNotContains('test7', $cids, "Existing cache id test7 is not in cids array.");
//
//	  // Test a second time after deleting and setting new keys which ensures that
//	  // if the backend uses statics it does not cause unexpected results.
//	  $backend->delete('test3');
//	  $backend->delete('test6');
//	  $backend->set('test19', 57);
//
//	  $cids = $reference;
//	  $ret = $backend->getMultiple($cids);
//	  // Test return - ensure it contains existing cache ids.
//	  $this->assertArrayHasKey('test2', $ret, "Existing cache id test2 is set");
//	  $this->assertArrayHasKey('test7', $ret, "Existing cache id test7 is set");
//	  $this->assertArrayHasKey('test19', $ret, "Added cache id test19 is set");
//	  // Test return - ensure it does not contain nonexistent cache ids.
//	  $this->assertFalse(isset($ret['test3']), "Deleted cache id test3 is not set");
//	  $this->assertFalse(isset($ret['test6']), "Deleted cache id test6 is not set");
//	  $this->assertFalse(isset($ret['test21']), "Nonexistent cache id test21 is not set");
//	  // Test values.
//	  $this->assertSame(3, $ret['test2']->data, "Existing cache id test2 has the correct value.");
//	  $this->assertSame(17, $ret['test7']->data, "Existing cache id test7 has the correct value.");
//	  $this->assertSame(57, $ret['test19']->data, "Added cache id test19 has the correct value.");
//	  // Test $cids array - ensure it contains cache id's that do not exist.
//	  $this->assertContains('test3', $cids, "Deleted cache id test3 is in cids array.");
//	  $this->assertContains('test6', $cids, "Deleted cache id test6 is in cids array.");
//	  $this->assertContains('test21', $cids, "Nonexistent cache id test21 is in cids array.");
//	  // Test $cids array - ensure it does not contain cache id's that exist.
//	  $this->assertNotContains('test2', $cids, "Existing cache id test2 is not in cids array.");
//	  $this->assertNotContains('test7', $cids, "Existing cache id test7 is not in cids array.");
//	  $this->assertNotContains('test19', $cids, "Added cache id test19 is not in cids array.");
//
//	  // Test with a long $cid and non-numeric array key.
//	  $cids = ['key:key' => $long_cid];
//	  $return = $backend->getMultiple($cids);
//	  $this->assertEquals(300, $return[$long_cid]->data);
//	  $this->assertEmpty($cids);
//	}
func GenericCacheBackendUnitTestBase_testGetMultiple(t *testing.T) {
	backend := getCacheBackend(t)

	// Set numerous testing keys.
	longCid := strings.Repeat("a", 300)
	backend.set("test1", int64(1))
	backend.set("test2", int64(3))
	backend.set("test3", int64(5))
	backend.set("test4", int64(7))
	backend.set("test5", int64(11))
	backend.set("test6", int64(13))
	backend.set("test7", int64(17))
	backend.set(longCid, int64(300))

	// Mismatch order for harder testing.
	reference := []string{
		"test3",
		"test7",
		// Cid does not exist.
		"test21",
		"test6",
		// Cid does not exist until added before second getMultiple().
		"test19",
		"test2",
	}

	cids := append([]string{}, reference...)
	ret := backend.getMultiple(&cids)
	// Test return - ensure it contains existing cache ids.
	for _, cid := range []string{"test2", "test3", "test6", "test7"} {
		assert.True(t, ret[cid] != nil, "Existing cache id "+cid+" is set.")
	}
	// Test return - ensure that objects has expected properties.
	assert.True(t, ret["test2"].Valid, "Item is marked as valid.")
	assert.True(t, ret["test2"].Created >= float64(kernel.RequestTime()), "assertGreaterThanOrEqual(request time, created)")
	assert.True(t, ret["test2"].Created <= microtime(), "assertLessThanOrEqual(microtime, created)")
	assert.Equal(t, int64(cache.Permanent), ret["test2"].Expire, "Expire time is correct.")
	// Test return - ensure it does not contain nonexistent cache ids.
	assert.True(t, ret["test19"] == nil, "Nonexistent cache id test19 is not set.")
	assert.True(t, ret["test21"] == nil, "Nonexistent cache id test21 is not set.")
	// Test values.
	assert.Same(t, int64(3), data(ret["test2"]), "Existing cache id test2 has the correct value.")
	assert.Same(t, int64(5), data(ret["test3"]), "Existing cache id test3 has the correct value.")
	assert.Same(t, int64(13), data(ret["test6"]), "Existing cache id test6 has the correct value.")
	assert.Same(t, int64(17), data(ret["test7"]), "Existing cache id test7 has the correct value.")
	// Test $cids array - ensure it contains cache id's that do not exist.
	assert.True(t, slicesContains(cids, "test19"), "Nonexistent cache id test19 is in cids array.")
	assert.True(t, slicesContains(cids, "test21"), "Nonexistent cache id test21 is in cids array.")
	// Test $cids array - ensure it does not contain cache id's that exist.
	for _, cid := range []string{"test2", "test3", "test6", "test7"} {
		assert.False(t, slicesContains(cids, cid), "Existing cache id "+cid+" is not in cids array.")
	}

	// Test a second time after deleting and setting new keys which ensures that if the
	// backend uses statics it does not cause unexpected results.
	backend.delete("test3")
	backend.delete("test6")
	backend.set("test19", int64(57))

	cids = append([]string{}, reference...)
	ret = backend.getMultiple(&cids)
	// Test return - ensure it contains existing cache ids.
	assert.True(t, ret["test2"] != nil, "Existing cache id test2 is set")
	assert.True(t, ret["test7"] != nil, "Existing cache id test7 is set")
	assert.True(t, ret["test19"] != nil, "Added cache id test19 is set")
	// Test return - ensure it does not contain nonexistent cache ids.
	assert.True(t, ret["test3"] == nil, "Deleted cache id test3 is not set")
	assert.True(t, ret["test6"] == nil, "Deleted cache id test6 is not set")
	assert.True(t, ret["test21"] == nil, "Nonexistent cache id test21 is not set")
	// Test values.
	assert.Same(t, int64(3), data(ret["test2"]), "Existing cache id test2 has the correct value.")
	assert.Same(t, int64(17), data(ret["test7"]), "Existing cache id test7 has the correct value.")
	assert.Same(t, int64(57), data(ret["test19"]), "Added cache id test19 has the correct value.")
	// Test $cids array - ensure it contains cache id's that do not exist.
	assert.True(t, slicesContains(cids, "test3"), "Deleted cache id test3 is in cids array.")
	assert.True(t, slicesContains(cids, "test6"), "Deleted cache id test6 is in cids array.")
	assert.True(t, slicesContains(cids, "test21"), "Nonexistent cache id test21 is in cids array.")
	// Test $cids array - ensure it does not contain cache id's that exist.
	for _, cid := range []string{"test2", "test7", "test19"} {
		assert.False(t, slicesContains(cids, cid), "Existing cache id "+cid+" is not in cids array.")
	}

	// Test with a long $cid and non-numeric array key.
	// adapt: $cids is a []string, so the 'key:key' array key has no Go counterpart.
	cids = []string{longCid}
	result := backend.getMultiple(&cids)
	assert.Equal(t, any(int64(300)), data(result[longCid]))
	assert.Len(t, 0, cids, "assertEmpty($cids)")
}

// GenericCacheBackendUnitTestBase_testSetMultiple ports:
//
//	public function testSetMultiple(): void {
//	  $backend = $this->getCacheBackend();
//
//	  $future_expiration = \Drupal::time()->getRequestTime() + 100;
//
//	  // Set multiple testing keys.
//	  $backend->set('cid_1', 'Some other value');
//	  $items = [
//	    'cid_1' => ['data' => 1],
//	    'cid_2' => ['data' => 2],
//	    'cid_3' => ['data' => [1, 2]],
//	    'cid_4' => ['data' => 1, 'expire' => $future_expiration],
//	    'cid_5' => ['data' => 1, 'tags' => ['test:a', 'test:b']],
//	  ];
//	  $backend->setMultiple($items);
//	  $cids = array_keys($items);
//	  $cached = $backend->getMultiple($cids);
//
//	  $this->assertEquals($items['cid_1']['data'], $cached['cid_1']->data, 'Over-written cache item set correctly.');
//	  $this->assertTrue($cached['cid_1']->valid, 'Item is marked as valid.');
//	  $this->assertGreaterThanOrEqual(\Drupal::time()->getRequestTime(), $cached['cid_1']->created);
//	  $this->assertLessThanOrEqual(round(microtime(TRUE), 3), $cached['cid_1']->created);
//	  $this->assertEquals(CacheBackendInterface::CACHE_PERMANENT, $cached['cid_1']->expire, 'Cache expiration defaults to permanent.');
//
//	  $this->assertEquals($items['cid_2']['data'], $cached['cid_2']->data, 'New cache item set correctly.');
//	  $this->assertEquals(CacheBackendInterface::CACHE_PERMANENT, $cached['cid_2']->expire, 'Cache expiration defaults to permanent.');
//
//	  $this->assertEquals($items['cid_3']['data'], $cached['cid_3']->data, 'New cache item with serialized data set correctly.');
//	  $this->assertEquals(CacheBackendInterface::CACHE_PERMANENT, $cached['cid_3']->expire, 'Cache expiration defaults to permanent.');
//
//	  $this->assertEquals($items['cid_4']['data'], $cached['cid_4']->data, 'New cache item set correctly.');
//	  $this->assertEquals($future_expiration, $cached['cid_4']->expire, 'Cache expiration has been correctly set.');
//
//	  $this->assertEquals($items['cid_5']['data'], $cached['cid_5']->data, 'New cache item set correctly.');
//
//	  // Calling ::setMultiple() with invalid cache tags. This should fail an
//	  // assertion.
//	  try {
//	    $items = [
//	      'exception_test_1' => ['data' => 1, 'tags' => []],
//	      'exception_test_2' => ['data' => 2, 'tags' => ['valid']],
//	      'exception_test_3' => ['data' => 3, 'tags' => ['node' => [3, 5, 7]]],
//	    ];
//	    $backend->setMultiple($items);
//	    $this->fail('::setMultiple() was called with invalid cache tags, but runtime assertion did not fail.');
//	  }
//	  catch (\AssertionError) {
//	    // Do nothing; continue testing in extending classes.
//	  }
//	}
func GenericCacheBackendUnitTestBase_testSetMultiple(t *testing.T) {
	backend := getCacheBackend(t)

	futureExpiration := kernel.RequestTime() + 100

	// Set multiple testing keys.
	backend.set("cid_1", "Some other value")
	items := []cache.SetItem{
		{CID: "cid_1", Data: int64(1), Expire: cache.Permanent},
		{CID: "cid_2", Data: int64(2), Expire: cache.Permanent},
		{CID: "cid_3", Data: phparray.List(int64(1), int64(2)), Expire: cache.Permanent},
		{CID: "cid_4", Data: int64(1), Expire: futureExpiration},
		{CID: "cid_5", Data: int64(1), Expire: cache.Permanent, Tags: []string{"test:a", "test:b"}},
	}
	must(backend.SetMultiple(ctx, items))
	cids := []string{"cid_1", "cid_2", "cid_3", "cid_4", "cid_5"}
	cached := backend.getMultiple(&cids)

	assert.Equal(t, items[0].Data, data(cached["cid_1"]), "Over-written cache item set correctly.")
	assert.True(t, cached["cid_1"].Valid, "Item is marked as valid.")
	assert.True(t, cached["cid_1"].Created >= float64(kernel.RequestTime()), "assertGreaterThanOrEqual(request time, created)")
	assert.True(t, cached["cid_1"].Created <= microtime(), "assertLessThanOrEqual(microtime, created)")
	assert.Equal(t, int64(cache.Permanent), cached["cid_1"].Expire, "Cache expiration defaults to permanent.")

	assert.Equal(t, items[1].Data, data(cached["cid_2"]), "New cache item set correctly.")
	assert.Equal(t, int64(cache.Permanent), cached["cid_2"].Expire, "Cache expiration defaults to permanent.")

	assert.Same(t, items[2].Data, data(cached["cid_3"]), "New cache item with serialized data set correctly.")
	assert.Equal(t, int64(cache.Permanent), cached["cid_3"].Expire, "Cache expiration defaults to permanent.")

	assert.Equal(t, items[3].Data, data(cached["cid_4"]), "New cache item set correctly.")
	assert.Equal(t, futureExpiration, cached["cid_4"].Expire, "Cache expiration has been correctly set.")

	assert.Equal(t, items[4].Data, data(cached["cid_5"]), "New cache item set correctly.")

	// adapt: the closing ::setMultiple() call with invalid (non-string) cache tags, which
	// fails an assertion in PHP, cannot be written: SetItem.Tags is a []string.
}

// GenericCacheBackendUnitTestBase_testDeleteMultiple ports:
//
//	public function testDeleteMultiple(): void {
//	  $backend = $this->getCacheBackend();
//
//	  // Set numerous testing keys.
//	  $backend->set('test1', 1);
//	  $backend->set('test2', 3);
//	  $backend->set('test3', 5);
//	  $backend->set('test4', 7);
//	  $backend->set('test5', 11);
//	  $backend->set('test6', 13);
//	  $backend->set('test7', 17);
//
//	  $backend->delete('test1');
//	  // Nonexistent key should not cause an error.
//	  $backend->delete('test23');
//	  $backend->deleteMultiple([
//	    'test3',
//	    'test5',
//	    'test7',
//	    // Nonexistent key should not cause an error.
//	    'test19',
//	    // Nonexistent key should not cause an error.
//	    'test21',
//	  ]);
//
//	  // Test if expected keys have been deleted.
//	  $this->assertFalse($backend->get('test1'), "Cache id test1 deleted.");
//	  $this->assertFalse($backend->get('test3'), "Cache id test3 deleted.");
//	  $this->assertFalse($backend->get('test5'), "Cache id test5 deleted.");
//	  $this->assertFalse($backend->get('test7'), "Cache id test7 deleted.");
//
//	  // Test if expected keys exist.
//	  $this->assertNotFalse($backend->get('test2'), "Cache id test2 exists.");
//	  $this->assertNotFalse($backend->get('test4'), "Cache id test4 exists.");
//	  $this->assertNotFalse($backend->get('test6'), "Cache id test6 exists.");
//
//	  // Test if that expected keys do not exist.
//	  $this->assertFalse($backend->get('test19'), "Cache id test19 does not exist.");
//	  $this->assertFalse($backend->get('test21'), "Cache id test21 does not exist.");
//
//	  // Calling deleteMultiple() with an empty array should not cause an error.
//	  $this->assertNull($backend->deleteMultiple([]));
//	}
func GenericCacheBackendUnitTestBase_testDeleteMultiple(t *testing.T) {
	backend := getCacheBackend(t)

	// Set numerous testing keys.
	backend.set("test1", int64(1))
	backend.set("test2", int64(3))
	backend.set("test3", int64(5))
	backend.set("test4", int64(7))
	backend.set("test5", int64(11))
	backend.set("test6", int64(13))
	backend.set("test7", int64(17))

	backend.delete("test1")
	// Nonexistent key should not cause an error.
	backend.delete("test23")
	backend.deleteMultiple([]string{
		"test3",
		"test5",
		"test7",
		// Nonexistent key should not cause an error.
		"test19",
		// Nonexistent key should not cause an error.
		"test21",
	})

	// Test if expected keys have been deleted.
	assert.Nil(t, backend.get("test1"), "Cache id test1 deleted.")
	assert.Nil(t, backend.get("test3"), "Cache id test3 deleted.")
	assert.Nil(t, backend.get("test5"), "Cache id test5 deleted.")
	assert.Nil(t, backend.get("test7"), "Cache id test7 deleted.")

	// Test if expected keys exist.
	assert.True(t, backend.get("test2") != nil, "Cache id test2 exists.")
	assert.True(t, backend.get("test4") != nil, "Cache id test4 exists.")
	assert.True(t, backend.get("test6") != nil, "Cache id test6 exists.")

	// Test if that expected keys do not exist.
	assert.Nil(t, backend.get("test19"), "Cache id test19 does not exist.")
	assert.Nil(t, backend.get("test21"), "Cache id test21 does not exist.")

	// Calling deleteMultiple() with an empty array should not cause an error.
	assert.NoError(t, backend.DeleteMultiple(ctx, []string{}))
}

// GenericCacheBackendUnitTestBase_testDeleteAll ports:
//
//	public function testDeleteAll(): void {
//	  $backend_a = $this->getCacheBackend();
//	  $backend_b = $this->getCacheBackend('bootstrap');
//
//	  // Set both expiring and permanent keys.
//	  $backend_a->set('test1', 1, Cache::PERMANENT);
//	  $backend_a->set('test2', 3, time() + 1000);
//	  $backend_b->set('test3', 4, Cache::PERMANENT);
//
//	  $backend_a->deleteAll();
//
//	  $this->assertFalse($backend_a->get('test1'), 'First key has been deleted.');
//	  $this->assertFalse($backend_a->get('test2'), 'Second key has been deleted.');
//	  $this->assertNotEmpty($backend_b->get('test3'), 'Item in other bin is preserved.');
//	}
func GenericCacheBackendUnitTestBase_testDeleteAll(t *testing.T) {
	backendA := getCacheBackend(t)
	backendB := getCacheBackend(t, "bootstrap")

	// Set both expiring and permanent keys.
	backendA.set("test1", int64(1), int64(cache.Permanent))
	backendA.set("test2", int64(3), time.Now().Unix()+1000)
	backendB.set("test3", int64(4), int64(cache.Permanent))

	backendA.deleteAll()

	assert.Nil(t, backendA.get("test1"), "First key has been deleted.")
	assert.Nil(t, backendA.get("test2"), "Second key has been deleted.")
	assert.True(t, backendB.get("test3") != nil, "Item in other bin is preserved.")
}

// GenericCacheBackendUnitTestBase_testInvalidate ports:
//
//	public function testInvalidate(): void {
//	  $backend = $this->getCacheBackend();
//	  $backend->set('test1', 1);
//	  $backend->set('test2', 2);
//	  $backend->set('test3', 2);
//	  $backend->set('test4', 2);
//
//	  $reference = ['test1', 'test2', 'test3', 'test4'];
//
//	  $cids = $reference;
//	  $ret = $backend->getMultiple($cids);
//	  $this->assertCount(4, $ret, 'Four items returned.');
//
//	  $backend->invalidate('test1');
//	  $backend->invalidateMultiple(['test2', 'test3']);
//
//	  $cids = $reference;
//	  $ret = $backend->getMultiple($cids);
//	  $this->assertCount(1, $ret, 'Only one item element returned.');
//
//	  $cids = $reference;
//	  $ret = $backend->getMultiple($cids, TRUE);
//	  $this->assertCount(4, $ret, 'Four items returned.');
//
//	  // Calling invalidateMultiple() with an empty array should not cause an
//	  // error.
//	  $this->assertNull($backend->invalidateMultiple([]));
//	}
func GenericCacheBackendUnitTestBase_testInvalidate(t *testing.T) {
	backend := getCacheBackend(t)
	backend.set("test1", int64(1))
	backend.set("test2", int64(2))
	backend.set("test3", int64(2))
	backend.set("test4", int64(2))

	reference := []string{"test1", "test2", "test3", "test4"}

	cids := append([]string{}, reference...)
	ret := backend.getMultiple(&cids)
	assert.Equal(t, 4, len(ret), "Four items returned.")

	backend.invalidate("test1")
	backend.invalidateMultiple([]string{"test2", "test3"})

	cids = append([]string{}, reference...)
	ret = backend.getMultiple(&cids)
	assert.Equal(t, 1, len(ret), "Only one item element returned.")

	cids = append([]string{}, reference...)
	ret = backend.getMultiple(&cids, true)
	assert.Equal(t, 4, len(ret), "Four items returned.")

	// Calling invalidateMultiple() with an empty array should not cause an error.
	assert.NoError(t, backend.InvalidateMultiple(ctx, []string{}))
}

// GenericCacheBackendUnitTestBase_testInvalidateTags ports:
//
//	public function testInvalidateTags(): void {
//	  $backend = $this->getCacheBackend();
//
//	  // Create two cache entries with the same tag and tag value.
//	  $backend->set('test_cid_invalidate1', $this->defaultValue, Cache::PERMANENT, ['test_tag:2']);
//	  $backend->set('test_cid_invalidate2', $this->defaultValue, Cache::PERMANENT, ['test_tag:2']);
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate1')->data);
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate2')->data);
//
//	  // Invalidate test_tag of value 1. This should invalidate both entries.
//	  Cache::invalidateTags(['test_tag:2']);
//	  $this->assertFalse($backend->get('test_cid_invalidate1') || $backend->get('test_cid_invalidate2'), 'Two cache items invalidated after invalidating a cache tag.');
//	  // Verify that cache items have not been deleted after invalidation.
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate1', TRUE)->data);
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate2', TRUE)->data);
//
//	  // Create two cache entries with the same tag and an array tag value.
//	  $backend->set('test_cid_invalidate1', $this->defaultValue, Cache::PERMANENT, ['test_tag:1']);
//	  $backend->set('test_cid_invalidate2', $this->defaultValue, Cache::PERMANENT, ['test_tag:1']);
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate1')->data);
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate2')->data);
//
//	  // Invalidate test_tag of value 1. This should invalidate both entries.
//	  Cache::invalidateTags(['test_tag:1']);
//	  $this->assertFalse($backend->get('test_cid_invalidate1') || $backend->get('test_cid_invalidate2'), 'Two caches removed after invalidating a cache tag.');
//	  // Verify that cache items have not been deleted after invalidation.
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate1', TRUE)->data);
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate2', TRUE)->data);
//
//	  // Create three cache entries with a mix of tags and tag values.
//	  $backend->set('test_cid_invalidate1', $this->defaultValue, Cache::PERMANENT, ['test_tag:1']);
//	  $backend->set('test_cid_invalidate2', $this->defaultValue, Cache::PERMANENT, ['test_tag:2']);
//	  $backend->set('test_cid_invalidate3', $this->defaultValue, Cache::PERMANENT, ['test_tag_foo:3']);
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate1')->data);
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate2')->data);
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate3')->data);
//	  Cache::invalidateTags(['test_tag_foo:3']);
//	  // Verify that cache items not matching the tag were not invalidated.
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate1')->data);
//	  $this->assertSame($this->defaultValue, $backend->get('test_cid_invalidate2')->data);
//	  $this->assertFalse($backend->get('test_cid_invalidate3'), 'Cached item matching the tag was removed.');
//
//	  // Create cache entry in multiple bins. Two cache entries
//	  // (test_cid_invalidate1 and test_cid_invalidate2) still exist from previous
//	  // tests.
//	  $tags = ['test_tag:1', 'test_tag:2', 'test_tag:3'];
//	  $bins = ['path', 'bootstrap', 'page'];
//	  foreach ($bins as $bin) {
//	    $this->getCacheBackend($bin)->set('test', $this->defaultValue, Cache::PERMANENT, $tags);
//	    $this->assertNotEmpty($this->getCacheBackend($bin)->get('test'), 'Cache item was set in bin.');
//	  }
//
//	  Cache::invalidateTags(['test_tag:2']);
//
//	  // Test that the cache entry has been invalidated in multiple bins.
//	  foreach ($bins as $bin) {
//	    $this->assertFalse($this->getCacheBackend($bin)->get('test'), 'Tag invalidation affected item in bin.');
//	  }
//	  // Test that the cache entry with a matching tag has been invalidated.
//	  $this->assertFalse($this->getCacheBackend($bin)->get('test_cid_invalidate2'), 'Cache items matching tag were invalidated.');
//	  // Test that the cache entry with without a matching tag still exists.
//	  $this->assertNotEmpty($this->getCacheBackend($bin)->get('test_cid_invalidate1'), 'Cache items not matching tag were not invalidated.');
//	}
func GenericCacheBackendUnitTestBase_testInvalidateTags(t *testing.T) {
	backend := getCacheBackend(t)
	defaultValue := generic.defaultValue

	// Create two cache entries with the same tag and tag value.
	backend.set("test_cid_invalidate1", defaultValue, int64(cache.Permanent), []string{"test_tag:2"})
	backend.set("test_cid_invalidate2", defaultValue, int64(cache.Permanent), []string{"test_tag:2"})
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate1")))
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate2")))

	// Invalidate test_tag of value 1. This should invalidate both entries.
	invalidateTags([]string{"test_tag:2"})
	assert.False(t, backend.get("test_cid_invalidate1") != nil || backend.get("test_cid_invalidate2") != nil, "Two cache items invalidated after invalidating a cache tag.")
	// Verify that cache items have not been deleted after invalidation.
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate1", true)))
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate2", true)))

	// Create two cache entries with the same tag and an array tag value.
	backend.set("test_cid_invalidate1", defaultValue, int64(cache.Permanent), []string{"test_tag:1"})
	backend.set("test_cid_invalidate2", defaultValue, int64(cache.Permanent), []string{"test_tag:1"})
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate1")))
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate2")))

	// Invalidate test_tag of value 1. This should invalidate both entries.
	invalidateTags([]string{"test_tag:1"})
	assert.False(t, backend.get("test_cid_invalidate1") != nil || backend.get("test_cid_invalidate2") != nil, "Two caches removed after invalidating a cache tag.")
	// Verify that cache items have not been deleted after invalidation.
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate1", true)))
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate2", true)))

	// Create three cache entries with a mix of tags and tag values.
	backend.set("test_cid_invalidate1", defaultValue, int64(cache.Permanent), []string{"test_tag:1"})
	backend.set("test_cid_invalidate2", defaultValue, int64(cache.Permanent), []string{"test_tag:2"})
	backend.set("test_cid_invalidate3", defaultValue, int64(cache.Permanent), []string{"test_tag_foo:3"})
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate1")))
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate2")))
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate3")))
	invalidateTags([]string{"test_tag_foo:3"})
	// Verify that cache items not matching the tag were not invalidated.
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate1")))
	assert.Same(t, defaultValue, data(backend.get("test_cid_invalidate2")))
	assert.Nil(t, backend.get("test_cid_invalidate3"), "Cached item matching the tag was removed.")

	// Create cache entry in multiple bins. Two cache entries (test_cid_invalidate1 and
	// test_cid_invalidate2) still exist from previous tests.
	tags := []string{"test_tag:1", "test_tag:2", "test_tag:3"}
	bins := []string{"path", "bootstrap", "page"}
	for _, bin := range bins {
		getCacheBackend(t, bin).set("test", defaultValue, int64(cache.Permanent), tags)
		assert.True(t, getCacheBackend(t, bin).get("test") != nil, "Cache item was set in bin.")
	}

	invalidateTags([]string{"test_tag:2"})

	// Test that the cache entry has been invalidated in multiple bins.
	for _, bin := range bins {
		assert.Nil(t, getCacheBackend(t, bin).get("test"), "Tag invalidation affected item in bin.")
	}
	// Test that the cache entry with a matching tag has been invalidated. ($bin is the last
	// bin of the loop, 'page'.)
	bin := bins[len(bins)-1]
	assert.Nil(t, getCacheBackend(t, bin).get("test_cid_invalidate2"), "Cache items matching tag were invalidated.")
	// Test that the cache entry with without a matching tag still exists.
	assert.True(t, getCacheBackend(t, bin).get("test_cid_invalidate1") != nil, "Cache items not matching tag were not invalidated.")
}

// GenericCacheBackendUnitTestBase_testInvalidateAll ports:
//
//	#[IgnoreDeprecations]
//	public function testInvalidateAll(): void {
//	  $backend_a = $this->getCacheBackend();
//	  $backend_b = $this->getCacheBackend('bootstrap');
//
//	  // Set both expiring and permanent keys.
//	  $backend_a->set('test1', 1, Cache::PERMANENT);
//	  $backend_a->set('test2', 3, time() + 1000);
//	  $backend_b->set('test3', 4, Cache::PERMANENT);
//
//	  $this->expectUserDeprecationMessage('CacheBackendInterface::invalidateAll() is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Use CacheBackendInterface::deleteAll() or cache tag invalidation instead. See https://www.drupal.org/node/3500622');
//	  $backend_a->invalidateAll();
//
//	  $this->assertFalse($backend_a->get('test1'), 'First key has been invalidated.');
//	  $this->assertFalse($backend_a->get('test2'), 'Second key has been invalidated.');
//	  $this->assertNotEmpty($backend_b->get('test3'), 'Item in other bin is preserved.');
//	  $this->assertNotEmpty($backend_a->get('test1', TRUE), 'First key has not been deleted.');
//	  $this->assertNotEmpty($backend_a->get('test2', TRUE), 'Second key has not been deleted.');
//	}
func GenericCacheBackendUnitTestBase_testInvalidateAll(t *testing.T) {
	backendA := getCacheBackend(t)
	backendB := getCacheBackend(t, "bootstrap")

	// Set both expiring and permanent keys.
	backendA.set("test1", int64(1), int64(cache.Permanent))
	backendA.set("test2", int64(3), time.Now().Unix()+1000)
	backendB.set("test3", int64(4), int64(cache.Permanent))

	// adapt: Go has no user deprecation notices; InvalidateAll is documented as deprecated.
	backendA.invalidateAll()

	assert.Nil(t, backendA.get("test1"), "First key has been invalidated.")
	assert.Nil(t, backendA.get("test2"), "Second key has been invalidated.")
	assert.True(t, backendB.get("test3") != nil, "Item in other bin is preserved.")
	assert.True(t, backendA.get("test1", true) != nil, "First key has not been deleted.")
	assert.True(t, backendA.get("test2", true) != nil, "Second key has not been deleted.")
}

// GenericCacheBackendUnitTestBase_testRemoveBin ports:
//
//	public function testRemoveBin(): void {
//	  $backend_a = $this->getCacheBackend();
//	  $backend_b = $this->getCacheBackend('bootstrap');
//
//	  // Set both expiring and permanent keys.
//	  $backend_a->set('test1', 1, Cache::PERMANENT);
//	  $backend_a->set('test2', 3, time() + 1000);
//	  $backend_b->set('test3', 4, Cache::PERMANENT);
//
//	  $backend_a->removeBin();
//
//	  $this->assertFalse($backend_a->get('test1'), 'First key has been deleted.');
//	  $this->assertFalse($backend_a->get('test2', TRUE), 'Second key has been deleted.');
//	  $this->assertNotEmpty($backend_b->get('test3'), 'Item in other bin is preserved.');
//	}
func GenericCacheBackendUnitTestBase_testRemoveBin(t *testing.T) {
	backendA := getCacheBackend(t)
	backendB := getCacheBackend(t, "bootstrap")

	// Set both expiring and permanent keys.
	backendA.set("test1", int64(1), int64(cache.Permanent))
	backendA.set("test2", int64(3), time.Now().Unix()+1000)
	backendB.set("test3", int64(4), int64(cache.Permanent))

	backendA.removeBin()

	assert.Nil(t, backendA.get("test1"), "First key has been deleted.")
	assert.Nil(t, backendA.get("test2", true), "Second key has been deleted.")
	assert.True(t, backendB.get("test3") != nil, "Item in other bin is preserved.")
}

// GenericCacheBackendUnitTestBase_testSetGet ports:
//
//	public function testSetGet(): void {
//	  $backend = $this->getCacheBackend();
//
//	  $with_backslash = ['foo' => '\Drupal\foo\Bar'];
//	  $backend->set('test1', $with_backslash);
//	  $cached = $backend->get('test1');
//	  $this->assertIsObject($cached);
//	  $this->assertSame($with_backslash, $cached->data);
//	  $this->assertTrue($cached->valid, 'Item is marked as valid.');
//	  // We need to round because microtime may be rounded up in the backend.
//	  $this->assertGreaterThanOrEqual(\Drupal::time()->getRequestTime(), $cached->created);
//	  $this->assertLessThanOrEqual(round(microtime(TRUE), 3), $cached->created);
//	  $this->assertEquals(Cache::PERMANENT, $cached->expire, 'Expire time is correct.');
//
//	  $backend->set('test2', ['value' => 3], \Drupal::time()->getRequestTime() + 3);
//	  $cached = $backend->get('test2');
//	  $this->assertIsObject($cached);
//	  $this->assertSame(['value' => 3], $cached->data);
//	  $this->assertTrue($cached->valid, 'Item is marked as valid.');
//	  $this->assertGreaterThanOrEqual(\Drupal::time()->getRequestTime(), $cached->created);
//	  $this->assertLessThanOrEqual(round(microtime(TRUE), 3), $cached->created);
//	  $this->assertEquals(\Drupal::time()->getRequestTime() + 3, $cached->expire, 'Expire time is correct.');
//
//	  $backend->set('test3', 'foobar', \Drupal::time()->getRequestTime() - 3);
//	  $this->assertFalse($backend->get('test3'), 'Invalid item not returned.');
//	  $cached = $backend->get('test3', TRUE);
//	  $this->assertIsObject($cached);
//	  $this->assertFalse($cached->valid, 'Item is marked as valid.');
//	  $this->assertGreaterThanOrEqual(\Drupal::time()->getRequestTime(), $cached->created);
//	  $this->assertLessThanOrEqual(round(microtime(TRUE), 3), $cached->created);
//	  $this->assertEquals(\Drupal::time()->getRequestTime() - 3, $cached->expire, 'Expire time is correct.');
//
//	  $with_eof = ['foo' => "\nEOF\ndata"];
//	  $backend->set('test4', $with_eof);
//	  $cached = $backend->get('test4');
//	  $this->assertIsObject($cached);
//	  $this->assertSame($with_eof, $cached->data);
//	  $this->assertTrue($cached->valid, 'Item is marked as valid.');
//	  $this->assertGreaterThanOrEqual(\Drupal::time()->getRequestTime(), $cached->created);
//	  $this->assertLessThanOrEqual(round(microtime(TRUE), 3), $cached->created);
//	  $this->assertEquals(Cache::PERMANENT, $cached->expire, 'Expire time is correct.');
//
//	  $with_eof_and_semicolon = ['foo' => "\nEOF;\ndata"];
//	  $backend->set('test5', $with_eof_and_semicolon);
//	  $cached = $backend->get('test5');
//	  $this->assertIsObject($cached);
//	  $this->assertSame($with_eof_and_semicolon, $cached->data);
//	  $this->assertTrue($cached->valid, 'Item is marked as valid.');
//	  $this->assertGreaterThanOrEqual(\Drupal::time()->getRequestTime(), $cached->created);
//	  $this->assertLessThanOrEqual(round(microtime(TRUE), 3), $cached->created);
//	  $this->assertEquals(Cache::PERMANENT, $cached->expire, 'Expire time is correct.');
//
//	  $with_variable = ['foo' => '$bar'];
//	  $backend->set('test6', $with_variable);
//	  $cached = $backend->get('test6');
//	  $this->assertIsObject($cached);
//	  $this->assertSame($with_variable, $cached->data);
//
//	  // Make sure that a cached object is not affected by changing the original.
//	  $data = new \stdClass();
//	  $data->value = 1;
//	  $data->obj = new \stdClass();
//	  $data->obj->value = 2;
//	  $backend->set('test7', $data);
//	  $expected_data = clone $data;
//	  // Add a property to the original. It should not appear in the cached data.
//	  $data->this_should_not_be_in_the_cache = TRUE;
//	  $cached = $backend->get('test7');
//	  $this->assertIsObject($cached);
//	  if ($this->testObjectProperties) {
//	    $this->assertEquals($expected_data, $cached->data);
//	    $this->assertFalse(isset($cached->data->this_should_not_be_in_the_cache));
//
//	    // Add a property to the cache data. It should not appear when we fetch
//	    // the data from cache again.
//	    $cached->data->this_should_not_be_in_the_cache = TRUE;
//	    $fresh_cached = $backend->get('test7');
//	    $this->assertFalse(isset($fresh_cached->data->this_should_not_be_in_the_cache));
//	  }
//	  else {
//	    $this->assertSame($data, $cached->data);
//	  }
//
//	  // Check with a long key.
//	  $cid = str_repeat('a', 300);
//	  $backend->set($cid, 'test');
//	  $this->assertEquals('test', $backend->get($cid)->data);
//
//	  // Check that the cache key is case sensitive.
//	  $backend->set('TEST8', 'value');
//	  $this->assertEquals('value', $backend->get('TEST8')->data);
//	  $this->assertFalse($backend->get('test8'));
//
//	  // Test a cid with and without a trailing space is treated as two different
//	  // IDs.
//	  $cid_nospace = 'trailing-space-test';
//	  $backend->set($cid_nospace, $cid_nospace);
//	  $this->assertSame($cid_nospace, $backend->get($cid_nospace)->data);
//	  $this->assertFalse($backend->get($cid_nospace . ' '));
//
//	  // Calling ::set() with invalid cache tags. This should fail an assertion.
//	  try {
//	    $backend->set('assertion_test', 'value', Cache::PERMANENT, ['node' => [3, 5, 7]]);
//	    $this->fail('::set() was called with invalid cache tags, but runtime assertion did not fail.');
//	  }
//	  catch (\AssertionError) {
//	    // Do nothing; continue testing in extending classes.
//	  }
//	}
func GenericCacheBackendUnitTestBase_testSetGet(t *testing.T) {
	backend := getCacheBackend(t)
	requestTime := float64(kernel.RequestTime())

	withBackslash := phparray.Of("foo", `\Drupal\foo\Bar`)
	backend.set("test1", withBackslash)
	cached := backend.get("test1")
	assert.True(t, cached != nil, "assertIsObject")
	assert.Same(t, withBackslash, data(cached))
	assert.True(t, cached.Valid, "Item is marked as valid.")
	// We need to round because microtime may be rounded up in the backend.
	assert.True(t, cached.Created >= requestTime, "assertGreaterThanOrEqual(request time, created)")
	assert.True(t, cached.Created <= microtime(), "assertLessThanOrEqual(microtime, created)")
	assert.Equal(t, int64(cache.Permanent), cached.Expire, "Expire time is correct.")

	backend.set("test2", phparray.Of("value", int64(3)), kernel.RequestTime()+3)
	cached = backend.get("test2")
	assert.True(t, cached != nil, "assertIsObject")
	assert.Same(t, phparray.Of("value", int64(3)), data(cached))
	assert.True(t, cached.Valid, "Item is marked as valid.")
	assert.True(t, cached.Created >= requestTime, "assertGreaterThanOrEqual(request time, created)")
	assert.True(t, cached.Created <= microtime(), "assertLessThanOrEqual(microtime, created)")
	assert.Equal(t, kernel.RequestTime()+3, cached.Expire, "Expire time is correct.")

	backend.set("test3", "foobar", kernel.RequestTime()-3)
	assert.Nil(t, backend.get("test3"), "Invalid item not returned.")
	cached = backend.get("test3", true)
	assert.True(t, cached != nil, "assertIsObject")
	assert.False(t, cached.Valid, "Item is marked as valid.")
	assert.True(t, cached.Created >= requestTime, "assertGreaterThanOrEqual(request time, created)")
	assert.True(t, cached.Created <= microtime(), "assertLessThanOrEqual(microtime, created)")
	assert.Equal(t, kernel.RequestTime()-3, cached.Expire, "Expire time is correct.")

	withEOF := phparray.Of("foo", "\nEOF\ndata")
	backend.set("test4", withEOF)
	cached = backend.get("test4")
	assert.True(t, cached != nil, "assertIsObject")
	assert.Same(t, withEOF, data(cached))
	assert.True(t, cached.Valid, "Item is marked as valid.")
	assert.True(t, cached.Created >= requestTime, "assertGreaterThanOrEqual(request time, created)")
	assert.True(t, cached.Created <= microtime(), "assertLessThanOrEqual(microtime, created)")
	assert.Equal(t, int64(cache.Permanent), cached.Expire, "Expire time is correct.")

	withEOFAndSemicolon := phparray.Of("foo", "\nEOF;\ndata")
	backend.set("test5", withEOFAndSemicolon)
	cached = backend.get("test5")
	assert.True(t, cached != nil, "assertIsObject")
	assert.Same(t, withEOFAndSemicolon, data(cached))
	assert.True(t, cached.Valid, "Item is marked as valid.")
	assert.True(t, cached.Created >= requestTime, "assertGreaterThanOrEqual(request time, created)")
	assert.True(t, cached.Created <= microtime(), "assertLessThanOrEqual(microtime, created)")
	assert.Equal(t, int64(cache.Permanent), cached.Expire, "Expire time is correct.")

	withVariable := phparray.Of("foo", "$bar")
	backend.set("test6", withVariable)
	cached = backend.get("test6")
	assert.True(t, cached != nil, "assertIsObject")
	assert.Same(t, withVariable, data(cached))

	// Make sure that a cached object is not affected by changing the original.
	// adapt: a stdClass is a map[string]any (its public properties); PHP objects are
	// handles, as Go maps are.
	obj := map[string]any{"value": int64(2)}
	value := map[string]any{"value": int64(1), "obj": obj}
	backend.set("test7", value)
	expectedData := map[string]any{"value": int64(1), "obj": map[string]any{"value": int64(2)}}
	// Add a property to the original. It should not appear in the cached data.
	value["this_should_not_be_in_the_cache"] = true
	cached = backend.get("test7")
	assert.True(t, cached != nil, "assertIsObject")
	if testObjectProperties(t) {
		assert.Equal(t, any(expectedData), data(cached))
		_, isset := data(cached).(map[string]any)["this_should_not_be_in_the_cache"]
		assert.False(t, isset)

		// Add a property to the cache data. It should not appear when we fetch the data
		// from cache again.
		data(cached).(map[string]any)["this_should_not_be_in_the_cache"] = true
		freshCached := backend.get("test7")
		_, isset = data(freshCached).(map[string]any)["this_should_not_be_in_the_cache"]
		assert.False(t, isset)
	} else {
		assert.Same(t, any(value), data(cached))
	}

	// Check with a long key.
	cid := strings.Repeat("a", 300)
	backend.set(cid, "test")
	assert.Equal(t, any("test"), data(backend.get(cid)))

	// Check that the cache key is case sensitive.
	backend.set("TEST8", "value")
	assert.Equal(t, any("value"), data(backend.get("TEST8")))
	assert.Nil(t, backend.get("test8"))

	// Test a cid with and without a trailing space is treated as two different IDs.
	cidNospace := "trailing-space-test"
	backend.set(cidNospace, cidNospace)
	assert.Same(t, cidNospace, data(backend.get(cidNospace)))
	assert.Nil(t, backend.get(cidNospace+" "))

	// adapt: the closing ::set() call with invalid (non-string) cache tags, which fails an
	// assertion in PHP, cannot be written: tags are a []string.
}

// genericState is the state of a GenericCacheBackendUnitTestBase test: $cacheBackends,
// $testBin and $defaultValue.
type genericState struct {
	backends     map[string]backendOps
	testBin      string
	defaultValue string
}

var generic *genericState

// GenericCacheBackendUnitTestBase_tearDown ports:
//
//	protected function tearDown(): void {
//	  foreach ($this->cacheBackends as $bin => $cache_backend) {
//	    $this->cacheBackends[$bin]->deleteAll();
//	  }
//	  unset($this->cacheBackends);
//
//	  $this->tearDownCacheBackend();
//
//	  parent::tearDown();
//	}
func GenericCacheBackendUnitTestBase_tearDown(t *testing.T) {
	for _, b := range generic.backends {
		// The database of the test may already be gone with the bin table; errors do not
		// matter here.
		_ = b.DeleteAll(ctx)
	}
	generic.backends = nil
}

// getTestBin is getTestBin(): 'page' unless set.
func getTestBin() string {
	if generic.testBin == "" {
		generic.testBin = "page"
	}
	return generic.testBin
}

// getCacheBackend is getCacheBackend($bin): one backend per bin, emptied when created.
func getCacheBackend(t *testing.T, bin ...string) backendOps {
	t.Helper()
	name := getTestBin()
	if len(bin) > 0 {
		name = bin[0]
	}
	if b, ok := generic.backends[name]; ok {
		return b
	}
	b := backendOps{createCacheBackend(t, name)}
	generic.backends[name] = b
	// Ensure the backend is empty.
	b.deleteAll()
	return b
}

// createCacheBackend is the abstract createCacheBackend($bin) of the concrete class.
func createCacheBackend(t *testing.T, bin string) cache.Backend {
	switch testkit.Class(t) {
	case "DatabaseBackendTest":
		return DatabaseBackendTest_createCacheBackend(bin)
	case "BackendChainTest":
		return BackendChainTest_createCacheBackend(bin)
	case "ChainedFastBackendTest":
		return ChainedFastBackendTest_createCacheBackend(bin)
	case "MemoryBackendTest":
		return MemoryBackendTest_createCacheBackend(bin)
	case "MemoryCacheGenericTest":
		return MemoryCacheGenericTest_createCacheBackend(bin)
	case "LruCacheGenericTest":
		return LruCacheGenericTest_createCacheBackend(bin)
	}
	t.Fatalf("no createCacheBackend() for %s", testkit.Class(t))
	return nil
}

// testObjectProperties is the class's $testObjectProperties (TRUE by default).
func testObjectProperties(t *testing.T) bool {
	switch testkit.Class(t) {
	case "MemoryCacheGenericTest", "LruCacheGenericTest":
		return false
	}
	return true
}

func slicesContains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

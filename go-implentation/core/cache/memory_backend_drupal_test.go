// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/MemoryBackendTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// fixedRequestTime is the mocked TimeInterface: getRequestTime() returns a constant.
type fixedRequestTime int64

func (f fixedRequestTime) RequestTime() int64 { return int64(f) }

// MemoryBackendTest_testGarbageCollection ports:
//
//	public function testGarbageCollection(): void {
//	  $time = $this->createMock(TimeInterface::class);
//	  $time->expects($this->any())
//	    ->method('getRequestTime')
//	    ->willReturn(100);
//	  $backend = new MemoryBackend($time);
//
//	  // Set a cache item that is expired.
//	  $backend->set('foo', 0, 10);
//	  // Set a cache item that is not expired.
//	  $backend->set('bar', 1, 200);
//	  // Set a permanent cache item.
//	  $backend->set('baz', 2, Cache::PERMANENT);
//
//	  // Verify that the cache entries were set.
//	  $this->assertInstanceOf(\stdClass::class, $backend->get('foo', TRUE));
//	  $this->assertInstanceOf(\stdClass::class, $backend->get('bar', TRUE));
//	  $this->assertInstanceOf(\stdClass::class, $backend->get('baz', TRUE));
//
//	  $backend->garbageCollection();
//
//	  // Verify that the cache entries were cleared or retained correctly.
//	  $this->assertFalse($backend->get('foo', TRUE));
//	  $this->assertInstanceOf(\stdClass::class, $backend->get('bar', TRUE));
//	  $this->assertInstanceOf(\stdClass::class, $backend->get('baz', TRUE));
//	}
func MemoryBackendTest_testGarbageCollection(t *testing.T) {
	ctx := context.Background()
	backend := cache.NewMemoryBackend(fixedRequestTime(100))
	get := func(cid string) *cache.Item {
		t.Helper()
		it, err := backend.Get(ctx, cid, true)
		assert.NoError(t, err)
		return it
	}

	// Set a cache item that is expired.
	assert.NoError(t, backend.Set(ctx, "foo", 0, 10, nil))
	// Set a cache item that is not expired.
	assert.NoError(t, backend.Set(ctx, "bar", 1, 200, nil))
	// Set a permanent cache item.
	assert.NoError(t, backend.Set(ctx, "baz", 2, cache.Permanent, nil))

	// Verify that the cache entries were set.
	assert.True(t, get("foo") != nil, "assertInstanceOf(stdClass, foo)")
	assert.True(t, get("bar") != nil, "assertInstanceOf(stdClass, bar)")
	assert.True(t, get("baz") != nil, "assertInstanceOf(stdClass, baz)")

	assert.NoError(t, backend.GarbageCollection(ctx))

	// Verify that the cache entries were cleared or retained correctly.
	assert.True(t, get("foo") == nil, "assertFalse(foo)")
	assert.True(t, get("bar") != nil, "assertInstanceOf(stdClass, bar)")
	assert.True(t, get("baz") != nil, "assertInstanceOf(stdClass, baz)")
}

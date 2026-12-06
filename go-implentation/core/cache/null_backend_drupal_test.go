// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/NullBackendTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cache_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// NullBackendTest_testNullBackend ports:
//
//	public function testNullBackend(): void {
//	  $null_cache = new NullBackend('test');
//
//	  $key = $this->randomMachineName();
//	  $value = $this->randomMachineName();
//
//	  $null_cache->set($key, $value);
//	  $this->assertFalse($null_cache->get($key));
//	}
func NullBackendTest_testNullBackend(t *testing.T) {
	ctx := context.Background()
	nullCache := cache.NewNullBackend("test")
	key := testkit.RandomMachineName(t, 8)
	value := testkit.RandomMachineName(t, 8)

	assert.NoError(t, nullCache.Set(ctx, key, value, cache.Permanent, nil))
	it, err := nullCache.Get(ctx, key, false)
	assert.NoError(t, err)
	assert.True(t, it == nil, "assertFalse($null_cache->get($key))")
}

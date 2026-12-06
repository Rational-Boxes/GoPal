// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/CachedStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// listAllStorage is the mocked StorageInterface: listAll() returns response and counts calls.
type listAllStorage struct {
	config.NullStorage
	response []string
	prefixes []string
}

func (s *listAllStorage) ListAll(_ context.Context, prefix string) ([]string, error) {
	s.prefixes = append(s.prefixes, prefix)
	return s.response, nil
}

// CachedStorageTest_testListAllStaticCache ports:
//
//	public function testListAllStaticCache(): void {
//	  $prefix = __FUNCTION__;
//	  $storage = $this->createMock('Drupal\Core\Config\StorageInterface');
//
//	  $response = ["$prefix." . $this->randomMachineName(), "$prefix." . $this->randomMachineName()];
//	  $storage->expects($this->once())
//	    ->method('listAll')
//	    ->with($prefix)
//	    ->willReturn($response);
//
//	  $cache = new NullBackend(__FUNCTION__);
//
//	  $cachedStorage = new CachedStorage($storage, $cache);
//	  $this->assertEquals($response, $cachedStorage->listAll($prefix));
//	  $this->assertEquals($response, $cachedStorage->listAll($prefix));
//	}
func CachedStorageTest_testListAllStaticCache(t *testing.T) {
	prefix := "testListAllStaticCache"
	response := []string{prefix + "." + testkit.RandomMachineName(t, 8), prefix + "." + testkit.RandomMachineName(t, 8)}
	storage := &listAllStorage{response: response}

	cachedStorage := config.NewCachedStorage(storage, cache.NewNullBackend("testListAllStaticCache"))
	got, err := cachedStorage.ListAll(context.Background(), prefix)
	assert.NoError(t, err)
	assert.Equal(t, response, got)
	got, err = cachedStorage.ListAll(context.Background(), prefix)
	assert.NoError(t, err)
	assert.Equal(t, response, got)
	assert.Equal(t, []string{prefix}, storage.prefixes, "listAll($prefix) called once")
}

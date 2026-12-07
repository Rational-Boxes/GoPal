// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Config/Storage/CachedStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package storage_test

import (
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
)

// CachedStorageTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  // Create a directory.
//	  $dir = PublicStream::basePath() . '/config';
//	  $this->fileStorage = new FileStorage($dir);
//	  $this->storage = new CachedStorage($this->fileStorage, \Drupal::service('cache.config'));
//	  $this->cache = \Drupal::service('cache_factory')->get('config');
//	}
func CachedStorageTest_setUp(t *testing.T) {
	// adapt: PublicStream::basePath() is a temporary directory; cache.config and
	// cache_factory->get('config') are one memory backend.
	dir := filepath.Join(t.TempDir(), "config")
	fileStorage := config.NewFileStorage(dir, config.DefaultCollection)
	cacheBackend := cache.NewMemoryBackend(&datetime.Time{})
	storage = config.NewCachedStorage(fileStorage, cacheBackend)
	invalidStorage = nil
	readRaw = func(t *testing.T, name string) any {
		t.Helper()
		item, err := cacheBackend.Get(t.Context(), name, false)
		if err != nil {
			t.Fatal(err)
		}
		// Cache misses fall through to the underlying storage.
		if item != nil {
			return item.Data
		}
		return read(t, fileStorage, name)
	}
}

// CachedStorageTest_testInvalidStorage ports:
//
//	public function testInvalidStorage(): void {
//	  $this->markTestSkipped('No-op as this test does not make sense');
//	}
func CachedStorageTest_testInvalidStorage(t *testing.T) {
	t.Skip("markTestSkipped(): No-op as this test does not make sense")
}

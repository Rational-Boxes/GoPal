// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Config/Storage/ManagedStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package storage_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
)

// ManagedStorageTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->storage = new ManagedStorage($this);
//	}
func ManagedStorageTest_setUp(t *testing.T) {
	storage = config.NewManagedStorage(managedStorageTest{})
	invalidStorage = nil
	readRaw = storageRead
}

// ManagedStorageTest_testInvalidStorage ports:
//
//	public function testInvalidStorage(): void {
//	  $this->markTestSkipped('ManagedStorage cannot be invalid.');
//	}
func ManagedStorageTest_testInvalidStorage(t *testing.T) {
	t.Skip("markTestSkipped(): ManagedStorage cannot be invalid.")
}

// managedStorageTest is the test class as StorageManagerInterface: getStorage() returns a
// new storage every time, to make sure the managed storage only calls it once.
type managedStorageTest struct{}

func (managedStorageTest) Storage(context.Context) (config.Storage, error) {
	return config.NewMemoryStorage(config.DefaultCollection), nil
}

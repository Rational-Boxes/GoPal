// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Config/Storage/MemoryStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package storage_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
)

// MemoryStorageTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->storage = new MemoryStorage();
//	}
func MemoryStorageTest_setUp(t *testing.T) {
	storage = config.NewMemoryStorage(config.DefaultCollection)
	invalidStorage = nil
	readRaw = storageRead
}

// MemoryStorageTest_testInvalidStorage ports:
//
//	public function testInvalidStorage(): void {
//	  $this->markTestSkipped('MemoryStorage cannot be invalid.');
//	}
func MemoryStorageTest_testInvalidStorage(t *testing.T) {
	t.Skip("markTestSkipped(): MemoryStorage cannot be invalid.")
}

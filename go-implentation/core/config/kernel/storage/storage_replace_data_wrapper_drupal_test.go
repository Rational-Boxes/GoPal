// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Config/Storage/StorageReplaceDataWrapperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package storage_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	configmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// StorageReplaceDataWrapperTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->storage = new StorageReplaceDataWrapper($this->container->get('config.storage'));
//	}
func StorageReplaceDataWrapperTest_setUp(t *testing.T) {
	// adapt: config.storage of a kernel test is the DatabaseStorage of the "config" table.
	storage = configmodule.NewStorageReplaceDataWrapper(config.NewDatabaseStorage(pgtest.Open(t), "config", nil, config.DefaultCollection), config.DefaultCollection)
	invalidStorage = nil
	readRaw = storageRead
}

// StorageReplaceDataWrapperTest_testInvalidStorage ports:
//
//	public function testInvalidStorage(): void {
//	  $this->markTestSkipped('No-op as this test does not make sense');
//	}
func StorageReplaceDataWrapperTest_testInvalidStorage(t *testing.T) {
	t.Skip("markTestSkipped(): No-op as this test does not make sense")
}

// StorageReplaceDataWrapperTest_testCreateCollection ports:
//
//	#[DataProvider('providerCollections')]
//	public function testCreateCollection($collection): void {
//	  $initial_collection_name = $this->storage->getCollectionName();
//
//	  // Create new storage with given collection and check it is set correctly.
//	  $new_storage = $this->storage->createCollection($collection);
//	  $this->assertSame($collection, $new_storage->getCollectionName());
//
//	  // Check collection not changed in the current storage instance.
//	  $this->assertSame($initial_collection_name, $this->storage->getCollectionName());
//	}
func StorageReplaceDataWrapperTest_testCreateCollection(t *testing.T, a testkit.Args) {
	collection := testkit.ToStr(a[0])
	initialCollectionName := storage.CollectionName()

	// Create new storage with given collection and check it is set correctly.
	newStorage := storage.CreateCollection(collection)
	assert.Same(t, collection, newStorage.CollectionName())

	// Check collection not changed in the current storage instance.
	assert.Same(t, initialCollectionName, storage.CollectionName())
}

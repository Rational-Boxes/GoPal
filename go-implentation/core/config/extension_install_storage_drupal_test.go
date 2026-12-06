// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/ExtensionInstallStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ExtensionInstallStorageTest_testCreateCollection ports:
//
//	public function testCreateCollection(): void {
//	  $memory = new MemoryStorage();
//	  $include_profile = FALSE;
//	  $profile = $this->randomMachineName();
//	  $collectionName = $this->randomMachineName();
//
//	  // Set up the storage.
//	  $storage = new ExtensionInstallStorage($memory, InstallStorage::CONFIG_INSTALL_DIRECTORY, StorageInterface::DEFAULT_COLLECTION, $include_profile, $profile);
//	  // Create a collection.
//	  $collection = $storage->createCollection($collectionName);
//
//	  static::assertEquals($collectionName, $collection->getCollectionName());
//	}
func ExtensionInstallStorageTest_testCreateCollection(t *testing.T) {
	testkit.TODO(t)
}

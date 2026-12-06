// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/ExtensionInstallStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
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
	memory := config.NewMemoryStorage(config.DefaultCollection)
	includeProfile := false
	profile := testkit.RandomMachineName(t, 8)
	collectionName := testkit.RandomMachineName(t, 8)
	// Set up the storage. Core files and discovery are not needed to create a collection.
	storage := config.NewExtensionInstallStorage(memory, nil, nil, config.InstallDirectory, config.DefaultCollection, includeProfile, profile)
	// Create a collection.
	collection := storage.CreateCollection(collectionName)
	assert.Equal(t, collectionName, collection.CollectionName())
}

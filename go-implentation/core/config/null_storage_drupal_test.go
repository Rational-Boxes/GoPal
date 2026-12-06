// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/NullStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// NullStorageTest_testCollection ports:
//
//	public function testCollection(): void {
//	  $nullStorage = new NullStorage();
//	  $collection = $nullStorage->createCollection('test');
//	  $this->assertInstanceOf(StorageInterface::class, $collection);
//	  $this->assertEquals(StorageInterface::DEFAULT_COLLECTION, $nullStorage->getCollectionName());
//	  $this->assertEquals('test', $collection->getCollectionName());
//	  $this->assertSame([], $collection->getAllCollectionNames());
//	}
func NullStorageTest_testCollection(t *testing.T) {
	nullStorage := config.NewNullStorage(config.DefaultCollection)
	collection := nullStorage.CreateCollection("test")
	// assertInstanceOf(StorageInterface::class) holds by type.
	assert.Equal(t, config.DefaultCollection, nullStorage.CollectionName())
	assert.Equal(t, "test", collection.CollectionName())
	names, err := collection.AllCollectionNames(context.Background())
	assert.NoError(t, err)
	assert.Same(t, []string{}, names)
}

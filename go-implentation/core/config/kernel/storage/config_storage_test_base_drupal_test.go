// Ported from Drupal 11.4.14 the base class ConfigStorageTestBase (inherited by core/tests/Drupal/KernelTests/Core/Config/Storage/CachedStorageTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package storage_test

import (
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ConfigStorageTestBase_testCRUD ports:
//
//	public function testCRUD(): void {
//	  $name = 'config_test.storage';
//
//	  // Checking whether a non-existing name exists returns FALSE.
//	  $this->assertFalse($this->storage->exists($name));
//
//	  // Checking whether readMultiple() works with empty storage.
//	  $this->assertEmpty($this->storage->readMultiple([$name]));
//
//	  // readMultiple() accepts an empty array.
//	  $this->assertSame([], $this->storage->readMultiple([]), 'Empty query should return empty array');
//
//	  // Reading a non-existing name returns FALSE.
//	  $data = $this->storage->read($name);
//	  $this->assertFalse($data);
//
//	  // Writing data returns TRUE and the data has been written.
//	  $data = ['foo' => 'bar'];
//	  $result = $this->storage->write($name, $data);
//	  $this->assertTrue($result);
//
//	  $raw_data = $this->read($name);
//	  $this->assertSame($data, $raw_data);
//
//	  // Checking whether an existing name exists returns TRUE.
//	  $this->assertTrue($this->storage->exists($name));
//
//	  // Writing and re-reading the identical data again still returns it.
//	  $this->storage->write($name, $data);
//	  $this->assertSame($data, $this->read($name));
//
//	  // Listing all names returns all.
//	  $this->storage->write('system.performance', []);
//	  $names = $this->storage->listAll();
//	  $this->assertContains('system.performance', $names);
//	  $this->assertContains($name, $names);
//
//	  // Listing all names with prefix returns names with that prefix only.
//	  $names = $this->storage->listAll('config_test.');
//	  $this->assertNotContains('system.performance', $names);
//	  $this->assertContains($name, $names);
//
//	  // Rename the configuration storage object.
//	  $new_name = 'config_test.storage_rename';
//	  $this->storage->rename($name, $new_name);
//	  $raw_data = $this->read($new_name);
//	  $this->assertSame($data, $raw_data);
//	  // Rename it back so further tests work.
//	  $this->storage->rename($new_name, $name);
//
//	  // Deleting an existing name returns TRUE.
//	  $result = $this->storage->delete($name);
//	  $this->assertTrue($result);
//
//	  // Deleting a non-existing name returns FALSE.
//	  $result = $this->storage->delete($name);
//	  $this->assertFalse($result);
//
//	  // Deleting all names with prefix deletes the appropriate data and returns
//	  // TRUE.
//	  $files = [
//	    'config_test.test.biff',
//	    'config_test.test.bang',
//	    'config_test.test.pow',
//	  ];
//	  foreach ($files as $name) {
//	    $this->storage->write($name, $data);
//	  }
//
//	  // Test that deleting a prefix that returns no configuration returns FALSE
//	  // because nothing is deleted.
//	  $this->assertFalse($this->storage->deleteAll('some_thing_that_cannot_exist'));
//
//	  $result = $this->storage->deleteAll('config_test.');
//	  $names = $this->storage->listAll('config_test.');
//	  $this->assertTrue($result);
//	  $this->assertSame([], $names);
//
//	  // Test renaming an object that does not exist returns FALSE.
//	  $this->assertFalse($this->storage->rename('config_test.storage_does_not_exist', 'config_test.storage_does_not_exist_rename'));
//
//	  // Test renaming to an object that already returns FALSE.
//	  $data = ['foo' => 'bar'];
//	  $this->assertTrue($this->storage->write($name, $data));
//	  $this->assertFalse($this->storage->rename('config_test.storage_does_not_exist', $name));
//	}
func ConfigStorageTestBase_testCRUD(t *testing.T) {
	name := "config_test.storage"

	// Checking whether a non-existing name exists returns FALSE.
	assert.False(t, exists(t, storage, name))

	// Checking whether readMultiple() works with empty storage.
	assert.Same(t, 0, readMultiple(t, storage, []string{name}).Len())

	// readMultiple() accepts an empty array.
	assert.Same(t, phparray.New(), readMultiple(t, storage, []string{}), "Empty query should return empty array")

	// Reading a non-existing name returns FALSE.
	assert.True(t, read(t, storage, name) == nil, "read() of a missing object is FALSE")

	// Writing data returns TRUE and the data has been written.
	data := phparray.Of("foo", "bar")
	assert.True(t, write(t, storage, name, data))

	assert.Same(t, data, readRaw(t, name))

	// Checking whether an existing name exists returns TRUE.
	assert.True(t, exists(t, storage, name))

	// Writing and re-reading the identical data again still returns it.
	write(t, storage, name, data)
	assert.Same(t, data, readRaw(t, name))

	// Listing all names returns all.
	write(t, storage, "system.performance", phparray.New())
	names := listAll(t, storage, "")
	assert.True(t, slices.Contains(names, "system.performance"), "assertContains system.performance")
	assert.True(t, slices.Contains(names, name), "assertContains "+name)

	// Listing all names with prefix returns names with that prefix only.
	names = listAll(t, storage, "config_test.")
	assert.False(t, slices.Contains(names, "system.performance"), "assertNotContains system.performance")
	assert.True(t, slices.Contains(names, name), "assertContains "+name)

	// Rename the configuration storage object.
	newName := "config_test.storage_rename"
	rename(t, storage, name, newName)
	assert.Same(t, data, readRaw(t, newName))
	// Rename it back so further tests work.
	rename(t, storage, newName, name)

	// Deleting an existing name returns TRUE.
	assert.True(t, del(t, storage, name))

	// Deleting a non-existing name returns FALSE.
	assert.False(t, del(t, storage, name))

	// Deleting all names with prefix deletes the appropriate data and returns TRUE.
	for _, n := range []string{"config_test.test.biff", "config_test.test.bang", "config_test.test.pow"} {
		name = n
		write(t, storage, name, data)
	}

	// Test that deleting a prefix that returns no configuration returns FALSE because
	// nothing is deleted.
	assert.False(t, deleteAll(t, storage, "some_thing_that_cannot_exist"))

	result := deleteAll(t, storage, "config_test.")
	names = listAll(t, storage, "config_test.")
	assert.True(t, result)
	assert.Same(t, []string{}, names)

	// Test renaming an object that does not exist returns FALSE.
	assert.False(t, rename(t, storage, "config_test.storage_does_not_exist", "config_test.storage_does_not_exist_rename"))

	// Test renaming to an object that already returns FALSE.
	data = phparray.Of("foo", "bar")
	assert.True(t, write(t, storage, name, data))
	assert.False(t, rename(t, storage, "config_test.storage_does_not_exist", name))
}

// ConfigStorageTestBase_testDataTypes ports:
//
//	public function testDataTypes(): void {
//	  $name = 'config_test.types';
//	  $data = [
//	    'array' => [],
//	    'boolean' => TRUE,
//	    'exp' => 1.2e+34,
//	    'float' => 3.14159,
//	    'hex' => 0xC,
//	    'int' => 99,
//	    'octal' => 0775,
//	    'string' => 'string',
//	    'string_int' => '1',
//	  ];
//
//	  $result = $this->storage->write($name, $data);
//	  $this->assertTrue($result);
//
//	  $read_data = $this->storage->read($name);
//	  $this->assertSame($data, $read_data);
//	}
func ConfigStorageTestBase_testDataTypes(t *testing.T) {
	name := "config_test.types"
	data := phparray.Of(
		"array", phparray.New(),
		"boolean", true,
		"exp", 1.2e+34,
		"float", 3.14159,
		"hex", int64(0xC),
		"int", int64(99),
		"octal", int64(0o775),
		"string", "string",
		"string_int", "1",
	)

	assert.True(t, write(t, storage, name, data))

	assert.Same(t, data, read(t, storage, name))
}

// ConfigStorageTestBase_testCollection ports:
//
//	public function testCollection(): void {
//	  $name = 'config_test.storage';
//	  $data = ['foo' => 'bar'];
//	  $result = $this->storage->write($name, $data);
//	  $this->assertTrue($result);
//	  $this->assertSame($data, $this->storage->read($name));
//
//	  // Create configuration in a new collection.
//	  $new_storage = $this->storage->createCollection('collection.sub.new');
//	  $this->assertFalse($new_storage->exists($name));
//	  $this->assertEquals([], $new_storage->listAll());
//	  $this->assertFalse($new_storage->delete($name));
//	  $this->assertFalse($new_storage->deleteAll('config_test.'));
//	  $this->assertFalse($new_storage->deleteAll());
//	  $this->assertFalse($new_storage->rename($name, 'config_test.another_name'));
//	  $new_storage->write($name, $data);
//	  $this->assertTrue($result);
//	  $this->assertSame($data, $new_storage->read($name));
//	  $this->assertEquals([$name], $new_storage->listAll());
//	  $this->assertTrue($new_storage->exists($name));
//	  $new_data = ['foo' => 'baz'];
//	  $new_storage->write($name, $new_data);
//	  $this->assertTrue($result);
//	  $this->assertSame($new_data, $new_storage->read($name));
//
//	  // Create configuration in another collection.
//	  $another_storage = $this->storage->createCollection('collection.sub.another');
//	  $this->assertFalse($another_storage->exists($name));
//	  $this->assertEquals([], $another_storage->listAll());
//	  $another_storage->write($name, $new_data);
//	  $this->assertTrue($result);
//	  $this->assertSame($new_data, $another_storage->read($name));
//	  $this->assertEquals([$name], $another_storage->listAll());
//	  $this->assertTrue($another_storage->exists($name));
//
//	  // Create configuration in yet another collection.
//	  $alt_storage = $this->storage->createCollection('alternate');
//	  $alt_storage->write($name, $new_data);
//	  $this->assertTrue($result);
//	  $this->assertSame($new_data, $alt_storage->read($name));
//
//	  // Switch back to the collection-less mode and check the data still exists
//	  // add has not been touched.
//	  $this->assertSame($data, $this->storage->read($name));
//
//	  // Check that the getAllCollectionNames() method works.
//	  $this->assertSame(['alternate', 'collection.sub.another', 'collection.sub.new'], $this->storage->getAllCollectionNames());
//
//	  // Check that the collections are removed when they are empty.
//	  $alt_storage->delete($name);
//	  $this->assertSame(['collection.sub.another', 'collection.sub.new'], $this->storage->getAllCollectionNames());
//
//	  // Create configuration in collection called 'collection'. This ensures that
//	  // FileStorage's collection storage works regardless of its use of
//	  // subdirectories.
//	  $parent_storage = $this->storage->createCollection('collection');
//	  $this->assertFalse($parent_storage->exists($name));
//	  $this->assertEquals([], $parent_storage->listAll());
//	  $parent_storage->write($name, $new_data);
//	  $this->assertTrue($result);
//	  $this->assertSame($new_data, $parent_storage->read($name));
//	  $this->assertEquals([$name], $parent_storage->listAll());
//	  $this->assertTrue($parent_storage->exists($name));
//	  $this->assertSame(['collection', 'collection.sub.another', 'collection.sub.new'], $this->storage->getAllCollectionNames());
//	  $parent_storage->deleteAll();
//	  $this->assertSame(['collection.sub.another', 'collection.sub.new'], $this->storage->getAllCollectionNames());
//
//	  // Test operations on a collection emptied through deletion.
//	  $this->assertFalse($parent_storage->exists($name));
//	  $this->assertEquals([], $parent_storage->listAll());
//	  $this->assertFalse($parent_storage->delete($name));
//	  $this->assertFalse($parent_storage->deleteAll('config_test.'));
//	  $this->assertFalse($parent_storage->deleteAll());
//	  $this->assertFalse($parent_storage->rename($name, 'config_test.another_name'));
//
//	  // Check that the having an empty collection-less storage does not break
//	  // anything. Before deleting check that the previous delete did not affect
//	  // data in another collection.
//	  $this->assertSame($data, $this->storage->read($name));
//	  $this->storage->delete($name);
//	  $this->assertSame(['collection.sub.another', 'collection.sub.new'], $this->storage->getAllCollectionNames());
//	}
func ConfigStorageTestBase_testCollection(t *testing.T) {
	name := "config_test.storage"
	data := phparray.Of("foo", "bar")
	result := write(t, storage, name, data)
	assert.True(t, result)
	assert.Same(t, data, read(t, storage, name))

	// Create configuration in a new collection.
	newStorage := storage.CreateCollection("collection.sub.new")
	assert.False(t, exists(t, newStorage, name))
	assert.Equal(t, []string{}, listAll(t, newStorage, ""))
	assert.False(t, del(t, newStorage, name))
	assert.False(t, deleteAll(t, newStorage, "config_test."))
	assert.False(t, deleteAll(t, newStorage, ""))
	assert.False(t, rename(t, newStorage, name, "config_test.another_name"))
	write(t, newStorage, name, data)
	assert.True(t, result)
	assert.Same(t, data, read(t, newStorage, name))
	assert.Equal(t, []string{name}, listAll(t, newStorage, ""))
	assert.True(t, exists(t, newStorage, name))
	newData := phparray.Of("foo", "baz")
	write(t, newStorage, name, newData)
	assert.True(t, result)
	assert.Same(t, newData, read(t, newStorage, name))

	// Create configuration in another collection.
	anotherStorage := storage.CreateCollection("collection.sub.another")
	assert.False(t, exists(t, anotherStorage, name))
	assert.Equal(t, []string{}, listAll(t, anotherStorage, ""))
	write(t, anotherStorage, name, newData)
	assert.True(t, result)
	assert.Same(t, newData, read(t, anotherStorage, name))
	assert.Equal(t, []string{name}, listAll(t, anotherStorage, ""))
	assert.True(t, exists(t, anotherStorage, name))

	// Create configuration in yet another collection.
	altStorage := storage.CreateCollection("alternate")
	write(t, altStorage, name, newData)
	assert.True(t, result)
	assert.Same(t, newData, read(t, altStorage, name))

	// Switch back to the collection-less mode and check the data still exists add has not
	// been touched.
	assert.Same(t, data, read(t, storage, name))

	// Check that the getAllCollectionNames() method works.
	assert.Same(t, []string{"alternate", "collection.sub.another", "collection.sub.new"}, collectionNames(t, storage))

	// Check that the collections are removed when they are empty.
	del(t, altStorage, name)
	assert.Same(t, []string{"collection.sub.another", "collection.sub.new"}, collectionNames(t, storage))

	// Create configuration in collection called 'collection'. This ensures that
	// FileStorage's collection storage works regardless of its use of subdirectories.
	parentStorage := storage.CreateCollection("collection")
	assert.False(t, exists(t, parentStorage, name))
	assert.Equal(t, []string{}, listAll(t, parentStorage, ""))
	write(t, parentStorage, name, newData)
	assert.True(t, result)
	assert.Same(t, newData, read(t, parentStorage, name))
	assert.Equal(t, []string{name}, listAll(t, parentStorage, ""))
	assert.True(t, exists(t, parentStorage, name))
	assert.Same(t, []string{"collection", "collection.sub.another", "collection.sub.new"}, collectionNames(t, storage))
	deleteAll(t, parentStorage, "")
	assert.Same(t, []string{"collection.sub.another", "collection.sub.new"}, collectionNames(t, storage))

	// Test operations on a collection emptied through deletion.
	assert.False(t, exists(t, parentStorage, name))
	assert.Equal(t, []string{}, listAll(t, parentStorage, ""))
	assert.False(t, del(t, parentStorage, name))
	assert.False(t, deleteAll(t, parentStorage, "config_test."))
	assert.False(t, deleteAll(t, parentStorage, ""))
	assert.False(t, rename(t, parentStorage, name, "config_test.another_name"))

	// Check that the having an empty collection-less storage does not break anything.
	// Before deleting check that the previous delete did not affect data in another
	// collection.
	assert.Same(t, data, read(t, storage, name))
	del(t, storage, name)
	assert.Same(t, []string{"collection.sub.another", "collection.sub.new"}, collectionNames(t, storage))
}

// ConfigStorageTestBase_testInvalidStorage ports:
//
//	public function testInvalidStorage(): void {
//	  $name = 'config_test.storage';
//
//	  // Write something to the valid storage to prove that the storages do not
//	  // pollute one another.
//	  $data = ['foo' => 'bar'];
//	  $result = $this->storage->write($name, $data);
//	  $this->assertTrue($result);
//
//	  $raw_data = $this->read($name);
//	  $this->assertSame($data, $raw_data);
//
//	  // Reading from a non-existing storage bin returns FALSE.
//	  $result = $this->invalidStorage->read($name);
//	  $this->assertFalse($result);
//
//	  // Deleting from a non-existing storage bin throws an exception.
//	  try {
//	    $this->invalidStorage->delete($name);
//	    $this->fail('Exception not thrown upon deleting from a non-existing storage bin.');
//	  }
//	  catch (\Exception) {
//	    // An exception occurred as expected; just continue.
//	  }
//
//	  // Listing on a non-existing storage bin returns an empty array.
//	  $result = $this->invalidStorage->listAll();
//	  $this->assertSame([], $result);
//
//	  // Getting all collections on a non-existing storage bin return an empty
//	  // array.
//	  $this->assertSame([], $this->invalidStorage->getAllCollectionNames());
//
//	  // Writing to a non-existing storage bin creates the bin.
//	  $this->invalidStorage->write($name, ['foo' => 'bar']);
//	  $result = $this->invalidStorage->read($name);
//	  $this->assertSame(['foo' => 'bar'], $result);
//	}
func ConfigStorageTestBase_testInvalidStorage(t *testing.T) {
	ctx := t.Context()
	name := "config_test.storage"

	// Write something to the valid storage to prove that the storages do not pollute one
	// another.
	data := phparray.Of("foo", "bar")
	assert.True(t, write(t, storage, name, data))

	assert.Same(t, data, readRaw(t, name))

	// Reading from a non-existing storage bin returns FALSE.
	assert.True(t, read(t, invalidStorage, name) == nil, "read() from a missing bin is FALSE")

	// Deleting from a non-existing storage bin throws an exception.
	// adapt: PHP's $this->fail() inside the try throws an AssertionFailedError, which is an
	// \Exception, so catch (\Exception) swallows it and the check can never fail
	// (FileStorage::delete() returns FALSE here, DatabaseStorage throws). The call is kept,
	// without an assertion, as PHPUnit effectively runs it.
	_, _ = invalidStorage.Delete(ctx, name)

	// Listing on a non-existing storage bin returns an empty array.
	assert.Same(t, []string{}, listAll(t, invalidStorage, ""))

	// Getting all collections on a non-existing storage bin return an empty array.
	assert.Same(t, []string{}, collectionNames(t, invalidStorage))

	// Writing to a non-existing storage bin creates the bin.
	write(t, invalidStorage, name, phparray.Of("foo", "bar"))
	assert.Same(t, phparray.Of("foo", "bar"), read(t, invalidStorage, name))
}

// storage and invalidStorage are $this->storage and $this->invalidStorage; readRaw is the
// test class's read($name), the object as the native storage holds it (nil for FALSE).
// The classes' insert(), update() and delete() helpers are not used by the base tests.
var (
	storage        config.Storage
	invalidStorage config.Storage
	readRaw        func(t *testing.T, name string) any
)

func exists(t *testing.T, s config.Storage, name string) bool {
	t.Helper()
	ok, err := s.Exists(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func read(t *testing.T, s config.Storage, name string) *phparray.Array {
	t.Helper()
	data, err := s.Read(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func readMultiple(t *testing.T, s config.Storage, names []string) *phparray.Array {
	t.Helper()
	data, err := s.ReadMultiple(t.Context(), names)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func write(t *testing.T, s config.Storage, name string, data *phparray.Array) bool {
	t.Helper()
	ok, err := s.Write(t.Context(), name, data)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func del(t *testing.T, s config.Storage, name string) bool {
	t.Helper()
	ok, err := s.Delete(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func rename(t *testing.T, s config.Storage, name, newName string) bool {
	t.Helper()
	ok, err := s.Rename(t.Context(), name, newName)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func listAll(t *testing.T, s config.Storage, prefix string) []string {
	t.Helper()
	names, err := s.ListAll(t.Context(), prefix)
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func deleteAll(t *testing.T, s config.Storage, prefix string) bool {
	t.Helper()
	ok, err := s.DeleteAll(t.Context(), prefix)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func collectionNames(t *testing.T, s config.Storage) []string {
	t.Helper()
	names, err := s.AllCollectionNames(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return names
}

// storageRead is read() for the storages whose read() helper reads through the storage.
func storageRead(t *testing.T, name string) any {
	t.Helper()
	return read(t, storage, name)
}

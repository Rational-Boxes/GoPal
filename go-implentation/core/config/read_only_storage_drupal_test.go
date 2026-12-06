// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/ReadOnlyStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"context"
	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ReadOnlyStorageTest's fields, set by setUp().
var readOnlyTest struct {
	memory  *config.MemoryStorage
	storage config.Storage
}

// setRandomFixtureConfig is ReadOnlyStorageTest::setRandomFixtureConfig().
func setRandomFixtureConfig(t *testing.T, fixture testkit.Map) {
	t.Helper()
	ctx := context.Background()
	// Erase previous fixture.
	names, err := readOnlyTest.memory.AllCollectionNames(ctx)
	assert.NoError(t, err)
	for _, c := range append([]string{config.DefaultCollection}, names...) {
		_, err := readOnlyTest.memory.CreateCollection(c).DeleteAll(ctx, "")
		assert.NoError(t, err)
	}
	for _, p := range fixture {
		storage := readOnlyTest.memory.CreateCollection(testkit.ToStr(p.Key))
		for _, key := range testkit.ToStrings(p.Value) {
			// Create some random config.
			_, err := storage.Write(ctx, key, randomObject())
			assert.NoError(t, err)
		}
	}
}

// ReadOnlyStorageTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Set up a memory storage we can manipulate to set fixtures.
//	  $this->memory = new MemoryStorage();
//	  // Wrap the memory storage in the read-only storage to test it.
//	  $this->storage = new ReadOnlyStorage($this->memory);
//	}
func ReadOnlyStorageTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// Set up a memory storage we can manipulate to set fixtures.
	readOnlyTest.memory = config.NewMemoryStorage(config.DefaultCollection)
	// Wrap the memory storage in the read-only storage to test it.
	readOnlyTest.storage = config.NewReadOnlyStorage(readOnlyTest.memory)
}

// ReadOnlyStorageTest_testReadOperations ports:
//
//	#[DataProvider('readMethodsProvider')]
//	public function testReadOperations($method, $arguments, $fixture): void {
//	  $this->setRandomFixtureConfig($fixture);
//
//	  $expected = call_user_func_array([$this->memory, $method], $arguments);
//	  $actual = call_user_func_array([$this->storage, $method], $arguments);
//	  $this->assertEquals($expected, $actual);
//	}
func ReadOnlyStorageTest_testReadOperations(t *testing.T, a testkit.Args) {
	method, arguments := a.Str(0), a.List(1)
	setRandomFixtureConfig(t, a.Map(2))
	ctx := context.Background()
	expected, err := callStorage(ctx, readOnlyTest.memory, method, arguments)
	assert.NoError(t, err)
	actual, err := callStorage(ctx, readOnlyTest.storage, method, arguments)
	assert.NoError(t, err)
	assert.Equal(t, expected, actual)
}

// ReadOnlyStorageTest_testWriteOperations ports:
//
//	#[DataProvider('writeMethodsProvider')]
//	public function testWriteOperations($method, $arguments, $fixture): void {
//	  $this->setRandomFixtureConfig($fixture);
//
//	  // Create an independent memory storage as a backup.
//	  $backup = new MemoryStorage();
//	  static::replaceStorageContents($this->memory, $backup);
//
//	  try {
//	    call_user_func_array([$this->storage, $method], $arguments);
//	    $this->fail("exception not thrown");
//	  }
//	  catch (\BadMethodCallException $exception) {
//	    $this->assertEquals(ReadOnlyStorage::class . '::' . $method . '() is not allowed on a ReadOnlyStorage', $exception->getMessage());
//	  }
//
//	  // Assert that the memory storage has not been altered.
//	  $this->assertEquals($backup, $this->memory);
//	}
func ReadOnlyStorageTest_testWriteOperations(t *testing.T, a testkit.Args) {
	method := a.Str(0)
	var arguments []any
	for _, v := range a.List(1) {
		arguments = append(arguments, phpArg(t, v))
	}
	setRandomFixtureConfig(t, a.Map(2))
	ctx := context.Background()

	// Create an independent memory storage as a backup.
	backup, err := config.ReplaceStorageContents(ctx, readOnlyTest.memory, config.NewMemoryStorage(config.DefaultCollection), nil)
	assert.NoError(t, err)

	_, err = callStorage(ctx, readOnlyTest.storage, method, arguments)
	if !errors.Is(err, config.ErrReadOnly) {
		t.Fatalf("exception not thrown: %v", err)
	}
	assert.Equal(t, `Drupal\Core\Config\ReadOnlyStorage::`+method+"() is not allowed on a ReadOnlyStorage", err.Error())
	// Assert that the memory storage has not been altered.
	assert.Equal(t, config.MemoryContents(backup.(*config.MemoryStorage)), config.MemoryContents(readOnlyTest.memory))
}

// ReadOnlyStorageTest_testCollections ports:
//
//	public function testCollections(): void {
//	  $fixture = [
//	    StorageInterface::DEFAULT_COLLECTION => [$this->randomMachineName()],
//	    'A' => [$this->randomMachineName()],
//	    'B' => [$this->randomMachineName()],
//	    'C' => [$this->randomMachineName()],
//	  ];
//	  $this->setRandomFixtureConfig($fixture);
//
//	  $this->assertEquals(['A', 'B', 'C'], $this->storage->getAllCollectionNames());
//	  foreach (array_keys($fixture) as $collection) {
//	    $storage = $this->storage->createCollection($collection);
//	    // Assert that the collection storage is still a read-only storage.
//	    $this->assertInstanceOf(ReadOnlyStorage::class, $storage);
//	    $this->assertEquals($collection, $storage->getCollectionName());
//	  }
//	}
func ReadOnlyStorageTest_testCollections(t *testing.T) {
	fixture := testkit.Map{
		{Key: config.DefaultCollection, Value: testkit.List{testkit.RandomMachineName(t, 8)}},
		{Key: "A", Value: testkit.List{testkit.RandomMachineName(t, 8)}},
		{Key: "B", Value: testkit.List{testkit.RandomMachineName(t, 8)}},
		{Key: "C", Value: testkit.List{testkit.RandomMachineName(t, 8)}},
	}
	setRandomFixtureConfig(t, fixture)
	names, err := readOnlyTest.storage.AllCollectionNames(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, []string{"A", "B", "C"}, names)
	for _, p := range fixture {
		collection := testkit.ToStr(p.Key)
		storage := readOnlyTest.storage.CreateCollection(collection)
		// Assert that the collection storage is still a read-only storage.
		_, ok := storage.(config.ReadOnlyStorage)
		assert.True(t, ok, "assertInstanceOf(ReadOnlyStorage::class)")
		assert.Equal(t, collection, storage.CollectionName())
	}
}

// ReadOnlyStorageTest_testEncodeDecode ports:
//
//	public function testEncodeDecode(): void {
//	  $array = (array) $this->getRandomGenerator()->object();
//	  $string = $this->getRandomGenerator()->string();
//
//	  // Assert reversibility of encoding and decoding.
//	  $this->assertEquals($array, $this->storage->decode($this->storage->encode($array)));
//	  $this->assertEquals($string, $this->storage->encode($this->storage->decode($string)));
//	  // Assert same results as the decorated storage.
//	  $this->assertEquals($this->memory->encode($array), $this->storage->encode($array));
//	  $this->assertEquals($this->memory->decode($string), $this->storage->decode($string));
//	}
func ReadOnlyStorageTest_testEncodeDecode(t *testing.T) {
	testkit.Skip(t, "encode() and decode() are not part of config.Storage; only storages that persist bytes have a codec, and nothing else calls it")
}

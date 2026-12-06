// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/Checkpoint/CheckpointStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package checkpoint_test

import (
	"testing"

	"context"
	"errors"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/checkpoint"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/configtest"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/state"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CheckpointStorageTest's fields, set by setUp().
var checkpointStorageTest struct {
	memory  *config.MemoryStorage
	storage *checkpoint.Storage
}

// savedConfig is the prophesized Config the event tests use: getOriginal(”, FALSE) gives
// original (nil for []), getRawData() gives raw and getStorage() gives storage.
func savedConfig(t *testing.T, storage config.Storage, original, raw *phparray.Array) *config.Config {
	t.Helper()
	c := config.NewConfig("test.config", config.Deps{Storage: storage})
	if original != nil {
		c.InitWithData(original)
	}
	assert.NoError(t, c.SetData(raw))
	return c
}

// setRandomFixtureConfig is CheckpointStorageTest::setRandomFixtureConfig(): fixture is
// collection => names.
func setRandomFixtureConfig(t *testing.T, fixture *phparray.Array) {
	t.Helper()
	ctx := context.Background()
	memory := checkpointStorageTest.memory
	// Erase previous fixture.
	collections, err := memory.AllCollectionNames(ctx)
	assert.NoError(t, err)
	for _, c := range append([]string{config.DefaultCollection}, collections...) {
		_, err := memory.CreateCollection(c).DeleteAll(ctx, "")
		assert.NoError(t, err)
	}
	for c, keys := range fixture.All() {
		s := memory.CreateCollection(testkit.ToStr(c))
		for _, key := range testkit.ToStrings(keys) {
			// Create some random config.
			_, err := s.Write(ctx, key, configtest.RandomObject())
			assert.NoError(t, err)
		}
	}
}

// CheckpointStorageTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  // Set up a memory storage we can manipulate to set fixtures.
//	  $this->memory = new MemoryStorage();
//	  $keyValueMemoryFactory = new KeyValueMemoryFactory();
//	  $state = new State($keyValueMemoryFactory, new NullBackend('test'), new NullLockBackend());
//	  $time = new Time();
//	  $checkpoints = new LinearHistory($state, $time);
//	  $this->storage = new CheckpointStorage($this->memory, $checkpoints, $keyValueMemoryFactory);
//	}
func CheckpointStorageTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	ctx := context.Background()
	// Set up a memory storage we can manipulate to set fixtures.
	checkpointStorageTest.memory = config.NewMemoryStorage(config.DefaultCollection)
	keyValueMemoryFactory := kv.NewMemoryFactory()
	st := state.New(keyValueMemoryFactory, cache.NewNullBackend("test"), &lock.Null{})
	checkpoints, err := checkpoint.NewLinearHistory(ctx, st, &datetime.Time{})
	assert.NoError(t, err)
	checkpointStorageTest.storage = checkpoint.NewStorage(checkpointStorageTest.memory, checkpoints, keyValueMemoryFactory)
}

// CheckpointStorageTest_testCheckpointCreation ports:
//
//	public function testCheckpointCreation(): void {
//	  $checkpoint = $this->storage->checkpoint('Test');
//	  $this->assertInstanceOf(Checkpoint::class, $checkpoint);
//	  $this->assertSame('Test', $checkpoint->label);
//
//	  $checkpoint2 = $this->storage->checkpoint('This will not make a checkpoint because nothing has changed');
//	  $this->assertSame($checkpoint2, $checkpoint);
//	  $config = $this->prophesize(Config::class);
//	  $config->getName()->willReturn('test.config');
//	  $config->getOriginal('', FALSE)->willReturn([]);
//	  $config->getRawData()->willReturn(['foo' => 'bar']);
//	  $config->getStorage()->willReturn($this->storage);
//	  $event = new ConfigCrudEvent($config->reveal());
//	  $this->storage->onConfigSaveAndDelete($event);
//
//	  $checkpoint3 = $this->storage->checkpoint('Created test.config');
//	  $this->assertNotSame($checkpoint3, $checkpoint);
//	  $this->assertSame('Created test.config', $checkpoint3->label);
//
//	  $checkpoint4 = $this->storage->checkpoint('This will not create a checkpoint either');
//	  $this->assertSame($checkpoint4, $checkpoint3);
//
//	  // Simulate a save with no change.
//	  $config = $this->prophesize(Config::class);
//	  $config->getName()->willReturn('test.config');
//	  $config->getOriginal('', FALSE)->willReturn(['foo' => 'bar']);
//	  $config->getRawData()->willReturn(['foo' => 'bar']);
//	  $config->getStorage()->willReturn($this->storage);
//	  $event = new ConfigCrudEvent($config->reveal());
//	  $this->storage->onConfigSaveAndDelete($event);
//
//	  $checkpoint5 = $this->storage->checkpoint('Save with no change');
//	  $this->assertSame($checkpoint5, $checkpoint3);
//
//	  // Create collection and ensure that checkpoints are kept in sync.
//	  $collection = $this->storage->createCollection('test');
//	  $config = $this->prophesize(Config::class);
//	  $config->getName()->willReturn('test.config');
//	  $config->getOriginal('', FALSE)->willReturn(['foo' => 'bar']);
//	  $config->getRawData()->willReturn(['foo' => 'collection_bar']);
//	  $config->getStorage()->willReturn($collection);
//	  $event = new ConfigCrudEvent($config->reveal());
//	  $collection->onConfigSaveAndDelete($event);
//
//	  $checkpoint6 = $this->storage->checkpoint('Save in collection');
//	  $this->assertNotSame($checkpoint6, $checkpoint3);
//	  $this->assertSame($collection->checkpoint('Calling checkpoint on collection'), $checkpoint6);
//	}
func CheckpointStorageTest_testCheckpointCreation(t *testing.T) {
	ctx := context.Background()
	storage := checkpointStorageTest.storage
	cp, err := storage.Checkpoint(ctx, "Test")
	assert.NoError(t, err)
	assert.Same(t, "Test", cp.Label)
	cp2, err := storage.Checkpoint(ctx, "This will not make a checkpoint because nothing has changed")
	assert.NoError(t, err)
	assert.True(t, cp2 == cp, "assertSame($checkpoint2, $checkpoint)")

	ev := &config.CrudEvent{Config: savedConfig(t, storage, nil, phparray.Of("foo", "bar"))}
	assert.NoError(t, storage.OnConfigSaveAndDelete(ctx, ev))
	cp3, err := storage.Checkpoint(ctx, "Created test.config")
	assert.NoError(t, err)
	assert.True(t, cp3 != cp, "assertNotSame($checkpoint3, $checkpoint)")
	assert.Same(t, "Created test.config", cp3.Label)
	cp4, err := storage.Checkpoint(ctx, "This will not create a checkpoint either")
	assert.NoError(t, err)
	assert.True(t, cp4 == cp3, "assertSame($checkpoint4, $checkpoint3)")

	// Simulate a save with no change.
	ev = &config.CrudEvent{Config: savedConfig(t, storage, phparray.Of("foo", "bar"), phparray.Of("foo", "bar"))}
	assert.NoError(t, storage.OnConfigSaveAndDelete(ctx, ev))
	cp5, err := storage.Checkpoint(ctx, "Save with no change")
	assert.NoError(t, err)
	assert.True(t, cp5 == cp3, "assertSame($checkpoint5, $checkpoint3)")

	// Create collection and ensure that checkpoints are kept in sync.
	collection := storage.CreateCollection("test").(*checkpoint.Storage)
	ev = &config.CrudEvent{Config: savedConfig(t, collection, phparray.Of("foo", "bar"), phparray.Of("foo", "collection_bar"))}
	assert.NoError(t, collection.OnConfigSaveAndDelete(ctx, ev))
	cp6, err := storage.Checkpoint(ctx, "Save in collection")
	assert.NoError(t, err)
	assert.True(t, cp6 != cp3, "assertNotSame($checkpoint6, $checkpoint3)")
	cpc, err := collection.Checkpoint(ctx, "Calling checkpoint on collection")
	assert.NoError(t, err)
	assert.True(t, cpc == cp6, "assertSame(collection checkpoint, $checkpoint6)")
}

// CheckpointStorageTest_testReadOperations ports:
//
//	#[DataProvider('readMethodsProvider')]
//	public function testReadOperations(string $method, array $arguments, array $fixture): void {
//	  // Create a checkpoint so the checkpoint storage can be read from.
//	  $this->storage->checkpoint('');
//	  $this->setRandomFixtureConfig($fixture);
//
//	  $expected = call_user_func_array([$this->memory, $method], $arguments);
//	  $actual = call_user_func_array([$this->storage, $method], $arguments);
//	  $this->assertEquals($expected, $actual);
//	}
func CheckpointStorageTest_testReadOperations(t *testing.T, a testkit.Args) {
	ctx := context.Background()
	method, arguments, fixture := a.Str(0), testkit.ToList(a.Get(1, nil)), testkit.ToArray(a.Get(2, nil))
	// Create a checkpoint so the checkpoint storage can be read from.
	_, err := checkpointStorageTest.storage.Checkpoint(ctx, "")
	assert.NoError(t, err)
	setRandomFixtureConfig(t, fixture)

	expected, err := configtest.CallStorage(ctx, checkpointStorageTest.memory, method, arguments)
	assert.NoError(t, err)
	actual, err := configtest.CallStorage(ctx, checkpointStorageTest.storage, method, arguments)
	assert.NoError(t, err)
	assert.Equal(t, expected, actual)
}

// CheckpointStorageTest_testWriteOperations ports:
//
//	#[DataProvider('writeMethodsProvider')]
//	public function testWriteOperations(string $method, array $arguments, array $fixture): void {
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
//	    $this->assertEquals(CheckpointStorage::class . '::' . $method . '() is not allowed on a CheckpointStorage', $exception->getMessage());
//	  }
//
//	  // Assert that the memory storage has not been altered.
//	  $this->assertEquals($backup, $this->memory);
//	}
func CheckpointStorageTest_testWriteOperations(t *testing.T, a testkit.Args) {
	ctx := context.Background()
	method, fixture := a.Str(0), testkit.ToArray(a.Get(2, nil))
	var arguments []any
	for _, v := range testkit.ToList(a.Get(1, nil)) {
		arguments = append(arguments, configtest.PHPArg(t, v))
	}
	setRandomFixtureConfig(t, fixture)
	// Create an independent memory storage as a backup.
	backup, err := configtest.Contents(ctx, checkpointStorageTest.memory)
	assert.NoError(t, err)

	_, err = configtest.CallStorage(ctx, checkpointStorageTest.storage, method, arguments)
	if !errors.Is(err, checkpoint.ErrNotAllowed) {
		t.Fatalf("exception not thrown: %v", err)
	}
	assert.Equal(t, `Drupal\Core\Config\Checkpoint\CheckpointStorage::`+method+"() is not allowed on a CheckpointStorage", err.Error())

	// Assert that the memory storage has not been altered.
	after, err := configtest.Contents(ctx, checkpointStorageTest.memory)
	assert.NoError(t, err)
	assert.Equal(t, backup, after)
}

// CheckpointStorageTest_testCollections ports:
//
//	public function testCollections(): void {
//	  $ref_readFromCheckpoint = new \ReflectionProperty($this->storage, 'readFromCheckpoint');
//
//	  // Create some checkpoints so the checkpoint storage can be read from.
//	  $checkpoint1 = $this->storage->checkpoint('1');
//	  $config = $this->prophesize(Config::class);
//	  $config->getName()->willReturn('test.config');
//	  $config->getOriginal('', FALSE)->willReturn([]);
//	  $config->getRawData()->willReturn(['foo' => 'bar']);
//	  $config->getStorage()->willReturn($this->storage);
//	  $event = new ConfigCrudEvent($config->reveal());
//	  $this->storage->onConfigSaveAndDelete($event);
//	  $checkpoint2 = $this->storage->checkpoint('2');
//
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
//	    // Assert that the collection storage is still a checkpoint storage.
//	    $this->assertInstanceOf(CheckpointStorage::class, $storage);
//	    $this->assertEquals($collection, $storage->getCollectionName());
//
//	    // Ensure that the
//	    // \Drupal\Core\Config\Checkpoint\CheckpointStorage::$readFromCheckpoint
//	    // property is kept in sync.
//	    $this->storage->setCheckpointToReadFrom($checkpoint2);
//	    $this->assertSame($checkpoint2->id, $ref_readFromCheckpoint->getValue($storage->createCollection($collection))?->id);
//	    if (isset($previous_collection)) {
//	      $previous_collection->setCheckpointToReadFrom($checkpoint1);
//	      $this->assertSame($checkpoint1->id, $ref_readFromCheckpoint->getValue($storage->createCollection($collection))?->id);
//	      $this->assertSame($checkpoint1->id, $ref_readFromCheckpoint->getValue($this->storage->createCollection($collection))?->id);
//	    }
//
//	    // Save the storage in a variable so we can test use
//	    // setCheckpointToReadFrom() on it.
//	    $previous_collection = $storage;
//	  }
//	}
func CheckpointStorageTest_testCollections(t *testing.T) {
	ctx := context.Background()
	storage := checkpointStorageTest.storage
	// Create some checkpoints so the checkpoint storage can be read from.
	cp1, err := storage.Checkpoint(ctx, "1")
	assert.NoError(t, err)
	ev := &config.CrudEvent{Config: savedConfig(t, storage, nil, phparray.Of("foo", "bar"))}
	assert.NoError(t, storage.OnConfigSaveAndDelete(ctx, ev))
	cp2, err := storage.Checkpoint(ctx, "2")
	assert.NoError(t, err)

	fixture := phparray.Of(
		config.DefaultCollection, []string{testkit.RandomMachineName(t, 8)},
		"A", []string{testkit.RandomMachineName(t, 8)},
		"B", []string{testkit.RandomMachineName(t, 8)},
		"C", []string{testkit.RandomMachineName(t, 8)},
	)
	setRandomFixtureConfig(t, fixture)
	names, err := storage.AllCollectionNames(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"A", "B", "C"}, names)

	// readFrom is the ReflectionProperty read of $readFromCheckpoint.
	readFrom := func(s config.Storage) string {
		if c := s.(*checkpoint.Storage).CheckpointToReadFrom(); c != nil {
			return c.ID
		}
		return ""
	}
	var previous *checkpoint.Storage
	for _, k := range fixture.Keys() {
		collection := testkit.ToStr(k)
		// Assert that the collection storage is still a checkpoint storage.
		cs, ok := storage.CreateCollection(collection).(*checkpoint.Storage)
		assert.True(t, ok, "assertInstanceOf(CheckpointStorage)")
		assert.Equal(t, collection, cs.CollectionName())
		// Ensure that $readFromCheckpoint is kept in sync.
		assert.NoError(t, storage.SetCheckpointToReadFrom(cp2.ID))
		assert.Same(t, cp2.ID, readFrom(cs.CreateCollection(collection)))
		if previous != nil {
			assert.NoError(t, previous.SetCheckpointToReadFrom(cp1.ID))
			assert.Same(t, cp1.ID, readFrom(cs.CreateCollection(collection)))
			assert.Same(t, cp1.ID, readFrom(storage.CreateCollection(collection)))
		}
		// Save the storage in a variable so we can test use setCheckpointToReadFrom() on it.
		previous = cs
	}
}

// CheckpointStorageTest_testEncodeDecode ports:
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
func CheckpointStorageTest_testEncodeDecode(t *testing.T) {
	testkit.Skip(t, "config.Storage has no encode()/decode(); the file storage owns its YAML encoding (see CachedStorageTest)")
}

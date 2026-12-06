// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Config/StorageCopyTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package config_test

import (
	"testing"

	"context"
	"log/slog"
	"math/rand/v2"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// generateRandomData is StorageCopyTraitTest::generateRandomData(), including its reuse of
// $i in the nested loop.
func generateRandomData(t *testing.T, storage config.Storage, collections bool) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < randInt(2, 10); i++ {
		_, err := storage.Write(ctx, testkit.RandomMachineName(t, 8), randomObject())
		assert.NoError(t, err)
	}
	if collections {
		for i := 0; i < randInt(1, 5); i++ {
			collection := storage.CreateCollection(testkit.RandomMachineName(t, 8))
			for i = 0; i < randInt(2, 10); i++ {
				_, err := collection.Write(ctx, testkit.RandomMachineName(t, 8), randomObject())
				assert.NoError(t, err)
			}
		}
	}
}

// testStorage is StorageCopyTraitTest's TestStorage: a MemoryStorage whose setValue() can
// store FALSE, which read() then returns.
type testStorage struct {
	*config.MemoryStorage
	invalid map[string]bool
}

func newTestStorage() *testStorage {
	return &testStorage{MemoryStorage: config.NewMemoryStorage(config.DefaultCollection), invalid: map[string]bool{}}
}

func (s *testStorage) setValue(name string) { s.invalid[s.CollectionName()+"\x00"+name] = true }

func (s *testStorage) Read(ctx context.Context, name string) (*phparray.Array, error) {
	if s.invalid[s.CollectionName()+"\x00"+name] {
		return nil, nil
	}
	return s.MemoryStorage.Read(ctx, name)
}

func (s *testStorage) CreateCollection(c string) config.Storage {
	return &testStorage{MemoryStorage: s.MemoryStorage.CreateCollection(c).(*config.MemoryStorage), invalid: s.invalid}
}

// noticeRecorder is the prophesized "config" logger channel.
type noticeRecorder struct {
	slog.Handler
	records []slog.Record
}

func (h *noticeRecorder) Enabled(context.Context, slog.Level) bool { return true }
func (h *noticeRecorder) Handle(_ context.Context, r slog.Record) error {
	h.records = append(h.records, r)
	return nil
}

// StorageCopyTraitTest_testReplaceStorageContents ports:
//
//	#[DataProvider('providerTestReplaceStorageContents')]
//	public function testReplaceStorageContents($source_collections, $target_collections): void {
//	  $source = new MemoryStorage();
//	  $target = new MemoryStorage();
//	  // Empty the storage should be the same.
//	  $this->assertEquals(self::toArray($source), self::toArray($target));
//
//	  // When the source is populated, they are not the same any more.
//	  $this->generateRandomData($source, $source_collections);
//	  $this->assertNotEquals(self::toArray($source), self::toArray($target));
//
//	  // When the target is filled with random data they are also not the same.
//	  $this->generateRandomData($target, $target_collections);
//	  $this->assertNotEquals(self::toArray($source), self::toArray($target));
//
//	  // Set the active collection to a random one on both source and target.
//	  if ($source_collections) {
//	    $collections = $source->getAllCollectionNames();
//	    $source = $source->createCollection($collections[array_rand($collections)]);
//	  }
//	  if ($target_collections) {
//	    $collections = $target->getAllCollectionNames();
//	    $target = $target->createCollection($collections[array_rand($collections)]);
//	  }
//
//	  $source_data = self::toArray($source);
//	  $source_name = $source->getCollectionName();
//
//	  // After copying they are the same, this asserts that items not present
//	  // in the source get removed from the target.
//	  self::replaceStorageContents($source, $target);
//	  $this->assertEquals($source_data, self::toArray($target));
//	  // Assert that the copy method did indeed not change the source.
//	  $this->assertEquals($source_data, self::toArray($source));
//
//	  // Assert that the active collection is the same as the original source.
//	  $this->assertEquals($source_name, $source->getCollectionName());
//	  $this->assertEquals($source_name, $target->getCollectionName());
//	}
func StorageCopyTraitTest_testReplaceStorageContents(t *testing.T, a testkit.Args) {
	sourceCollections, targetCollections := a.Bool(0), a.Bool(1)
	ctx := context.Background()
	var source config.Storage = config.NewMemoryStorage(config.DefaultCollection)
	var target config.Storage = config.NewMemoryStorage(config.DefaultCollection)
	toArray := func(s config.Storage) *phparray.Array { return config.MemoryContents(s.(*config.MemoryStorage)) }

	// Empty the storage should be the same.
	assert.Equal(t, toArray(source), toArray(target))
	// When the source is populated, they are not the same any more.
	generateRandomData(t, source, sourceCollections)
	assert.NotEqual(t, toArray(source), toArray(target))
	// When the target is filled with random data they are also not the same.
	generateRandomData(t, target, targetCollections)
	assert.NotEqual(t, toArray(source), toArray(target))

	// Set the active collection to a random one on both source and target.
	if sourceCollections {
		collections, err := source.AllCollectionNames(ctx)
		assert.NoError(t, err)
		source = source.CreateCollection(collections[rand.IntN(len(collections))])
	}
	if targetCollections {
		collections, err := target.AllCollectionNames(ctx)
		assert.NoError(t, err)
		target = target.CreateCollection(collections[rand.IntN(len(collections))])
	}

	sourceData := toArray(source)
	sourceName := source.CollectionName()

	// After copying they are the same, this asserts that items not present in the source get
	// removed from the target.
	target, err := config.ReplaceStorageContents(ctx, source, target, nil)
	assert.NoError(t, err)
	assert.Equal(t, sourceData, toArray(target))
	// Assert that the copy method did indeed not change the source.
	assert.Equal(t, sourceData, toArray(source))
	// Assert that the active collection is the same as the original source.
	assert.Equal(t, sourceName, source.CollectionName())
	assert.Equal(t, sourceName, target.CollectionName())
}

// StorageCopyTraitTest_testWithInvalidConfiguration ports:
//
//	public function testWithInvalidConfiguration(): void {
//	  $source = new TestStorage();
//	  $this->generateRandomData($source);
//
//	  // Get a name from the source config storage and set the config value to
//	  // false. It mimics a config storage read return value when that config
//	  // storage has an invalid configuration.
//	  $names = $source->listAll();
//	  $test_name = reset($names);
//	  $source->setValue($test_name, FALSE);
//
//	  $logger_factory = $this->prophesize(LoggerChannelFactoryInterface::class);
//	  $container = new ContainerBuilder();
//	  $container->set('logger.factory', $logger_factory->reveal());
//	  \Drupal::setContainer($container);
//
//	  // Reading a config storage with an invalid configuration logs a notice.
//	  $channel = $this->prophesize(LoggerChannelInterface::class);
//	  $logger_factory->get('config')->willReturn($channel->reveal());
//	  $channel->notice('Missing required data for configuration: %config', Argument::withEntry('%config', $test_name))->shouldBeCalled();
//
//	  // Copy the config from the source storage to the target storage.
//	  $target = new TestStorage();
//	  self::replaceStorageContents($source, $target);
//
//	  // Test that all configuration is copied correctly and that the value of the
//	  // config with the invalid configuration has not been copied to the target
//	  // storage.
//	  foreach ($names as $name) {
//	    if ($name === $test_name) {
//	      $this->assertFalse($source->read($name));
//	      $this->assertFalse($target->exists($name));
//	    }
//	    else {
//	      $this->assertEquals($source->read($name), $target->read($name));
//	    }
//	  }
//
//	  // Test that the invalid configuration's name is in the source config
//	  // storage, but not the target config storage. This ensures that it was not
//	  // copied.
//	  $this->assertContains($test_name, $source->listAll());
//	  $this->assertNotContains($test_name, $target->listAll());
//	}
func StorageCopyTraitTest_testWithInvalidConfiguration(t *testing.T) {
	ctx := context.Background()
	source := newTestStorage()
	generateRandomData(t, source, true)

	// Get a name from the source config storage and set the config value to false. It mimics a
	// config storage read return value when that config storage has an invalid configuration.
	names, err := source.ListAll(ctx, "")
	assert.NoError(t, err)
	testName := names[0]
	source.setValue(testName)

	// Reading a config storage with an invalid configuration logs a notice.
	channel := &noticeRecorder{}

	// Copy the config from the source storage to the target storage.
	target := newTestStorage()
	_, err = config.ReplaceStorageContents(ctx, source, target, slog.New(channel))
	assert.NoError(t, err)

	var notices []string
	for _, r := range channel.records {
		r.Attrs(func(a slog.Attr) bool {
			if a.Key == "%config" {
				notices = append(notices, r.Message+" "+a.Value.String())
			}
			return true
		})
	}
	assert.Equal(t, []string{"Missing required data for configuration: %config " + testName}, notices, "notice() called")

	// Test that all configuration is copied correctly and that the value of the config with the
	// invalid configuration has not been copied to the target storage.
	for _, name := range names {
		if name == testName {
			data, err := source.Read(ctx, name)
			assert.NoError(t, err)
			assert.Nil(t, data)
			exists, err := target.Exists(ctx, name)
			assert.NoError(t, err)
			assert.False(t, exists)
		} else {
			want, err := source.Read(ctx, name)
			assert.NoError(t, err)
			got, err := target.Read(ctx, name)
			assert.NoError(t, err)
			assert.Equal(t, want, got)
		}
	}

	// Test that the invalid configuration's name is in the source config storage, but not the
	// target config storage. This ensures that it was not copied.
	sourceNames, err := source.ListAll(ctx, "")
	assert.NoError(t, err)
	assert.True(t, slices.Contains(sourceNames, testName))
	targetNames, err := target.ListAll(ctx, "")
	assert.NoError(t, err)
	assert.False(t, slices.Contains(targetNames, testName))
}

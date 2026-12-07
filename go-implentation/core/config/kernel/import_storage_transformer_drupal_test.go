// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Config/ImportStorageTransformerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ImportStorageTransformerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installConfig(['system']);
//	}
func ImportStorageTransformerTest_setUp(t *testing.T) {
	setUpKernel(t, []string{"config_transformer_test", "system"})
	installConfig(t, "system")
	registerTransformerTest(t)
}

// ImportStorageTransformerTest_testTransform ports:
//
//	public function testTransform(): void {
//	  // Get the raw system.site config and set it in the sync storage.
//	  $rawConfig = $this->config('system.site')->getRawData();
//
//	  $storage = new MemoryStorage();
//	  $this->copyConfig($this->container->get('config.storage'), $storage);
//
//	  $import = $this->container->get('config.import_transformer')->transform($storage);
//	  $config = $import->read('system.site');
//	  // The test subscriber always adds "Arrr" to the current site name.
//	  $this->assertEquals($rawConfig['name'] . ' Arrr', $config['name']);
//	  $this->assertEquals($rawConfig['slogan'], $config['slogan']);
//
//	  // Update the site config in the storage to test a second transformation.
//	  $config['name'] = 'New name';
//	  $config['slogan'] = 'New slogan';
//	  $storage->write('system.site', $config);
//
//	  $import = $this->container->get('config.import_transformer')->transform($storage);
//	  $config = $import->read('system.site');
//	  // The test subscriber always adds "Arrr" to the current site name.
//	  $this->assertEquals($rawConfig['name'] . ' Arrr', $config['name']);
//	  $this->assertEquals('New slogan', $config['slogan']);
//	}
func ImportStorageTransformerTest_testTransform(t *testing.T) {
	ctx := t.Context()
	// Get the raw system.site config and set it in the sync storage.
	rawConfig := kernel.Config("system.site").RawData()

	storage := config.NewMemoryStorage(config.DefaultCollection)
	copyConfig(t, kernel.Active, storage)

	imp, err := importTransformer(t).Transform(ctx, storage)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := imp.Read(ctx, "system.site")
	// The test subscriber always adds "Arrr" to the current site name.
	assert.Equal[any](t, phparray.ScalarString(rawConfig.Value("name"))+" Arrr", c.Value("name"))
	assert.Equal(t, rawConfig.Value("slogan"), c.Value("slogan"))

	// Update the site config in the storage to test a second transformation.
	c.Set("name", "New name")
	c.Set("slogan", "New slogan")
	if _, err := storage.Write(ctx, "system.site", c); err != nil {
		t.Fatal(err)
	}

	imp, err = importTransformer(t).Transform(ctx, storage)
	if err != nil {
		t.Fatal(err)
	}
	c, _ = imp.Read(ctx, "system.site")
	// The test subscriber always adds "Arrr" to the current site name.
	assert.Equal[any](t, phparray.ScalarString(rawConfig.Value("name"))+" Arrr", c.Value("name"))
	assert.Equal[any](t, "New slogan", c.Value("slogan"))
}

// ImportStorageTransformerTest_testTransformLocked ports:
//
//	public function testTransformLocked(): void {
//	  // Mock the request lock not being available.
//	  $lock = $this->createMock('Drupal\Core\Lock\LockBackendInterface');
//	  $lock->expects($this->exactly(2))
//	    ->method('acquire')
//	    ->with(ImportStorageTransformer::LOCK_NAME)
//	    ->willReturn(FALSE);
//	  $lock->expects($this->once())
//	    ->method('wait')
//	    ->with(ImportStorageTransformer::LOCK_NAME);
//
//	  // The import transformer under test.
//	  $transformer = new ImportStorageTransformer(
//	    $this->container->get('event_dispatcher'),
//	    $this->container->get('database'),
//	    $lock,
//	    new NullLockBackend()
//	  );
//
//	  $this->expectException(StorageTransformerException::class);
//	  $this->expectExceptionMessage("Cannot acquire config import transformer lock.");
//	  $transformer->transform(new MemoryStorage());
//	}
func ImportStorageTransformerTest_testTransformLocked(t *testing.T) {
	// Mock the request lock not being available.
	lk := &mockLock{acquire: false}

	// The import transformer under test.
	transformer := config.NewImportStorageTransformer(kernel.Events, kernelDatabase(t), lk, &lock.Null{})

	_, err := transformer.Transform(t.Context(), config.NewMemoryStorage(config.DefaultCollection))
	assert.ErrorIs(t, err, config.ErrStorageTransformer)
	assert.ErrorContains(t, err, "Cannot acquire config import transformer lock.")
	lk.expect(t, config.ImportStorageTransformerLockName, 2, 1, 0)
}

// ImportStorageTransformerTest_testTransformWhileImporting ports:
//
//	public function testTransformWhileImporting(): void {
//	  // Set up the database table with the current active config.
//	  // This simulates the config importer having its transformation done.
//	  $storage = $this->container->get('config.import_transformer')->transform($this->container->get('config.storage'));
//
//	  // Mock the persistent lock being unavailable due to a config import.
//	  $lock = $this->createMock('Drupal\Core\Lock\LockBackendInterface');
//	  $lock->expects($this->once())
//	    ->method('lockMayBeAvailable')
//	    ->with(ConfigImporter::LOCK_NAME)
//	    ->willReturn(FALSE);
//
//	  // The import transformer under test.
//	  $transformer = new ImportStorageTransformer(
//	    $this->container->get('event_dispatcher'),
//	    $this->container->get('database'),
//	    new NullLockBackend(),
//	    $lock
//	  );
//
//	  // Transform an empty memory storage.
//	  $import = $transformer->transform(new MemoryStorage());
//	  // Assert that the transformed storage is the same as the one used to
//	  // set up the simulated config importer.
//	  $this->assertEquals($storage->listAll(), $import->listAll());
//	  $this->assertNotEmpty($import->read('system.site'));
//	}
func ImportStorageTransformerTest_testTransformWhileImporting(t *testing.T) {
	ctx := t.Context()
	// Set up the database table with the current active config. This simulates the config
	// importer having its transformation done.
	storage, err := importTransformer(t).Transform(ctx, kernel.Active)
	if err != nil {
		t.Fatal(err)
	}

	// Mock the persistent lock being unavailable due to a config import.
	lk := &mockLock{acquire: true, mayBeAvailable: false}

	// The import transformer under test.
	transformer := config.NewImportStorageTransformer(kernel.Events, kernelDatabase(t), &lock.Null{}, lk)

	// Transform an empty memory storage.
	imp, err := transformer.Transform(ctx, config.NewMemoryStorage(config.DefaultCollection))
	if err != nil {
		t.Fatal(err)
	}
	// Assert that the transformed storage is the same as the one used to set up the
	// simulated config importer.
	want, _ := storage.ListAll(ctx, "")
	got, _ := imp.ListAll(ctx, "")
	assert.Equal(t, want, got)
	site, _ := imp.Read(ctx, "system.site")
	assert.True(t, site != nil && site.Len() > 0, "assertNotEmpty")
	lk.expect(t, config.ImporterLockName, 0, 0, 1)
}

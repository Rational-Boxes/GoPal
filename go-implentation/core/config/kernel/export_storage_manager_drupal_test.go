// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Config/ExportStorageManagerTest.php.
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

// ExportStorageManagerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installConfig(['system']);
//	}
func ExportStorageManagerTest_setUp(t *testing.T) {
	setUpKernel(t, []string{"config_transformer_test", "system"})
	installConfig(t, "system")
	registerTransformerTest(t)
}

// ExportStorageManagerTest_testGetStorage ports:
//
//	public function testGetStorage(): void {
//	  // Get the raw system.site config and set it in the sync storage.
//	  $rawConfig = $this->config('system.site')->getRawData();
//	  $this->container->get('config.storage.sync')->write('system.site', $rawConfig);
//
//	  // The export storage manager under test.
//	  $manager = new ExportStorageManager(
//	    $this->container->get('config.storage'),
//	    $this->container->get('database'),
//	    $this->container->get('event_dispatcher'),
//	    new NullLockBackend()
//	  );
//
//	  $storage = $manager->getStorage();
//	  $exported = $storage->read('system.site');
//	  // The test subscriber adds "Arrr" to the slogan of the sync config.
//	  $this->assertEquals($rawConfig['name'], $exported['name']);
//	  $this->assertEquals($rawConfig['slogan'] . ' Arrr', $exported['slogan']);
//
//	  // Save the config to active storage so that the transformer can alter it.
//	  $this->config('system.site')
//	    ->set('name', 'New name')
//	    ->set('slogan', 'New slogan')
//	    ->save();
//
//	  // Get the storage again.
//	  $storage = $manager->getStorage();
//	  $exported = $storage->read('system.site');
//	  // The test subscriber adds "Arrr" to the slogan of the sync config.
//	  $this->assertEquals('New name', $exported['name']);
//	  $this->assertEquals($rawConfig['slogan'] . ' Arrr', $exported['slogan']);
//
//	  // Change what the transformer does without changing anything else to assert
//	  // that the event is dispatched every time the storage is needed.
//	  $this->container->get('state')->set('config_transform_test_mail', 'config@drupal.example');
//	  $storage = $manager->getStorage();
//	  $exported = $storage->read('system.site');
//	  // The mail is still set to the value from the beginning.
//	  $this->assertEquals('config@drupal.example', $exported['mail']);
//	}
func ExportStorageManagerTest_testGetStorage(t *testing.T) {
	ctx := t.Context()
	// Get the raw system.site config and set it in the sync storage.
	rawConfig := kernel.Config("system.site").RawData()
	if _, err := syncStorage.Write(ctx, "system.site", rawConfig); err != nil {
		t.Fatal(err)
	}

	// The export storage manager under test.
	manager := config.NewExportStorageManager(kernel.Active, kernelDatabase(t), kernel.Events, &lock.Null{})

	storage, err := manager.Storage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	exported, _ := storage.Read(ctx, "system.site")
	// The test subscriber adds "Arrr" to the slogan of the sync config.
	assert.Equal(t, rawConfig.Value("name"), exported.Value("name"))
	assert.Equal[any](t, phparray.ScalarString(rawConfig.Value("slogan"))+" Arrr", exported.Value("slogan"))

	// Save the config to active storage so that the transformer can alter it.
	c := kernel.Config("system.site")
	if err := c.Set("name", "New name"); err != nil {
		t.Fatal(err)
	}
	if err := c.Set("slogan", "New slogan"); err != nil {
		t.Fatal(err)
	}
	if err := c.Save(ctx); err != nil {
		t.Fatal(err)
	}

	// Get the storage again.
	storage, err = manager.Storage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	exported, _ = storage.Read(ctx, "system.site")
	// The test subscriber adds "Arrr" to the slogan of the sync config.
	assert.Equal[any](t, "New name", exported.Value("name"))
	assert.Equal[any](t, phparray.ScalarString(rawConfig.Value("slogan"))+" Arrr", exported.Value("slogan"))

	// Change what the transformer does without changing anything else to assert that the
	// event is dispatched every time the storage is needed.
	kernel.State["config_transform_test_mail"] = "config@drupal.example"
	storage, err = manager.Storage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	exported, _ = storage.Read(ctx, "system.site")
	// The mail is still set to the value from the beginning.
	assert.Equal[any](t, "config@drupal.example", exported.Value("mail"))
}

// ExportStorageManagerTest_testGetStorageLock ports:
//
//	public function testGetStorageLock(): void {
//	  $lock = $this->createMock('Drupal\Core\Lock\LockBackendInterface');
//	  $lock->expects($this->exactly(2))
//	    ->method('acquire')
//	    ->with(ExportStorageManager::LOCK_NAME)
//	    ->willReturn(FALSE);
//	  $lock->expects($this->once())
//	    ->method('wait')
//	    ->with(ExportStorageManager::LOCK_NAME);
//
//	  // The export storage manager under test.
//	  $manager = new ExportStorageManager(
//	    $this->container->get('config.storage'),
//	    $this->container->get('database'),
//	    $this->container->get('event_dispatcher'),
//	    $lock
//	  );
//
//	  $this->expectException(StorageTransformerException::class);
//	  $this->expectExceptionMessage("Cannot acquire config export transformer lock.");
//	  $manager->getStorage();
//	}
func ExportStorageManagerTest_testGetStorageLock(t *testing.T) {
	lk := &mockLock{acquire: false}

	// The export storage manager under test.
	manager := config.NewExportStorageManager(kernel.Active, kernelDatabase(t), kernel.Events, lk)

	_, err := manager.Storage(t.Context())
	assert.ErrorIs(t, err, config.ErrStorageTransformer)
	assert.ErrorContains(t, err, "Cannot acquire config export transformer lock.")
	lk.expect(t, config.ExportStorageManagerLockName, 2, 1, 0)
}

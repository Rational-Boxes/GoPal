// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Config/FileStorageFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	coresite "github.com/Rational-Boxes/GoPal/go-implentation/core/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FileStorageFactoryTest_testGetSync ports:
//
//	public function testGetSync(): void {
//
//	  // Write some random data to the sync storage.
//	  $name = $this->randomMachineName();
//	  $data = (array) $this->getRandomGenerator()->object();
//	  $storage = new FileStorage(Settings::get('config_sync_directory'));
//	  $storage->write($name, $data);
//
//	  // Get the sync storage and read from it.
//	  $sync = FileStorageFactory::getSync();
//	  $this->assertEquals($data, $sync->read($name));
//
//	  // Unset the sync directory setting.
//	  $settings = Settings::getInstance() ? Settings::getAll() : [];
//	  unset($settings['config_sync_directory']);
//	  new Settings($settings);
//
//	  // On an empty settings there is an exception thrown.
//	  $this->expectException(ConfigDirectoryNotDefinedException::class);
//	  $this->expectExceptionMessage('The config sync directory is not defined in $settings["config_sync_directory"]');
//	  FileStorageFactory::getSync();
//	}
func FileStorageFactoryTest_testGetSync(t *testing.T) {
	setUpKernel(t, nil)
	ctx := t.Context()

	// Write some random data to the sync storage.
	name := testkit.RandomMachineName(t, 8)
	data := phparray.Of("a", testkit.RandomString(t, 8), "b", testkit.RandomString(t, 8))
	settings := kernelSettings(t)
	storage := config.NewFileStorage(phparray.ScalarString(settings.Get("config_sync_directory", nil)), config.DefaultCollection)
	if _, err := storage.Write(ctx, name, data); err != nil {
		t.Fatal(err)
	}

	// Get the sync storage and read from it.
	sync, err := config.FileStorageFactorySync(settings)
	if err != nil {
		t.Fatal(err)
	}
	got, err := sync.Read(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, data, got)

	// Unset the sync directory setting.
	all := settings.All()
	all.Delete("config_sync_directory")
	settings = coresite.New(all, coresite.Options{})

	// On an empty settings there is an exception thrown.
	_, err = config.FileStorageFactorySync(settings)
	assert.ErrorIs(t, err, config.ErrConfigDirectoryNotDefined)
	assert.ErrorContains(t, err, `The config sync directory is not defined in $settings["config_sync_directory"]`)
}

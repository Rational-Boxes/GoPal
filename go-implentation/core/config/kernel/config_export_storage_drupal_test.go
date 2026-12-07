// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Config/ConfigExportStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package kernel_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ConfigExportStorageTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installConfig(['system', 'config_test']);
//	}
func ConfigExportStorageTest_setUp(t *testing.T) {
	setUpKernel(t, []string{"system", "config_test"})
	installConfig(t, "system", "config_test")
}

// ConfigExportStorageTest_testExportStorage ports:
//
//	public function testExportStorage(): void {
//	  /** @var \Drupal\Core\Config\StorageInterface $active */
//	  $active = $this->container->get('config.storage');
//	  /** @var \Drupal\Core\Config\StorageInterface $export */
//	  $export = $this->container->get('config.storage.export');
//
//	  // Test that the active and the export storage contain the same config.
//	  $this->assertNotEmpty($active->listAll());
//	  $this->assertEquals($active->listAll(), $export->listAll());
//	  foreach ($active->listAll() as $name) {
//	    $this->assertEquals($active->read($name), $export->read($name));
//	  }
//
//	  // Test that the export storage is read-only.
//	  $this->expectException(\BadMethodCallException::class);
//	  $export->deleteAll();
//	}
func ConfigExportStorageTest_testExportStorage(t *testing.T) {
	ctx := t.Context()
	// adapt: config.storage is the kernel's active storage copied to the "config" table.
	active := databaseActive(t)
	export := exportStorage(t, active)

	// Test that the active and the export storage contain the same config.
	names, err := active.ListAll(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	assert.True(t, len(names) > 0, "assertNotEmpty")
	exported, err := export.ListAll(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, names, exported)
	for _, name := range names {
		a, _ := active.Read(ctx, name)
		e, _ := export.Read(ctx, name)
		assert.Equal(t, a, e)
	}

	// Test that the export storage is read-only.
	_, err = export.DeleteAll(ctx, "")
	assert.ErrorIs(t, err, config.ErrReadOnly)
}

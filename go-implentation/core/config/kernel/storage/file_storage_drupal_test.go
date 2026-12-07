// Ported from Drupal 11.4.14 core/tests/Drupal/KernelTests/Core/Config/Storage/FileStorageTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package storage_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// FileStorageTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  // Create a directory.
//	  $this->directory = PublicStream::basePath() . '/config';
//	  $this->storage = new FileStorage($this->directory);
//	  $this->invalidStorage = new FileStorage($this->directory . '/nonexisting');
//
//	  // FileStorage::listAll() requires other configuration data to exist.
//	  $this->storage->write('system.performance', $this->config('system.performance')->get());
//	  $this->storage->write('core.extension', ['module' => []]);
//	}
func FileStorageTest_setUp(t *testing.T) {
	// adapt: PublicStream::basePath() is a temporary directory.
	fileDirectory = filepath.Join(t.TempDir(), "config")
	fs := config.NewFileStorage(fileDirectory, config.DefaultCollection)
	storage = fs
	invalidStorage = config.NewFileStorage(fileDirectory+"/nonexisting", config.DefaultCollection)
	readRaw = func(t *testing.T, name string) any {
		t.Helper()
		raw, err := os.ReadFile(fs.FilePath(name))
		if err != nil {
			t.Fatal(err)
		}
		v, err := serialization.YAMLDecode(string(raw))
		if err != nil {
			t.Fatal(err)
		}
		return v
	}

	// FileStorage::listAll() requires other configuration data to exist.
	// adapt: no module is installed, so $this->config('system.performance')->get() is an
	// empty array.
	write(t, storage, "system.performance", phparray.New())
	write(t, storage, "core.extension", phparray.Of("module", phparray.New()))
}

// FileStorageTest_testListAll ports:
//
//	public function testListAll(): void {
//	  $expected_files = [
//	    'core.extension',
//	    'system.performance',
//	  ];
//
//	  $config_files = $this->storage->listAll();
//	  $this->assertSame($expected_files, $config_files, 'Relative path, two config files found.');
//
//	  // @todo https://www.drupal.org/node/2666954 FileStorage::listAll() is
//	  //   case-sensitive. However, \Drupal\Core\Config\DatabaseStorage::listAll()
//	  //   is case-insensitive.
//	  $this->assertSame(['system.performance'], $this->storage->listAll('system'), 'The FileStorage::listAll() with prefix works.');
//	  $this->assertSame([], $this->storage->listAll('System'), 'The FileStorage::listAll() is case sensitive.');
//	}
func FileStorageTest_testListAll(t *testing.T) {
	expectedFiles := []string{"core.extension", "system.performance"}

	assert.Same(t, expectedFiles, listAll(t, storage, ""), "Relative path, two config files found.")

	// @todo https://www.drupal.org/node/2666954 FileStorage::listAll() is case-sensitive.
	//   However, \Drupal\Core\Config\DatabaseStorage::listAll() is case-insensitive.
	assert.Same(t, []string{"system.performance"}, listAll(t, storage, "system"), "The FileStorage::listAll() with prefix works.")
	assert.Same(t, []string{}, listAll(t, storage, "System"), "The FileStorage::listAll() is case sensitive.")
}

// FileStorageTest_testUnsupportedDataTypeConfigException ports:
//
//	public function testUnsupportedDataTypeConfigException(): void {
//	  $name = 'core.extension';
//	  $path = $this->storage->getFilePath($name);
//	  $this->expectException(UnsupportedDataTypeConfigException::class);
//	  $this->expectExceptionMessageMatches("@Invalid data type in config $name, found in file $path: @");
//	  file_put_contents($path, PHP_EOL . 'foo : @bar', FILE_APPEND);
//	  $this->storage->read($name);
//	}
func FileStorageTest_testUnsupportedDataTypeConfigException(t *testing.T) {
	name := "core.extension"
	path := storage.(*config.FileStorage).FilePath(name)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("\nfoo : @bar"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	_, err = storage.Read(t.Context(), name)
	assert.ErrorIs(t, err, config.ErrUnsupportedDataType)
	assert.ErrorContains(t, err, "Invalid data type in config "+name+", found in file "+path+": ")
}

// fileDirectory is $this->directory.
var fileDirectory string

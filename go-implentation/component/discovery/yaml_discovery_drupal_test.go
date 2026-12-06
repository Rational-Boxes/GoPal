// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Discovery/YamlDiscoveryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package discovery_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// YamlDiscoveryTest_setUp ports:
//
//	protected function setUp(): void {
//	  // Ensure that FileCacheFactory has a prefix.
//	  FileCacheFactory::setPrefix('prefix');
//	}
func YamlDiscoveryTest_setUp(t *testing.T) {
	// adapt: FileCacheFactory::setPrefix('prefix') has no counterpart: Gopal does not cache
	// discovery in FileCache (doc 03).
}

// YamlDiscoveryTest_testDiscovery ports:
//
//	public function testDiscovery(): void {
//	  vfsStreamWrapper::register();
//	  $root = new vfsStreamDirectory('modules');
//	  vfsStreamWrapper::setRoot($root);
//	  $url = vfsStream::url('modules');
//
//	  mkdir($url . '/test_1');
//	  file_put_contents($url . '/test_1/test_1.test.yml', 'name: test');
//	  file_put_contents($url . '/test_1/test_2.test.yml', 'name: test');
//
//	  mkdir($url . '/test_2');
//	  file_put_contents($url . '/test_2/test_3.test.yml', 'name: test');
//	  // Write an empty YAML file.
//	  file_put_contents($url . '/test_2/test_4.test.yml', '');
//
//	  // Set up the directories to search.
//	  $directories = [
//	    'test_1' => $url . '/test_1',
//	    'test_2' => $url . '/test_1',
//	    'test_3' => $url . '/test_2',
//	    'test_4' => $url . '/test_2',
//	  ];
//
//	  $discovery = new YamlDiscovery('test', $directories);
//	  $data = $discovery->findAll();
//
//	  $this->assertCount(4, $data);
//	  $this->assertArrayHasKey('test_1', $data);
//	  $this->assertArrayHasKey('test_2', $data);
//	  $this->assertArrayHasKey('test_3', $data);
//	  $this->assertArrayHasKey('test_4', $data);
//
//	  foreach (['test_1', 'test_2', 'test_3'] as $key) {
//	    $this->assertArrayHasKey('name', $data[$key]);
//	    $this->assertEquals('test', $data[$key]['name']);
//	  }
//
//	  $this->assertSame([], $data['test_4']);
//	}
func YamlDiscoveryTest_testDiscovery(t *testing.T) {
	// adapt: vfsStreamWrapper -> t.TempDir().
	url := filepath.Join(t.TempDir(), "modules")
	assert.NoError(t, os.MkdirAll(filepath.Join(url, "test_1"), 0o755))
	assert.NoError(t, os.WriteFile(url+"/test_1/test_1.test.yml", []byte("name: test"), 0o644))
	assert.NoError(t, os.WriteFile(url+"/test_1/test_2.test.yml", []byte("name: test"), 0o644))
	assert.NoError(t, os.MkdirAll(filepath.Join(url, "test_2"), 0o755))
	assert.NoError(t, os.WriteFile(url+"/test_2/test_3.test.yml", []byte("name: test"), 0o644))
	// Write an empty YAML file.
	assert.NoError(t, os.WriteFile(url+"/test_2/test_4.test.yml", []byte(""), 0o644))

	// Set up the directories to search.
	directories := []discovery.Provider{
		{Name: "test_1", Directories: []string{url + "/test_1"}},
		{Name: "test_2", Directories: []string{url + "/test_1"}},
		{Name: "test_3", Directories: []string{url + "/test_2"}},
		{Name: "test_4", Directories: []string{url + "/test_2"}},
	}

	d := discovery.NewYamlDiscovery("test", directories)
	data, err := d.FindAll()
	assert.NoError(t, err)

	assert.Equal(t, 4, data.Len())
	assert.True(t, data.Has("test_1"))
	assert.True(t, data.Has("test_2"))
	assert.True(t, data.Has("test_3"))
	assert.True(t, data.Has("test_4"))

	for _, key := range []string{"test_1", "test_2", "test_3"} {
		entry, _ := data.Value(key).(*phparray.Array)
		assert.True(t, entry.Has("name"), "assertArrayHasKey('name', $data['"+key+"'])")
		assert.Equal(t, any("test"), entry.Value("name"))
	}

	assert.Same(t, phparray.New(), data.Value("test_4"))
}

// YamlDiscoveryTest_testForBrokenYml ports:
//
//	public function testForBrokenYml(): void {
//	  vfsStreamWrapper::register();
//	  $root = new vfsStreamDirectory('modules');
//	  vfsStreamWrapper::setRoot($root);
//	  $url = vfsStream::url('modules');
//
//	  mkdir($url . '/test_broken');
//	  file_put_contents($url . '/test_broken/test_broken.test.yml', "broken:\n:");
//
//	  $this->expectException(InvalidDataTypeException::class);
//	  $this->expectExceptionMessage('vfs://modules/test_broken/test_broken.test.yml');
//
//	  $directories = ['test_broken' => $url . '/test_broken'];
//	  $discovery = new YamlDiscovery('test', $directories);
//	  $discovery->findAll();
//	}
func YamlDiscoveryTest_testForBrokenYml(t *testing.T) {
	url := filepath.Join(t.TempDir(), "modules")
	assert.NoError(t, os.MkdirAll(filepath.Join(url, "test_broken"), 0o755))
	assert.NoError(t, os.WriteFile(url+"/test_broken/test_broken.test.yml", []byte("broken:\n:"), 0o644))

	directories := []discovery.Provider{{Name: "test_broken", Directories: []string{url + "/test_broken"}}}
	_, err := discovery.NewYamlDiscovery("test", directories).FindAll()
	assert.ErrorIs(t, err, serialization.ErrInvalidDataType)
	assert.ErrorContains(t, err, url+"/test_broken/test_broken.test.yml")
}

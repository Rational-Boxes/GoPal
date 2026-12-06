// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Discovery/YamlDirectoryDiscoveryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package discovery_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/discovery"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// tree is a vfsStream directory structure: string values are files, trees are directories.
type tree map[string]any

// setupTree is vfsStream::setup($name, NULL, $structure) under a temporary directory; it
// returns the root, the counterpart of vfsStream::url($name).
func setupTree(t *testing.T, name string, structure tree) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), name)
	writeTree(t, root, structure)
	return root
}

func writeTree(t *testing.T, dir string, structure tree) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, v := range structure {
		path := filepath.Join(dir, name)
		switch x := v.(type) {
		case tree:
			writeTree(t, path, x)
		case string:
			if err := os.WriteFile(path, []byte(x), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// sub is $array[$key] for a nested array (nil when missing).
func sub(a *phparray.Array, key any) *phparray.Array {
	v, _ := a.Value(key).(*phparray.Array)
	return v
}

func item(pairs ...any) *phparray.Array { return phparray.Of(pairs...) }

// YamlDirectoryDiscoveryTest_setUp ports:
//
//	protected function setUp(): void {
//	  // Ensure that FileCacheFactory has a prefix.
//	  FileCacheFactory::setPrefix('prefix');
//	}
func YamlDirectoryDiscoveryTest_setUp(t *testing.T) {
	// adapt: FileCacheFactory::setPrefix('prefix') has no counterpart: Gopal does not cache
	// discovery in FileCache (doc 03).
}

// YamlDirectoryDiscoveryTest_testDiscovery ports:
//
//	public function testDiscovery(): void {
//	  vfsStream::setup('modules', NULL, [
//	    'test_1' => [
//	      'subdir1' => [
//	        'item_1.test.yml' => "id: item1\nname: 'test1 item 1'",
//	      ],
//	      'subdir2' => [
//	        'item_2.test.yml' => "id: item2\nname: 'test1 item 2'",
//	      ],
//	    ],
//	    'test_2' => [
//	      'subdir1' => [
//	        'item_3.test.yml' => "id: item3\nname: 'test2 item 3'",
//	      ],
//	      'subdir2' => [],
//	    ],
//	    'test_3' => [],
//	    'test_4' => [
//	      'subdir1' => [
//	        'item_4.test.yml' => "id: item4\nname: 'test4 item 4'",
//	        'item_5.test.yml' => "id: item5\nname: 'test4 item 5'",
//	        'item_6.test.yml' => "id: item6\nname: 'test4 item 6'",
//	      ],
//	    ],
//	  ]);
//
//	  // Set up the directories to search.
//	  $directories = [
//	    // Multiple directories both with valid items.
//	    'test_1' => [
//	      vfsStream::url('modules/test_1/subdir1'),
//	      vfsStream::url('modules/test_1/subdir2'),
//	    ],
//	    // The subdir2 directory is empty.
//	    'test_2' => [
//	      vfsStream::url('modules/test_2/subdir1'),
//	      vfsStream::url('modules/test_2/subdir2'),
//	    ],
//	    // Directories that do not exist.
//	    'test_3' => [
//	      vfsStream::url('modules/test_3/subdir1'),
//	      vfsStream::url('modules/test_3/subdir2'),
//	    ],
//	    // A single directory.
//	    'test_4' => vfsStream::url('modules/test_4/subdir1'),
//	  ];
//
//	  $discovery = new YamlDirectoryDiscovery($directories, 'test');
//	  $data = $discovery->findAll();
//
//	  // The file path is dependent on the operating system, so we adjust the
//	  // directory separator.
//	  $this->assertSame(
//	    [
//	      'id' => 'item1',
//	      'name' => 'test1 item 1',
//	      YamlDirectoryDiscovery::FILE_KEY => 'vfs://modules/test_1/subdir1' . DIRECTORY_SEPARATOR . 'item_1.test.yml',
//	    ],
//	    $data['test_1']['item1'],
//	  );
//	  $this->assertSame(
//	    [
//	      'id' => 'item2',
//	      'name' => 'test1 item 2',
//	      YamlDirectoryDiscovery::FILE_KEY => 'vfs://modules/test_1/subdir2' . DIRECTORY_SEPARATOR . 'item_2.test.yml',
//	    ],
//	    $data['test_1']['item2'],
//	  );
//	  $this->assertCount(2, $data['test_1']);
//
//	  $this->assertSame(
//	    [
//	      'id' => 'item3',
//	      'name' => 'test2 item 3',
//	      YamlDirectoryDiscovery::FILE_KEY => 'vfs://modules/test_2/subdir1' . DIRECTORY_SEPARATOR . 'item_3.test.yml',
//	    ],
//	    $data['test_2']['item3'],
//	  );
//	  $this->assertCount(1, $data['test_2']);
//
//	  $this->assertArrayNotHasKey('test_3', $data, 'test_3 provides 0 items');
//
//	  $this->assertSame(
//	    [
//	      'id' => 'item4',
//	      'name' => 'test4 item 4',
//	      YamlDirectoryDiscovery::FILE_KEY => 'vfs://modules/test_4/subdir1' . DIRECTORY_SEPARATOR . 'item_4.test.yml',
//	    ],
//	    $data['test_4']['item4'],
//	  );
//	  $this->assertSame(
//	    [
//	      'id' => 'item5',
//	      'name' => 'test4 item 5',
//	      YamlDirectoryDiscovery::FILE_KEY => 'vfs://modules/test_4/subdir1' . DIRECTORY_SEPARATOR . 'item_5.test.yml',
//	    ],
//	    $data['test_4']['item5'],
//	  );
//	  $this->assertSame(
//	    [
//	      'id' => 'item6',
//	      'name' => 'test4 item 6',
//	      YamlDirectoryDiscovery::FILE_KEY => 'vfs://modules/test_4/subdir1' . DIRECTORY_SEPARATOR . 'item_6.test.yml',
//	    ],
//	    $data['test_4']['item6'],
//	  );
//	  $this->assertCount(3, $data['test_4']);
//	}
func YamlDirectoryDiscoveryTest_testDiscovery(t *testing.T) {
	// adapt: vfsStream -> t.TempDir(); $directories -> []discovery.Provider.
	modules := setupTree(t, "modules", tree{
		"test_1": tree{
			"subdir1": tree{
				"item_1.test.yml": "id: item1\nname: 'test1 item 1'",
			},
			"subdir2": tree{
				"item_2.test.yml": "id: item2\nname: 'test1 item 2'",
			},
		},
		"test_2": tree{
			"subdir1": tree{
				"item_3.test.yml": "id: item3\nname: 'test2 item 3'",
			},
			"subdir2": tree{},
		},
		"test_3": tree{},
		"test_4": tree{
			"subdir1": tree{
				"item_4.test.yml": "id: item4\nname: 'test4 item 4'",
				"item_5.test.yml": "id: item5\nname: 'test4 item 5'",
				"item_6.test.yml": "id: item6\nname: 'test4 item 6'",
			},
		},
	})
	url := func(p string) string { return filepath.Join(modules, filepath.FromSlash(p)) }

	// Set up the directories to search.
	directories := []discovery.Provider{
		// Multiple directories both with valid items.
		{Name: "test_1", Directories: []string{url("test_1/subdir1"), url("test_1/subdir2")}},
		// The subdir2 directory is empty.
		{Name: "test_2", Directories: []string{url("test_2/subdir1"), url("test_2/subdir2")}},
		// Directories that do not exist.
		{Name: "test_3", Directories: []string{url("test_3/subdir1"), url("test_3/subdir2")}},
		// A single directory.
		{Name: "test_4", Directories: []string{url("test_4/subdir1")}},
	}

	d := discovery.NewYamlDirectoryDiscovery(directories, "test", "")
	data, err := d.FindAll()
	assert.NoError(t, err)

	assert.Same(t, item("id", "item1", "name", "test1 item 1", discovery.FileKey, url("test_1/subdir1")+string(filepath.Separator)+"item_1.test.yml"), sub(sub(data, "test_1"), "item1"))
	assert.Same(t, item("id", "item2", "name", "test1 item 2", discovery.FileKey, url("test_1/subdir2")+string(filepath.Separator)+"item_2.test.yml"), sub(sub(data, "test_1"), "item2"))
	assert.Equal(t, 2, sub(data, "test_1").Len())

	assert.Same(t, item("id", "item3", "name", "test2 item 3", discovery.FileKey, url("test_2/subdir1")+string(filepath.Separator)+"item_3.test.yml"), sub(sub(data, "test_2"), "item3"))
	assert.Equal(t, 1, sub(data, "test_2").Len())

	assert.False(t, data.Has("test_3"), "test_3 provides 0 items")

	assert.Same(t, item("id", "item4", "name", "test4 item 4", discovery.FileKey, url("test_4/subdir1")+string(filepath.Separator)+"item_4.test.yml"), sub(sub(data, "test_4"), "item4"))
	assert.Same(t, item("id", "item5", "name", "test4 item 5", discovery.FileKey, url("test_4/subdir1")+string(filepath.Separator)+"item_5.test.yml"), sub(sub(data, "test_4"), "item5"))
	assert.Same(t, item("id", "item6", "name", "test4 item 6", discovery.FileKey, url("test_4/subdir1")+string(filepath.Separator)+"item_6.test.yml"), sub(sub(data, "test_4"), "item6"))
	assert.Equal(t, 3, sub(data, "test_4").Len())
}

// YamlDirectoryDiscoveryTest_testDiscoveryAlternateId ports:
//
//	public function testDiscoveryAlternateId(): void {
//	  vfsStream::setup('modules', NULL, [
//	    'test_1' => [
//	      'item_1.test.yml' => "alt_id: item1\nid: ignored",
//	    ],
//	  ]);
//
//	  // Set up the directories to search.
//	  $directories = ['test_1' => vfsStream::url('modules/test_1')];
//
//	  $discovery = new YamlDirectoryDiscovery($directories, 'test', 'alt_id');
//	  $data = $discovery->findAll();
//
//	  $this->assertSame(
//	    [
//	      'alt_id' => 'item1',
//	      'id' => 'ignored',
//	      YamlDirectoryDiscovery::FILE_KEY => 'vfs://modules/test_1' . DIRECTORY_SEPARATOR . 'item_1.test.yml',
//	    ],
//	    $data['test_1']['item1'],
//	  );
//	  $this->assertCount(1, $data['test_1']);
//	}
func YamlDirectoryDiscoveryTest_testDiscoveryAlternateId(t *testing.T) {
	modules := setupTree(t, "modules", tree{
		"test_1": tree{
			"item_1.test.yml": "alt_id: item1\nid: ignored",
		},
	})
	directories := []discovery.Provider{{Name: "test_1", Directories: []string{filepath.Join(modules, "test_1")}}}
	d := discovery.NewYamlDirectoryDiscovery(directories, "test", "alt_id")
	data, err := d.FindAll()
	assert.NoError(t, err)
	assert.Same(t, item("alt_id", "item1", "id", "ignored", discovery.FileKey, filepath.Join(modules, "test_1")+string(filepath.Separator)+"item_1.test.yml"), sub(sub(data, "test_1"), "item1"))
	assert.Equal(t, 1, sub(data, "test_1").Len())
}

// YamlDirectoryDiscoveryTest_testDiscoveryNoIdException ports:
//
//	public function testDiscoveryNoIdException(): void {
//	  $this->expectException(DiscoveryException::class);
//	  $this->expectExceptionMessage('The vfs://modules/test_1' . DIRECTORY_SEPARATOR . 'item_1.test.yml contains no data in the identifier key \'id\'');
//	  vfsStream::setup('modules', NULL, [
//	    'test_1' => [
//	      'item_1.test.yml' => "",
//	    ],
//	  ]);
//
//	  // Set up the directories to search.
//	  $directories = ['test_1' => vfsStream::url('modules/test_1')];
//
//	  $discovery = new YamlDirectoryDiscovery($directories, 'test');
//	  $discovery->findAll();
//	}
func YamlDirectoryDiscoveryTest_testDiscoveryNoIdException(t *testing.T) {
	modules := setupTree(t, "modules", tree{
		"test_1": tree{
			"item_1.test.yml": "",
		},
	})
	directories := []discovery.Provider{{Name: "test_1", Directories: []string{filepath.Join(modules, "test_1")}}}
	_, err := discovery.NewYamlDirectoryDiscovery(directories, "test", "").FindAll()
	assert.ErrorIs(t, err, discovery.ErrDiscovery)
	assert.ErrorContains(t, err, "The "+filepath.Join(modules, "test_1")+string(filepath.Separator)+"item_1.test.yml contains no data in the identifier key 'id'")
}

// YamlDirectoryDiscoveryTest_testDiscoveryInvalidYamlException ports:
//
//	public function testDiscoveryInvalidYamlException(): void {
//	  $this->expectException(DiscoveryException::class);
//	  $this->expectExceptionMessage('The vfs://modules/test_1' . DIRECTORY_SEPARATOR . 'item_1.test.yml contains invalid YAML');
//	  vfsStream::setup('modules', NULL, [
//	    'test_1' => [
//	      'item_1.test.yml' => "id: invalid\nfoo : [bar}",
//	    ],
//	  ]);
//
//	  // Set up the directories to search.
//	  $directories = ['test_1' => vfsStream::url('modules/test_1')];
//
//	  $discovery = new YamlDirectoryDiscovery($directories, 'test');
//	  $discovery->findAll();
//	}
func YamlDirectoryDiscoveryTest_testDiscoveryInvalidYamlException(t *testing.T) {
	modules := setupTree(t, "modules", tree{
		"test_1": tree{
			"item_1.test.yml": "id: invalid\nfoo : [bar}",
		},
	})
	directories := []discovery.Provider{{Name: "test_1", Directories: []string{filepath.Join(modules, "test_1")}}}
	_, err := discovery.NewYamlDirectoryDiscovery(directories, "test", "").FindAll()
	assert.ErrorIs(t, err, discovery.ErrDiscovery)
	assert.ErrorContains(t, err, "The "+filepath.Join(modules, "test_1")+string(filepath.Separator)+"item_1.test.yml contains invalid YAML")
}

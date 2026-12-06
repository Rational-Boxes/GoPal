// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ExtensionListTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"context"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// The prophecy mocks of getMocks(): a cache that always misses, a state that has nothing,
// a module handler whose alter() does nothing. Other methods are not called.
type missCache struct{ cache.Backend }

func (missCache) Get(context.Context, string, bool) (*cache.Item, error)  { return nil, nil }
func (missCache) Set(context.Context, string, any, int64, []string) error { return nil }
func (missCache) Delete(context.Context, string) error                    { return nil }

type emptyState struct{}

func (emptyState) Get(context.Context, string, any) (any, error) { return nil, nil }
func (emptyState) Set(context.Context, string, any) error        { return nil }
func (emptyState) Delete(context.Context, string) error          { return nil }

type noAlter struct{}

func (noAlter) Alter(context.Context, string, any, any, any) error { return nil }

// yamlInfoParser is the mocked parse(): Yaml::decode() of the file under the root.
type yamlInfoParser struct{ root fs.FS }

func (p yamlInfoParser) Parse(filename string) (*phparray.Array, error) {
	raw, err := fs.ReadFile(p.root, filename)
	if err != nil {
		return nil, err
	}
	v, err := serialization.YAMLDecode(string(raw))
	if err != nil {
		return nil, err
	}
	a, _ := v.(*phparray.Array)
	return a, nil
}

// scanResult is the mocked ExtensionDiscovery: scan('test_extension') returns the list.
type scanResult []*extension.Extension

func (s scanResult) Scan(kind string) ([]*extension.Extension, error) {
	if kind != "test_extension" {
		return nil, nil
	}
	return s, nil
}

// testExtensionList is the TestExtension subclass: settable installed names and discovery.
type testExtensionList struct {
	*extension.List
	installed []string
}

func newTestExtensionList(root fs.FS, parser extension.InfoParserInterface, discovery extension.Scanner) *testExtensionList {
	l := &testExtensionList{List: extension.NewList(root, "test_extension", missCache{}, parser, noAlter{}, emptyState{}, "testing")}
	l.InstalledNames = func(context.Context) ([]string, error) { return l.installed, nil }
	l.Discovery = func() extension.Scanner { return discovery }
	return l
}

// setupTestExtensionList is the PHP helper.
func setupTestExtensionList(t *testing.T, names []string, additional *phparray.Array) *testExtensionList {
	t.Helper()
	dir := t.TempDir()
	var scan scanResult
	root := os.DirFS(dir)
	for _, name := range names {
		info := testkit.Parse("name", "test name", "type", "test_extension", "core", "8.x")
		if additional != nil {
			for _, k := range additional.Keys() {
				if !info.Has(k) {
					info.Set(k, additional.Value(k))
				}
			}
		}
		yaml, err := serialization.YAMLEncode(info)
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, "example", name, name+".info.yml")
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		mtime := time.Unix(123456789, 0)
		if err := os.Chtimes(file, mtime, mtime); err != nil {
			t.Fatal(err)
		}
		scan = append(scan, extension.NewExtension(root, "test_extension", "example/"+name+"/"+name+".info.yml", ""))
	}
	return newTestExtensionList(root, yamlInfoParser{root}, scan)
}

func testInfo() *phparray.Array {
	return testkit.Parse("type", "test_extension", "core", "8.x", "name", "test name", "mtime", 123456789)
}

// ExtensionListTest_testGetNameWithNonExistingExtension ports:
//
//	public function testGetNameWithNonExistingExtension(): void {
//	  [$cache, $info_parser, $module_handler, $state] = $this->getMocks();
//	  $test_extension_list = new TestExtension($this->randomMachineName(), 'test_extension', $cache->reveal(), $info_parser->reveal(), $module_handler->reveal(), $state->reveal(), 'testing');
//
//	  $extension_discovery = $this->prophesize(ExtensionDiscovery::class);
//	  $extension_discovery->scan('test_extension')->willReturn([]);
//	  $test_extension_list->setExtensionDiscovery($extension_discovery->reveal());
//
//	  $this->expectException(UnknownExtensionException::class);
//	  $test_extension_list->getName('test_name');
//	}
func ExtensionListTest_testGetNameWithNonExistingExtension(t *testing.T) {
	l := newTestExtensionList(os.DirFS(testkit.RandomMachineName(t, 8)), yamlInfoParser{}, scanResult{})
	_, err := l.Name(context.Background(), "test_name")
	assert.ErrorIs(t, err, extension.ErrUnknownExtension)
}

// ExtensionListTest_testGetName ports:
//
//	public function testGetName(): void {
//	  $test_extension_list = $this->setupTestExtensionList();
//
//	  $this->assertEquals('test name', $test_extension_list->getName('test_name'));
//	}
func ExtensionListTest_testGetName(t *testing.T) {
	l := setupTestExtensionList(t, []string{"test_name"}, nil)
	name, err := l.Name(context.Background(), "test_name")
	assert.NoError(t, err)
	assert.Equal(t, any("test name"), name)
}

// ExtensionListTest_testGetWithNonExistingExtension ports:
//
//	public function testGetWithNonExistingExtension(): void {
//	  [$cache, $info_parser, $module_handler, $state] = $this->getMocks();
//	  $test_extension_list = new TestExtension($this->randomMachineName(), 'test_extension', $cache->reveal(), $info_parser->reveal(), $module_handler->reveal(), $state->reveal(), 'testing');
//
//	  $extension_discovery = $this->prophesize(ExtensionDiscovery::class);
//	  $extension_discovery->scan('test_extension')->willReturn([]);
//	  $test_extension_list->setExtensionDiscovery($extension_discovery->reveal());
//
//	  $this->expectException(UnknownExtensionException::class);
//	  $test_extension_list->get('test_name');
//	}
func ExtensionListTest_testGetWithNonExistingExtension(t *testing.T) {
	l := newTestExtensionList(os.DirFS(testkit.RandomMachineName(t, 8)), yamlInfoParser{}, scanResult{})
	_, err := l.Get(context.Background(), "test_name")
	assert.ErrorIs(t, err, extension.ErrUnknownExtension)
}

// ExtensionListTest_testGet ports:
//
//	public function testGet(): void {
//	  $test_extension_list = $this->setupTestExtensionList();
//
//	  $extension = $test_extension_list->get('test_name');
//	  $this->assertInstanceOf(Extension::class, $extension);
//	  $this->assertEquals('test_name', $extension->getName());
//	}
func ExtensionListTest_testGet(t *testing.T) {
	l := setupTestExtensionList(t, []string{"test_name"}, nil)
	e, err := l.Get(context.Background(), "test_name")
	if assert.NoError(t, err) {
		assert.Same(t, "test_name", e.Name())
	}
}

// ExtensionListTest_testGetList ports:
//
//	public function testGetList(): void {
//	  $test_extension_list = $this->setupTestExtensionList();
//
//	  $extensions = $test_extension_list->getList();
//	  $this->assertCount(1, $extensions);
//	  $this->assertEquals('test_name', $extensions['test_name']->getName());
//	}
func ExtensionListTest_testGetList(t *testing.T) {
	l := setupTestExtensionList(t, []string{"test_name"}, nil)
	list, err := l.GetList(context.Background(), false)
	if assert.NoError(t, err) {
		assert.Same(t, 1, list.Len())
		assert.Same(t, "test_name", list.Get("test_name").Name())
	}
}

// ExtensionListTest_testGetExtensionInfo ports:
//
//	public function testGetExtensionInfo(): void {
//	  $test_extension_list = $this->setupTestExtensionList();
//	  $test_extension_list->setInstalledExtensions(['test_name']);
//
//	  $info = $test_extension_list->getExtensionInfo('test_name');
//	  $this->assertEquals([
//	    'type' => 'test_extension',
//	    'core' => '8.x',
//	    'name' => 'test name',
//	    'mtime' => 123456789,
//	  ], $info);
//	}
func ExtensionListTest_testGetExtensionInfo(t *testing.T) {
	l := setupTestExtensionList(t, []string{"test_name"}, nil)
	l.installed = []string{"test_name"}
	info, err := l.ExtensionInfo(context.Background(), "test_name")
	assert.NoError(t, err)
	assert.Equal(t, any(testInfo()), any(info))
}

// ExtensionListTest_testGetAllAvailableInfo ports:
//
//	public function testGetAllAvailableInfo(): void {
//	  $test_extension_list = $this->setupTestExtensionList();
//
//	  $infos = $test_extension_list->getAllAvailableInfo();
//	  $this->assertEquals([
//	    'test_name' => [
//	      'type' => 'test_extension',
//	      'core' => '8.x',
//	      'name' => 'test name',
//	      'mtime' => 123456789,
//	    ],
//	  ], $infos);
//	}
func ExtensionListTest_testGetAllAvailableInfo(t *testing.T) {
	l := setupTestExtensionList(t, []string{"test_name"}, nil)
	infos, err := l.AllAvailableInfo(context.Background())
	assert.NoError(t, err)
	want := phparray.New()
	want.Set("test_name", testInfo())
	assert.Equal(t, any(want), any(infos))
}

// ExtensionListTest_testGetAllInstalledInfo ports:
//
//	public function testGetAllInstalledInfo(): void {
//	  $test_extension_list = $this->setupTestExtensionList(['test_name', 'test_name_2']);
//	  $test_extension_list->setInstalledExtensions(['test_name_2']);
//
//	  $infos = $test_extension_list->getAllInstalledInfo();
//	  $this->assertEquals([
//	    'test_name_2' => [
//	      'type' => 'test_extension',
//	      'core' => '8.x',
//	      'name' => 'test name',
//	      'mtime' => 123456789,
//	    ],
//	  ], $infos);
//	}
func ExtensionListTest_testGetAllInstalledInfo(t *testing.T) {
	l := setupTestExtensionList(t, []string{"test_name", "test_name_2"}, nil)
	l.installed = []string{"test_name_2"}
	infos, err := l.AllInstalledInfo(context.Background())
	assert.NoError(t, err)
	want := phparray.New()
	want.Set("test_name_2", testInfo())
	assert.Equal(t, any(want), any(infos))
}

// ExtensionListTest_testGetPathNames ports:
//
//	public function testGetPathNames(): void {
//	  $test_extension_list = $this->setupTestExtensionList();
//
//	  $filenames = $test_extension_list->getPathNames();
//	  $this->assertEquals([
//	    'test_name' => 'example/test_name/test_name.info.yml',
//	  ], $filenames);
//	}
func ExtensionListTest_testGetPathNames(t *testing.T) {
	l := setupTestExtensionList(t, []string{"test_name"}, nil)
	names, err := l.PathNames(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, any(testkit.Parse("test_name", "example/test_name/test_name.info.yml")), any(names))
}

// ExtensionListTest_testGetPathname ports:
//
//	public function testGetPathname(): void {
//	  $test_extension_list = $this->setupTestExtensionList();
//
//	  $pathname = $test_extension_list->getPathname('test_name');
//	  $this->assertEquals('example/test_name/test_name.info.yml', $pathname);
//	}
func ExtensionListTest_testGetPathname(t *testing.T) {
	l := setupTestExtensionList(t, []string{"test_name"}, nil)
	p, err := l.Pathname(context.Background(), "test_name")
	assert.NoError(t, err)
	assert.Same(t, "example/test_name/test_name.info.yml", p)
}

// ExtensionListTest_testSetPathname ports:
//
//	public function testSetPathname(): void {
//	  $test_extension_list = $this->setupTestExtensionList();
//
//	  $test_extension_list->setPathname('test_name', 'vfs://drupal_root/example2/test_name/test_name.info.yml');
//	  $this->assertEquals('vfs://drupal_root/example2/test_name/test_name.info.yml', $test_extension_list->getPathname('test_name'));
//	}
func ExtensionListTest_testSetPathname(t *testing.T) {
	l := setupTestExtensionList(t, []string{"test_name"}, nil)
	l.SetPathname("test_name", "vfs://drupal_root/example2/test_name/test_name.info.yml")
	p, err := l.Pathname(context.Background(), "test_name")
	assert.NoError(t, err)
	assert.Same(t, "vfs://drupal_root/example2/test_name/test_name.info.yml", p)
}

// ExtensionListTest_testSetPathnameSurvivesReset ports:
//
//	public function testSetPathnameSurvivesReset(): void {
//	  $test_extension_list = $this->setupTestExtensionList();
//
//	  $pathname = 'vfs://drupal_root/example2/test_name/test_name.info.yml';
//	  $test_extension_list->setPathname('test_name', $pathname);
//	  $this->assertSame($pathname, $test_extension_list->getPathname('test_name'));
//
//	  $test_extension_list->reset();
//
//	  $this->assertSame($pathname, $test_extension_list->getPathname('test_name'));
//	  $this->assertSame('vfs://drupal_root/example2/test_name', $test_extension_list->getPath('test_name'));
//	}
func ExtensionListTest_testSetPathnameSurvivesReset(t *testing.T) {
	ctx := context.Background()
	l := setupTestExtensionList(t, []string{"test_name"}, nil)
	pathname := "vfs://drupal_root/example2/test_name/test_name.info.yml"
	l.SetPathname("test_name", pathname)
	p, _ := l.Pathname(ctx, "test_name")
	assert.Same(t, pathname, p)
	assert.NoError(t, l.Reset(ctx))
	p, _ = l.Pathname(ctx, "test_name")
	assert.Same(t, pathname, p)
	dir, err := l.Path(ctx, "test_name")
	assert.NoError(t, err)
	assert.Same(t, "vfs://drupal_root/example2/test_name", dir)
}

// ExtensionListTest_testGetPath ports:
//
//	public function testGetPath(): void {
//	  $test_extension_list = $this->setupTestExtensionList();
//
//	  $path = $test_extension_list->getPath('test_name');
//	  $this->assertEquals('example/test_name', $path);
//	}
func ExtensionListTest_testGetPath(t *testing.T) {
	l := setupTestExtensionList(t, []string{"test_name"}, nil)
	p, err := l.Path(context.Background(), "test_name")
	assert.NoError(t, err)
	assert.Same(t, "example/test_name", p)
}

// ExtensionListTest_testReset ports:
//
//	public function testReset(): void {
//	  $test_extension_list = $this->setupTestExtensionList();
//
//	  $path = $test_extension_list->getPath('test_name');
//	  $this->assertEquals('example/test_name', $path);
//	  $pathname = $test_extension_list->getPathname('test_name');
//	  $this->assertEquals('example/test_name/test_name.info.yml', $pathname);
//	  $filenames = $test_extension_list->getPathNames();
//	  $this->assertEquals([
//	    'test_name' => 'example/test_name/test_name.info.yml',
//	  ], $filenames);
//
//	  $test_extension_list->reset();
//
//	  // Ensure that everything is still usable after the resetting.
//	  $path = $test_extension_list->getPath('test_name');
//	  $this->assertEquals('example/test_name', $path);
//	  $pathname = $test_extension_list->getPathname('test_name');
//	  $this->assertEquals('example/test_name/test_name.info.yml', $pathname);
//	  $filenames = $test_extension_list->getPathNames();
//	  $this->assertEquals([
//	    'test_name' => 'example/test_name/test_name.info.yml',
//	  ], $filenames);
//	}
func ExtensionListTest_testReset(t *testing.T) {
	ctx := context.Background()
	l := setupTestExtensionList(t, []string{"test_name"}, nil)
	check := func() {
		t.Helper()
		p, err := l.Path(ctx, "test_name")
		assert.NoError(t, err)
		assert.Same(t, "example/test_name", p)
		pn, err := l.Pathname(ctx, "test_name")
		assert.NoError(t, err)
		assert.Same(t, "example/test_name/test_name.info.yml", pn)
		names, err := l.PathNames(ctx)
		assert.NoError(t, err)
		assert.Equal(t, any(testkit.Parse("test_name", "example/test_name/test_name.info.yml")), any(names))
	}
	check()
	assert.NoError(t, l.Reset(ctx))
	check()
}

// ExtensionListTest_testCheckIncompatibility ports:
//
//	#[DataProvider('providerCheckIncompatibility')]
//	public function testCheckIncompatibility($additional_settings, $expected): void {
//	  $test_extension_list = $this->setupTestExtensionList(['test_name'], $additional_settings);
//	  $this->assertSame($expected, $test_extension_list->checkIncompatibility('test_name'));
//	}
func ExtensionListTest_testCheckIncompatibility(t *testing.T, a testkit.Args) {
	l := setupTestExtensionList(t, []string{"test_name"}, testkit.ToArray(a.Get(0, nil)))
	got, err := l.CheckIncompatibility(context.Background(), "test_name")
	assert.NoError(t, err)
	assert.Same(t, a.Bool(1), got)
}

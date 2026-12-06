// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ExtensionDiscoveryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// populateFilesystemStructure is the PHP helper: it writes the info files (and the two
// main files) under dir and returns the expected type => name => pathname.
func populateFilesystemStructure(t *testing.T, dir string) map[string]map[string]string {
	t.Helper()
	infoByFile := []struct{ file, kind string }{
		{"core/profiles/standard/standard.info.yml", "profile"},
		{"core/profiles/minimal/minimal.info.yml", "profile"},
		{"core/themes/test_theme/test_theme.info.yml", "theme"},
		{"sites/default/themes/test_theme/test_theme.info.yml", "theme"},
		{"sites/default/profiles/minimal/minimal.info.yml", "profile"},
		{"profiles/my_profile/my_profile.info.yml", "profile"},
		{"profiles/my_profile/modules/my_profile_nested_module/my_profile_nested_module.info.yml", ""},
		{"profiles/other_profile/other_profile.info.yml", "profile"},
		{"core/modules/user/user.info.yml", ""},
		{"profiles/other_profile/modules/other_profile_nested_module/other_profile_nested_module.info.yml", ""},
		{"core/modules/system/system.info.yml", ""},
		{"modules/devel/devel.info.yml", ""},
		{"modules/poorly_placed_theme/poorly_placed_theme.info.yml", "theme"},
		{"core/themes/engines/twig/twig.info.yml", "theme_engine"},
	}
	expected := map[string]map[string]string{}
	contents := map[string]string{}
	for _, f := range infoByFile {
		name := strings.TrimSuffix(path.Base(f.file), ".info.yml")
		info := phparray.New()
		kind := f.kind
		if kind != "" {
			info.Set("type", kind)
		} else {
			kind = "module"
			info.Set("type", kind)
		}
		info.Set("name", "Name of ("+name+")")
		info.Set("core", "8.x")
		yaml, err := serialization.YAMLEncode(info)
		if err != nil {
			t.Fatal(err)
		}
		contents[f.file] = yaml
		if expected[kind] == nil {
			expected[kind] = map[string]string{}
		}
		expected[kind][name] = f.file
	}
	contents["core/modules/system/system.module"] = "<?php"
	contents["core/themes/engines/twig/twig.engine"] = "<?php"
	for file, content := range contents {
		full := filepath.Join(dir, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	delete(expected["module"], "other_profile_nested_module")
	return expected
}

// assertExtensionEquals is assertEquals() on two Extension objects: every property.
func assertExtensionEquals(t *testing.T, want, got *extension.Extension, msg string) {
	t.Helper()
	if !assert.True(t, got != nil, msg) {
		return
	}
	assert.True(t, want.Root() == got.Root(), msg+": root")
	w, _ := want.Serialize()
	g, _ := got.Serialize()
	assert.Same(t, w, g, msg)
}

// ExtensionDiscoveryTest_testExtensionDiscoveryVfs ports:
//
//	public function testExtensionDiscoveryVfs(): void {
//
//	  // Set up the file system.
//	  $filesystem = [];
//	  $files_by_type_and_name_expected = $this->populateFilesystemStructure($filesystem);
//
//	  $vfs = vfsStream::setup('root', NULL, $filesystem);
//	  $root = $vfs->url();
//
//	  $this->assertFileExists($root . '/core/modules/system/system.module');
//	  $this->assertFileExists($root . '/core/modules/system/system.info.yml');
//
//	  // Create an ExtensionDiscovery with $root.
//	  $extension_discovery = new ExtensionDiscovery($root, FALSE, NULL, 'sites/default');
//
//	  /** @var \Drupal\Core\Extension\Extension[][] $extensions_by_type */
//	  $extensions_by_type = [];
//	  $files_by_type_and_name = [];
//	  foreach (['profile', 'module', 'theme', 'theme_engine'] as $type) {
//	    $extensions_by_type[$type] = $extension_discovery->scan($type, FALSE);
//	    foreach ($extensions_by_type[$type] as $name => $extension) {
//	      $files_by_type_and_name[$type][$name] = $extension->getPathname();
//	    }
//	    if ($type === 'profile') {
//	      // Set profile directories for discovery of the other extension types.
//	      $extension_discovery->setProfileDirectories(['my_profile' => 'profiles/my_profile']);
//	    }
//	  }
//
//	  $this->assertEquals($files_by_type_and_name_expected, $files_by_type_and_name);
//
//	  $extension_expected = new Extension($root, 'module', 'core/modules/system/system.info.yml', 'system.module');
//	  $extension_expected->subpath = 'modules/system';
//	  $extension_expected->origin = 'core';
//	  $this->assertEquals($extension_expected, $extensions_by_type['module']['system'], 'system');
//
//	  $extension_expected = new Extension($root, 'theme_engine', 'core/themes/engines/twig/twig.info.yml', 'twig.engine');
//	  $extension_expected->subpath = 'themes/engines/twig';
//	  $extension_expected->origin = 'core';
//	  $this->assertEquals($extension_expected, $extensions_by_type['theme_engine']['twig'], 'twig');
//	}
func ExtensionDiscoveryTest_testExtensionDiscoveryVfs(t *testing.T) {
	// Set up the file system.
	dir := t.TempDir()
	expected := populateFilesystemStructure(t, dir)
	root := os.DirFS(dir)
	_, err := os.Stat(filepath.Join(dir, "core/modules/system/system.module"))
	assert.NoError(t, err)
	_, err = os.Stat(filepath.Join(dir, "core/modules/system/system.info.yml"))
	assert.NoError(t, err)

	// Create an ExtensionDiscovery with $this->root set to the virtual file system.
	discovery := extension.NewExtensionDiscovery(root, false, nil, extension.DiscoveryOptions{SitePath: "sites/default"})
	byType := map[string]map[string]*extension.Extension{}
	filesByTypeAndName := map[string]map[string]string{}
	for _, kind := range []string{"profile", "module", "theme", "theme_engine"} {
		list, err := discovery.ScanTests(kind, false)
		if !assert.NoError(t, err) {
			return
		}
		byType[kind] = map[string]*extension.Extension{}
		for _, e := range list {
			byType[kind][e.Name()] = e
			if filesByTypeAndName[kind] == nil {
				filesByTypeAndName[kind] = map[string]string{}
			}
			filesByTypeAndName[kind][e.Name()] = e.Pathname()
		}
		if kind == "profile" {
			// Set profile directories for discovery of the other extension types.
			discovery.SetProfileDirectories([]extension.ProfileDirectory{{Key: "my_profile", Path: "profiles/my_profile"}})
		}
	}
	assert.Equal(t, expected, filesByTypeAndName)

	want := extension.NewExtension(root, "module", "core/modules/system/system.info.yml", "system.module")
	want.Set("subpath", "modules/system")
	want.Set("origin", "core")
	assertExtensionEquals(t, want, byType["module"]["system"], "system")

	want = extension.NewExtension(root, "theme_engine", "core/themes/engines/twig/twig.info.yml", "twig.engine")
	want.Set("subpath", "themes/engines/twig")
	want.Set("origin", "core")
	assertExtensionEquals(t, want, byType["theme_engine"]["twig"], "twig")
}

// ExtensionDiscoveryTest_testExtensionDiscoveryTypeComment ports:
//
//	public function testExtensionDiscoveryTypeComment(): void {
//	  $extension_discovery = new ExtensionDiscovery($this->root, TRUE, [], 'sites/default');
//	  $modules = $extension_discovery->scan('module', TRUE);
//	  $this->assertArrayHasKey('module_info_type_comment', $modules);
//	}
func ExtensionDiscoveryTest_testExtensionDiscoveryTypeComment(t *testing.T) {
	// adapt: PHP scans Drupal's whole tree for the module_info_type_comment test module;
	// testdata/type_comment_root holds that module's info file at the same path.
	discovery := extension.NewExtensionDiscovery(os.DirFS("testdata/type_comment_root"), true, []extension.ProfileDirectory{}, extension.DiscoveryOptions{SitePath: "sites/default"})
	modules, err := discovery.ScanTests("module", true)
	if !assert.NoError(t, err) {
		return
	}
	names := []string{}
	for _, m := range modules {
		names = append(names, m.Name())
	}
	assert.Equal(t, []string{"module_info_type_comment"}, names)
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Asset/LibraryDiscoveryParserTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package asset_test

import (
	"testing"

	"context"
	"os"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/buildinfo"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// ldpFix holds the mocks of LibraryDiscoveryParserTest: the module handler's moduleExists(),
// the extension path resolver, the active theme, the stream wrapper manager's isValidUri()
// and the libraries directory finder.
var ldpFix struct {
	p            *asset.LibraryDiscoveryParser
	moduleExists bool
	path         string
	pathTypes    []string
	theme        *asset.ActiveTheme
	validURI     bool
	find         func(string) (string, bool)
	deprecations []string
}

func buildLDP(t *testing.T, extension string) *phparray.Array {
	t.Helper()
	libraries, err := ldpFix.p.BuildByExtension(context.Background(), extension)
	must(t, err)
	return libraries
}

// LibraryDiscoveryParserTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->moduleHandler = $this->createMock('Drupal\Core\Extension\ModuleHandlerInterface');
//	  $this->themeManager = $this->createMock(ThemeManagerInterface::class);
//	  $this->activeTheme = $this->getMockBuilder(ActiveTheme::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->activeTheme->expects($this->any())
//	    ->method('getLibrariesOverride')
//	    ->willReturn([]);
//	  $this->themeManager->expects($this->any())
//	    ->method('getActiveTheme')
//	    ->willReturn($this->activeTheme);
//	  $this->streamWrapperManager = $this->createMock(StreamWrapperManagerInterface::class);
//	  $this->librariesDirectoryFileFinder = $this->createMock(LibrariesDirectoryFileFinder::class);
//	  $this->extensionPathResolver = $this->createMock(ExtensionPathResolver::class);
//	  $this->componentPluginManager = $this->createMock(ComponentPluginManager::class);
//
//	  $this->yamlCacheCollector = new YamlCacheCollector('library.yaml_parser', new MemoryCache(new Time()), new NullLockBackend(), new Time());
//	  $this->libraryDiscoveryParser = new TestLibraryDiscoveryParser($this->root, $this->moduleHandler, $this->themeManager, $this->streamWrapperManager, $this->librariesDirectoryFileFinder, $this->extensionPathResolver, $this->componentPluginManager, $this->yamlCacheCollector);
//	}
func LibraryDiscoveryParserTest_setUp(t *testing.T) {
	root := testkit.DrupalRoot(t)
	ldpFix.moduleExists = false
	ldpFix.path = libraryTestFiles
	ldpFix.pathTypes = nil
	// getLibrariesOverride() returns [].
	ldpFix.theme = &asset.ActiveTheme{LibrariesOverride: phparray.New()}
	ldpFix.validURI = false
	ldpFix.find = nil
	ldpFix.deprecations = nil
	// The YamlCacheCollector is the parser's own in-memory parsing cache.
	ldpFix.p = &asset.LibraryDiscoveryParser{
		Root:         os.DirFS(root),
		ModuleExists: func(string) bool { return ldpFix.moduleExists },
		ExtensionPath: func(typ, name string) string {
			ldpFix.pathTypes = append(ldpFix.pathTypes, typ)
			return ldpFix.path
		},
		Theme:            func(context.Context) *asset.ActiveTheme { return ldpFix.theme },
		IsValidStreamURI: func(string) bool { return ldpFix.validURI },
		FindLibrary: func(p string) (string, bool) {
			if ldpFix.find == nil {
				return "", false
			}
			return ldpFix.find(p)
		},
		Deprecated: func(m string) { ldpFix.deprecations = append(ldpFix.deprecations, m) },
	}
}

// LibraryDiscoveryParserTest_testBuildByExtensionSimple ports:
//
//	#[RunInSeparateProcess]
//	public function testBuildByExtensionSimple(): void {
//	  $this->libraryDiscoveryParser = new TestLibraryDiscoveryParser($this->root, $this->moduleHandler, $this->themeManager, $this->streamWrapperManager, $this->librariesDirectoryFileFinder, $this->extensionPathResolver, $this->componentPluginManager, $this->yamlCacheCollector);
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('example_module')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'example_module')
//	    ->willReturn($path);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('example_module');
//	  $library = $libraries['example'];
//
//	  $this->assertCount(0, $library['js']);
//	  $this->assertCount(2, $library['css']);
//	  $this->assertCount(0, $library['dependencies']);
//	  $this->assertEquals($path . '/css/example.css', $library['css'][0]['data']);
//
//	  // Ensures that VERSION is replaced by the current core version.
//	  $this->assertEquals(\Drupal::VERSION, $library['version']);
//
//	  // Ensure that the expected FileCache entry exists.
//	  $cache = $this->yamlCacheCollector->get($path . '/example_module.libraries.yml');
//	  $this->assertArrayHasKey('example', $cache);
//	}
func LibraryDiscoveryParserTest_testBuildByExtensionSimple(t *testing.T) {
	ldpFix.moduleExists = true
	path := ldpFix.path
	libraries := buildLDP(t, "example_module")
	library := at(libraries, "example")
	assertCount(t, 0, at(library, "js"))
	assertCount(t, 2, at(library, "css"))
	assertCount(t, 0, at(library, "dependencies"))
	assertEquals(t, path+"/css/example.css", at(library, "css", 0, "data"))
	assertEquals(t, buildinfo.DrupalEquivalent, at(library, "version"))
	cache := ldpFix.p.ParsedFile(path + "/example_module.libraries.yml")
	if cache == nil || !cache.Has("example") {
		t.Errorf("parsing cache has no example: %v", cache)
	}
}

// LibraryDiscoveryParserTest_testBuildByExtensionWithTheme ports:
//
//	public function testBuildByExtensionWithTheme(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('example_theme')
//	    ->willReturn(FALSE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('theme', 'example_theme')
//	    ->willReturn($path);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('example_theme');
//	  $library = $libraries['example'];
//
//	  $this->assertCount(0, $library['js']);
//	  $this->assertCount(1, $library['css']);
//	  $this->assertCount(0, $library['dependencies']);
//	  $this->assertEquals($path . '/css/example.css', $library['css'][0]['data']);
//	}
func LibraryDiscoveryParserTest_testBuildByExtensionWithTheme(t *testing.T) {
	ldpFix.moduleExists = false
	path := ldpFix.path
	libraries := buildLDP(t, "example_theme")
	library := at(libraries, "example")
	assertCount(t, 0, at(library, "js"))
	assertCount(t, 1, at(library, "css"))
	assertCount(t, 0, at(library, "dependencies"))
	assertEquals(t, path+"/css/example.css", at(library, "css", 0, "data"))
	if len(ldpFix.pathTypes) == 0 || ldpFix.pathTypes[0] != "theme" {
		t.Errorf("getPath types %q, want theme", ldpFix.pathTypes)
	}
}

// LibraryDiscoveryParserTest_testBuildByExtensionWithMissingLibraryFile ports:
//
//	public function testBuildByExtensionWithMissingLibraryFile(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('example_module')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files_not_existing';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'example_module')
//	    ->willReturn($path);
//
//	  $this->assertSame($this->libraryDiscoveryParser->buildByExtension('example_module'), []);
//	}
func LibraryDiscoveryParserTest_testBuildByExtensionWithMissingLibraryFile(t *testing.T) {
	ldpFix.moduleExists = true
	ldpFix.path = "core/tests/Drupal/Tests/Core/Asset/library_test_files_not_existing"
	assertSame(t, phparray.New(), buildLDP(t, "example_module"))
}

// LibraryDiscoveryParserTest_testInvalidLibrariesFile ports:
//
//	public function testInvalidLibrariesFile(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('invalid_file')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'invalid_file')
//	    ->willReturn($path);
//
//	  $this->expectException(InvalidLibraryFileException::class);
//	  $this->libraryDiscoveryParser->buildByExtension('invalid_file');
//	}
func LibraryDiscoveryParserTest_testInvalidLibrariesFile(t *testing.T) {
	ldpFix.moduleExists = true
	_, err := ldpFix.p.BuildByExtension(context.Background(), "invalid_file")
	expectException(t, err, asset.ErrInvalidLibraryFile, "")
}

// LibraryDiscoveryParserTest_testBuildByExtensionWithOnlyDependencies ports:
//
//	public function testBuildByExtensionWithOnlyDependencies(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('example_module_only_dependencies')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'example_module_only_dependencies')
//	    ->willReturn($path);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('example_module_only_dependencies');
//	  $this->assertArrayHasKey('example', $libraries);
//	}
func LibraryDiscoveryParserTest_testBuildByExtensionWithOnlyDependencies(t *testing.T) {
	ldpFix.moduleExists = true
	libraries := buildLDP(t, "example_module_only_dependencies")
	if !libraries.Has("example") {
		t.Error("no example library")
	}
}

// LibraryDiscoveryParserTest_testBuildByExtensionWithMissingInformation ports:
//
//	public function testBuildByExtensionWithMissingInformation(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('example_module_missing_information')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'example_module_missing_information')
//	    ->willReturn($path);
//
//	  $this->expectException(IncompleteLibraryDefinitionException::class);
//	  $this->expectExceptionMessage("Incomplete library definition for definition 'example' in extension 'example_module_missing_information'");
//	  $this->libraryDiscoveryParser->buildByExtension('example_module_missing_information');
//	}
func LibraryDiscoveryParserTest_testBuildByExtensionWithMissingInformation(t *testing.T) {
	ldpFix.moduleExists = true
	_, err := ldpFix.p.BuildByExtension(context.Background(), "example_module_missing_information")
	expectException(t, err, asset.ErrIncompleteLibraryDefinition, "Incomplete library definition for definition 'example' in extension 'example_module_missing_information'")
}

// LibraryDiscoveryParserTest_testVersion ports:
//
//	public function testVersion(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('versions')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'versions')
//	    ->willReturn($path);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('versions');
//
//	  $this->assertArrayNotHasKey('version', $libraries['no_version']);
//	  $this->assertEquals(-1, $libraries['no_version']['css'][0]['version']);
//	  $this->assertEquals(-1, $libraries['no_version']['js'][0]['version']);
//
//	  $this->assertEquals('9.8.7.6', $libraries['versioned']['version']);
//	  $this->assertEquals('9.8.7.6', $libraries['versioned']['css'][0]['version']);
//	  $this->assertEquals('9.8.7.6', $libraries['versioned']['js'][0]['version']);
//
//	  $this->assertEquals(\Drupal::VERSION, $libraries['core-versioned']['version']);
//	  $this->assertEquals(\Drupal::VERSION, $libraries['core-versioned']['css'][0]['version']);
//	  $this->assertEquals(\Drupal::VERSION, $libraries['core-versioned']['js'][0]['version']);
//	}
func LibraryDiscoveryParserTest_testVersion(t *testing.T) {
	ldpFix.moduleExists = true
	libraries := buildLDP(t, "versions")
	if at(libraries, "no_version").(*phparray.Array).Has("version") {
		t.Error("no_version has a version")
	}
	assertEquals(t, -1, at(libraries, "no_version", "css", 0, "version"))
	assertEquals(t, -1, at(libraries, "no_version", "js", 0, "version"))
	assertEquals(t, "9.8.7.6", at(libraries, "versioned", "version"))
	assertEquals(t, "9.8.7.6", at(libraries, "versioned", "css", 0, "version"))
	assertEquals(t, "9.8.7.6", at(libraries, "versioned", "js", 0, "version"))
	assertEquals(t, buildinfo.DrupalEquivalent, at(libraries, "core-versioned", "version"))
	assertEquals(t, buildinfo.DrupalEquivalent, at(libraries, "core-versioned", "css", 0, "version"))
	assertEquals(t, buildinfo.DrupalEquivalent, at(libraries, "core-versioned", "js", 0, "version"))
}

// LibraryDiscoveryParserTest_testExternalLibraries ports:
//
//	public function testExternalLibraries(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('external')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'external')
//	    ->willReturn($path);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('external');
//	  $library = $libraries['example_external'];
//
//	  $this->assertEquals('http://example.com/css/example_external.css', $library['css'][0]['data']);
//	  $this->assertEquals('http://example.com/example_external.js', $library['js'][0]['data']);
//	  $this->assertEquals('3.14', $library['version']);
//	}
func LibraryDiscoveryParserTest_testExternalLibraries(t *testing.T) {
	ldpFix.moduleExists = true
	library := at(buildLDP(t, "external"), "example_external")
	assertEquals(t, "http://example.com/css/example_external.css", at(library, "css", 0, "data"))
	assertEquals(t, "http://example.com/example_external.js", at(library, "js", 0, "data"))
	assertEquals(t, "3.14", at(library, "version"))
}

// LibraryDiscoveryParserTest_testDefaultCssWeights ports:
//
//	public function testDefaultCssWeights(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('css_weights')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'css_weights')
//	    ->willReturn($path);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('css_weights');
//	  $library = $libraries['example'];
//	  $css = $library['css'];
//	  $this->assertCount(10, $css);
//
//	  // The following default weights are tested:
//	  // - CSS_BASE: -200
//	  // - CSS_LAYOUT: -100
//	  // - CSS_COMPONENT: 0
//	  // - CSS_STATE: 100
//	  // - CSS_THEME: 200
//	  $this->assertEquals(200, $css[0]['weight']);
//	  $this->assertEquals(200 + 29, $css[1]['weight']);
//	  $this->assertEquals(-200, $css[2]['weight']);
//	  $this->assertEquals(-200 + 97, $css[3]['weight']);
//	  $this->assertEquals(-100, $css[4]['weight']);
//	  $this->assertEquals(-100 + 92, $css[5]['weight']);
//	  $this->assertEquals(0, $css[6]['weight']);
//	  $this->assertEquals(45, $css[7]['weight']);
//	  $this->assertEquals(100, $css[8]['weight']);
//	  $this->assertEquals(100 + 8, $css[9]['weight']);
//	}
func LibraryDiscoveryParserTest_testDefaultCssWeights(t *testing.T) {
	ldpFix.moduleExists = true
	css := at(buildLDP(t, "css_weights"), "example", "css")
	assertCount(t, 10, css)
	for i, w := range []int{200, 200 + 29, -200, -200 + 97, -100, -100 + 92, 0, 45, 100, 100 + 8} {
		assertEquals(t, w, at(css, i, "weight"))
	}
}

// LibraryDiscoveryParserTest_testJsWithPositiveWeight ports:
//
//	public function testJsWithPositiveWeight(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('js_positive_weight')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'js_positive_weight')
//	    ->willReturn($path);
//
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->libraryDiscoveryParser->buildByExtension('js_positive_weight');
//	}
func LibraryDiscoveryParserTest_testJsWithPositiveWeight(t *testing.T) {
	ldpFix.moduleExists = true
	_, err := ldpFix.p.BuildByExtension(context.Background(), "js_positive_weight")
	expectException(t, err, asset.ErrUnexpectedValue, "")
}

// LibraryDiscoveryParserTest_testLibraryWithCssJsSetting ports:
//
//	public function testLibraryWithCssJsSetting(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('css_js_settings')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'css_js_settings')
//	    ->willReturn($path);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('css_js_settings');
//	  $library = $libraries['example'];
//
//	  // Ensures that the group and type are set automatically.
//	  $this->assertEquals(-100, $library['js'][0]['group']);
//	  $this->assertEquals('file', $library['js'][0]['type']);
//	  $this->assertEquals($path . '/js/example.js', $library['js'][0]['data']);
//
//	  $this->assertEquals(0, $library['css'][0]['group']);
//	  $this->assertEquals('file', $library['css'][0]['type']);
//	  $this->assertEquals($path . '/css/base.css', $library['css'][0]['data']);
//
//	  $this->assertEquals(['key' => 'value'], $library['drupalSettings']);
//	}
func LibraryDiscoveryParserTest_testLibraryWithCssJsSetting(t *testing.T) {
	ldpFix.moduleExists = true
	path := ldpFix.path
	library := at(buildLDP(t, "css_js_settings"), "example")
	assertEquals(t, -100, at(library, "js", 0, "group"))
	assertEquals(t, "file", at(library, "js", 0, "type"))
	assertEquals(t, path+"/js/example.js", at(library, "js", 0, "data"))
	assertEquals(t, 0, at(library, "css", 0, "group"))
	assertEquals(t, "file", at(library, "css", 0, "type"))
	assertEquals(t, path+"/css/base.css", at(library, "css", 0, "data"))
	assertEquals(t, phparray.Of("key", "value"), at(library, "drupalSettings"))
}

// LibraryDiscoveryParserTest_testLibraryWithDependencies ports:
//
//	public function testLibraryWithDependencies(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('dependencies')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'dependencies')
//	    ->willReturn($path);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('dependencies');
//	  $library = $libraries['example'];
//
//	  $this->assertCount(2, $library['dependencies']);
//	  $this->assertEquals('external/example_external', $library['dependencies'][0]);
//	  $this->assertEquals('example_module/example', $library['dependencies'][1]);
//	}
func LibraryDiscoveryParserTest_testLibraryWithDependencies(t *testing.T) {
	ldpFix.moduleExists = true
	library := at(buildLDP(t, "dependencies"), "example")
	assertCount(t, 2, at(library, "dependencies"))
	assertEquals(t, "external/example_external", at(library, "dependencies", 0))
	assertEquals(t, "example_module/example", at(library, "dependencies", 1))
}

// LibraryDiscoveryParserTest_testLibraryWithDataTypes ports:
//
//	public function testLibraryWithDataTypes(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('data_types')
//	    ->willReturn(TRUE);
//	  $this->streamWrapperManager->expects($this->atLeastOnce())
//	    ->method('isValidUri')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'data_types')
//	    ->willReturn($path);
//
//	  $this->libraryDiscoveryParser->setFileValidUri('public://test.css', TRUE);
//	  $this->libraryDiscoveryParser->setFileValidUri('public://test2.css', FALSE);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('data_types');
//	  $library = $libraries['example'];
//
//	  $this->assertCount(5, $library['css']);
//	  $this->assertEquals('external', $library['css'][0]['type']);
//	  $this->assertEquals('http://example.com/test.css', $library['css'][0]['data']);
//	  $this->assertEquals('file', $library['css'][1]['type']);
//	  $this->assertEquals('tmp/test.css', $library['css'][1]['data']);
//	  $this->assertEquals('external', $library['css'][2]['type']);
//	  $this->assertEquals('//cdn.com/test.css', $library['css'][2]['data']);
//	  $this->assertEquals('file', $library['css'][3]['type']);
//	  $this->assertEquals('public://test.css', $library['css'][3]['data']);
//	}
func LibraryDiscoveryParserTest_testLibraryWithDataTypes(t *testing.T) {
	ldpFix.moduleExists = true
	// isValidUri() returns TRUE for every source; setFileValidUri() feeds fileValidUri(), which
	// buildByExtension() never calls.
	ldpFix.validURI = true
	library := at(buildLDP(t, "data_types"), "example")
	assertCount(t, 5, at(library, "css"))
	assertEquals(t, "external", at(library, "css", 0, "type"))
	assertEquals(t, "http://example.com/test.css", at(library, "css", 0, "data"))
	assertEquals(t, "file", at(library, "css", 1, "type"))
	assertEquals(t, "tmp/test.css", at(library, "css", 1, "data"))
	assertEquals(t, "external", at(library, "css", 2, "type"))
	assertEquals(t, "//cdn.com/test.css", at(library, "css", 2, "data"))
	assertEquals(t, "file", at(library, "css", 3, "type"))
	assertEquals(t, "public://test.css", at(library, "css", 3, "data"))
}

// LibraryDiscoveryParserTest_testLibraryWithJavaScript ports:
//
//	public function testLibraryWithJavaScript(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('js')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'js')
//	    ->willReturn($path);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('js');
//	  $library = $libraries['example'];
//
//	  $this->assertCount(2, $library['js']);
//	  $this->assertEquals(FALSE, $library['js'][0]['minified']);
//	  $this->assertEquals(TRUE, $library['js'][1]['minified']);
//	}
func LibraryDiscoveryParserTest_testLibraryWithJavaScript(t *testing.T) {
	ldpFix.moduleExists = true
	library := at(buildLDP(t, "js"), "example")
	assertCount(t, 2, at(library, "js"))
	assertEquals(t, false, at(library, "js", 0, "minified"))
	assertEquals(t, true, at(library, "js", 1, "minified"))
}

// LibraryDiscoveryParserTest_testLibraryThirdPartyWithMissingLicense ports:
//
//	public function testLibraryThirdPartyWithMissingLicense(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('licenses_missing_information')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'licenses_missing_information')
//	    ->willReturn($path);
//
//	  $this->expectException(LibraryDefinitionMissingLicenseException::class);
//	  $this->expectExceptionMessage("Missing license information in library definition for definition 'no-license-info-but-remote' extension 'licenses_missing_information': it has a remote, but no license.");
//	  $this->libraryDiscoveryParser->buildByExtension('licenses_missing_information');
//	}
func LibraryDiscoveryParserTest_testLibraryThirdPartyWithMissingLicense(t *testing.T) {
	ldpFix.moduleExists = true
	_, err := ldpFix.p.BuildByExtension(context.Background(), "licenses_missing_information")
	expectException(t, err, asset.ErrLibraryDefinitionMissingLicense, "Missing license information in library definition for definition 'no-license-info-but-remote' extension 'licenses_missing_information': it has a remote, but no license.")
}

// LibraryDiscoveryParserTest_testLibraryWithLicenses ports:
//
//	public function testLibraryWithLicenses(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('licenses')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'licenses')
//	    ->willReturn($path);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('licenses');
//
//	  // For libraries without license info, the default license is applied.
//	  $library = $libraries['no-license-info'];
//	  $this->assertCount(1, $library['css']);
//	  $this->assertCount(1, $library['js']);
//	  $this->assertTrue(isset($library['license']));
//	  $default_license = [
//	    'name' => 'GPL-2.0-or-later',
//	    'url' => 'https://www.drupal.org/licensing/faq',
//	    'gpl-compatible' => TRUE,
//	  ];
//	  $this->assertEquals($library['license'], $default_license);
//
//	  // GPL2-licensed libraries.
//	  $library = $libraries['gpl2'];
//	  $this->assertCount(1, $library['css']);
//	  $this->assertCount(1, $library['js']);
//	  $expected_license = [
//	    'name' => 'gpl2',
//	    'url' => 'https://url-to-gpl2-license',
//	    'gpl-compatible' => TRUE,
//	  ];
//	  $this->assertEquals($library['license'], $expected_license);
//
//	  // MIT-licensed libraries.
//	  $library = $libraries['mit'];
//	  $this->assertCount(1, $library['css']);
//	  $this->assertCount(1, $library['js']);
//	  $expected_license = [
//	    'name' => 'MIT',
//	    'url' => 'https://url-to-mit-license',
//	    'gpl-compatible' => TRUE,
//	  ];
//	  $this->assertEquals($library['license'], $expected_license);
//
//	  // Libraries in the Public Domain.
//	  $library = $libraries['public-domain'];
//	  $this->assertCount(1, $library['css']);
//	  $this->assertCount(1, $library['js']);
//	  $expected_license = [
//	    'name' => 'Public Domain',
//	    'url' => 'https://url-to-public-domain-license',
//	    'gpl-compatible' => TRUE,
//	  ];
//	  $this->assertEquals($library['license'], $expected_license);
//
//	  // Apache-licensed libraries.
//	  $library = $libraries['apache'];
//	  $this->assertCount(1, $library['css']);
//	  $this->assertCount(1, $library['js']);
//	  $expected_license = [
//	    'name' => 'apache',
//	    'url' => 'https://url-to-apache-license',
//	    'gpl-compatible' => FALSE,
//	  ];
//	  $this->assertEquals($library['license'], $expected_license);
//
//	  // Copyrighted libraries.
//	  $library = $libraries['copyright'];
//	  $this->assertCount(1, $library['css']);
//	  $this->assertCount(1, $library['js']);
//	  $expected_license = [
//	    'name' => '© Some company',
//	    'gpl-compatible' => FALSE,
//	  ];
//	  $this->assertEquals($library['license'], $expected_license);
//	}
func LibraryDiscoveryParserTest_testLibraryWithLicenses(t *testing.T) {
	ldpFix.moduleExists = true
	libraries := buildLDP(t, "licenses")
	for _, c := range []struct {
		name    string
		license *phparray.Array
	}{
		{"no-license-info", phparray.Of("name", "GPL-2.0-or-later", "url", "https://www.drupal.org/licensing/faq", "gpl-compatible", true)},
		{"gpl2", phparray.Of("name", "gpl2", "url", "https://url-to-gpl2-license", "gpl-compatible", true)},
		{"mit", phparray.Of("name", "MIT", "url", "https://url-to-mit-license", "gpl-compatible", true)},
		{"public-domain", phparray.Of("name", "Public Domain", "url", "https://url-to-public-domain-license", "gpl-compatible", true)},
		{"apache", phparray.Of("name", "apache", "url", "https://url-to-apache-license", "gpl-compatible", false)},
		{"copyright", phparray.Of("name", "© Some company", "gpl-compatible", false)},
	} {
		library := at(libraries, c.name)
		assertCount(t, 1, at(library, "css"))
		assertCount(t, 1, at(library, "js"))
		assertEquals(t, c.license, at(library, "license"))
	}
}

// LibraryDiscoveryParserTest_testLibraryOverride ports:
//
//	public function testLibraryOverride(): void {
//	  $mock_theme_path = 'mocked_themes/kittens';
//	  $this->themeManager = $this->createMock(ThemeManagerInterface::class);
//	  $this->activeTheme = $this->getMockBuilder(ActiveTheme::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->activeTheme->expects($this->atLeastOnce())
//	    ->method('getLibrariesOverride')
//	    ->willReturn([
//	      $mock_theme_path => [
//	        'example_module/example' => [
//	          'css' => [
//	            'theme' => [
//	              'css/example.css' => 'css/overridden.css',
//	              'css/example2.css' => FALSE,
//	            ],
//	          ],
//	        ],
//	      ],
//	    ]);
//	  $this->themeManager->expects($this->any())
//	    ->method('getActiveTheme')
//	    ->willReturn($this->activeTheme);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'example_module')
//	    ->willReturn($path);
//	  $this->componentPluginManager = $this->createMock(ComponentPluginManager::class);
//
//	  $this->libraryDiscoveryParser = new TestLibraryDiscoveryParser($this->root, $this->moduleHandler, $this->themeManager, $this->streamWrapperManager, $this->librariesDirectoryFileFinder, $this->extensionPathResolver, $this->componentPluginManager, $this->yamlCacheCollector);
//
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('example_module')
//	    ->willReturn(TRUE);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('example_module');
//	  $library = $libraries['example'];
//
//	  $this->assertCount(0, $library['js']);
//	  $this->assertCount(1, $library['css']);
//	  $this->assertCount(0, $library['dependencies']);
//	  $this->assertEquals($mock_theme_path . '/css/overridden.css', $library['css'][0]['data']);
//	}
func LibraryDiscoveryParserTest_testLibraryOverride(t *testing.T) {
	mockThemePath := "mocked_themes/kittens"
	ldpFix.theme = &asset.ActiveTheme{LibrariesOverride: phparray.Of(
		mockThemePath, phparray.Of(
			"example_module/example", phparray.Of(
				"css", phparray.Of(
					"theme", phparray.Of(
						"css/example.css", "css/overridden.css",
						"css/example2.css", false,
					),
				),
			),
		),
	)}
	ldpFix.moduleExists = true
	library := at(buildLDP(t, "example_module"), "example")
	assertCount(t, 0, at(library, "js"))
	assertCount(t, 1, at(library, "css"))
	assertCount(t, 0, at(library, "dependencies"))
	assertEquals(t, mockThemePath+"/css/overridden.css", at(library, "css", 0, "data"))
}

// LibraryDiscoveryParserTest_testLibraryOverrideDeprecated ports:
//
//	#[IgnoreDeprecations]
//	public function testLibraryOverrideDeprecated(): void {
//	  $this->expectUserDeprecationMessage('Theme "test_theme" is overriding a deprecated library. The "deprecated/deprecated" asset library is deprecated in drupal:X.0.0 and is removed from drupal:Y.0.0. Use another library instead. See https://www.example.com');
//	  $mock_theme_path = 'mocked_themes/kittens';
//	  $this->themeManager = $this->createMock(ThemeManagerInterface::class);
//	  $this->activeTheme = $this->getMockBuilder(ActiveTheme::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->activeTheme->expects($this->atLeastOnce())
//	    ->method('getName')
//	    ->willReturn('test_theme');
//	  $this->activeTheme->expects($this->atLeastOnce())
//	    ->method('getLibrariesOverride')
//	    ->willReturn([
//	      $mock_theme_path => [
//	        'deprecated/deprecated' => [
//	          'css' => [
//	            'theme' => [
//	              'css/example.css' => 'css/overridden.css',
//	            ],
//	          ],
//	        ],
//	      ],
//	    ]);
//	  $this->themeManager->expects($this->any())
//	    ->method('getActiveTheme')
//	    ->willReturn($this->activeTheme);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'deprecated')
//	    ->willReturn($path);
//	  $this->componentPluginManager = $this->createStub(ComponentPluginManager::class);
//	  $this->libraryDiscoveryParser = new TestLibraryDiscoveryParser($this->root, $this->moduleHandler, $this->themeManager, $this->streamWrapperManager, $this->librariesDirectoryFileFinder, $this->extensionPathResolver, $this->componentPluginManager, $this->yamlCacheCollector);
//
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('deprecated')
//	    ->willReturn(TRUE);
//
//	  $this->libraryDiscoveryParser->buildByExtension('deprecated');
//	}
func LibraryDiscoveryParserTest_testLibraryOverrideDeprecated(t *testing.T) {
	mockThemePath := "mocked_themes/kittens"
	ldpFix.theme = &asset.ActiveTheme{Name: "test_theme", LibrariesOverride: phparray.Of(
		mockThemePath, phparray.Of(
			"deprecated/deprecated", phparray.Of(
				"css", phparray.Of("theme", phparray.Of("css/example.css", "css/overridden.css")),
			),
		),
	)}
	ldpFix.moduleExists = true
	buildLDP(t, "deprecated")
	want := `Theme "test_theme" is overriding a deprecated library. The "deprecated/deprecated" asset library is deprecated in drupal:X.0.0 and is removed from drupal:Y.0.0. Use another library instead. See https://www.example.com`
	if len(ldpFix.deprecations) != 1 || ldpFix.deprecations[0] != want {
		t.Errorf("deprecations %q, want %q", ldpFix.deprecations, want)
	}
}

// LibraryDiscoveryParserTest_testCssAssert ports:
//
//	#[DataProvider('providerTestCssAssert')]
//	public function testCssAssert($extension, $exception_message): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with($extension)
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', $extension)
//	    ->willReturn($path);
//
//	  $this->expectException(\AssertionError::class);
//	  $this->expectExceptionMessage($exception_message);
//	  $this->libraryDiscoveryParser->buildByExtension($extension);
//	}
func LibraryDiscoveryParserTest_testCssAssert(t *testing.T, a testkit.Args) {
	extension, message := a.Str(0), a.Str(1)
	ldpFix.moduleExists = true
	_, err := ldpFix.p.BuildByExtension(context.Background(), extension)
	expectException(t, err, asset.ErrAssertion, message)
}

// LibraryDiscoveryParserTest_testNonCoreLibrariesFound ports:
//
//	public function testNonCoreLibrariesFound(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('example_contrib_module')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'example_contrib_module')
//	    ->willReturn($path);
//
//	  $this->librariesDirectoryFileFinder->expects($this->once())
//	    ->method('find')
//	    ->with('third_party_library/css/example.css')
//	    ->willReturn('sites/example.com/libraries/third_party_library/css/example.css');
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('example_contrib_module');
//	  $library = $libraries['third_party_library'];
//
//	  $this->assertCount(0, $library['js']);
//	  $this->assertCount(1, $library['css']);
//	  $this->assertCount(0, $library['dependencies']);
//	  // The location is determined by the libraries directory file finder.
//	  $this->assertEquals('sites/example.com/libraries/third_party_library/css/example.css', $library['css'][0]['data']);
//	}
func LibraryDiscoveryParserTest_testNonCoreLibrariesFound(t *testing.T) {
	ldpFix.moduleExists = true
	var asked []string
	ldpFix.find = func(p string) (string, bool) {
		asked = append(asked, p)
		return "sites/example.com/libraries/third_party_library/css/example.css", true
	}
	library := at(buildLDP(t, "example_contrib_module"), "third_party_library")
	assertCount(t, 0, at(library, "js"))
	assertCount(t, 1, at(library, "css"))
	assertCount(t, 0, at(library, "dependencies"))
	assertEquals(t, "sites/example.com/libraries/third_party_library/css/example.css", at(library, "css", 0, "data"))
	if len(asked) != 1 || asked[0] != "third_party_library/css/example.css" {
		t.Errorf("find() calls %q", asked)
	}
}

// LibraryDiscoveryParserTest_testNonCoreLibrariesNotFound ports:
//
//	public function testNonCoreLibrariesNotFound(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('example_contrib_module')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//
//	  $this->extensionPathResolver->expects($this->once())
//	    ->method('getPath')
//	    ->willReturnMap([
//	      ['module', 'example_contrib_module', $path],
//	      ['profile', 'library_testing', 'profiles/library_testing'],
//	    ]);
//
//	  $this->librariesDirectoryFileFinder->expects($this->once())
//	    ->method('find')
//	    ->with('third_party_library/css/example.css')
//	    ->willReturn(FALSE);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('example_contrib_module');
//	  $library = $libraries['third_party_library'];
//
//	  $this->assertCount(0, $library['js']);
//	  $this->assertCount(1, $library['css']);
//	  $this->assertCount(0, $library['dependencies']);
//	  // The location will be the same as provided in the library definition even
//	  // though it does not exist.
//	  $this->assertEquals('libraries/third_party_library/css/example.css', $library['css'][0]['data']);
//	}
func LibraryDiscoveryParserTest_testNonCoreLibrariesNotFound(t *testing.T) {
	ldpFix.moduleExists = true
	var asked []string
	ldpFix.find = func(p string) (string, bool) {
		asked = append(asked, p)
		return "", false
	}
	library := at(buildLDP(t, "example_contrib_module"), "third_party_library")
	assertCount(t, 0, at(library, "js"))
	assertCount(t, 1, at(library, "css"))
	assertCount(t, 0, at(library, "dependencies"))
	assertEquals(t, "libraries/third_party_library/css/example.css", at(library, "css", 0, "data"))
	if len(asked) != 1 || asked[0] != "third_party_library/css/example.css" {
		t.Errorf("find() calls %q", asked)
	}
}

// LibraryDiscoveryParserTest_testEmptyLibraryFile ports:
//
//	public function testEmptyLibraryFile(): void {
//	  $this->moduleHandler->expects($this->atLeastOnce())
//	    ->method('moduleExists')
//	    ->with('empty')
//	    ->willReturn(TRUE);
//
//	  $path = __DIR__ . '/library_test_files';
//	  $path = substr($path, strlen($this->root) + 1);
//	  $this->extensionPathResolver->expects($this->atLeastOnce())
//	    ->method('getPath')
//	    ->with('module', 'empty')
//	    ->willReturn($path);
//
//	  $libraries = $this->libraryDiscoveryParser->buildByExtension('empty');
//
//	  $this->assertEquals([], $libraries);
//	}
func LibraryDiscoveryParserTest_testEmptyLibraryFile(t *testing.T) {
	ldpFix.moduleExists = true
	assertEquals(t, phparray.New(), buildLDP(t, "empty"))
}

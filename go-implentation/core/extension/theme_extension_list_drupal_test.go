// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ThemeExtensionListTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"context"
	"os"
	"regexp"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// themeListRoot is $this->root for this test: Drupal's three info files it reads, copied
// to testdata/theme_root at the same paths.
const themeListRoot = "testdata/theme_root"

// stubConfig is getConfigFactoryStub(): immutable config objects with the given data.
type stubConfig map[string]*phparray.Array

func (s stubConfig) Get(_ context.Context, name string) (*config.Config, error) {
	c := config.NewImmutableConfig(name, config.Deps{})
	if data, ok := s[name]; ok {
		c.InitWithData(data)
	}
	return c, nil
}

// themeModuleHandler is the prophecy module handler: alter() is recorded,
// buildModuleDependencies() returns its argument.
type themeModuleHandler struct{ alters int }

func (m *themeModuleHandler) Alter(_ context.Context, kind string, data, ctx1, _ any) error {
	if _, ok := data.(*phparray.Array); ok && kind == "system_info" {
		if _, ok := ctx1.(*extension.Extension); ok {
			m.alters++
		}
	}
	return nil
}

func (m *themeModuleHandler) BuildModuleDependencies(x *extension.Extensions) *extension.Extensions {
	return x
}

// recordingParser is the prophecy info parser: it only accepts the three expected paths and
// parses them with a real InfoParser.
type recordingParser struct {
	t      *testing.T
	real   *extension.InfoParser
	called int
}

func (p *recordingParser) Parse(path string) (*phparray.Array, error) {
	switch path {
	case "core/modules/system/tests/themes/test_subtheme/test_subtheme.info.yml",
		"core/modules/system/tests/themes/test_base_theme/test_base_theme.info.yml",
		"core/themes/engines/twig/twig.info.yml":
	default:
		p.t.Errorf("unexpected parse(%q)", path)
	}
	p.called++
	return p.real.Parse(path)
}

type fixedScan map[string][]*extension.Extension

func (f fixedScan) Scan(kind string) ([]*extension.Extension, error) { return f[kind], nil }

var objectField = regexp.MustCompile(`'(name|base theme)'\s*=>\s*'([^']*)'`)

// themesFromProvider builds the provider's (object) ['name' => …, 'info' => […]] themes:
// the first 'name' is the object's, the rest belong to its info.
func themesFromProvider(t *testing.T, v any) *extension.Extensions {
	t.Helper()
	var list []*extension.Extension
	for _, pair := range v.(testkit.Map) {
		src := pair.Value.(testkit.PHP).Source
		matches := objectField.FindAllStringSubmatch(src, -1)
		if len(matches) < 1 || matches[0][1] != "name" {
			t.Fatalf("unexpected provider object %s", src)
		}
		name := matches[0][2]
		info := phparray.New()
		for _, m := range matches[1:] {
			info.Set(m[1], m[2])
		}
		e := extension.NewExtension(nil, "theme", "themes/"+name+"/"+name+".info.yml", "")
		e.Info = info
		list = append(list, e)
	}
	return extension.NewExtensions(list)
}

func newBareThemeList() *extension.ThemeList {
	root := os.DirFS(themeListRoot)
	return extension.NewThemeList(root, "theme", missCache{}, extension.NewInfoParser(root), &themeModuleHandler{}, mapState{}, stubConfig{}, nil, "test")
}

// ThemeExtensionListTest_testRebuildThemeDataWithThemeParents ports:
//
//	public function testRebuildThemeDataWithThemeParents(): void {
//	  $extension_discovery = $this->prophesize(ExtensionDiscovery::class);
//	  $extension_discovery
//	    ->scan('theme')
//	    ->willReturn([
//	      'test_subtheme'  => new Extension($this->root, 'theme', 'core/modules/system/tests/themes/test_subtheme/test_subtheme.info.yml', 'test_subtheme.info.yml'),
//	      'test_base_theme' => new Extension($this->root, 'theme', 'core/modules/system/tests/themes/test_base_theme/test_base_theme.info.yml', 'test_base_theme.info.yml'),
//	    ]);
//	  $extension_discovery
//	    ->scan('theme_engine')
//	    ->willReturn([
//	      'twig' => new Extension($this->root, 'theme_engine', 'core/themes/engines/twig/twig.info.yml', 'twig.engine'),
//	    ]);
//
//	  // Verify that info parser is called with the specified paths.
//	  $argument_condition = function ($path) {
//	    return in_array($path, [
//	      'core/modules/system/tests/themes/test_subtheme/test_subtheme.info.yml',
//	      'core/modules/system/tests/themes/test_base_theme/test_base_theme.info.yml',
//	      'core/themes/engines/twig/twig.info.yml',
//	    ], TRUE);
//	  };
//	  $info_parser = $this->prophesize(InfoParserInterface::class);
//	  $root = $this->root;
//	  $info_parser->parse(Argument::that($argument_condition))
//	    ->shouldBeCalled()
//	    ->will(function ($file) use ($root) {
//	      $info_parser = new InfoParser($root);
//	      return $info_parser->parse($root . '/' . $file[0]);
//	    });
//
//	  $module_handler = $this->prophesize(ModuleHandlerInterface::class);
//	  $module_handler
//	    ->buildModuleDependencies(Argument::type('array'))
//	    ->willReturnArgument(0);
//	  $module_handler
//	    ->alter('system_info', Argument::type('array'), Argument::type(Extension::class), Argument::any())
//	    ->shouldBeCalled();
//
//	  $state = new State(new KeyValueMemoryFactory(), new NullBackend('bin'), new NullLockBackend());
//
//	  $config_factory = $this->getConfigFactoryStub([
//	    'core.extension' => [
//	      'module' => [],
//	      'theme' => [],
//	      'disabled' => [
//	        'theme' => [],
//	      ],
//	      'theme_engine' => '',
//	    ],
//	  ]);
//
//	  $theme_engine_list = new TestThemeEngineExtensionList($this->root, 'theme_engine', new NullBackend('test'), $info_parser->reveal(), $module_handler->reveal(), $state, $config_factory);
//	  $theme_engine_list->setExtensionDiscovery($extension_discovery->reveal());
//
//	  $theme_list = new TestThemeExtensionList($this->root, 'theme', new NullBackend('test'), $info_parser->reveal(), $module_handler->reveal(), $state, $config_factory, $theme_engine_list, 'testing');
//	  $theme_list->setExtensionDiscovery($extension_discovery->reveal());
//
//	  $theme_data = $theme_list->reset()->getList();
//	  $this->assertCount(2, $theme_data);
//
//	  $info_base_theme = $theme_data['test_base_theme'];
//	  $info_subtheme = $theme_data['test_subtheme'];
//
//	  // Ensure some basic properties.
//	  $this->assertInstanceOf('Drupal\Core\Extension\Extension', $info_base_theme);
//	  $this->assertEquals('test_base_theme', $info_base_theme->getName());
//	  $this->assertInstanceOf('Drupal\Core\Extension\Extension', $info_subtheme);
//	  $this->assertEquals('test_subtheme', $info_subtheme->getName());
//
//	  // Test the parent/child-theme properties.
//	  $info_subtheme->info['base theme'] = 'test_base_theme';
//	  $info_base_theme->sub_themes = ['test_subtheme'];
//
//	  $this->assertEquals('core/themes/engines/twig/twig.engine', $info_base_theme->owner);
//	  $this->assertEquals('twig', $info_base_theme->prefix);
//	  $this->assertEquals('core/themes/engines/twig/twig.engine', $info_subtheme->owner);
//	  $this->assertEquals('twig', $info_subtheme->prefix);
//	}
func ThemeExtensionListTest_testRebuildThemeDataWithThemeParents(t *testing.T) {
	ctx := context.Background()
	root := os.DirFS(themeListRoot)
	discovery := fixedScan{
		"theme": {
			extension.NewExtension(root, "theme", "core/modules/system/tests/themes/test_subtheme/test_subtheme.info.yml", "test_subtheme.info.yml"),
			extension.NewExtension(root, "theme", "core/modules/system/tests/themes/test_base_theme/test_base_theme.info.yml", "test_base_theme.info.yml"),
		},
		"theme_engine": {
			extension.NewExtension(root, "theme_engine", "core/themes/engines/twig/twig.info.yml", "twig.engine"),
		},
	}
	parser := &recordingParser{t: t, real: extension.NewInfoParser(root)}
	mh := &themeModuleHandler{}
	st := mapState{}
	cfg := stubConfig{"core.extension": testkit.Parse("module", testkit.Map{}, "theme", testkit.Map{}, "disabled", testkit.Map{{Key: "theme", Value: testkit.Map{}}}, "theme_engine", "")}
	engines := extension.NewThemeEngineList(root, "theme_engine", missCache{}, parser, mh, st)
	engines.Discovery = func() extension.Scanner { return discovery }
	themes := extension.NewThemeList(root, "theme", missCache{}, parser, mh, st, cfg, engines, "testing")
	themes.Discovery = func() extension.Scanner { return discovery }
	if !assert.NoError(t, themes.Reset(ctx)) {
		return
	}
	data, err := themes.GetList(ctx, false)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, 2, data.Len())
	base, sub := data.Get("test_base_theme"), data.Get("test_subtheme")
	if !assert.True(t, base != nil && sub != nil) {
		return
	}
	assert.Same(t, "test_base_theme", base.Name())
	assert.Same(t, "test_subtheme", sub.Name())
	assert.Same(t, "core/themes/engines/twig/twig.engine", base.Value("owner"))
	assert.Same(t, "twig", base.Value("prefix"))
	assert.Same(t, "core/themes/engines/twig/twig.engine", sub.Value("owner"))
	assert.Same(t, "twig", sub.Value("prefix"))
	assert.True(t, parser.called > 0, "parse() should be called")
	assert.True(t, mh.alters > 0, "alter('system_info', …) should be called")
}

// ThemeExtensionListTest_testGetBaseThemes ports:
//
//	#[DataProvider('providerTestDoGetBaseThemes')]
//	#[IgnoreDeprecations]
//	public function testGetBaseThemes(array $themes, $theme, array $expected): void {
//	  // Mocks and stubs.
//	  $module_handler = $this->prophesize(ModuleHandlerInterface::class);
//	  $state = new State(new KeyValueMemoryFactory(), new NullBackend('bin'), new NullLockBackend());
//	  $config_factory = $this->getConfigFactoryStub([]);
//	  $theme_engine_list = $this->prophesize(ThemeEngineExtensionList::class);
//	  $theme_listing = new ThemeExtensionList($this->root, 'theme', new NullBackend('test'), new InfoParser($this->root), $module_handler->reveal(), $state, $config_factory, $theme_engine_list->reveal(), 'test');
//
//	  $this->expectUserDeprecationMessage("\Drupal\Core\Extension\ThemeExtensionList::getBaseThemes() is deprecated in drupal:10.3.0 and is removed from drupal:12.0.0. There is no direct replacement. See https://www.drupal.org/node/3413187");
//	  $base_themes = $theme_listing->getBaseThemes($themes, $theme);
//
//	  $this->assertEquals($expected, $base_themes);
//	}
func ThemeExtensionListTest_testGetBaseThemes(t *testing.T, a testkit.Args) {
	l := newBareThemeList()
	var deprecations []string
	l.Deprecated = func(m string) { deprecations = append(deprecations, m) }
	got := l.GetBaseThemes(themesFromProvider(t, a.Get(0, nil)), a.Str(1))
	assert.Equal(t, []string{`\Drupal\Core\Extension\ThemeExtensionList::getBaseThemes() is deprecated in drupal:10.3.0 and is removed from drupal:12.0.0. There is no direct replacement. See https://www.drupal.org/node/3413187`}, deprecations)
	assert.Equal(t, any(testkit.ToArray(a.Get(2, nil))), any(got))
}

// ThemeExtensionListTest_testDoGetBaseThemes ports:
//
//	#[DataProvider('providerTestDoGetBaseThemes')]
//	public function testDoGetBaseThemes(array $themes, $theme, array $expected): void {
//	  // Mocks and stubs.
//	  $module_handler = $this->prophesize(ModuleHandlerInterface::class);
//	  $state = new State(new KeyValueMemoryFactory(), new NullBackend('bin'), new NullLockBackend());
//	  $config_factory = $this->getConfigFactoryStub([]);
//	  $theme_engine_list = $this->prophesize(ThemeEngineExtensionList::class);
//	  $theme_listing = new ThemeExtensionList($this->root, 'theme', new NullBackend('test'), new InfoParser($this->root), $module_handler->reveal(), $state, $config_factory, $theme_engine_list->reveal(), 'test');
//
//	  $method_to_test = (new \ReflectionObject($theme_listing))->getMethod('doGetBaseThemes');
//	  $base_themes = $method_to_test->invoke($theme_listing, $themes, $theme);
//
//	  $this->assertEquals($expected, $base_themes);
//	}
func ThemeExtensionListTest_testDoGetBaseThemes(t *testing.T, a testkit.Args) {
	l := newBareThemeList()
	got := l.DoGetBaseThemes(themesFromProvider(t, a.Get(0, nil)), a.Str(1))
	assert.Equal(t, any(testkit.ToArray(a.Get(2, nil))), any(got))
}

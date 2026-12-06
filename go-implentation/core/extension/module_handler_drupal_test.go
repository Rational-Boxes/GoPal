// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ModuleHandlerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"context"
	"fmt"
	"os"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/hook"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// moduleHandlerRoot is $this->root for this test: the fixture modules it reads, copied to
// testdata/module_handler_root at the same paths.
const moduleHandlerRoot = "testdata/module_handler_root"

const mhModules = "core/tests/Drupal/Tests/Core/Extension/modules"

// fixtureFunction is a function of a fixture module's files (or TestHookClass::someMethod,
// module ""): Go has no files to load, so the module says when PHP would define it.
type fixtureFunction struct {
	module string
	fn     hook.Listener
}

func returnArg(args ...any) (any, error) { return args[0], nil }

var fixtureFunctions = map[string]fixtureFunction{
	"module_handler_test_hook":         {"module_handler_test", returnArg},
	"module_handler_test_added_hook":   {"module_handler_test_added", returnArg},
	"module_handler_test_added_helper": {"module_handler_test_added", returnArg},
	"module_handler_test_all1_hook": {"module_handler_test_all1", func(args ...any) (any, error) {
		return phparray.List(args[0]), nil
	}},
	"module_handler_test_all2_hook": {"module_handler_test_all2", returnArg},
	"TestHookClass::someMethod":     {"", func(...any) (any, error) { return nil, nil }},
	"test_module_token_info":        {"test_module", func(...any) (any, error) { return phparray.New(), nil }},
}

// fixtureResolver is the mocked CallableResolver: a definition is its own callable.
type fixtureResolver struct{}

func (fixtureResolver) Callable(id string) (hook.Listener, error) {
	if f, ok := fixtureFunctions[id]; ok {
		return f.fn, nil
	}
	return nil, fmt.Errorf("no callable %s", id)
}

func (fixtureResolver) Function(name string) (hook.Listener, bool) {
	f, ok := fixtureFunctions[name]
	return f.fn, ok
}

// functionExists is function_exists(): the function's module has been loaded.
func functionExists(h *extension.ModuleHandler, name string) bool {
	f, ok := fixtureFunctions[name]
	return ok && h.IsModuleLoaded(f.module)
}

type mhModule struct{ name, path string }

// newModuleHandler is `new ModuleHandler($this->root, [module => [type, pathname,
// filename]], new KeyValueMemoryFactory(), $resolver, new NullBackend('bootstrap'))`.
func newModuleHandler(modules []mhModule, kvf kv.Factory) *extension.ModuleHandler {
	var list []extension.ModuleListEntry
	for _, m := range modules {
		filename := ""
		if _, err := os.Stat(moduleHandlerRoot + "/" + m.path + "/" + m.name + ".module"); err == nil {
			filename = m.name + ".module"
		}
		list = append(list, extension.ModuleListEntry{Name: m.name, Type: "module", Pathname: m.path + "/" + m.name + ".info.yml", Filename: filename})
	}
	if kvf == nil {
		kvf = kv.NewMemoryFactory()
	}
	return extension.NewModuleHandler(os.DirFS(moduleHandlerRoot), list, kvf, fixtureResolver{}, cache.NewNullBackend("bootstrap"))
}

// getModuleHandler is getModuleHandler(): module_handler_test is added after the given
// modules; nil arrays are [].
func getModuleHandler(t *testing.T, modules []mhModule, implementations, includes, groupIncludes *phparray.Array, loadAll bool) *extension.ModuleHandler {
	t.Helper()
	modules = append(modules, mhModule{"module_handler_test", mhModules + "/module_handler_test"})
	kvf := kv.NewMemoryFactory()
	store := kvf.Get("hook_data")
	for k, v := range map[string]*phparray.Array{"hook_list": implementations, "includes": includes, "group_includes": groupIncludes} {
		if v == nil {
			v = phparray.New()
		}
		if err := store.Set(context.Background(), k, v); err != nil {
			t.Fatal(err)
		}
	}
	h := newModuleHandler(modules, kvf)
	if loadAll {
		h.LoadAll()
	}
	return h
}

// moduleList is getModuleList() as name => [type, pathname, filename].
func moduleList(x *extension.Extensions) map[string][3]string {
	out := map[string][3]string{}
	for _, e := range x.All() {
		out[e.Name()] = [3]string{e.Type(), e.Pathname(), e.ExtensionFilename()}
	}
	return out
}

// implementationLists is the protected $hookImplementationLists as hook => [identifiers,
// modules], with the hooks in the order they were built.
func implementationLists(h *extension.ModuleHandler) ([]string, map[string][2][]string) {
	order, lists := h.ImplementationLists()
	out := map[string][2][]string{}
	for k, l := range lists {
		out[k] = [2][]string{l.Identifiers, l.Modules}
	}
	return order, out
}

// ModuleHandlerTest_testLoadModule ports:
//
//	public function testLoadModule(): void {
//	  $moduleList = [
//	    'module_handler_test_added' => 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test_added',
//	  ];
//	  $module_handler = $this->getModuleHandler($moduleList);
//	  $this->assertTrue($module_handler->load('module_handler_test'));
//	  $this->assertTrue(function_exists('module_handler_test_hook'));
//
//	  $this->assertTrue($module_handler->load('module_handler_test_added'));
//	  $this->assertTrue(function_exists('module_handler_test_added_helper'), 'Function exists after being loaded.');
//	  $this->assertTrue($module_handler->load('module_handler_test_added'));
//
//	  $this->assertFalse($module_handler->load('module_handler_test_dne'), 'Non-existent modules returns false.');
//	}
func ModuleHandlerTest_testLoadModule(t *testing.T) {
	h := getModuleHandler(t, []mhModule{{"module_handler_test_added", mhModules + "/module_handler_test_added"}}, nil, nil, nil, true)
	assert.True(t, h.Load("module_handler_test"))
	assert.True(t, functionExists(h, "module_handler_test_hook"))

	assert.True(t, h.Load("module_handler_test_added"))
	assert.True(t, functionExists(h, "module_handler_test_added_helper"), "Function exists after being loaded.")
	assert.True(t, h.Load("module_handler_test_added"))

	assert.False(t, h.Load("module_handler_test_dne"), "Non-existent modules returns false.")
}

// ModuleHandlerTest_testLoadAllModules ports:
//
//	#[IgnoreDeprecations]
//	public function testLoadAllModules(): void {
//	  $moduleList = [
//	    'module_handler_test_all1' => 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test_all1',
//	    'module_handler_test_all2' => 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test_all2',
//	  ];
//	  $module_handler = $this->getModuleHandler($moduleList);
//	  $module_handler->loadAll();
//	  $this->assertTrue(function_exists('module_handler_test_all1_hook'), 'Function exists after being loaded.');
//	  $this->assertTrue(function_exists('module_handler_test_all2_hook'), 'Function exists after being loaded.');
//	}
func ModuleHandlerTest_testLoadAllModules(t *testing.T) {
	h := getModuleHandler(t, []mhModule{
		{"module_handler_test_all1", mhModules + "/module_handler_test_all1"},
		{"module_handler_test_all2", mhModules + "/module_handler_test_all2"},
	}, nil, nil, nil, true)
	h.LoadAll()
	assert.True(t, functionExists(h, "module_handler_test_all1_hook"), "Function exists after being loaded.")
	assert.True(t, functionExists(h, "module_handler_test_all2_hook"), "Function exists after being loaded.")
}

// ModuleHandlerTest_testModuleReloading ports:
//
//	public function testModuleReloading(): void {
//	  $module_handler = $this->getMockBuilder(ModuleHandler::class)
//	    ->setConstructorArgs([
//	      $this->root,
//	      [
//	        'module_handler_test' => [
//	          'type' => 'module',
//	          'pathname' => 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test/module_handler_test.info.yml',
//	          'filename' => 'module_handler_test.module',
//	        ],
//	      ],
//	      new KeyValueMemoryFactory(),
//	      $this->createMock(CallableResolver::class),
//	      new NullBackend('bootstrap'),
//	    ])
//	    ->onlyMethods(['load'])
//	    ->getMock();
//	  $calls = [
//	    'module_handler_test',
//	  ];
//	  $module_handler->expects($this->once())
//	    ->method('load')
//	    ->with($this->callback(function (string $module) use (&$calls): bool {
//	      return $module === array_shift($calls);
//	    }));
//	  $module_handler->reload();
//	}
func ModuleHandlerTest_testModuleReloading(t *testing.T) {
	// adapt: load() cannot be mocked; reload() must load the one module.
	h := newModuleHandler([]mhModule{{"module_handler_test", mhModules + "/module_handler_test"}}, nil)
	assert.False(t, h.IsModuleLoaded("module_handler_test"))
	h.Reload()
	assert.True(t, h.IsModuleLoaded("module_handler_test"))
	assert.True(t, h.IsLoaded())
}

// ModuleHandlerTest_testIsLoaded ports:
//
//	public function testIsLoaded(): void {
//	  $module_handler = $this->getModuleHandler(loadAll: FALSE);
//	  $this->assertFalse($module_handler->isLoaded());
//	  $module_handler->loadAll();
//	  $this->assertTrue($module_handler->isLoaded());
//	}
func ModuleHandlerTest_testIsLoaded(t *testing.T) {
	h := getModuleHandler(t, nil, nil, nil, nil, false)
	assert.False(t, h.IsLoaded())
	h.LoadAll()
	assert.True(t, h.IsLoaded())
}

// ModuleHandlerTest_testGetModuleList ports:
//
//	public function testGetModuleList(): void {
//	  $this->assertEquals($this->getModuleHandler()->getModuleList(), [
//	    'module_handler_test' => new Extension($this->root, 'module', 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test/module_handler_test.info.yml', 'module_handler_test.module'),
//	  ]);
//	}
func ModuleHandlerTest_testGetModuleList(t *testing.T) {
	assert.Equal(t, map[string][3]string{
		"module_handler_test": {"module", mhModules + "/module_handler_test/module_handler_test.info.yml", "module_handler_test.module"},
	}, moduleList(getModuleHandler(t, nil, nil, nil, nil, true).ModuleList()))
}

// ModuleHandlerTest_testGetModuleWithExistingModule ports:
//
//	public function testGetModuleWithExistingModule(): void {
//	  $this->assertEquals($this->getModuleHandler()->getModule('module_handler_test'), new Extension($this->root, 'module', 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test/module_handler_test.info.yml', 'module_handler_test.module'));
//	}
func ModuleHandlerTest_testGetModuleWithExistingModule(t *testing.T) {
	e, err := getModuleHandler(t, nil, nil, nil, nil, true).Module("module_handler_test")
	if assert.NoError(t, err) {
		assert.Equal(t, [3]string{"module", mhModules + "/module_handler_test/module_handler_test.info.yml", "module_handler_test.module"}, [3]string{e.Type(), e.Pathname(), e.ExtensionFilename()})
	}
}

// ModuleHandlerTest_testGetModuleWithNonExistingModule ports:
//
//	public function testGetModuleWithNonExistingModule(): void {
//	  $this->expectException(UnknownExtensionException::class);
//	  $this->getModuleHandler()->getModule('claire_alice_watch_my_little_pony_module_that_does_not_exist');
//	}
func ModuleHandlerTest_testGetModuleWithNonExistingModule(t *testing.T) {
	_, err := getModuleHandler(t, nil, nil, nil, nil, true).Module("claire_alice_watch_my_little_pony_module_that_does_not_exist")
	assert.ErrorIs(t, err, extension.ErrUnknownExtension)
}

// ModuleHandlerTest_testSetModuleList ports:
//
//	public function testSetModuleList(): void {
//	  $fixture_module_handler = $this->getModuleHandler();
//	  $module_handler = $this->getMockBuilder(ModuleHandler::class)
//	    ->setConstructorArgs([
//	      $this->root,
//	      [],
//	      new KeyValueMemoryFactory(),
//	      $this->createMock(CallableResolver::class),
//	      new NullBackend('bootstrap'),
//	    ])
//	    ->onlyMethods(['resetImplementations'])
//	    ->getMock();
//
//	  // Ensure we reset implementations when settings a new modules list.
//	  $module_handler->expects($this->once())->method('resetImplementations');
//
//	  // Make sure we're starting empty.
//	  $this->assertEquals([], $module_handler->getModuleList());
//
//	  // Replace the list with a prebuilt list.
//	  $module_handler->setModuleList($fixture_module_handler->getModuleList());
//
//	  // Ensure those changes are stored.
//	  $this->assertEquals($fixture_module_handler->getModuleList(), $module_handler->getModuleList());
//	}
func ModuleHandlerTest_testSetModuleList(t *testing.T) {
	// adapt: resetImplementations() cannot be mocked; a list built before setModuleList()
	// must be gone after it.
	ctx := context.Background()
	fixture := getModuleHandler(t, nil, nil, nil, nil, true)
	h := newModuleHandler(nil, nil)
	_, _ = h.HasImplementations(ctx, "hook")
	order, _ := implementationLists(h)
	assert.Equal(t, []string{"hook"}, order)
	assert.Equal(t, map[string][3]string{}, moduleList(h.ModuleList()))
	h.SetModuleList(fixture.ModuleList())
	assert.Equal(t, moduleList(fixture.ModuleList()), moduleList(h.ModuleList()))
	order, _ = implementationLists(h)
	assert.Equal(t, []string(nil), order)
}

// ModuleHandlerTest_testModuleExists ports:
//
//	public function testModuleExists(): void {
//	  $module_handler = $this->getModuleHandler();
//	  $this->assertTrue($module_handler->moduleExists('module_handler_test'));
//	  $this->assertFalse($module_handler->moduleExists('module_handler_test_added'));
//	}
func ModuleHandlerTest_testModuleExists(t *testing.T) {
	h := getModuleHandler(t, nil, nil, nil, nil, true)
	assert.True(t, h.ModuleExists("module_handler_test"))
	assert.False(t, h.ModuleExists("module_handler_test_added"))
}

// ModuleHandlerTest_testLoadAllIncludes ports:
//
//	#[IgnoreDeprecations]
//	public function testLoadAllIncludes(): void {
//	  $this->expectUserDeprecationMessage('ModuleHandler::loadAllIncludes() is deprecated in drupal:11.3.0 and is removed from drupal:13.0.0. There is no replacement. See https://www.drupal.org/node/3536432');
//	  $this->assertTrue(TRUE);
//	  $module_handler = $this->getMockBuilder(ModuleHandler::class)
//	    ->setConstructorArgs([
//	      $this->root,
//	      [
//	        'module_handler_test' => [
//	          'type' => 'module',
//	          'pathname' => 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test/module_handler_test.info.yml',
//	          'filename' => 'module_handler_test.module',
//	        ],
//	      ],
//	      new KeyValueMemoryFactory(),
//	      $this->createMock(CallableResolver::class),
//	      new NullBackend('bootstrap'),
//	    ])
//	    ->onlyMethods(['loadInclude'])
//	    ->getMock();
//
//	  // Ensure we reset implementations when settings a new modules list.
//	  $module_handler->expects($this->once())->method('loadInclude');
//	  $module_handler->loadAllIncludes('hook');
//	}
func ModuleHandlerTest_testLoadAllIncludes(t *testing.T) {
	// adapt: loadInclude() cannot be mocked; the deprecation is checked.
	h := newModuleHandler([]mhModule{{"module_handler_test", mhModules + "/module_handler_test"}}, nil)
	var deprecations []string
	h.Deprecated = func(m string) { deprecations = append(deprecations, m) }
	h.LoadAllIncludes("hook", "")
	assert.Equal(t, []string{"ModuleHandler::loadAllIncludes() is deprecated in drupal:11.3.0 and is removed from drupal:13.0.0. There is no replacement. See https://www.drupal.org/node/3536432"}, deprecations)
}

// ModuleHandlerTest_testLoadInclude ports:
//
//	#[PreserveGlobalState(FALSE)]
//	#[RunInSeparateProcess]
//	public function testLoadInclude(): void {
//	  $module_handler = $this->getModuleHandler();
//	  // Include exists.
//	  $this->assertEquals(__DIR__ . '/modules/module_handler_test/hook_include.inc', $module_handler->loadInclude('module_handler_test', 'inc', 'hook_include'));
//	  $this->assertTrue(function_exists('module_handler_test_hook_include'));
//	  // Include doesn't exist.
//	  $this->assertFalse($module_handler->loadInclude('module_handler_test', 'install'));
//	}
func ModuleHandlerTest_testLoadInclude(t *testing.T) {
	// adapt: the path is relative to the root, and nothing is included (so
	// module_handler_test_hook_include() is not checked).
	h := getModuleHandler(t, nil, nil, nil, nil, true)
	assert.Same(t, mhModules+"/module_handler_test/hook_include.inc", h.LoadInclude("module_handler_test", "inc", "hook_include"))
	assert.Same(t, "", h.LoadInclude("module_handler_test", "install", ""))
}

// ModuleHandlerTest_testInvokeModuleEnabled ports:
//
//	public function testInvokeModuleEnabled(): void {
//	  $module_handler = $this->getModuleHandler();
//	  $module_handler->loadAll();
//	  $this->assertTrue($module_handler->invoke('module_handler_test', 'hook', [TRUE]), 'Installed module runs hook.');
//	  $this->assertFalse($module_handler->invoke('module_handler_test', 'hook', [FALSE]), 'Installed module runs hook.');
//	  $this->assertNull($module_handler->invoke('module_handler_test_fake', 'hook', [FALSE]), 'Installed module runs hook.');
//	}
func ModuleHandlerTest_testInvokeModuleEnabled(t *testing.T) {
	ctx := context.Background()
	h := getModuleHandler(t, nil, nil, nil, nil, true)
	h.LoadAll()
	got, err := h.Invoke(ctx, "module_handler_test", "hook", true)
	assert.NoError(t, err)
	assert.Same(t, true, got, "Installed module runs hook.")
	got, err = h.Invoke(ctx, "module_handler_test", "hook", false)
	assert.NoError(t, err)
	assert.Same(t, false, got, "Installed module runs hook.")
	got, err = h.Invoke(ctx, "module_handler_test_fake", "hook", false)
	assert.NoError(t, err)
	assert.Nil(t, got, "Installed module runs hook.")
}

// ModuleHandlerTest_testImplementsHookModuleEnabled ports:
//
//	public function testImplementsHookModuleEnabled(): void {
//	  $implementations = [
//	    'hook' => [
//	      'module_handler_test_hook' => 'module_handler_test',
//	      'module_handler_test_added_hook' => 'module_handler_test_added',
//	    ],
//	  ];
//	  $moduleList = [
//	    'module_handler_test_added' => 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test_added',
//	    'module_handler_test_no_hook' => 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test_no_hook',
//	  ];
//	  $includes_per_function = [
//	    'hook' => [
//	      'module_handler_test_added_hook' => 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test_added/module_handler_test_added.hook.inc',
//	    ],
//	  ];
//	  $module_handler = $this->getModuleHandler($moduleList, $implementations, $includes_per_function);
//
//	  $this->assertTrue($module_handler->hasImplementations('hook', 'module_handler_test'), 'Installed module implementation found.');
//	  $this->assertTrue($module_handler->hasImplementations('hook', 'module_handler_test_added'), 'Runtime added module with implementation in include found.');
//	  $this->assertFalse($module_handler->hasImplementations('hook', 'module_handler_test_no_hook'), 'Missing implementation not found.');
//	}
func ModuleHandlerTest_testImplementsHookModuleEnabled(t *testing.T) {
	ctx := context.Background()
	implementations := phparray.Of("hook", phparray.Of(
		"module_handler_test_hook", "module_handler_test",
		"module_handler_test_added_hook", "module_handler_test_added",
	))
	includes := phparray.Of("hook", phparray.Of(
		"module_handler_test_added_hook", mhModules+"/module_handler_test_added/module_handler_test_added.hook.inc",
	))
	h := getModuleHandler(t, []mhModule{
		{"module_handler_test_added", mhModules + "/module_handler_test_added"},
		{"module_handler_test_no_hook", mhModules + "/module_handler_test_no_hook"},
	}, implementations, includes, nil, true)
	has := func(module string) bool {
		ok, err := h.HasImplementationsFor(ctx, "hook", module)
		assert.NoError(t, err)
		return ok
	}
	assert.True(t, has("module_handler_test"), "Installed module implementation found.")
	assert.True(t, has("module_handler_test_added"), "Runtime added module with implementation in include found.")
	assert.False(t, has("module_handler_test_no_hook"), "Missing implementation not found.")
}

// ModuleHandlerTest_testInvokeAll ports:
//
//	#[IgnoreDeprecations]
//	public function testInvokeAll(): void {
//	  $implementations = [
//	    'hook' => [
//	      'module_handler_test_hook' => 'module_handler_test',
//	      'module_handler_test_all1_hook' => 'module_handler_test_all1',
//	      'module_handler_test_all2_hook' => 'module_handler_test_all2',
//	    ],
//	  ];
//	  $moduleList = [
//	    'module_handler_test_all1' => 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test_all1',
//	    'module_handler_test_all2' => 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test_all2',
//	  ];
//	  $module_handler = $this->getModuleHandler($moduleList, $implementations);
//	  $this->assertEquals([TRUE, TRUE, TRUE], $module_handler->invokeAll('hook', [TRUE]));
//	}
func ModuleHandlerTest_testInvokeAll(t *testing.T) {
	implementations := phparray.Of("hook", phparray.Of(
		"module_handler_test_hook", "module_handler_test",
		"module_handler_test_all1_hook", "module_handler_test_all1",
		"module_handler_test_all2_hook", "module_handler_test_all2",
	))
	h := getModuleHandler(t, []mhModule{
		{"module_handler_test_all1", mhModules + "/module_handler_test_all1"},
		{"module_handler_test_all2", mhModules + "/module_handler_test_all2"},
	}, implementations, nil, nil, true)
	got, err := h.InvokeAll(context.Background(), "hook", true)
	if assert.NoError(t, err) {
		assert.Same(t, phparray.List(true, true, true), got)
	}
}

// ModuleHandlerTest_testHasImplementations ports:
//
//	public function testHasImplementations(): void {
//	  $implementations = [
//	    'some_hook' => [
//	      TestHookClass::class . '::someMethod' => 'some_module',
//	    ],
//	    // Set up a hook list closure with empty result.
//	    // This can theoretically happen if the implementations are for modules that
//	    // are not installed.
//	    'empty_hook' => [],
//	  ];
//
//	  $module_handler = $this->getModuleHandler([], $implementations);
//	  $module_handler->setModuleList(['some_module' => TRUE]);
//	  $r = new \ReflectionObject($module_handler);
//	  $get_lists = fn () => $r->getProperty('hookImplementationLists')->getValue($module_handler);
//
//	  $this->assertSame([], $get_lists());
//	  $this->assertTrue($module_handler->hasImplementations('some_hook'));
//	  $this->assertEquals(
//	    [
//	      'some_hook' => new ImplementationList([TestHookClass::class . '::someMethod'], ['some_module']),
//	    ],
//	    $get_lists(),
//	  );
//	  $this->assertFalse($module_handler->hasImplementations('unknown_hook'));
//	  $this->assertEquals(
//	    [
//	      'some_hook' => new ImplementationList([TestHookClass::class . '::someMethod'], ['some_module']),
//	      'unknown_hook' => new ImplementationList([], []),
//	    ],
//	    $get_lists(),
//	  );
//	  $this->assertFalse($module_handler->hasImplementations('empty_hook'));
//	  $this->assertEquals(
//	    [
//	      'some_hook' => new ImplementationList([TestHookClass::class . '::someMethod'], ['some_module']),
//	      'unknown_hook' => new ImplementationList([], []),
//	      'empty_hook' => new ImplementationList([], []),
//	    ],
//	    $get_lists(),
//	  );
//	}
func ModuleHandlerTest_testHasImplementations(t *testing.T) {
	ctx := context.Background()
	implementations := phparray.Of(
		"some_hook", phparray.Of("TestHookClass::someMethod", "some_module"),
		"empty_hook", phparray.New(),
	)
	h := getModuleHandler(t, nil, implementations, nil, nil, true)
	// adapt: setModuleList(['some_module' => TRUE]); Go's list holds extensions.
	h.SetModuleList(extension.NewExtensions([]*extension.Extension{extension.NewExtension(os.DirFS(moduleHandlerRoot), "module", "some_module/some_module.info.yml", "")}))
	some := [2][]string{{"TestHookClass::someMethod"}, {"some_module"}}
	none := [2][]string{nil, nil}
	check := func(order []string, lists map[string][2][]string) {
		t.Helper()
		gotOrder, gotLists := implementationLists(h)
		assert.Equal(t, order, gotOrder)
		assert.Equal(t, lists, gotLists)
	}
	check(nil, map[string][2][]string{})
	ok, err := h.HasImplementations(ctx, "some_hook")
	assert.NoError(t, err)
	assert.True(t, ok)
	check([]string{"some_hook"}, map[string][2][]string{"some_hook": some})
	ok, _ = h.HasImplementations(ctx, "unknown_hook")
	assert.False(t, ok)
	check([]string{"some_hook", "unknown_hook"}, map[string][2][]string{"some_hook": some, "unknown_hook": none})
	ok, _ = h.HasImplementations(ctx, "empty_hook")
	assert.False(t, ok)
	check([]string{"some_hook", "unknown_hook", "empty_hook"}, map[string][2][]string{"some_hook": some, "unknown_hook": none, "empty_hook": none})
}

// ModuleHandlerTest_testGetModuleDirectories ports:
//
//	public function testGetModuleDirectories(): void {
//	  $moduleList = [
//	    'node' => 'core/modules/node',
//	  ];
//	  $module_handler = $this->getModuleHandler($moduleList);
//	  $moduleDirectories = [
//	    'node' => $this->root . '/core/modules/node',
//	    'module_handler_test' => $this->root . '/core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test',
//	  ];
//	  $this->assertEquals($moduleDirectories, $module_handler->getModuleDirectories());
//	}
func ModuleHandlerTest_testGetModuleDirectories(t *testing.T) {
	// adapt: directories are relative to the root (PHP prefixes $this->root).
	h := getModuleHandler(t, []mhModule{{"node", "core/modules/node"}}, nil, nil, nil, true)
	assert.Same(t, phparray.Of(
		"node", "core/modules/node",
		"module_handler_test", mhModules+"/module_handler_test",
	), h.ModuleDirectories())
}

// ModuleHandlerTest_testGroupIncludes ports:
//
//	#[IgnoreDeprecations]
//	public function testGroupIncludes(): void {
//	  self::setupGroupIncludes();
//	  $this->expectUserDeprecationMessage('Autoloading hooks in the file (vfs://drupal_root/test_module.tokens.inc) is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Move the functions in this file to either the .module file or other appropriate location. See https://www.drupal.org/node/3489765');
//	  $moduleHandler = $this->getModuleHandler([], ['token_info' => ['test_module_token_info' => 'test_module']], [], ['token_info' => self::GROUP_INCLUDES['token_info']]);
//	  $this->assertFalse(function_exists('_test_module_helper'));
//	  $moduleHandler->invokeAll('token_info');
//	  $this->assertTrue(function_exists('_test_module_helper'));
//	}
func ModuleHandlerTest_testGroupIncludes(t *testing.T) {
	// adapt: self::setupGroupIncludes() writes PHP files to vfs; Go includes nothing, so the
	// deprecation that the group include triggers when the list is built is what is checked.
	const tokens = "vfs://drupal_root/test_module.tokens.inc"
	h := getModuleHandler(t, nil,
		phparray.Of("token_info", phparray.Of("test_module_token_info", "test_module")), nil,
		phparray.Of("token_info", phparray.List(tokens)), true)
	var deprecations []string
	h.Deprecated = func(m string) { deprecations = append(deprecations, m) }
	assert.Equal(t, []string(nil), deprecations)
	_, err := h.InvokeAll(context.Background(), "token_info")
	assert.NoError(t, err)
	assert.Equal(t, []string{"Autoloading hooks in the file (" + tokens + ") is deprecated in drupal:11.2.0 and is removed from drupal:12.0.0. Move the functions in this file to either the .module file or other appropriate location. See https://www.drupal.org/node/3489765"}, deprecations)
}

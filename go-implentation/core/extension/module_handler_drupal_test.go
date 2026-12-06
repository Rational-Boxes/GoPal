// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ModuleHandlerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// ModuleHandlerTest_testGetModuleList ports:
//
//	public function testGetModuleList(): void {
//	  $this->assertEquals($this->getModuleHandler()->getModuleList(), [
//	    'module_handler_test' => new Extension($this->root, 'module', 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test/module_handler_test.info.yml', 'module_handler_test.module'),
//	  ]);
//	}
func ModuleHandlerTest_testGetModuleList(t *testing.T) {
	testkit.TODO(t)
}

// ModuleHandlerTest_testGetModuleWithExistingModule ports:
//
//	public function testGetModuleWithExistingModule(): void {
//	  $this->assertEquals($this->getModuleHandler()->getModule('module_handler_test'), new Extension($this->root, 'module', 'core/tests/Drupal/Tests/Core/Extension/modules/module_handler_test/module_handler_test.info.yml', 'module_handler_test.module'));
//	}
func ModuleHandlerTest_testGetModuleWithExistingModule(t *testing.T) {
	testkit.TODO(t)
}

// ModuleHandlerTest_testGetModuleWithNonExistingModule ports:
//
//	public function testGetModuleWithNonExistingModule(): void {
//	  $this->expectException(UnknownExtensionException::class);
//	  $this->getModuleHandler()->getModule('claire_alice_watch_my_little_pony_module_that_does_not_exist');
//	}
func ModuleHandlerTest_testGetModuleWithNonExistingModule(t *testing.T) {
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// ModuleHandlerTest_testModuleExists ports:
//
//	public function testModuleExists(): void {
//	  $module_handler = $this->getModuleHandler();
//	  $this->assertTrue($module_handler->moduleExists('module_handler_test'));
//	  $this->assertFalse($module_handler->moduleExists('module_handler_test_added'));
//	}
func ModuleHandlerTest_testModuleExists(t *testing.T) {
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ExtensionListTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
}

// ExtensionListTest_testGetName ports:
//
//	public function testGetName(): void {
//	  $test_extension_list = $this->setupTestExtensionList();
//
//	  $this->assertEquals('test name', $test_extension_list->getName('test_name'));
//	}
func ExtensionListTest_testGetName(t *testing.T) {
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// ExtensionListTest_testCheckIncompatibility ports:
//
//	#[DataProvider('providerCheckIncompatibility')]
//	public function testCheckIncompatibility($additional_settings, $expected): void {
//	  $test_extension_list = $this->setupTestExtensionList(['test_name'], $additional_settings);
//	  $this->assertSame($expected, $test_extension_list->checkIncompatibility('test_name'));
//	}
func ExtensionListTest_testCheckIncompatibility(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

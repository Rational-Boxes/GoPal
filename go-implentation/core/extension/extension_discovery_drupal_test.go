// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Extension/ExtensionDiscoveryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package extension_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
}

// ExtensionDiscoveryTest_testExtensionDiscoveryTypeComment ports:
//
//	public function testExtensionDiscoveryTypeComment(): void {
//	  $extension_discovery = new ExtensionDiscovery($this->root, TRUE, [], 'sites/default');
//	  $modules = $extension_discovery->scan('module', TRUE);
//	  $this->assertArrayHasKey('module_info_type_comment', $modules);
//	}
func ExtensionDiscoveryTest_testExtensionDiscoveryTypeComment(t *testing.T) {
	testkit.TODO(t)
}

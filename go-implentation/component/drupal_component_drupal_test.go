// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/DrupalComponentTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package component_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// DrupalComponentTest_testNoCoreInComponent ports:
//
//	public function testNoCoreInComponent(): void {
//	  $component_path = dirname(substr(__DIR__, 0, -strlen(__NAMESPACE__))) . '/lib/Drupal/Component';
//	  foreach ($this->findPhpClasses($component_path) as $class) {
//	    $this->assertNoCoreUsage($class);
//	  }
//	}
func DrupalComponentTest_testNoCoreInComponent(t *testing.T) {
	testkit.TODO(t)
}

// DrupalComponentTest_testNoCoreInComponentTests ports:
//
//	public function testNoCoreInComponentTests(): void {
//	  $component_path = dirname(substr(__DIR__, 0, -strlen(__NAMESPACE__))) . '/tests/Drupal/Tests/Component';
//	  foreach ($this->findPhpClasses($component_path) as $class) {
//	    $this->assertNoCoreUsage($class);
//	  }
//	}
func DrupalComponentTest_testNoCoreInComponentTests(t *testing.T) {
	testkit.TODO(t)
}

// DrupalComponentTest_testComponentLicense ports:
//
//	#[DataProvider('getComponents')]
//	public function testComponentLicense(string $component_path): void {
//	  $this->assertFileExists($component_path . DIRECTORY_SEPARATOR . 'LICENSE.txt');
//	  $this->assertSame('e84dac1d9fbb5a4a69e38654ce644cea769aa76b', hash_file('sha1', $component_path . DIRECTORY_SEPARATOR . 'LICENSE.txt'));
//	}
func DrupalComponentTest_testComponentLicense(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// DrupalComponentTest_testAssertNoCoreUsage ports:
//
//	#[DataProvider('providerAssertNoCoreUsage')]
//	public function testAssertNoCoreUsage($expected_pass, $file_data): void {
//	  // Set up a virtual file to read.
//	  $vfs_root = vfsStream::setup('root');
//	  vfsStream::newFile('Test.php')->at($vfs_root)->setContent($file_data);
//	  $file_uri = vfsStream::url('root/Test.php');
//
//	  try {
//	    $pass = TRUE;
//	    $this->assertNoCoreUsage($file_uri);
//	  }
//	  catch (AssertionFailedError) {
//	    $pass = FALSE;
//	  }
//	  $this->assertEquals($expected_pass, $pass, $expected_pass ?
//	    'Test caused a false positive' :
//	    'Test failed to detect Core usage');
//	}
func DrupalComponentTest_testAssertNoCoreUsage(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// DrupalComponentTest_getComponents_manual ports the data provider:
//
//	public static function getComponents(): array {
//	  $root_component_path = dirname(substr(__DIR__, 0, -strlen(__NAMESPACE__))) . '/lib/Drupal/Component';
//	  $component_paths = [];
//	  foreach (new \DirectoryIterator($root_component_path) as $file) {
//	    if ($file->isDir() && !$file->isDot()) {
//	      $component_paths[$file->getBasename()] = [$file->getPathname()];
//	    }
//	  }
//	  return $component_paths;
//	}
func DrupalComponentTest_getComponents_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

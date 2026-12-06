// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/FileSecurity/FileSecurityTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package filesecurity_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// FileSecurityTest_testWriteHtaccessPrivate ports:
//
//	public function testWriteHtaccessPrivate(): void {
//	  vfsStream::setup('root');
//	  FileSecurity::writeHtaccess(vfsStream::url('root'));
//	  $htaccess_file = vfsStream::url('root') . '/.htaccess';
//	  $this->assertFileExists($htaccess_file);
//	  $this->assertEquals('0444', substr(sprintf('%o', fileperms($htaccess_file)), -4));
//	  $htaccess_contents = file_get_contents($htaccess_file);
//	  $this->assertStringContainsString("Require all denied", $htaccess_contents);
//	}
func FileSecurityTest_testWriteHtaccessPrivate(t *testing.T) {
	testkit.TODO(t)
}

// FileSecurityTest_testWriteHtaccessPublic ports:
//
//	public function testWriteHtaccessPublic(): void {
//	  vfsStream::setup('root');
//	  $this->assertTrue(FileSecurity::writeHtaccess(vfsStream::url('root'), FALSE));
//	  $htaccess_file = vfsStream::url('root') . '/.htaccess';
//	  $this->assertFileExists($htaccess_file);
//	  $this->assertEquals('0444', substr(sprintf('%o', fileperms($htaccess_file)), -4));
//	  $htaccess_contents = file_get_contents($htaccess_file);
//	  $this->assertStringNotContainsString("Require all denied", $htaccess_contents);
//	}
func FileSecurityTest_testWriteHtaccessPublic(t *testing.T) {
	testkit.TODO(t)
}

// FileSecurityTest_testWriteHtaccessForceOverwrite ports:
//
//	public function testWriteHtaccessForceOverwrite(): void {
//	  vfsStream::setup('root');
//	  $htaccess_file = vfsStream::url('root') . '/.htaccess';
//	  file_put_contents($htaccess_file, "foo");
//	  $this->assertTrue(FileSecurity::writeHtaccess(vfsStream::url('root'), TRUE, TRUE));
//	  $htaccess_contents = file_get_contents($htaccess_file);
//	  $this->assertStringContainsString("Require all denied", $htaccess_contents);
//	  $this->assertStringNotContainsString("foo", $htaccess_contents);
//	}
func FileSecurityTest_testWriteHtaccessForceOverwrite(t *testing.T) {
	testkit.TODO(t)
}

// FileSecurityTest_testWriteHtaccessFailure ports:
//
//	public function testWriteHtaccessFailure(): void {
//	  vfsStream::setup('root');
//	  $this->assertFalse(FileSecurity::writeHtaccess(vfsStream::url('root') . '/foo'));
//	}
func FileSecurityTest_testWriteHtaccessFailure(t *testing.T) {
	testkit.TODO(t)
}

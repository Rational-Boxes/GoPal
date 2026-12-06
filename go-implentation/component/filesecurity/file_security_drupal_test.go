// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/FileSecurity/FileSecurityTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package filesecurity_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/filesecurity"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// adapt: vfsStream::setup('root') -> t.TempDir().

// assertReadOnly checks the file mode, like substr(sprintf('%o', fileperms($file)), -4).
func assertReadOnly(t *testing.T, file string) {
	t.Helper()
	info, err := os.Stat(file)
	if !assert.NoError(t, err, "assertFileExists") {
		return
	}
	assert.Equal(t, "0444", fmt.Sprintf("%04o", info.Mode().Perm()))
}

func readFile(t *testing.T, file string) string {
	t.Helper()
	b, err := os.ReadFile(file)
	assert.NoError(t, err)
	return string(b)
}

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
	root := t.TempDir()
	filesecurity.WriteHtaccess(root, true, false)
	htaccessFile := filepath.Join(root, ".htaccess")
	assertReadOnly(t, htaccessFile)
	assert.Contains(t, "Require all denied", readFile(t, htaccessFile))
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
	root := t.TempDir()
	assert.True(t, filesecurity.WriteHtaccess(root, false, false))
	htaccessFile := filepath.Join(root, ".htaccess")
	assertReadOnly(t, htaccessFile)
	assert.NotContains(t, "Require all denied", readFile(t, htaccessFile))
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
	root := t.TempDir()
	htaccessFile := filepath.Join(root, ".htaccess")
	assert.NoError(t, os.WriteFile(htaccessFile, []byte("foo"), 0o644))
	assert.True(t, filesecurity.WriteHtaccess(root, true, true))
	contents := readFile(t, htaccessFile)
	assert.Contains(t, "Require all denied", contents)
	assert.NotContains(t, "foo", contents)
}

// FileSecurityTest_testWriteHtaccessFailure ports:
//
//	public function testWriteHtaccessFailure(): void {
//	  vfsStream::setup('root');
//	  $this->assertFalse(FileSecurity::writeHtaccess(vfsStream::url('root') . '/foo'));
//	}
func FileSecurityTest_testWriteHtaccessFailure(t *testing.T) {
	root := t.TempDir()
	assert.False(t, filesecurity.WriteHtaccess(filepath.Join(root, "foo"), true, false))
}

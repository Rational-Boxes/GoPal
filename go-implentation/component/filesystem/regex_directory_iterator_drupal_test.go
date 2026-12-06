// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/FileSystem/RegexDirectoryIteratorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package filesystem_test

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/filesystem"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// makeTree is vfsStream::setup('root', NULL, $directory): string values are files, maps are
// directories.
func makeTree(t *testing.T, dir string, tree testkit.Map) {
	t.Helper()
	for _, p := range tree {
		path := filepath.Join(dir, testkit.ToStr(p.Key))
		if sub, ok := p.Value.(testkit.Map); ok {
			if err := os.Mkdir(path, 0o755); err != nil {
				t.Fatal(err)
			}
			makeTree(t, path, sub)
			continue
		}
		if err := os.WriteFile(path, []byte(testkit.ToStr(p.Value)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// pcre converts the provider's delimited PCRE ("/\\.yml$/") to a Go regexp. These patterns use
// only syntax the two share.
func pcre(t *testing.T, pattern string) *regexp.Regexp {
	t.Helper()
	if len(pattern) < 2 || pattern[0] != '/' || pattern[len(pattern)-1] != '/' {
		t.Fatalf("unsupported PCRE %q", pattern)
	}
	return regexp.MustCompile(pattern[1 : len(pattern)-1])
}

// RegexDirectoryIteratorTest_testRegexDirectoryIterator ports:
//
//	#[DataProvider('providerTestRegexDirectoryIterator')]
//	public function testRegexDirectoryIterator(array $directory, $regex, array $expected): void {
//	  vfsStream::setup('root', NULL, $directory);
//	  $iterator = new RegexDirectoryIterator(vfsStream::url('root'), $regex);
//
//	  // Create an array of filenames to assert against.
//	  $file_list = array_map(function (\SplFileInfo $file) {
//	    return $file->getFilename();
//	  }, array_values(iterator_to_array($iterator)));
//
//	  $this->assertSame($expected, $file_list);
//	}
func RegexDirectoryIteratorTest_testRegexDirectoryIterator(t *testing.T, a testkit.Args) {
	// adapt: vfsStream -> t.TempDir(); the PCRE string -> *regexp.Regexp.
	directory, expected := a.Get(0, nil), a.Strings(2)
	root := t.TempDir()
	if m, ok := directory.(testkit.Map); ok {
		makeTree(t, root, m)
	}
	fileList, err := filesystem.RegexDirectory(root, pcre(t, a.Str(1)))
	assert.NoError(t, err)
	if expected == nil {
		expected = []string{}
	}
	if fileList == nil {
		fileList = []string{}
	}
	assert.Same(t, expected, fileList)
}

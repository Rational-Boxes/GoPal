// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/FileSystem/RegexDirectoryIteratorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package filesystem_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
}

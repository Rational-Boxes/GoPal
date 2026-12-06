// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Gettext/PoStreamReaderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package gettext_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// PoStreamReaderTest_testOpeningFileError ports:
//
//	public function testOpeningFileError(): void {
//	  $reader = new PoStreamReader();
//	  $reader->setURI('fake');
//	  $this->expectException(\RuntimeException::class);
//	  $this->expectExceptionMessage('Cannot open stream for uri fake');
//	  $reader->open();
//	}
func PoStreamReaderTest_testOpeningFileError(t *testing.T) {
	testkit.TODO(t)
}

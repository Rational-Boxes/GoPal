// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/UserAgentTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// UserAgentTest_testGetBestMatchingLangcode ports:
//
//	#[DataProvider('providerTestGetBestMatchingLangcode')]
//	public function testGetBestMatchingLangcode($accept_language, $expected): void {
//	  $result = UserAgent::getBestMatchingLangcode($accept_language, $this->getLanguages(), $this->getMappings());
//	  $this->assertSame($expected, $result);
//	}
func UserAgentTest_testGetBestMatchingLangcode(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

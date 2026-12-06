// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/UserAgentTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// userAgentTestLanguages is UserAgentTest::getLanguages().
var userAgentTestLanguages = []string{
	// In our test case, 'en' has priority over 'en-US'.
	"en",
	"en-US",
	// But 'fr-CA' has priority over 'fr'.
	"fr-CA",
	"fr",
	// 'es-MX' is alone.
	"es-MX",
	// 'pt' is alone.
	"pt",
	// Language codes with more then one dash are actually valid.
	// eh-oh-laa-laa is the official language code of the Teletubbies.
	"eh-oh-laa-laa",
	// Chinese languages.
	"zh-hans",
	"zh-hant",
	"zh-hant-tw",
}

// userAgentTestMappings is UserAgentTest::getMappings().
var userAgentTestMappings = map[string]string{
	"no":     "nb",
	"pt":     "pt-pt",
	"zh":     "zh-hans",
	"zh-tw":  "zh-hant",
	"zh-hk":  "zh-hant",
	"zh-mo":  "zh-hant",
	"zh-cht": "zh-hant",
	"zh-cn":  "zh-hans",
	"zh-sg":  "zh-hans",
	"zh-chs": "zh-hans",
}

// UserAgentTest_testGetBestMatchingLangcode ports:
//
//	#[DataProvider('providerTestGetBestMatchingLangcode')]
//	public function testGetBestMatchingLangcode($accept_language, $expected): void {
//	  $result = UserAgent::getBestMatchingLangcode($accept_language, $this->getLanguages(), $this->getMappings());
//	  $this->assertSame($expected, $result);
//	}
func UserAgentTest_testGetBestMatchingLangcode(t *testing.T, a testkit.Args) {
	acceptLanguage := a.Get(0, nil)
	if _, isPHP := acceptLanguage.(testkit.PHP); isPHP { // $random->name(10, TRUE)
		acceptLanguage = randomName(utility.NewRandom(), 10)
	}
	result, ok := utility.GetBestMatchingLangcode(testkit.ToStr(acceptLanguage), userAgentTestLanguages, userAgentTestMappings)
	// PHP returns FALSE when nothing matches.
	if expected, isString := a.Get(1, nil).(string); isString {
		assert.True(t, ok)
		assert.Same(t, expected, result)
	} else {
		assert.False(t, ok, "expected no match, got ", result)
	}
}

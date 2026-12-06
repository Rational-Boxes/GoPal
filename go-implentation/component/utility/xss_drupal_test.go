// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/XssTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// xssProtocols is what XssTest::setUp() passes to UrlHelper::setAllowedProtocols().
var xssProtocols []string

// allowedTags is the optional ?array $allowed_tags argument: nil means Xss's defaults.
func allowedTags(a testkit.Args, i int) []string {
	if a.IsNull(i) {
		return nil
	}
	tags := a.Strings(i)
	if tags == nil {
		tags = []string{}
	}
	return tags
}

// assertNormalized is XssTest::assertNormalized().
func assertNormalized(t *testing.T, haystack, needle, message string) {
	t.Helper()
	assert.Contains(t, needle, strings.ToLower(utility.DecodeEntities(haystack)), message)
}

// assertNotNormalized is XssTest::assertNotNormalized().
func assertNotNormalized(t *testing.T, haystack, needle, message string) {
	t.Helper()
	assert.NotContains(t, needle, strings.ToLower(utility.DecodeEntities(haystack)), message)
}

// XssTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $allowed_protocols = [
//	    'http',
//	    'https',
//	    'ftp',
//	    'news',
//	    'nntp',
//	    'telnet',
//	    'mailto',
//	    'irc',
//	    'ssh',
//	    'sftp',
//	    'webcal',
//	    'rtsp',
//	  ];
//	  UrlHelper::setAllowedProtocols($allowed_protocols);
//	}
func XssTest_setUp(t *testing.T) {
	xssProtocols = []string{
		"http",
		"https",
		"ftp",
		"news",
		"nntp",
		"telnet",
		"mailto",
		"irc",
		"ssh",
		"sftp",
		"webcal",
		"rtsp",
	}
}

// XssTest_testFilterXssNormalized ports:
//
//	#[DataProvider('providerTestFilterXssNormalized')]
//	public function testFilterXssNormalized($value, $expected, $message, ?array $allowed_tags = NULL): void {
//	  if ($allowed_tags === NULL) {
//	    $value = Xss::filter($value);
//	  }
//	  else {
//	    $value = Xss::filter($value, $allowed_tags);
//	  }
//	  $this->assertNormalized($value, $expected, $message);
//	}
func XssTest_testFilterXssNormalized(t *testing.T, a testkit.Args) {
	value, expected, message := a.Str(0), a.Str(1), a.Str(2)
	value = utility.XssFilter(value, allowedTags(a, 3), xssProtocols)
	assertNormalized(t, value, expected, message)
}

// XssTest_testFilterXssNotNormalized ports:
//
//	#[DataProvider('providerTestFilterXssNotNormalized')]
//	public function testFilterXssNotNormalized($value, $expected, $message, ?array $allowed_tags = NULL): void {
//	  if ($allowed_tags === NULL) {
//	    $value = Xss::filter($value);
//	  }
//	  else {
//	    $value = Xss::filter($value, $allowed_tags);
//	  }
//	  $this->assertNotNormalized($value, $expected, $message);
//	}
func XssTest_testFilterXssNotNormalized(t *testing.T, a testkit.Args) {
	value, expected, message := a.Str(0), a.Str(1), a.Str(2)
	value = utility.XssFilter(value, allowedTags(a, 3), xssProtocols)
	assertNotNormalized(t, value, expected, message)
}

// XssTest_testInvalidMultiByte ports:
//
//	#[DataProvider('providerTestInvalidMultiByte')]
//	public function testInvalidMultiByte($value, $expected, $message): void {
//	  $this->assertEquals(Xss::filter($value), $expected, $message);
//	}
func XssTest_testInvalidMultiByte(t *testing.T, a testkit.Args) {
	value, expected, message := a.Str(0), a.Str(1), a.Str(2)
	assert.Equal(t, utility.XssFilter(value, nil, xssProtocols), expected, message)
}

// XssTest_testQuestionSign ports:
//
//	public function testQuestionSign(): void {
//	  $value = Xss::filter('<?xml:namespace ns="urn:schemas-microsoft-com:time">');
//	  $this->assertStringNotContainsStringIgnoringCase('<?xml', $value, 'HTML tag stripping evasion -- starting with a question sign (processing instructions).');
//	}
func XssTest_testQuestionSign(t *testing.T) {
	value := utility.XssFilter(`<?xml:namespace ns="urn:schemas-microsoft-com:time">`, nil, xssProtocols)
	assert.NotContains(t, "<?xml", strings.ToLower(value), "HTML tag stripping evasion -- starting with a question sign (processing instructions).")
}

// XssTest_testAttribute ports:
//
//	#[DataProvider('providerTestAttributes')]
//	public function testAttribute(string $value, string $expected_non_normalized, string $expected_normalized, string $message, ?array $allowed_tags = NULL): void {
//	  $value = Xss::filter($value, $allowed_tags);
//	  $normalized_value = Html::normalize($value);
//
//	  $this->assertSame($expected_normalized, $normalized_value);
//	  $this->assertSame($expected_non_normalized, $value);
//	}
func XssTest_testAttribute(t *testing.T, a testkit.Args) {
	value, expectedNonNormalized, expectedNormalized := a.Str(0), a.Str(1), a.Str(2)
	value = utility.XssFilter(value, allowedTags(a, 4), xssProtocols)
	normalizedValue := utility.Normalize(value)
	assert.Same(t, expectedNormalized, normalizedValue)
	assert.Same(t, expectedNonNormalized, value)
}

// XssTest_testFilterXSSAdmin ports:
//
//	public function testFilterXSSAdmin(): void {
//	  $value = Xss::filterAdmin('<style /><iframe /><frame /><frameset /><meta /><link /><embed /><applet /><param /><layer />');
//	  $this->assertEquals('', $value, 'Admin HTML filter -- should never allow some tags.');
//	}
func XssTest_testFilterXSSAdmin(t *testing.T) {
	value := utility.XssFilterAdmin("<style /><iframe /><frame /><frameset /><meta /><link /><embed /><applet /><param /><layer />", xssProtocols)
	assert.Equal(t, "", value, "Admin HTML filter -- should never allow some tags.")
}

// XssTest_testFilterXssAdminNotNormalized ports:
//
//	#[DataProvider('providerTestFilterXssAdminNotNormalized')]
//	public function testFilterXssAdminNotNormalized($value, $expected, $message): void {
//	  $this->assertNotNormalized(Xss::filterAdmin($value), $expected, $message);
//	}
func XssTest_testFilterXssAdminNotNormalized(t *testing.T, a testkit.Args) {
	value, expected, message := a.Str(0), a.Str(1), a.Str(2)
	assertNotNormalized(t, utility.XssFilterAdmin(value, xssProtocols), expected, message)
}

// XssTest_testFilterNormalizedHtml5 ports:
//
//	public function testFilterNormalizedHtml5(): void {
//	  $input = '<span data-caption="foo &lt;em&gt;bar&lt;/em&gt;"></span>';
//	  $this->assertEquals($input, Xss::filter(Html::normalize($input), ['span']));
//	}
func XssTest_testFilterNormalizedHtml5(t *testing.T) {
	input := `<span data-caption="foo &lt;em&gt;bar&lt;/em&gt;"></span>`
	assert.Equal(t, input, utility.XssFilter(utility.Normalize(input), []string{"span"}, xssProtocols))
}

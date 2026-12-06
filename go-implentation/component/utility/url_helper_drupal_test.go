// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/UrlHelperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// UrlHelperTest_testBuildQuery ports:
//
//	#[DataProvider('providerTestBuildQuery')]
//	public function testBuildQuery($query, $expected, $message): void {
//	  $this->assertEquals(UrlHelper::buildQuery($query), $expected, $message);
//	}
func UrlHelperTest_testBuildQuery(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_testValidAbsolute ports:
//
//	#[DataProvider('providerTestValidAbsoluteData')]
//	public function testValidAbsolute(string $url, string $scheme): void {
//	  $test_url = $scheme . '://' . $url;
//	  $valid_url = UrlHelper::isValid($test_url, TRUE);
//	  $this->assertTrue($valid_url, $test_url . ' is a valid URL.');
//	}
func UrlHelperTest_testValidAbsolute(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_testCompressUncompress ports:
//
//	public function testCompressUncompress(): void {
//	  $data = [];
//	  while (count($data) < 30) {
//	    $data[] = 'drupal/drupal' . count($data);
//	  }
//	  $data = implode(',', $data);
//	  $compressed = UrlHelper::compressQueryParameter($data);
//	  $uncompressed = UrlHelper::uncompressQueryParameter($compressed);
//	  $this->assertEquals($data, $uncompressed);
//	  $this->assertLessThan(strlen($uncompressed), strlen($compressed));
//	}
func UrlHelperTest_testCompressUncompress(t *testing.T) {
	testkit.TODO(t)
}

// UrlHelperTest_testUncompressExceededLengthLimit ports:
//
//	public function testUncompressExceededLengthLimit(): void {
//	  $data = str_repeat('a', 20000);
//	  $compressed = UrlHelper::compressQueryParameter($data);
//
//	  $this->assertSame($compressed, UrlHelper::uncompressQueryParameter($compressed));
//	}
func UrlHelperTest_testUncompressExceededLengthLimit(t *testing.T) {
	testkit.TODO(t)
}

// UrlHelperTest_testUncompressInvalidString ports:
//
//	public function testUncompressInvalidString(): void {
//	  // Pass an invalid string to ::uncompressQueryParameter() and ensure it
//	  // returns the passed string without resulting in a PHP warning.
//	  $this->assertSame('llama', UrlHelper::uncompressQueryParameter('llama'));
//	}
func UrlHelperTest_testUncompressInvalidString(t *testing.T) {
	testkit.TODO(t)
}

// UrlHelperTest_testInvalidAbsolute ports:
//
//	#[DataProvider('providerTestInvalidAbsolute')]
//	public function testInvalidAbsolute(string $url, string $scheme): void {
//	  $test_url = $scheme . '://' . $url;
//	  $valid_url = UrlHelper::isValid($test_url, TRUE);
//	  $this->assertFalse($valid_url, $test_url . ' is NOT a valid URL.');
//	}
func UrlHelperTest_testInvalidAbsolute(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_testValidRelative ports:
//
//	#[DataProvider('providerTestValidRelativeData')]
//	public function testValidRelative(string $url, string $prefix): void {
//	  $test_url = $prefix . $url;
//	  $valid_url = UrlHelper::isValid($test_url);
//	  $this->assertTrue($valid_url, $test_url . ' is a valid URL.');
//	}
func UrlHelperTest_testValidRelative(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_testInvalidRelative ports:
//
//	#[DataProvider('providerTestInvalidRelativeData')]
//	public function testInvalidRelative(string $url, string $prefix): void {
//	  $test_url = $prefix . $url;
//	  $valid_url = UrlHelper::isValid($test_url);
//	  $this->assertFalse($valid_url, $test_url . ' is NOT a valid URL.');
//	}
func UrlHelperTest_testInvalidRelative(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_testFilterQueryParameters ports:
//
//	#[DataProvider('providerTestFilterQueryParameters')]
//	public function testFilterQueryParameters($query, $exclude, $expected): void {
//	  $filtered = UrlHelper::filterQueryParameters($query, $exclude);
//	  $this->assertEquals($expected, $filtered, 'The query was not properly filtered.');
//	}
func UrlHelperTest_testFilterQueryParameters(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_testParse ports:
//
//	#[DataProvider('providerTestParse')]
//	public function testParse($url, $expected): void {
//	  $parsed = UrlHelper::parse($url);
//	  $this->assertEquals($expected, $parsed, 'The URL was not properly parsed.');
//	}
func UrlHelperTest_testParse(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_testEncodePath ports:
//
//	#[DataProvider('providerTestEncodePath')]
//	public function testEncodePath($path, $expected): void {
//	  $encoded = UrlHelper::encodePath($path);
//	  $this->assertEquals($expected, $encoded);
//	}
func UrlHelperTest_testEncodePath(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_testIsExternal ports:
//
//	#[DataProvider('providerTestIsExternal')]
//	public function testIsExternal($path, $expected): void {
//	  $isExternal = UrlHelper::isExternal($path);
//	  $this->assertEquals($expected, $isExternal);
//	}
func UrlHelperTest_testIsExternal(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_testFilterBadProtocol ports:
//
//	#[DataProvider('providerTestFilterBadProtocol')]
//	#[RunInSeparateProcess]
//	public function testFilterBadProtocol($uri, $expected, $protocols): void {
//	  UrlHelper::setAllowedProtocols($protocols);
//	  $this->assertEquals($expected, UrlHelper::filterBadProtocol($uri));
//	  // Multiple calls to UrlHelper::filterBadProtocol() do not cause double
//	  // escaping.
//	  $this->assertEquals($expected, UrlHelper::filterBadProtocol(UrlHelper::filterBadProtocol($uri)));
//	}
func UrlHelperTest_testFilterBadProtocol(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_testStripDangerousProtocols ports:
//
//	#[DataProvider('providerTestStripDangerousProtocols')]
//	#[RunInSeparateProcess]
//	public function testStripDangerousProtocols($uri, $expected, $protocols): void {
//	  UrlHelper::setAllowedProtocols($protocols);
//	  $stripped = UrlHelper::stripDangerousProtocols($uri);
//	  $this->assertEquals($expected, $stripped);
//	}
func UrlHelperTest_testStripDangerousProtocols(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_testExternalIsLocal ports:
//
//	#[DataProvider('providerTestExternalIsLocal')]
//	public function testExternalIsLocal($url, $base_url, $expected): void {
//	  $this->assertSame($expected, UrlHelper::externalIsLocal($url, $base_url));
//	}
func UrlHelperTest_testExternalIsLocal(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_testExternalIsLocalInvalid ports:
//
//	#[DataProvider('providerTestExternalIsLocalInvalid')]
//	public function testExternalIsLocalInvalid($url, $base_url): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  UrlHelper::externalIsLocal($url, $base_url);
//	}
func UrlHelperTest_testExternalIsLocalInvalid(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// UrlHelperTest_providerTestInvalidAbsolute_manual ports the data provider:
//
//	public static function providerTestInvalidAbsolute(): array {
//	  $data = [
//	    '',
//	    'ex!ample.com',
//	    'ex%ample.com',
//	  ];
//	  return self::dataEnhanceWithScheme($data);
//	}
func UrlHelperTest_providerTestInvalidAbsolute_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

// UrlHelperTest_providerTestInvalidRelativeData_manual ports the data provider:
//
//	public static function providerTestInvalidRelativeData(): array {
//	  $data = [
//	    // cspell:disable-next-line
//	    'ex^mple',
//	    'example<>',
//	    'ex%ample',
//	  ];
//	  return self::dataEnhanceWithPrefix($data);
//	}
func UrlHelperTest_providerTestInvalidRelativeData_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

// UrlHelperTest_providerTestValidAbsoluteData_manual ports the data provider:
//
//	public static function providerTestValidAbsoluteData(): array {
//	  $urls = [
//	    'example.com',
//	    'www.example.com',
//	    'ex-ample.com',
//	    // cspell:disable-next-line
//	    '3xampl3.com',
//	    'example.com/parenthesis',
//	    'example.com/index.html#page-top',
//	    'example.com:8080',
//	    'subdomain.example.com',
//	    'example.com/index.php/node',
//	    'example.com/index.php/node?param=false',
//	    'user@www.example.com',
//	    'user:pass@www.example.com:8080/login.php?do=login&style=%23#page-top',
//	    '127.0.0.1',
//	    'example.org?',
//	    'john%20doe:secret:foo@example.org/',
//	    'example.org/~,$\'*;',
//	    'caf%C3%A9.example.org',
//	    // cspell:ignore FEDC
//	    '[FEDC:BA98:7654:3210:FEDC:BA98:7654:3210]:80/index.html',
//	  ];
//
//	  return self::dataEnhanceWithScheme($urls);
//	}
func UrlHelperTest_providerTestValidAbsoluteData_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

// UrlHelperTest_providerTestValidRelativeData_manual ports the data provider:
//
//	public static function providerTestValidRelativeData(): array {
//	  $data = [
//	    'paren(the)sis',
//	    'index.html#page-top',
//	    'index.php/node',
//	    'index.php/node?param=false',
//	    'login.php?do=login&style=%23#page-top',
//	  ];
//
//	  return self::dataEnhanceWithPrefix($data);
//	}
func UrlHelperTest_providerTestValidRelativeData_manual() []testkit.Case {
	return nil // not translated yet: the test fails until this returns cases
}

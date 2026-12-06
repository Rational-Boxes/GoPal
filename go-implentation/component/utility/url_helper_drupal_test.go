// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Component/Utility/UrlHelperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package utility_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// urlParts converts UrlHelper::parse()'s result to the PHP array the test compares with.
func urlParts(p utility.URLParts) *phparray.Array {
	query := p.Query
	if query == nil {
		query = phparray.New()
	}
	return phparray.Of("path", p.Path, "query", query, "fragment", p.Fragment)
}

// UrlHelperTest_testBuildQuery ports:
//
//	#[DataProvider('providerTestBuildQuery')]
//	public function testBuildQuery($query, $expected, $message): void {
//	  $this->assertEquals(UrlHelper::buildQuery($query), $expected, $message);
//	}
func UrlHelperTest_testBuildQuery(t *testing.T, a testkit.Args) {
	query, expected, message := testkit.ToArray(a.Get(0, nil)), a.Str(1), a.Str(2)
	assert.Equal(t, utility.BuildQuery(query, ""), expected, message)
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
	url, scheme := a.Str(0), a.Str(1)
	testURL := scheme + "://" + url
	validURL := utility.IsValidURL(testURL, true)
	assert.True(t, validURL, testURL+" is a valid URL.")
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
	var parts []string
	for len(parts) < 30 {
		parts = append(parts, fmt.Sprintf("drupal/drupal%d", len(parts)))
	}
	data := strings.Join(parts, ",")
	compressed := utility.CompressQueryParameter(data)
	uncompressed := utility.UncompressQueryParameter(compressed)
	assert.Equal(t, data, uncompressed)
	assert.True(t, len(compressed) < len(uncompressed), "compressed is shorter than uncompressed")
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
	data := strings.Repeat("a", 20000)
	compressed := utility.CompressQueryParameter(data)
	assert.Same(t, compressed, utility.UncompressQueryParameter(compressed))
}

// UrlHelperTest_testUncompressInvalidString ports:
//
//	public function testUncompressInvalidString(): void {
//	  // Pass an invalid string to ::uncompressQueryParameter() and ensure it
//	  // returns the passed string without resulting in a PHP warning.
//	  $this->assertSame('llama', UrlHelper::uncompressQueryParameter('llama'));
//	}
func UrlHelperTest_testUncompressInvalidString(t *testing.T) {
	assert.Same(t, "llama", utility.UncompressQueryParameter("llama"))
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
	url, scheme := a.Str(0), a.Str(1)
	testURL := scheme + "://" + url
	validURL := utility.IsValidURL(testURL, true)
	assert.False(t, validURL, testURL+" is NOT a valid URL.")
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
	url, prefix := a.Str(0), a.Str(1)
	testURL := prefix + url
	validURL := utility.IsValidURL(testURL, false)
	assert.True(t, validURL, testURL+" is a valid URL.")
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
	url, prefix := a.Str(0), a.Str(1)
	testURL := prefix + url
	validURL := utility.IsValidURL(testURL, false)
	assert.False(t, validURL, testURL+" is NOT a valid URL.")
}

// UrlHelperTest_testFilterQueryParameters ports:
//
//	#[DataProvider('providerTestFilterQueryParameters')]
//	public function testFilterQueryParameters($query, $exclude, $expected): void {
//	  $filtered = UrlHelper::filterQueryParameters($query, $exclude);
//	  $this->assertEquals($expected, $filtered, 'The query was not properly filtered.');
//	}
func UrlHelperTest_testFilterQueryParameters(t *testing.T, a testkit.Args) {
	query, exclude, expected := testkit.ToArray(a.Get(0, nil)), a.Strings(1), testkit.ToArray(a.Get(2, nil))
	filtered := utility.FilterQueryParameters(query, exclude, "")
	assert.Equal(t, expected, filtered, "The query was not properly filtered.")
}

// UrlHelperTest_testParse ports:
//
//	#[DataProvider('providerTestParse')]
//	public function testParse($url, $expected): void {
//	  $parsed = UrlHelper::parse($url);
//	  $this->assertEquals($expected, $parsed, 'The URL was not properly parsed.');
//	}
func UrlHelperTest_testParse(t *testing.T, a testkit.Args) {
	url, expected := a.Str(0), testkit.ToArray(a.Get(1, nil))
	parsed := urlParts(utility.ParseURL(url))
	assert.Equal(t, expected, parsed, "The URL was not properly parsed.")
}

// UrlHelperTest_testEncodePath ports:
//
//	#[DataProvider('providerTestEncodePath')]
//	public function testEncodePath($path, $expected): void {
//	  $encoded = UrlHelper::encodePath($path);
//	  $this->assertEquals($expected, $encoded);
//	}
func UrlHelperTest_testEncodePath(t *testing.T, a testkit.Args) {
	path, expected := a.Str(0), a.Str(1)
	assert.Equal(t, expected, utility.EncodePath(path))
}

// UrlHelperTest_testIsExternal ports:
//
//	#[DataProvider('providerTestIsExternal')]
//	public function testIsExternal($path, $expected): void {
//	  $isExternal = UrlHelper::isExternal($path);
//	  $this->assertEquals($expected, $isExternal);
//	}
func UrlHelperTest_testIsExternal(t *testing.T, a testkit.Args) {
	path, expected := a.Str(0), a.Bool(1)
	assert.Equal(t, expected, utility.IsExternal(path))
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
	// PHP runs this in a separate process because setAllowedProtocols() is static; Go passes
	// the list explicitly.
	uri, expected, protocols := a.Str(0), a.Str(1), a.Strings(2)
	assert.Equal(t, expected, utility.FilterBadProtocol(uri, protocols))
	assert.Equal(t, expected, utility.FilterBadProtocol(utility.FilterBadProtocol(uri, protocols), protocols))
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
	uri, expected, protocols := a.Str(0), a.Str(1), a.Strings(2)
	stripped := utility.StripDangerousProtocols(uri, protocols)
	assert.Equal(t, expected, stripped)
}

// UrlHelperTest_testExternalIsLocal ports:
//
//	#[DataProvider('providerTestExternalIsLocal')]
//	public function testExternalIsLocal($url, $base_url, $expected): void {
//	  $this->assertSame($expected, UrlHelper::externalIsLocal($url, $base_url));
//	}
func UrlHelperTest_testExternalIsLocal(t *testing.T, a testkit.Args) {
	url, baseURL, expected := a.Str(0), a.Str(1), a.Bool(2)
	got, err := utility.ExternalIsLocal(url, baseURL)
	assert.NoError(t, err)
	assert.Same(t, expected, got)
}

// UrlHelperTest_testExternalIsLocalInvalid ports:
//
//	#[DataProvider('providerTestExternalIsLocalInvalid')]
//	public function testExternalIsLocalInvalid($url, $base_url): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  UrlHelper::externalIsLocal($url, $base_url);
//	}
func UrlHelperTest_testExternalIsLocalInvalid(t *testing.T, a testkit.Args) {
	// PHP: expectException(\InvalidArgumentException::class).
	_, err := utility.ExternalIsLocal(a.Str(0), a.Str(1))
	assert.Error(t, err)
}

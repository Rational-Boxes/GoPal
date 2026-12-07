// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/SessionConfigurationTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// createSessionConfiguration is SessionConfigurationTest::createSessionConfiguration(): the
// mocked drupalValidTestUa() returns NULL, which a nil ValidTestUA gives.
func createSessionConfiguration(options *phparray.Array) *session.SessionConfiguration {
	return session.NewSessionConfiguration(options)
}

// sessionRequest is Request::create($uri).
func sessionRequest(uri string) *http.Request {
	return httptest.NewRequest(http.MethodGet, uri, nil)
}

// sessionNameCases is the array_map() of the session name providers.
func sessionNameCases(data [][3]string) []testkit.Case {
	var cases []testkit.Case
	for i, record := range data {
		sum := sha256.Sum256([]byte(record[2]))
		cases = append(cases, testkit.Case{Name: "#" + strconv.Itoa(i), Args: testkit.Args{record[0], record[1] + hex.EncodeToString(sum[:])[:32]}})
	}
	return cases
}

// SessionConfigurationTest_testGeneratedCookieDomain ports:
//
//	#[DataProvider('providerTestGeneratedCookieDomain')]
//	public function testGeneratedCookieDomain($uri, $expected_domain): void {
//	  $config = $this->createSessionConfiguration();
//
//	  $request = Request::create($uri);
//	  $options = $config->getOptions($request);
//
//	  $this->assertEquals($expected_domain, $options['cookie_domain']);
//	}
func SessionConfigurationTest_testGeneratedCookieDomain(t *testing.T, a testkit.Args) {
	config := createSessionConfiguration(nil)

	request := sessionRequest(a.Str(0))
	options := config.Options(request)

	assert.Equal(t, a.Str(1), phparray.ScalarString(options.Value("cookie_domain")))
}

// SessionConfigurationTest_testEnforcedCookieDomain ports:
//
//	#[DataProvider('providerTestEnforcedCookieDomain')]
//	public function testEnforcedCookieDomain($uri, $expected_domain): void {
//	  $config = $this->createSessionConfiguration(['cookie_domain' => '.example.com']);
//
//	  $request = Request::create($uri);
//	  $options = $config->getOptions($request);
//
//	  $this->assertEquals($expected_domain, $options['cookie_domain']);
//	}
func SessionConfigurationTest_testEnforcedCookieDomain(t *testing.T, a testkit.Args) {
	config := createSessionConfiguration(phparray.Of("cookie_domain", ".example.com"))

	request := sessionRequest(a.Str(0))
	options := config.Options(request)

	assert.Equal(t, a.Str(1), phparray.ScalarString(options.Value("cookie_domain")))
}

// SessionConfigurationTest_testCookieSecure ports:
//
//	#[DataProvider('providerTestCookieSecure')]
//	public function testCookieSecure($uri, $expected_secure): void {
//	  $config = $this->createSessionConfiguration();
//
//	  $request = Request::create($uri);
//	  $options = $config->getOptions($request);
//
//	  $this->assertEquals($expected_secure, $options['cookie_secure']);
//	}
func SessionConfigurationTest_testCookieSecure(t *testing.T, a testkit.Args) {
	config := createSessionConfiguration(nil)

	request := sessionRequest(a.Str(0))
	options := config.Options(request)

	assert.Equal(t, a.Bool(1), phparray.ToBool(options.Value("cookie_secure")))
}

// SessionConfigurationTest_testSameSiteCookie ports:
//
//	public function testSameSiteCookie(): void {
//	  $request = Request::create('https://example.com');
//
//	  $config = $this->createSessionConfiguration(['cookie_samesite' => 'Strict']);
//	  $options = $config->getOptions($request);
//	  $this->assertEquals('Strict', $options['cookie_samesite']);
//	}
func SessionConfigurationTest_testSameSiteCookie(t *testing.T) {
	request := sessionRequest("https://example.com")

	config := createSessionConfiguration(phparray.Of("cookie_samesite", "Strict"))
	options := config.Options(request)
	assert.Equal(t, "Strict", phparray.ScalarString(options.Value("cookie_samesite")))
}

// SessionConfigurationTest_testCookieSecureNotOverridable ports:
//
//	#[DataProvider('providerTestCookieSecure')]
//	public function testCookieSecureNotOverridable($uri, $expected_secure): void {
//	  $config = $this->createSessionConfiguration(['cookie_secure' => FALSE]);
//
//	  $request = Request::create($uri);
//	  $options = $config->getOptions($request);
//
//	  $this->assertEquals($expected_secure, $options['cookie_secure']);
//	}
func SessionConfigurationTest_testCookieSecureNotOverridable(t *testing.T, a testkit.Args) {
	config := createSessionConfiguration(phparray.Of("cookie_secure", false))

	request := sessionRequest(a.Str(0))
	options := config.Options(request)

	assert.Equal(t, a.Bool(1), phparray.ToBool(options.Value("cookie_secure")))
}

// SessionConfigurationTest_testGeneratedSessionName ports:
//
//	#[DataProvider('providerTestGeneratedSessionName')]
//	public function testGeneratedSessionName($uri, $expected_name): void {
//	  $config = $this->createSessionConfiguration();
//
//	  $request = Request::create($uri);
//	  $options = $config->getOptions($request);
//
//	  $this->assertEquals($expected_name, $options['name']);
//	}
func SessionConfigurationTest_testGeneratedSessionName(t *testing.T, a testkit.Args) {
	config := createSessionConfiguration(nil)

	request := sessionRequest(a.Str(0))
	options := config.Options(request)

	assert.Equal(t, a.Str(1), phparray.ScalarString(options.Value("name")))
}

// SessionConfigurationTest_testEnforcedSessionNameViaCookieDomain ports:
//
//	#[DataProvider('providerTestEnforcedSessionName')]
//	public function testEnforcedSessionNameViaCookieDomain($uri, $expected_name): void {
//	  $config = $this->createSessionConfiguration(['cookie_domain' => '.example.com']);
//
//	  $request = Request::create($uri);
//	  $options = $config->getOptions($request);
//
//	  $this->assertEquals($expected_name, $options['name']);
//	}
func SessionConfigurationTest_testEnforcedSessionNameViaCookieDomain(t *testing.T, a testkit.Args) {
	config := createSessionConfiguration(phparray.Of("cookie_domain", ".example.com"))

	request := sessionRequest(a.Str(0))
	options := config.Options(request)

	assert.Equal(t, a.Str(1), phparray.ScalarString(options.Value("name")))
}

// SessionConfigurationTest_testConstructorDefaultSettings ports:
//
//	public function testConstructorDefaultSettings(): void {
//	  $config = $this->createSessionConfiguration([]);
//	  $options = $config->getOptions(Request::createFromGlobals());
//	  $this->assertSame('', $options['name_suffix']);
//
//	  $config = $this->createSessionConfiguration(['name_suffix' => 'some-suffix']);
//	  $options = $config->getOptions(Request::createFromGlobals());
//	  $this->assertSame('some-suffix', $options['name_suffix']);
//	}
func SessionConfigurationTest_testConstructorDefaultSettings(t *testing.T) {
	// adapt: Request::createFromGlobals() is a plain GET request.
	config := createSessionConfiguration(phparray.New())
	options := config.Options(sessionRequest("/"))
	assert.Same(t, "", options.Value("name_suffix"))

	config = createSessionConfiguration(phparray.Of("name_suffix", "some-suffix"))
	options = config.Options(sessionRequest("/"))
	assert.Same(t, "some-suffix", options.Value("name_suffix"))
}

// SessionConfigurationTest_providerTestEnforcedSessionName_manual ports the data provider:
//
//	public static function providerTestEnforcedSessionName(): array {
//	  $data = [
//	    ['http://example.com/path/index.php', 'SESS', '.example.com'],
//	    ['http://www.example.com/path/index.php', 'SESS', '.example.com'],
//	    ['http://subdomain.example.com/path/index.php', 'SESS', '.example.com'],
//	    ['http://example.com:8080/path/index.php', 'SESS', '.example.com'],
//	    ['https://example.com/path/index.php', 'SSESS', '.example.com'],
//	    ['http://example.com/path/core/install.php', 'SESS', '.example.com'],
//	    ['http://localhost/path/index.php', 'SESS', '.example.com'],
//	    ['http://127.0.0.1/path/index.php', 'SESS', '.example.com'],
//	    ['http://127.0.0.1:8888/path/index.php', 'SESS', '.example.com'],
//	    ['https://127.0.0.1/path/index.php', 'SSESS', '.example.com'],
//	    ['https://127.0.0.1:8443/path/index.php', 'SSESS', '.example.com'],
//	    ['http://1.1.1.1/path/index.php', 'SESS', '.example.com'],
//	    ['https://1.1.1.1/path/index.php', 'SSESS', '.example.com'],
//	    ['http://[::1]/path/index.php', 'SESS', '.example.com'],
//	    ['http://[::1]:8888/path/index.php', 'SESS', '.example.com'],
//	    ['https://[::1]/path/index.php', 'SSESS', '.example.com'],
//	    ['https://[::1]:8443/path/index.php', 'SSESS', '.example.com'],
//	  ];
//
//	  return array_map(function ($record) {
//	    return [$record[0], $record[1] . substr(hash('sha256', $record[2]), 0, 32)];
//	  }, $data);
//	}
func SessionConfigurationTest_providerTestEnforcedSessionName_manual() []testkit.Case {
	return sessionNameCases([][3]string{
		{"http://example.com/path/index.php", "SESS", ".example.com"},
		{"http://www.example.com/path/index.php", "SESS", ".example.com"},
		{"http://subdomain.example.com/path/index.php", "SESS", ".example.com"},
		{"http://example.com:8080/path/index.php", "SESS", ".example.com"},
		{"https://example.com/path/index.php", "SSESS", ".example.com"},
		{"http://example.com/path/core/install.php", "SESS", ".example.com"},
		{"http://localhost/path/index.php", "SESS", ".example.com"},
		{"http://127.0.0.1/path/index.php", "SESS", ".example.com"},
		{"http://127.0.0.1:8888/path/index.php", "SESS", ".example.com"},
		{"https://127.0.0.1/path/index.php", "SSESS", ".example.com"},
		{"https://127.0.0.1:8443/path/index.php", "SSESS", ".example.com"},
		{"http://1.1.1.1/path/index.php", "SESS", ".example.com"},
		{"https://1.1.1.1/path/index.php", "SSESS", ".example.com"},
		{"http://[::1]/path/index.php", "SESS", ".example.com"},
		{"http://[::1]:8888/path/index.php", "SESS", ".example.com"},
		{"https://[::1]/path/index.php", "SSESS", ".example.com"},
		{"https://[::1]:8443/path/index.php", "SSESS", ".example.com"},
	})
}

// SessionConfigurationTest_providerTestGeneratedSessionName_manual ports the data provider:
//
//	public static function providerTestGeneratedSessionName(): array {
//	  $data = [
//	    ['http://example.com/path/index.php', 'SESS', 'example.com'],
//	    ['http://www.example.com/path/index.php', 'SESS', 'www.example.com'],
//	    ['http://subdomain.example.com/path/index.php', 'SESS', 'subdomain.example.com'],
//	    ['http://example.com:8080/path/index.php', 'SESS', 'example.com'],
//	    ['https://example.com/path/index.php', 'SSESS', 'example.com'],
//	    ['http://example.com/path/core/install.php', 'SESS', 'example.com'],
//	    ['http://localhost/path/index.php', 'SESS', 'localhost'],
//	    ['http://127.0.0.1/path/index.php', 'SESS', '127.0.0.1'],
//	    ['http://127.0.0.1:8888/path/index.php', 'SESS', '127.0.0.1'],
//	    ['https://127.0.0.1/path/index.php', 'SSESS', '127.0.0.1'],
//	    ['https://127.0.0.1:8443/path/index.php', 'SSESS', '127.0.0.1'],
//	    ['http://1.1.1.1/path/index.php', 'SESS', '1.1.1.1'],
//	    ['https://1.1.1.1/path/index.php', 'SSESS', '1.1.1.1'],
//	    ['http://[::1]/path/index.php', 'SESS', '[::1]'],
//	    ['http://[::1]:8888/path/index.php', 'SESS', '[::1]'],
//	    ['https://[::1]/path/index.php', 'SSESS', '[::1]'],
//	    ['https://[::1]:8443/path/index.php', 'SSESS', '[::1]'],
//	  ];
//
//	  return array_map(function ($record) {
//	    return [$record[0], $record[1] . substr(hash('sha256', $record[2]), 0, 32)];
//	  }, $data);
//	}
func SessionConfigurationTest_providerTestGeneratedSessionName_manual() []testkit.Case {
	return sessionNameCases([][3]string{
		{"http://example.com/path/index.php", "SESS", "example.com"},
		{"http://www.example.com/path/index.php", "SESS", "www.example.com"},
		{"http://subdomain.example.com/path/index.php", "SESS", "subdomain.example.com"},
		{"http://example.com:8080/path/index.php", "SESS", "example.com"},
		{"https://example.com/path/index.php", "SSESS", "example.com"},
		{"http://example.com/path/core/install.php", "SESS", "example.com"},
		{"http://localhost/path/index.php", "SESS", "localhost"},
		{"http://127.0.0.1/path/index.php", "SESS", "127.0.0.1"},
		{"http://127.0.0.1:8888/path/index.php", "SESS", "127.0.0.1"},
		{"https://127.0.0.1/path/index.php", "SSESS", "127.0.0.1"},
		{"https://127.0.0.1:8443/path/index.php", "SSESS", "127.0.0.1"},
		{"http://1.1.1.1/path/index.php", "SESS", "1.1.1.1"},
		{"https://1.1.1.1/path/index.php", "SSESS", "1.1.1.1"},
		{"http://[::1]/path/index.php", "SESS", "[::1]"},
		{"http://[::1]:8888/path/index.php", "SESS", "[::1]"},
		{"https://[::1]/path/index.php", "SSESS", "[::1]"},
		{"https://[::1]:8443/path/index.php", "SSESS", "[::1]"},
	})
}

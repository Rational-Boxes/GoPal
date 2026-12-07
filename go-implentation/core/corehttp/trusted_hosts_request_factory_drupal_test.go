// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Http/TrustedHostsRequestFactoryTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package corehttp_test

import (
	"net/http"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/corehttp"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// TrustedHostsRequestFactoryTest_testCreateRequest ports:
//
//	#[DataProvider('providerTestCreateRequest')]
//	public function testCreateRequest($host, $server, $expected): void {
//	  $request_factory = new TrustedHostsRequestFactory($host);
//	  $request = $request_factory->createRequest([], [], [], [], [], $server, []);
//	  $this->assertEquals($expected, $request->getHost());
//	}
func TrustedHostsRequestFactoryTest_testCreateRequest(t *testing.T, a testkit.Args) {
	host, server, expected := a.Str(0), testkit.ToMap(a[1]), a.Str(2)
	requestFactory := corehttp.TrustedHostsRequestFactory{Host: host}
	// adapt: createRequest()'s $server array becomes a Go request whose Host is HTTP_HOST.
	r, err := http.NewRequest("GET", "/", nil)
	assert.NoError(t, err)
	r.Host = testkit.ToStr(server.Get("HTTP_HOST"))
	request := requestFactory.CreateRequest(r)
	assert.Equal(t, expected, request.Host)
}

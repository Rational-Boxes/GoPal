// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/CookieCacheContextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cachecontext_test

import (
	"testing"

	"net/http"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache/cachecontext"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CookieCacheContextTest_testGetContext ports:
//
//	#[DataProvider('providerTestGetContext')]
//	public function testGetContext($cookies, $cookie_name, $context): void {
//	  $request_stack = new RequestStack();
//	  $request = Request::create('/', 'GET');
//	  foreach ($cookies as $cookie => $value) {
//	    $request->cookies->set($cookie, $value);
//	  }
//	  $request_stack->push($request);
//	  $cache_context = new CookiesCacheContext($request_stack);
//	  $this->assertSame($cache_context->getContext($cookie_name), $context);
//	}
func CookieCacheContextTest_testGetContext(t *testing.T, a testkit.Args) {
	request := newRequest(t, "GET", "/")
	for _, c := range a.Map(0) {
		request.AddCookie(&http.Cookie{Name: testkit.ToStr(c.Key), Value: testkit.ToStr(c.Value)})
	}
	ctx := withRequest(&sdk.Request{HTTP: request})
	got, err := cachecontext.Cookies{}.Context(ctx, param(a.Get(1, nil)))
	assert.NoError(t, err)
	// PHP keeps the int the test stored in the cookie bag; real cookies are strings.
	assert.Equal(t, testkit.ToStr(a.Get(2, nil)), got)
}

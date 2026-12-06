// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/CookieCacheContextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cachecontext_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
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
	testkit.TODO(t)
}

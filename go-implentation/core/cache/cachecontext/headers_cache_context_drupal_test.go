// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/HeadersCacheContextTest.php.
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

// HeadersCacheContextTest_testGetContext ports:
//
//	#[DataProvider('providerTestGetContext')]
//	public function testGetContext($headers, $header_name, $context): void {
//	  $request_stack = new RequestStack();
//	  $request = Request::create('/', 'GET');
//	  // Request defaults could change, so compare with default values instead of
//	  // passed in context value.
//	  $request->headers->replace($headers);
//	  $request_stack->push($request);
//	  $cache_context = new HeadersCacheContext($request_stack);
//	  $this->assertSame($cache_context->getContext($header_name), $context);
//	}
func HeadersCacheContextTest_testGetContext(t *testing.T, a testkit.Args) {
	request := newRequest(t, "GET", "/")
	// headers->replace(): exactly these headers. A list value is several values; an empty
	// list is a header with none.
	for _, h := range a.Map(0) {
		name := http.CanonicalHeaderKey(testkit.ToStr(h.Key))
		if list, ok := h.Value.(testkit.List); ok {
			request.Header[name] = testkit.ToStrings(list)
		} else {
			request.Header[name] = []string{testkit.ToStr(h.Value)}
		}
	}
	got, err := cachecontext.Headers{}.Context(withRequest(&sdk.Request{HTTP: request}), param(a.Get(1, nil)))
	assert.NoError(t, err)
	assert.Equal(t, a.Str(2), got)
}

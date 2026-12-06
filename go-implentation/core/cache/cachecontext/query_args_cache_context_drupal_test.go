// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/QueryArgsCacheContextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cachecontext_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache/cachecontext"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// QueryArgsCacheContextTest_testGetContext ports:
//
//	#[DataProvider('providerTestGetContext')]
//	public function testGetContext(array $query_args, $cache_context_parameter, $context): void {
//	  $request_stack = new RequestStack();
//	  $request = Request::create('/', 'GET', $query_args);
//	  $request_stack->push($request);
//	  $cache_context = new QueryArgsCacheContext($request_stack);
//	  $this->assertSame($cache_context->getContext($cache_context_parameter), $context);
//	}
func QueryArgsCacheContextTest_testGetContext(t *testing.T, a testkit.Args) {
	// Request::create('/', 'GET', $query_args) puts the parameters in the query string.
	request := newRequest(t, "GET", "/")
	request.URL.RawQuery = phparray.BuildQuery(testkit.ToArray(a.Get(0, nil)), phparray.RFC1738)
	got, err := cachecontext.QueryArgs{}.Context(withRequest(&sdk.Request{HTTP: request}), param(a.Get(1, nil)))
	assert.NoError(t, err)
	assert.Equal(t, a.Str(2), got)
}

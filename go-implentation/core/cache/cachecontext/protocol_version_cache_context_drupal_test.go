// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/ProtocolVersionCacheContextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cachecontext_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache/cachecontext"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ProtocolVersionCacheContextTest_testGetContext ports:
//
//	#[DataProvider('providerTestGetContext')]
//	public function testGetContext($protocol, $context): void {
//	  $request_stack = new RequestStack();
//	  $request = Request::create('/');
//	  $request->server->set('SERVER_PROTOCOL', $protocol);
//	  $request_stack->push($request);
//	  $cache_context = new ProtocolVersionCacheContext($request_stack);
//	  $this->assertSame($cache_context->getContext(), $context);
//	}
func ProtocolVersionCacheContextTest_testGetContext(t *testing.T, a testkit.Args) {
	request := newRequest(t, "GET", "/")
	request.Proto = a.Str(0) // $request->server->set('SERVER_PROTOCOL', $protocol)
	got, err := cachecontext.ProtocolVersion{}.Context(withRequest(&sdk.Request{HTTP: request}))
	assert.NoError(t, err)
	assert.Equal(t, a.Str(1), got)
}

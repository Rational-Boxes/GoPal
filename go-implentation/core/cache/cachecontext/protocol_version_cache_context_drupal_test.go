// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/ProtocolVersionCacheContextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cachecontext_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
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
	testkit.TODO(t)
}

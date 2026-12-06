// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/PathParentCacheContextTest.php.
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

// PathParentCacheContextTest_testGetContext ports:
//
//	#[DataProvider('providerTestGetContext')]
//	public function testGetContext($original_path, $context): void {
//	  $request_stack = new RequestStack();
//	  $request = Request::create($original_path);
//	  $request_stack->push($request);
//	  $cache_context = new PathParentCacheContext($request_stack);
//	  $this->assertSame($cache_context->getContext(), $context);
//	}
func PathParentCacheContextTest_testGetContext(t *testing.T, a testkit.Args) {
	ctx := withRequest(&sdk.Request{HTTP: newRequest(t, "GET", a.Str(0))})
	got, err := cachecontext.PathParent{}.Context(ctx)
	assert.NoError(t, err)
	assert.Equal(t, a.Str(1), got)
}

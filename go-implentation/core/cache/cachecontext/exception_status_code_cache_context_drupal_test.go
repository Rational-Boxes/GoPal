// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/ExceptionStatusCodeCacheContextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cachecontext_test

import (
	"testing"

	"fmt"
	"net/http"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache/cachecontext"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// httpError stands in for Symfony's HttpException subclasses.
type httpError int

func (e httpError) Error() string   { return http.StatusText(int(e)) }
func (e httpError) StatusCode() int { return int(e) }

// symfonyStatus is the status code each Symfony HTTP exception class carries.
var symfonyStatus = map[string]int{
	"Symfony\\Component\\HttpKernel\\Exception\\NotFoundHttpException":         404,
	"Symfony\\Component\\HttpKernel\\Exception\\AccessDeniedHttpException":     403,
	"Symfony\\Component\\HttpKernel\\Exception\\BadRequestHttpException":       400,
	"Symfony\\Component\\HttpKernel\\Exception\\MethodNotAllowedHttpException": 405,
}

// ExceptionStatusCodeCacheContextTest_testGetContext ports:
//
//	#[DataProvider('providerTestGetContext')]
//	public function testGetContext(?\Exception $exception, string $result): void {
//	  $request_stack = new RequestStack();
//	  $request = Request::create('/', 'GET');
//	  if (isset($exception)) {
//	    $request->attributes->set('exception', $exception);
//	  }
//	  $request_stack->push($request);
//	  $cache_context = new ExceptionStatusCodeCacheContext($request_stack);
//	  $this->assertSame($cache_context->getContext(), $result);
//	}
func ExceptionStatusCodeCacheContextTest_testGetContext(t *testing.T, a testkit.Args) {
	r := &sdk.Request{HTTP: newRequest(t, "GET", "/")}
	if e, ok := a.Get(0, nil).(testkit.New); ok {
		code, known := symfonyStatus[e.Class]
		if !known {
			t.Fatalf("unknown exception class %s", e.Class)
		}
		r.Error = fmt.Errorf("wrapped: %w", httpError(code))
	}
	got, err := cachecontext.ExceptionStatusCode{}.Context(withRequest(r))
	assert.NoError(t, err)
	assert.Equal(t, a.Str(1), got)
}

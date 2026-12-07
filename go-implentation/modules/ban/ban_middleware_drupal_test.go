// Ported from Drupal 11.4.14 core/modules/ban/tests/src/Unit/BanMiddlewareTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package ban_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/modules/ban"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// kernelMock is the mocked HttpKernelInterface: the handler the middleware wraps. It records
// the requests it handles and answers with its response.
type kernelMock struct {
	requests []*http.Request
	status   int
	body     string
}

func (k *kernelMock) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	k.requests = append(k.requests, r)
	w.WriteHeader(k.status)
	_, _ = w.Write([]byte(k.body))
}

// The test's properties: $this->kernel, $this->banManager, $this->banMiddleware.
var (
	middlewareKernel  *kernelMock
	middlewareManager *ipManagerMock
	banMiddleware     http.Handler
)

// BanMiddlewareTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->kernel = $this->createMock('Symfony\Component\HttpKernel\HttpKernelInterface');
//	  $this->banManager = $this->createMock('Drupal\ban\BanIpManagerInterface');
//	  $this->banMiddleware = new BanMiddleware($this->kernel, $this->banManager);
//	}
func BanMiddlewareTest_setUp(t *testing.T) {
	middlewareKernel = &kernelMock{}
	middlewareManager = &ipManagerMock{t: t}
	// adapt: the decorated kernel is the next handler, given to Wrap().
	banMiddleware = ban.NewMiddleware(middlewareManager, nil).Wrap(middlewareKernel)
}

// BanMiddlewareTest_testBannedIp ports:
//
//	public function testBannedIp(): void {
//	  $banned_ip = '17.0.0.2';
//	  $this->banManager->expects($this->once())
//	    ->method('isBanned')
//	    ->with($banned_ip)
//	    ->willReturn(TRUE);
//
//	  $this->kernel->expects($this->never())
//	    ->method('handle');
//
//	  $request = Request::create('/test-path');
//	  $request->server->set('REMOTE_ADDR', $banned_ip);
//	  $response = $this->banMiddleware->handle($request);
//
//	  $this->assertEquals(403, $response->getStatusCode());
//	}
func BanMiddlewareTest_testBannedIp(t *testing.T) {
	bannedIP := "17.0.0.2"
	middlewareManager.expectIsBanned(t, bannedIP, true)

	// $this->kernel->expects($this->never())->method('handle').
	t.Cleanup(func() { assert.Len(t, 0, middlewareKernel.requests, "handle() calls") })

	request := httptest.NewRequest("GET", "/test-path", nil)
	request.RemoteAddr = bannedIP + ":1234"
	response := httptest.NewRecorder()
	banMiddleware.ServeHTTP(response, request)

	assert.Equal(t, 403, response.Code)
}

// BanMiddlewareTest_testUnbannedIp ports:
//
//	public function testUnbannedIp(): void {
//	  $unbanned_ip = '18.0.0.2';
//	  $this->banManager->expects($this->once())
//	    ->method('isBanned')
//	    ->with($unbanned_ip)
//	    ->willReturn(FALSE);
//
//	  $request = Request::create('/test-path');
//	  $request->server->set('REMOTE_ADDR', $unbanned_ip);
//	  $expected_response = new Response(status: 200);
//	  $this->kernel->expects($this->once())
//	    ->method('handle')
//	    ->with($request, HttpKernelInterface::MAIN_REQUEST, TRUE)
//	    ->willReturn($expected_response);
//
//	  $response = $this->banMiddleware->handle($request);
//
//	  $this->assertSame($expected_response, $response);
//	}
func BanMiddlewareTest_testUnbannedIp(t *testing.T) {
	unbannedIP := "18.0.0.2"
	middlewareManager.expectIsBanned(t, unbannedIP, false)

	request := httptest.NewRequest("GET", "/test-path", nil)
	request.RemoteAddr = unbannedIP + ":1234"
	// adapt: new Response(status: 200) is what the next handler writes; assertSame() of the
	// response becomes "the kernel's response is what the client gets".
	middlewareKernel.status, middlewareKernel.body = 200, "expected response"
	// ->with($request, HttpKernelInterface::MAIN_REQUEST, TRUE), once.
	t.Cleanup(func() {
		if assert.Len(t, 1, middlewareKernel.requests, "handle() calls") {
			assert.True(t, middlewareKernel.requests[0] == request, "handle() got another request")
		}
	})

	response := httptest.NewRecorder()
	banMiddleware.ServeHTTP(response, request)

	assert.Equal(t, 200, response.Code)
	assert.Equal(t, "expected response", response.Body.String())
}

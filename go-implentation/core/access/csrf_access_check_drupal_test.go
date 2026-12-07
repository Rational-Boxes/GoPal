// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Access/CsrfAccessCheckTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CsrfAccessCheckTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->csrfToken = $this->getMockBuilder(CsrfTokenGenerator::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $this->parameterBag = $this->createMock(ParameterBagInterface::class);
//
//	  $this->routeMatch = $this->createMock(RouteMatchInterface::class);
//
//	  $this->accessCheck = new CsrfAccessCheck($this->csrfToken);
//	}
func CsrfAccessCheckTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	csrfAccessToken = &fakeCSRFTokens{}
	// adapt: the route match mock's getRawParameters() becomes a real RouteMatch built from
	// the raw parameters the parameter bag mock returns from all().
	csrfAccessCheck = &access.CsrfAccessCheck{CsrfToken: csrfAccessToken}
}

// CsrfAccessCheckTest_testAccessTokenPass ports:
//
//	public function testAccessTokenPass(): void {
//	  $this->csrfToken->expects($this->once())
//	    ->method('validate')
//	    ->with('test_query', 'test-path/42')
//	    ->willReturn(TRUE);
//
//	  $this->parameterBag
//	    ->method('all')
//	    ->willReturn(['node' => 42]);
//
//	  $this->routeMatch->expects($this->once())
//	    ->method('getRawParameters')
//	    ->willReturn($this->parameterBag);
//
//	  $route = new Route('/test-path/{node}', [], ['_csrf_token' => 'TRUE']);
//	  $request = Request::create('/test-path/42?token=test_query');
//
//	  $this->assertEquals(AccessResult::allowed()->setCacheMaxAge(0), $this->accessCheck->access($route, $request, $this->routeMatch));
//	}
func CsrfAccessCheckTest_testAccessTokenPass(t *testing.T) {
	expectValidate(t, "test_query", "test-path/42", true)
	route := newRoute("/test-path/{node}", nil, phparray.Of("_csrf_token", "TRUE"), nil)
	routeMatch := access.NewRouteMatch("", route, nil, phparray.Of("node", int64(42)))
	request := httptest.NewRequest("GET", "/test-path/42?token=test_query", nil)

	result, err := csrfAccessCheck.AccessRoute(context.Background(), route, request, routeMatch)
	assert.NoError(t, err)
	assertResultEquals(t, access.Allowed().SetCacheMaxAge(0), result)
}

// CsrfAccessCheckTest_testCsrfTokenInvalid ports:
//
//	public function testCsrfTokenInvalid(): void {
//	  $this->csrfToken->expects($this->once())
//	    ->method('validate')
//	    ->with('test_query', 'test-path')
//	    ->willReturn(FALSE);
//
//	  $this->parameterBag
//	    ->method('all')
//	    ->willReturn([]);
//
//	  $this->routeMatch->expects($this->once())
//	    ->method('getRawParameters')
//	    ->willReturn($this->parameterBag);
//
//	  $route = new Route('/test-path', [], ['_csrf_token' => 'TRUE']);
//	  $request = Request::create('/test-path?token=test_query');
//
//	  $this->assertEquals(AccessResult::forbidden("'csrf_token' URL query argument is invalid.")->setCacheMaxAge(0), $this->accessCheck->access($route, $request, $this->routeMatch));
//	}
func CsrfAccessCheckTest_testCsrfTokenInvalid(t *testing.T) {
	expectValidate(t, "test_query", "test-path", false)
	route := newRoute("/test-path", nil, phparray.Of("_csrf_token", "TRUE"), nil)
	routeMatch := access.NewRouteMatch("", route, nil, nil)
	request := httptest.NewRequest("GET", "/test-path?token=test_query", nil)

	result, err := csrfAccessCheck.AccessRoute(context.Background(), route, request, routeMatch)
	assert.NoError(t, err)
	assertResultEquals(t, access.Forbidden("'csrf_token' URL query argument is invalid.").SetCacheMaxAge(0), result)
}

// CsrfAccessCheckTest_testCsrfTokenMissing ports:
//
//	public function testCsrfTokenMissing(): void {
//	  $this->csrfToken->expects($this->once())
//	    ->method('validate')
//	    ->with('', 'test-path')
//	    ->willReturn(FALSE);
//
//	  $this->parameterBag
//	    ->method('all')
//	    ->willReturn([]);
//
//	  $this->routeMatch->expects($this->once())
//	    ->method('getRawParameters')
//	    ->willReturn($this->parameterBag);
//
//	  $route = new Route('/test-path', [], ['_csrf_token' => 'TRUE']);
//	  $request = Request::create('/test-path');
//	  $this->assertEquals(AccessResult::forbidden("'csrf_token' URL query argument is missing.")->setCacheMaxAge(0), $this->accessCheck->access($route, $request, $this->routeMatch));
//	}
func CsrfAccessCheckTest_testCsrfTokenMissing(t *testing.T) {
	expectValidate(t, "", "test-path", false)
	route := newRoute("/test-path", nil, phparray.Of("_csrf_token", "TRUE"), nil)
	routeMatch := access.NewRouteMatch("", route, nil, nil)
	request := httptest.NewRequest("GET", "/test-path", nil)

	result, err := csrfAccessCheck.AccessRoute(context.Background(), route, request, routeMatch)
	assert.NoError(t, err)
	assertResultEquals(t, access.Forbidden("'csrf_token' URL query argument is missing.").SetCacheMaxAge(0), result)
}

// fakeCSRFTokens is the CsrfTokenGenerator mock: validate() checks its arguments against the
// expected ones and returns valid; get() and validate() fall back to the given callbacks.
type fakeCSRFTokens struct {
	get       func(value string) string
	validate  func(token, value string) bool
	gets      []string
	validates [][2]string
}

func (f *fakeCSRFTokens) Get(_ context.Context, value string) (string, error) {
	f.gets = append(f.gets, value)
	if f.get == nil {
		return "", nil // An unconfigured mock method returns NULL.
	}
	return f.get(value), nil
}

func (f *fakeCSRFTokens) Validate(_ context.Context, token, value string) (bool, error) {
	f.validates = append(f.validates, [2]string{token, value})
	if f.validate == nil {
		return false, nil
	}
	return f.validate(token, value), nil
}

// CsrfAccessCheckTest's fixtures, set by setUp().
var (
	csrfAccessToken *fakeCSRFTokens
	csrfAccessCheck *access.CsrfAccessCheck
)

// expectValidate is ->expects($this->once())->method('validate')->with($token, $value)
// ->willReturn($result).

func expectValidate(t *testing.T, token, value string, result bool) {
	csrfAccessToken.validate = func(string, string) bool { return result }
	t.Cleanup(func() {
		assert.Equal(t, [][2]string{{token, value}}, csrfAccessToken.validates, "validate() calls")
	})
}

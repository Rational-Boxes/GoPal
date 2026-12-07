// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Access/RoutePathGenerationTraitTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RoutePathGenerationTraitTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->csrfToken = $this->getMockBuilder(CsrfTokenGenerator::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  // Make CsrfTokenGenerator mock use a simple hash of the value passed as
//	  // parameter, as it is enough for the sake of our tests.
//	  $this->csrfToken->method('get')->willReturnCallback(function ($value) {
//	    return hash('sha256', $value);
//	  });
//	  $this->csrfToken->method('validate')->willReturnCallback(function ($token, $value) {
//	    return $token === hash('sha256', $value);
//	  });
//	  $this->requestStack = $this->createMock(RequestStack::class);
//	  $this->processor = new RouteProcessorCsrf($this->csrfToken, $this->requestStack);
//	  $this->accessCheck = new CsrfAccessCheck($this->csrfToken);
//	}
func RoutePathGenerationTraitTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	sha := func(v string) string {
		s := sha256.Sum256([]byte(v))
		return hex.EncodeToString(s[:])
	}
	// Make CsrfTokenGenerator mock use a simple hash of the value passed as parameter, as it
	// is enough for the sake of our tests.
	rpgCsrfToken = &fakeCSRFTokens{
		get:      sha,
		validate: func(token, value string) bool { return token == sha(value) },
	}
	// adapt: the request stack mock is never asked here (processOutbound() is called without
	// bubbleable metadata), so RequestFormat stays unset.
	rpgProcessor = &access.RouteProcessorCsrf{CsrfToken: rpgCsrfToken}
	rpgAccessCheck = &access.CsrfAccessCheck{CsrfToken: rpgCsrfToken}
}

// RoutePathGenerationTraitTest_testCsrfTokenCompleteLifeCycle ports:
//
//	#[DataProvider('providerTestCsrfTokenCompleteLifeCycle')]
//	public function testCsrfTokenCompleteLifeCycle($params): void {
//
//	  // Mock a route.
//	  $route = $this->createMock(Route::class);
//	  $route
//	    ->method('getPath')
//	    ->willReturn('test/example/{param}');
//	  $route
//	    ->method('hasRequirement')
//	    ->with('_csrf_token')
//	    ->willReturn(TRUE);
//
//	  // Process the route so the "token" param is generated.
//	  $routeParams = $params;
//	  $this->processor->processOutbound('test.example', $route, $routeParams);
//
//	  $requestParams = $params + ['token' => $routeParams['token']];
//
//	  // Mock Parameter bag.
//	  $parameterBag = $this->createMock(ParameterBagInterface::class);
//	  $parameterBag->method('get')->willReturnCallback(function ($key, $default = NULL) use ($requestParams) {
//	    return $requestParams[$key] ?? $default;
//	  });
//	  $parameterBag->method('all')->willReturn($requestParams);
//
//	  // Get a real InputBag because it is a final class.
//	  $inputBag = new InputBag($requestParams);
//
//	  // Mock Request.
//	  $request = $this->createMock(Request::class);
//	  $request->query = $inputBag;
//
//	  // Mock RouteMatch.
//	  $routeMatch = $this->createMock(RouteMatchInterface::class);
//	  $routeMatch->method('getRawParameters')->willReturn($parameterBag);
//
//	  // Check for allowed access.
//	  $this->assertInstanceOf(AccessResultAllowed::class, $this->accessCheck->access($route, $request, $routeMatch));
//	}
func RoutePathGenerationTraitTest_testCsrfTokenCompleteLifeCycle(t *testing.T, a testkit.Args) {
	params := testkit.ToArray(a.Get(0, nil))
	// Mock a route: getPath() is 'test/example/{param}' and hasRequirement('_csrf_token')
	// is TRUE.
	route := newRoute("test/example/{param}", nil, phparray.Of("_csrf_token", "TRUE"), nil)

	// Process the route so the "token" param is generated.
	routeParams := params.Copy()
	rpgProcessor.ProcessOutbound(context.Background(), "test.example", route, routeParams, nil)

	// $requestParams = $params + ['token' => $routeParams['token']].
	requestParams := params.Copy()
	if !requestParams.Has("token") {
		requestParams.Set("token", routeParams.Value("token"))
	}

	// adapt: the parameter bag, request and route match mocks become a request whose query
	// holds the request parameters and a route match over a route whose variables are the
	// request parameters' keys, so RouteMatch's filtering keeps all of them as the mocked
	// all() does.
	query := url.Values{}
	for k, v := range requestParams.All() {
		if v != nil {
			query.Set(phparray.ScalarString(k), phparray.ScalarString(v))
		}
	}
	request := httptest.NewRequest("GET", "/?"+query.Encode(), nil)
	matchRoute := newRoute(route.GetPath(), nil, route.GetRequirements(), nil)
	for k := range requestParams.All() {
		matchRoute.defaults.Set(k, nil)
	}
	routeMatch := access.NewRouteMatch("test.example", matchRoute, nil, requestParams)

	// Check for allowed access.
	result, err := rpgAccessCheck.AccessRoute(context.Background(), route, request, routeMatch)
	assert.NoError(t, err)
	assert.True(t, result != nil && result.Kind() == access.KindAllowed, "instanceof AccessResultAllowed")
}

// RoutePathGenerationTraitTest's fixtures, set by setUp().
var (
	rpgCsrfToken   *fakeCSRFTokens
	rpgProcessor   *access.RouteProcessorCsrf
	rpgAccessCheck *access.CsrfAccessCheck
)

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/AccessAwareRouterTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AccessAwareRouterTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->route = new Route('test');
//	  $this->accessManager = $this->createMock('Drupal\Core\Access\AccessManagerInterface');
//	  $this->currentUser = $this->createMock('Drupal\Core\Session\AccountInterface');
//	}
func AccessAwareRouterTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	aar = &aarFixture{t: t, route: routing.NewRoute("test"), accessManager: &aarAccessManager{}}
}

// AccessAwareRouterTest_testMatchRequestAllowed ports:
//
//	public function testMatchRequestAllowed(): void {
//	  $this->setupRouter();
//	  $request = new Request();
//	  $access_result = AccessResult::allowed();
//	  $this->accessManager->expects($this->once())
//	    ->method('checkRequest')
//	    ->with($request)
//	    ->willReturn($access_result);
//	  $parameters = $this->accessAwareRouter->matchRequest($request);
//	  $expected = [
//	    RouteObjectInterface::ROUTE_OBJECT => $this->route,
//	    AccessAwareRouterInterface::ACCESS_RESULT => $access_result,
//	  ];
//	  $this->assertSame($expected, $request->attributes->all());
//	  $this->assertSame($expected, $parameters);
//	}
func AccessAwareRouterTest_testMatchRequestAllowed(t *testing.T) {
	aarSetupRouter(t)
	request := routing.NewRequest()
	accessResult := aarAccessResult{allowed: true}
	aar.accessManager.expect(t, request, accessResult)
	parameters, err := aar.accessAwareRouter.MatchRequest(context.Background(), request)
	if !assert.NoError(t, err) {
		return
	}
	expected := phparray.Of(
		routing.RouteObjectAttribute, aar.route,
		routing.AccessResultAttribute, accessResult,
	)
	assert.Same(t, expected, request.Attributes)
	assert.Same(t, expected, parameters)
}

// AccessAwareRouterTest_testMatchRequestDenied ports:
//
//	public function testMatchRequestDenied(): void {
//	  $this->setupRouter();
//	  $request = new Request();
//	  $access_result = AccessResult::forbidden();
//	  $this->accessManager->expects($this->once())
//	    ->method('checkRequest')
//	    ->with($request)
//	    ->willReturn($access_result);
//	  $this->expectException(AccessDeniedHttpException::class);
//	  $this->accessAwareRouter->matchRequest($request);
//	}
func AccessAwareRouterTest_testMatchRequestDenied(t *testing.T) {
	aarSetupRouter(t)
	request := routing.NewRequest()
	accessResult := aarAccessResult{}
	aar.accessManager.expect(t, request, accessResult)
	_, err := aar.accessAwareRouter.MatchRequest(context.Background(), request)
	assert.ErrorIs(t, err, routing.ErrAccessDenied)
}

// AccessAwareRouterTest_testCheckAccessResultWithReason ports:
//
//	public function testCheckAccessResultWithReason(): void {
//	  $this->setupRouter();
//	  $request = new Request();
//	  $reason = $this->getRandomGenerator()->string();
//	  $access_result = AccessResult::forbidden($reason);
//	  $this->accessManager->expects($this->once())
//	    ->method('checkRequest')
//	    ->with($request)
//	    ->willReturn($access_result);
//	  $this->expectException(AccessDeniedHttpException::class);
//	  $this->expectExceptionMessage($reason);
//	  $this->accessAwareRouter->matchRequest($request);
//	}
func AccessAwareRouterTest_testCheckAccessResultWithReason(t *testing.T) {
	aarSetupRouter(t)
	request := routing.NewRequest()
	reason := testkit.RandomString(t, 8)
	accessResult := aarAccessResult{reason: reason}
	aar.accessManager.expect(t, request, accessResult)
	_, err := aar.accessAwareRouter.MatchRequest(context.Background(), request)
	assert.ErrorIs(t, err, routing.ErrAccessDenied)
	assert.ErrorContains(t, err, reason)
}

// AccessAwareRouterTest_testCall ports:
//
//	public function testCall(): void {
//	  $mock_router = $this->createMock(RouterInterface::class);
//
//	  $this->router = $this->getMockBuilder(MockRouterInterface::class)
//	    ->disableOriginalConstructor()
//	    ->onlyMethods(['getRouteCollection', 'match', 'getContext', 'setContext', 'generate', 'add'])
//	    ->getMock();
//	  $this->router->expects($this->once())
//	    ->method('add')
//	    ->with($mock_router)
//	    ->willReturnSelf();
//	  $this->accessAwareRouter = new AccessAwareRouter($this->router, $this->accessManager, $this->currentUser);
//
//	  $this->accessAwareRouter->add($mock_router);
//	}
func AccessAwareRouterTest_testCall(t *testing.T) {
	testkit.Skip(t, "AccessAwareRouter::__call() forwards unknown methods to the wrapped router; Go has no magic methods (the wrapped router is AccessAwareRouter.Router())")
}

// aarFixture is AccessAwareRouterTest's state.
type aarFixture struct {
	t                 *testing.T
	route             *routing.Route
	router            *aarRouter
	accessManager     *aarAccessManager
	accessAwareRouter *routing.AccessAwareRouter
}

var aar *aarFixture

// aarSetupRouter ports:
//
//	protected function setupRouter(): void {
//	  $this->router = $this->getMockBuilder('Drupal\Core\Routing\Router')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->router->expects($this->once())
//	    ->method('matchRequest')
//	    ->willReturn([RouteObjectInterface::ROUTE_OBJECT => $this->route]);
//	  $this->accessAwareRouter = new AccessAwareRouter($this->router, $this->accessManager, $this->currentUser);
//	}
func aarSetupRouter(t *testing.T) {
	aar.router = &aarRouter{result: phparray.Of(routing.RouteObjectAttribute, aar.route)}
	t.Cleanup(func() { assert.Equal(t, 1, aar.router.calls, "matchRequest() is called once") })
	// adapt: the mocked current user is not used by the access-aware router itself.
	aar.accessAwareRouter = routing.NewAccessAwareRouter(aar.router, aar.accessManager, nil)
}

// aarRouter is the mocked Router.
type aarRouter struct {
	result *phparray.Array
	calls  int
}

func (r *aarRouter) MatchRequest(context.Context, *routing.Request) (*phparray.Array, error) {
	r.calls++
	return r.result.Copy(), nil
}

// aarAccessManager is the mocked AccessManagerInterface: checkRequest() is expected once, with
// the request.
type aarAccessManager struct {
	request *routing.Request
	result  routing.AccessResult
	calls   int
}

func (m *aarAccessManager) expect(t *testing.T, request *routing.Request, result routing.AccessResult) {
	m.request, m.result = request, result
	t.Cleanup(func() { assert.Equal(t, 1, m.calls, "checkRequest() is called once") })
}

func (m *aarAccessManager) CheckRequest(_ context.Context, request *routing.Request, _ sdk.Account) (routing.AccessResult, error) {
	m.calls++
	if request != m.request {
		aar.t.Error("checkRequest() is called with another request")
	}
	return m.result, nil
}

// aarAccessResult is AccessResult::allowed() or AccessResult::forbidden($reason).
type aarAccessResult struct {
	allowed bool
	reason  string
}

func (r aarAccessResult) IsAllowed() bool { return r.allowed }
func (r aarAccessResult) Reason() string  { return r.reason }

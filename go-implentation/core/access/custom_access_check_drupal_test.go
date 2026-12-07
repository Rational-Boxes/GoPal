// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Access/CustomAccessCheckTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CustomAccessCheckTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->callableResolver = $this->createMock(CallableResolver::class);
//	  $this->argumentsResolverFactory = $this->createMock('Drupal\Core\Access\AccessArgumentsResolverFactoryInterface');
//	  $this->accessChecker = new CustomAccessCheck($this->callableResolver, $this->argumentsResolverFactory);
//	}
func CustomAccessCheckTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	customCallableResolver = &fakeCallableResolver{}
	customArgumentsResolverFactory = &fakeArgumentsResolverFactory{}
	customAccessChecker = &access.CustomAccessCheck{CallableResolver: customCallableResolver, ArgumentsResolverFactory: customArgumentsResolverFactory}
}

// CustomAccessCheckTest_testAccess ports:
//
//	public function testAccess(): void {
//	  $route_match = $this->createMock('Drupal\Core\Routing\RouteMatchInterface');
//
//	  $this->callableResolver
//	    ->expects($this->exactly(4))
//	    ->method('getCallableFromDefinition')
//	    ->willReturnMap([
//	      ['\Drupal\Tests\Core\Access\TestController::accessDeny', [new TestController(), 'accessDeny']],
//	      ['\Drupal\Tests\Core\Access\TestController::accessAllow', [new TestController(), 'accessAllow']],
//	      ['\Drupal\Tests\Core\Access\TestController::accessParameter', [new TestController(), 'accessParameter']],
//	      ['\Drupal\Tests\Core\Access\TestController::accessRequest', [new TestController(), 'accessRequest']],
//	    ]);
//
//	  $resolver0 = $this->createMock('Drupal\Component\Utility\ArgumentsResolverInterface');
//	  $resolver0->expects($this->once())
//	    ->method('getArguments')
//	    ->willReturn([]);
//	  $resolver1 = $this->createMock('Drupal\Component\Utility\ArgumentsResolverInterface');
//	  $resolver1->expects($this->once())
//	    ->method('getArguments')
//	    ->willReturn([]);
//	  $resolver2 = $this->createMock('Drupal\Component\Utility\ArgumentsResolverInterface');
//	  $resolver2->expects($this->once())
//	    ->method('getArguments')
//	    ->willReturn(['parameter' => 'TRUE']);
//	  $request = Request::create('/foo?example=muh');
//	  $resolver3 = $this->createMock('Drupal\Component\Utility\ArgumentsResolverInterface');
//	  $resolver3->expects($this->once())
//	    ->method('getArguments')
//	    ->willReturn(['request' => $request]);
//
//	  $this->argumentsResolverFactory->expects($this->exactly(4))
//	    ->method('getArgumentsResolver')
//	    ->willReturnOnConsecutiveCalls(
//	      $resolver0,
//	      $resolver1,
//	      $resolver2,
//	      $resolver3,
//	    );
//
//	  $route = new Route('/test-route', [], ['_custom_access' => '\Drupal\Tests\Core\Access\TestController::accessDeny']);
//	  $account = $this->createMock('Drupal\Core\Session\AccountInterface');
//	  $this->assertEquals(AccessResult::neutral(), $this->accessChecker->access($route, $route_match, $account, $request));
//
//	  $route = new Route('/test-route', [], ['_custom_access' => '\Drupal\Tests\Core\Access\TestController::accessAllow']);
//	  $this->assertEquals(AccessResult::allowed(), $this->accessChecker->access($route, $route_match, $account, $request));
//
//	  $route = new Route('/test-route', ['parameter' => 'TRUE'], ['_custom_access' => '\Drupal\Tests\Core\Access\TestController::accessParameter']);
//	  $this->assertEquals(AccessResult::allowed(), $this->accessChecker->access($route, $route_match, $account, $request));
//
//	  $route = new Route('/test-route', ['parameter' => 'TRUE'], ['_custom_access' => '\Drupal\Tests\Core\Access\TestController::accessRequest']);
//	  $this->assertEquals(AccessResult::allowed(), $this->accessChecker->access($route, $route_match, $account, $request));
//	}
func CustomAccessCheckTest_testAccess(t *testing.T) {
	ctx := context.Background()
	routeMatch := (*access.RouteMatch)(nil)
	customCallableResolver.callables = testController
	t.Cleanup(func() {
		assert.Equal(t, 4, customCallableResolver.calls, "getCallableFromDefinition() calls")
		assert.Equal(t, 4, len(customArgumentsResolverFactory.calls), "getArgumentsResolver() calls")
	})

	request := httptest.NewRequest("GET", "/foo?example=muh", nil)
	// adapt: each ArgumentsResolver mock's getArguments() result becomes the Arguments the
	// factory returns: [], [], ['parameter' => 'TRUE'] and ['request' => $request].
	customArgumentsResolverFactory.results = []*access.Arguments{
		{},
		{},
		{RawParameters: phparray.Of("parameter", "TRUE")},
		{Request: request},
	}

	route := newRoute("/test-route", nil, phparray.Of("_custom_access", `\Drupal\Tests\Core\Access\TestController::accessDeny`), nil)
	account := &testAccount{}
	check := func(route access.Route) access.Result {
		t.Helper()
		r, err := customAccessChecker.AccessRoute(ctx, route, routeMatch, account, request)
		assert.NoError(t, err)
		return r
	}
	assertResultEquals(t, access.Neutral(), check(route))

	route = newRoute("/test-route", nil, phparray.Of("_custom_access", `\Drupal\Tests\Core\Access\TestController::accessAllow`), nil)
	assertResultEquals(t, access.Allowed(), check(route))

	route = newRoute("/test-route", phparray.Of("parameter", "TRUE"), phparray.Of("_custom_access", `\Drupal\Tests\Core\Access\TestController::accessParameter`), nil)
	assertResultEquals(t, access.Allowed(), check(route))

	route = newRoute("/test-route", phparray.Of("parameter", "TRUE"), phparray.Of("_custom_access", `\Drupal\Tests\Core\Access\TestController::accessRequest`), nil)
	assertResultEquals(t, access.Allowed(), check(route))
}

// CustomAccessCheckTest_testAccessException ports:
//
//	public function testAccessException(): void {
//	  // Create callableResolver mock to return InvalidArgumentException.
//	  $this->callableResolver = $this->getMockBuilder(CallableResolver::class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $this->callableResolver->expects($this->any())
//	    ->method('getCallableFromDefinition')
//	    ->willThrowException(new \InvalidArgumentException());
//
//	  // Overwrite the access checker using the newly mocked callable resolve.
//	  $this->accessChecker = new CustomAccessCheck($this->callableResolver, $this->argumentsResolverFactory);
//
//	  // Add a route with a _custom_access route that doesn't exist.
//	  $route = new Route('/test-route', [], ['_custom_access' => '\Drupal\Tests\Core\Access\NonExistentController::nonExistentMethod']);
//	  $route_match = $this->createMock(RouteMatchInterface::class);
//	  $account = $this->createMock(AccountInterface::class);
//	  $request = Request::create('/foo?example=muh');
//
//	  $this->expectException(\BadMethodCallException::class);
//	  $this->expectExceptionMessage('The "\Drupal\Tests\Core\Access\NonExistentController::nonExistentMethod" method is not callable as a _custom_access callback in route "/test-route"');
//
//	  // Run the access check.
//	  $this->accessChecker->access($route, $route_match, $account, $request);
//	}
func CustomAccessCheckTest_testAccessException(t *testing.T) {
	// Create callableResolver mock to return InvalidArgumentException.
	customCallableResolver = &fakeCallableResolver{err: errors.New("invalid argument")}
	// Overwrite the access checker using the newly mocked callable resolve.
	customAccessChecker = &access.CustomAccessCheck{CallableResolver: customCallableResolver, ArgumentsResolverFactory: customArgumentsResolverFactory}

	// Add a route with a _custom_access route that doesn't exist.
	route := newRoute("/test-route", nil, phparray.Of("_custom_access", `\Drupal\Tests\Core\Access\NonExistentController::nonExistentMethod`), nil)
	request := httptest.NewRequest("GET", "/foo?example=muh", nil)

	// Run the access check.
	_, err := customAccessChecker.AccessRoute(context.Background(), route, nil, &testAccount{}, request)
	assert.ErrorIs(t, err, access.ErrBadMethodCall)
	assert.ErrorContains(t, err, `The "\Drupal\Tests\Core\Access\NonExistentController::nonExistentMethod" method is not callable as a _custom_access callback in route "/test-route"`)
}

// fakeCallableResolver is the CallableResolver mock: getCallableFromDefinition() answers from
// a map (willReturnMap) or fails with err (willThrowException).
type fakeCallableResolver struct {
	callables map[string]access.CheckFunc
	err       error
	calls     int
}

func (r *fakeCallableResolver) CallableFromDefinition(definition string) (access.CheckFunc, error) {
	r.calls++
	if r.err != nil {
		return nil, r.err
	}
	return r.callables[definition], nil
}

// fakeArgumentsResolverFactory is the AccessArgumentsResolverFactoryInterface mock:
// getArgumentsResolver() returns the next of results (willReturnOnConsecutiveCalls) or the
// result of callback, recording its arguments.
type fakeArgumentsResolverFactory struct {
	results  []*access.Arguments
	callback func(routeMatch *access.RouteMatch, account sdk.Account, request *http.Request) *access.Arguments
	calls    []fakeResolverCall
}

type fakeResolverCall struct {
	routeMatch *access.RouteMatch
	account    sdk.Account
	request    *http.Request
}

func (f *fakeArgumentsResolverFactory) ArgumentsResolver(routeMatch *access.RouteMatch, account sdk.Account, request *http.Request) *access.Arguments {
	f.calls = append(f.calls, fakeResolverCall{routeMatch, account, request})
	if f.callback != nil {
		return f.callback(routeMatch, account, request)
	}
	if len(f.results) == 0 {
		return nil
	}
	r := f.results[0]
	f.results = f.results[1:]
	return r
}

// testController is Drupal\Tests\Core\Access\TestController.
var testController = map[string]access.CheckFunc{
	`\Drupal\Tests\Core\Access\TestController::accessAllow`: func(context.Context, *access.Arguments) (access.Result, error) {
		return access.Allowed(), nil
	},
	`\Drupal\Tests\Core\Access\TestController::accessDeny`: func(context.Context, *access.Arguments) (access.Result, error) {
		return access.Neutral(), nil
	},
	`\Drupal\Tests\Core\Access\TestController::accessParameter`: func(_ context.Context, args *access.Arguments) (access.Result, error) {
		return access.AllowedIf(phparray.LooseEqual(args.Get("parameter"), "TRUE")), nil
	},
	`\Drupal\Tests\Core\Access\TestController::accessRequest`: func(_ context.Context, args *access.Arguments) (access.Result, error) {
		return access.AllowedIf(args.Request.URL.Query().Get("example") == "muh"), nil
	},
}

// CustomAccessCheckTest's fixtures, set by setUp().
var (
	customAccessChecker            *access.CustomAccessCheck
	customCallableResolver         *fakeCallableResolver
	customArgumentsResolverFactory *fakeArgumentsResolverFactory
)

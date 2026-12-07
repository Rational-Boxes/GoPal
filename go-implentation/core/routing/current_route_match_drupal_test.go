// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/CurrentRouteMatchTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// CurrentRouteMatchTest_testGetCurrentRouteObject ports:
//
//	public function testGetCurrentRouteObject(): void {
//
//	  $request_stack = new RequestStack();
//	  $request = new Request();
//	  $request_stack->push($request);
//	  $current_route_match = new CurrentRouteMatch($request_stack);
//
//	  // Before routing.
//	  $this->assertNull($current_route_match->getRouteObject());
//
//	  // After routing.
//	  $route = new Route('/test-route/{foo}');
//	  $request->attributes->set(RouteObjectInterface::ROUTE_NAME, 'test_route');
//	  $request->attributes->set(RouteObjectInterface::ROUTE_OBJECT, $route);
//	  $request->attributes->set('foo', '1');
//	  $this->assertSame('1', $current_route_match->getParameter('foo'));
//
//	  // Immutable for the same request once a route has been matched.
//	  $request->attributes->set('foo', '2');
//	  $this->assertSame('1', $current_route_match->getParameter('foo'));
//
//	  // Subrequest.
//	  $subrequest = new Request();
//	  $subrequest->attributes->set(RouteObjectInterface::ROUTE_NAME, 'test_subrequest_route');
//	  $subrequest->attributes->set(RouteObjectInterface::ROUTE_OBJECT, new Route('/test-subrequest-route/{foo}'));
//	  $subrequest->attributes->set('foo', '2');
//	  $request_stack->push($subrequest);
//	  $this->assertSame('2', $current_route_match->getParameter('foo'));
//
//	  // Restored original request.
//	  $request_stack->pop();
//	  $this->assertSame('1', $current_route_match->getParameter('foo'));
//
//	  // Test a null request.
//	  $request_stack->pop();
//	  $this->assertTrue($current_route_match->getCurrentRouteMatch() instanceof NullRouteMatch);
//	}
func CurrentRouteMatchTest_testGetCurrentRouteObject(t *testing.T) {
	requestStack := routing.NewRequestStack()
	request := routing.NewRequest()
	requestStack.Push(request)
	currentRouteMatch := routing.NewCurrentRouteMatch(requestStack)

	// Before routing.
	assert.True(t, currentRouteMatch.RouteObject() == nil)

	// After routing.
	route := routing.NewRoute("/test-route/{foo}")
	request.Attributes.Set(routing.RouteNameAttribute, "test_route")
	request.Attributes.Set(routing.RouteObjectAttribute, route)
	request.Attributes.Set("foo", "1")
	assert.Same(t, "1", currentRouteMatch.Parameter("foo"))

	// Immutable for the same request once a route has been matched.
	request.Attributes.Set("foo", "2")
	assert.Same(t, "1", currentRouteMatch.Parameter("foo"))

	// Subrequest.
	subrequest := routing.NewRequest()
	subrequest.Attributes.Set(routing.RouteNameAttribute, "test_subrequest_route")
	subrequest.Attributes.Set(routing.RouteObjectAttribute, routing.NewRoute("/test-subrequest-route/{foo}"))
	subrequest.Attributes.Set("foo", "2")
	requestStack.Push(subrequest)
	assert.Same(t, "2", currentRouteMatch.Parameter("foo"))

	// Restored original request.
	requestStack.Pop()
	assert.Same(t, "1", currentRouteMatch.Parameter("foo"))

	// Test a null request.
	requestStack.Pop()
	_, isNull := currentRouteMatch.CurrentRouteMatch().(routing.NullRouteMatch)
	assert.True(t, isNull)
}

// CurrentRouteMatchTest_testGetRouteMatchFromRequestWithRouting ports:
//
//	public function testGetRouteMatchFromRequestWithRouting(): void {
//	  $request_stack = new RequestStack();
//	  $request = new Request();
//	  $request_stack->push($request);
//	  $current_route_match = new CurrentRouteMatch($request_stack);
//
//	  $route_match = $current_route_match->getRouteMatchFromRequest($request);
//
//	  $this->assertNull($route_match->getRouteName());
//	  $this->assertNull($route_match->getRouteObject());
//	}
func CurrentRouteMatchTest_testGetRouteMatchFromRequestWithRouting(t *testing.T) {
	requestStack := routing.NewRequestStack()
	request := routing.NewRequest()
	requestStack.Push(request)
	currentRouteMatch := routing.NewCurrentRouteMatch(requestStack)

	routeMatch := currentRouteMatch.RouteMatchFromRequest(request)

	// adapt: a NULL route name is "".
	assert.Same(t, "", routeMatch.RouteName())
	assert.True(t, routeMatch.RouteObject() == nil)
}

// CurrentRouteMatchTest_testGetRouteMatchFromRequest ports:
//
//	public function testGetRouteMatchFromRequest(): void {
//	  $request_stack = new RequestStack();
//	  $request = new Request();
//	  $request_stack->push($request);
//	  $route = new Route('/test-route/{foo}');
//
//	  $request->attributes->set(RouteObjectInterface::ROUTE_NAME, 'test_route');
//	  $request->attributes->set(RouteObjectInterface::ROUTE_OBJECT, $route);
//	  $request->attributes->set('foo', '1');
//	  $current_route_match = new CurrentRouteMatch($request_stack);
//
//	  $route_match = $current_route_match->getRouteMatchFromRequest($request);
//	  $this->assertEquals('test_route', $route_match->getRouteName());
//	  $this->assertEquals($route, $route_match->getRouteObject());
//	}
func CurrentRouteMatchTest_testGetRouteMatchFromRequest(t *testing.T) {
	requestStack := routing.NewRequestStack()
	request := routing.NewRequest()
	requestStack.Push(request)
	route := routing.NewRoute("/test-route/{foo}")

	request.Attributes.Set(routing.RouteNameAttribute, "test_route")
	request.Attributes.Set(routing.RouteObjectAttribute, route)
	request.Attributes.Set("foo", "1")
	currentRouteMatch := routing.NewCurrentRouteMatch(requestStack)

	routeMatch := currentRouteMatch.RouteMatchFromRequest(request)
	assert.Equal(t, "test_route", routeMatch.RouteName())
	assert.True(t, route.Equal(routeMatch.RouteObject()))
}

// CurrentRouteMatchTest_testResetRouteMatch ports:
//
//	public function testResetRouteMatch(): void {
//	  $route = new Route('/test-route/{foo}');
//	  $request = new Request();
//	  $request->attributes->set(RouteObjectInterface::ROUTE_NAME, 'test_route');
//	  $request->attributes->set(RouteObjectInterface::ROUTE_OBJECT, $route);
//	  $request_stack = new RequestStack();
//	  $request_stack->push($request);
//
//	  $current_route_match = new CurrentRouteMatch($request_stack);
//
//	  $route_name = $current_route_match->getRouteName();
//	  $this->assertSame('test_route', $route_name);
//
//	  // Replace the matched route on the request.
//	  $request->attributes->set(RouteObjectInterface::ROUTE_NAME, NULL);
//	  $request->attributes->set(RouteObjectInterface::ROUTE_OBJECT, NULL);
//	  // Reset the route match.
//	  $current_route_match->resetRouteMatch();
//
//	  $route_name = $current_route_match->getRouteName();
//	  $this->assertNull($route_name);
//	}
func CurrentRouteMatchTest_testResetRouteMatch(t *testing.T) {
	route := routing.NewRoute("/test-route/{foo}")
	request := routing.NewRequest()
	request.Attributes.Set(routing.RouteNameAttribute, "test_route")
	request.Attributes.Set(routing.RouteObjectAttribute, route)
	requestStack := routing.NewRequestStack()
	requestStack.Push(request)

	currentRouteMatch := routing.NewCurrentRouteMatch(requestStack)

	routeName := currentRouteMatch.RouteName()
	assert.Same(t, "test_route", routeName)

	// Replace the matched route on the request.
	request.Attributes.Set(routing.RouteNameAttribute, nil)
	request.Attributes.Set(routing.RouteObjectAttribute, nil)
	// Reset the route match.
	currentRouteMatch.ResetRouteMatch()

	routeName = currentRouteMatch.RouteName()
	// adapt: a NULL route name is "".
	assert.Same(t, "", routeName)
}

// CurrentRouteMatchTest_getRouteMatch ports:
//
//	protected static function getRouteMatch(string $name, Route $route, array $parameters, array $raw_parameters): RouteMatchInterface {
//	  $request_stack = new RequestStack();
//	  $request = new Request();
//	  $request_stack->push($request);
//
//	  $request = $request_stack->getCurrentRequest();
//	  $request->attributes = new ParameterBag($parameters);
//	  $request->attributes->set(RouteObjectInterface::ROUTE_NAME, $name);
//	  $request->attributes->set(RouteObjectInterface::ROUTE_OBJECT, $route);
//	  $request->attributes->set('_raw_variables', new InputBag($raw_parameters));
//	  return new CurrentRouteMatch($request_stack);
//	}
func CurrentRouteMatchTest_getRouteMatch(name string, route *routing.Route, parameters, rawParameters *phparray.Array) routing.RouteMatchInterface {
	requestStack := routing.NewRequestStack()
	requestStack.Push(routing.NewRequest())

	request := requestStack.CurrentRequest()
	request.Attributes = parameters.Copy()
	request.Attributes.Set(routing.RouteNameAttribute, name)
	request.Attributes.Set(routing.RouteObjectAttribute, route)
	request.Attributes.Set("_raw_variables", rawParameters.Copy())
	return routing.NewCurrentRouteMatch(requestStack)
}

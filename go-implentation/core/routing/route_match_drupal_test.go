// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/RouteMatchTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RouteMatchTest_testRouteMatchFromRequest ports:
//
//	public function testRouteMatchFromRequest(): void {
//	  $request = new Request();
//
//	  // A request that hasn't been routed yet.
//	  $route_match = RouteMatch::createFromRequest($request);
//	  $this->assertNull($route_match->getRouteName());
//	  $this->assertNull($route_match->getRouteObject());
//	  $this->assertSame([], $route_match->getParameters()->all());
//	  $this->assertNull($route_match->getParameter('foo'));
//	  $this->assertSame([], $route_match->getRawParameters()->all());
//	  $this->assertNull($route_match->getRawParameter('foo'));
//
//	  // A routed request without parameter upcasting.
//	  $route = new Route('/test-route/{foo}');
//	  $request->attributes->set(RouteObjectInterface::ROUTE_NAME, 'test_route');
//	  $request->attributes->set(RouteObjectInterface::ROUTE_OBJECT, $route);
//	  $request->attributes->set('foo', '1');
//	  $route_match = RouteMatch::createFromRequest($request);
//	  $this->assertSame('test_route', $route_match->getRouteName());
//	  $this->assertSame($route, $route_match->getRouteObject());
//	  $this->assertSame(['foo' => '1'], $route_match->getParameters()->all());
//	  $this->assertSame([], $route_match->getRawParameters()->all());
//
//	  // A routed request with parameter upcasting.
//	  $foo = new \stdClass();
//	  $foo->value = 1;
//	  $request->attributes->set('foo', $foo);
//	  $request->attributes->set('_raw_variables', new InputBag(['foo' => '1']));
//	  $route_match = RouteMatch::createFromRequest($request);
//	  $this->assertSame(['foo' => $foo], $route_match->getParameters()->all());
//	  $this->assertSame(['foo' => '1'], $route_match->getRawParameters()->all());
//	}
func RouteMatchTest_testRouteMatchFromRequest(t *testing.T) {
	request := routing.NewRequest()

	// A request that hasn't been routed yet.
	routeMatch := routing.RouteMatchFromRequest(request)
	// adapt: a NULL route name is "".
	assert.Same(t, "", routeMatch.RouteName())
	assert.True(t, routeMatch.RouteObject() == nil)
	assert.Same(t, phparray.New(), routeMatch.Parameters())
	assert.Nil(t, routeMatch.Parameter("foo"))
	assert.Same(t, phparray.New(), routeMatch.RawParameters())
	assert.Nil(t, routeMatch.RawParameter("foo"))

	// A routed request without parameter upcasting.
	route := routing.NewRoute("/test-route/{foo}")
	request.Attributes.Set(routing.RouteNameAttribute, "test_route")
	request.Attributes.Set(routing.RouteObjectAttribute, route)
	request.Attributes.Set("foo", "1")
	routeMatch = routing.RouteMatchFromRequest(request)
	assert.Same(t, "test_route", routeMatch.RouteName())
	assert.True(t, route == routeMatch.RouteObject())
	assert.Same(t, phparray.Of("foo", "1"), routeMatch.Parameters())
	assert.Same(t, phparray.New(), routeMatch.RawParameters())

	// A routed request with parameter upcasting.
	foo := &struct{ value int }{value: 1}
	request.Attributes.Set("foo", foo)
	request.Attributes.Set("_raw_variables", phparray.Of("foo", "1"))
	routeMatch = routing.RouteMatchFromRequest(request)
	assert.Same(t, phparray.Of("foo", foo), routeMatch.Parameters())
	assert.Same(t, phparray.Of("foo", "1"), routeMatch.RawParameters())
}

// RouteMatchTest_getRouteMatch ports:
//
//	protected static function getRouteMatch(string $name, Route $route, array $parameters, array $raw_parameters): RouteMatchInterface {
//	  return new RouteMatch($name, $route, $parameters, $raw_parameters);
//	}
func RouteMatchTest_getRouteMatch(name string, route *routing.Route, parameters, rawParameters *phparray.Array) routing.RouteMatchInterface {
	return routing.NewRouteMatch(name, route, parameters, rawParameters)
}

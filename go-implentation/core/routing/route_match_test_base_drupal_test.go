// Ported from Drupal 11.4.14 the base class RouteMatchTestBase (inherited by core/tests/Drupal/Tests/Core/Routing/CurrentRouteMatchTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RouteMatchTestBase_testGetRouteName ports:
//
//	#[DataProvider('routeMatchProvider')]
//	public function testGetRouteName(RouteMatchInterface $route_match, Route $route, array $parameters, array $expected_filtered_parameters): void {
//	  $this->assertSame('test_route', $route_match->getRouteName());
//	}
func RouteMatchTestBase_testGetRouteName(t *testing.T, a testkit.Args) {
	routeMatch, _, _, _ := routeMatchCase(t, a)
	assert.Same(t, "test_route", routeMatch.RouteName())
}

// RouteMatchTestBase_testGetRouteObject ports:
//
//	#[DataProvider('routeMatchProvider')]
//	public function testGetRouteObject(RouteMatchInterface $route_match, Route $route, array $parameters, array $expected_filtered_parameters): void {
//	  $this->assertSame($route, $route_match->getRouteObject());
//	}
func RouteMatchTestBase_testGetRouteObject(t *testing.T, a testkit.Args) {
	routeMatch, route, _, _ := routeMatchCase(t, a)
	assert.True(t, route == routeMatch.RouteObject(), "the route object is the same")
}

// RouteMatchTestBase_testGetParameter ports:
//
//	#[DataProvider('routeMatchProvider')]
//	public function testGetParameter(RouteMatchInterface $route_match, Route $route, array $parameters, array $expected_filtered_parameters): void {
//	  foreach ($expected_filtered_parameters as $name => $expected_value) {
//	    $this->assertSame($expected_value, $route_match->getParameter($name));
//	  }
//	  foreach (array_diff_key($parameters, $expected_filtered_parameters) as $name) {
//	    $this->assertNull($route_match->getParameter($name));
//	  }
//	}
func RouteMatchTestBase_testGetParameter(t *testing.T, a testkit.Args) {
	routeMatch, _, parameters, expected := routeMatchCase(t, a)
	for name, expectedValue := range expected.All() {
		assert.Same(t, expectedValue, routeMatch.Parameter(phparray.ScalarString(name)))
	}
	// adapt: PHP's foreach over array_diff_key() iterates the values ('value'), not the keys,
	// so it checks getParameter('value'); the port does the same.
	for k, v := range parameters.All() {
		if !expected.Has(k) {
			assert.Nil(t, routeMatch.Parameter(phparray.ScalarString(v)))
		}
	}
}

// RouteMatchTestBase_testGetParameters ports:
//
//	#[DataProvider('routeMatchProvider')]
//	public function testGetParameters(RouteMatchInterface $route_match, Route $route, array $parameters, array $expected_filtered_parameters): void {
//	  $this->assertSame($expected_filtered_parameters, $route_match->getParameters()->all());
//	}
func RouteMatchTestBase_testGetParameters(t *testing.T, a testkit.Args) {
	routeMatch, _, _, expected := routeMatchCase(t, a)
	assert.Same(t, expected, routeMatch.Parameters())
}

// RouteMatchTestBase_testGetRawParameter ports:
//
//	#[DataProvider('routeMatchProvider')]
//	public function testGetRawParameter(RouteMatchInterface $route_match, Route $route, array $parameters, array $expected_filtered_parameters): void {
//	  foreach ($expected_filtered_parameters as $name => $expected_value) {
//	    $this->assertSame($expected_value, $route_match->getRawParameter($name));
//	  }
//	  foreach (array_diff_key($parameters, $expected_filtered_parameters) as $name) {
//	    $this->assertNull($route_match->getRawParameter($name));
//	  }
//	}
func RouteMatchTestBase_testGetRawParameter(t *testing.T, a testkit.Args) {
	routeMatch, _, parameters, expected := routeMatchCase(t, a)
	for name, expectedValue := range expected.All() {
		assert.Same(t, expectedValue, routeMatch.RawParameter(phparray.ScalarString(name)))
	}
	// As in testGetParameter, PHP iterates the values of array_diff_key().
	for k, v := range parameters.All() {
		if !expected.Has(k) {
			assert.Nil(t, routeMatch.RawParameter(phparray.ScalarString(v)))
		}
	}
}

// RouteMatchTestBase_testGetRawParameters ports:
//
//	#[DataProvider('routeMatchProvider')]
//	public function testGetRawParameters(RouteMatchInterface $route_match, Route $route, array $parameters, array $expected_filtered_parameters): void {
//	  $this->assertSame($expected_filtered_parameters, $route_match->getRawParameters()->all());
//	}
func RouteMatchTestBase_testGetRawParameters(t *testing.T, a testkit.Args) {
	routeMatch, _, _, expected := routeMatchCase(t, a)
	assert.Same(t, expected, routeMatch.RawParameters())
}

// routeMatchCase builds a routeMatchProvider() data set: the route match (made by the concrete
// class's getRouteMatch()), the route, the parameters and the expected filtered parameters.
// The provider's two `new Route(…)` are one object in PHP ($route), so the route match is
// built here from the route argument.
func routeMatchCase(t *testing.T, a testkit.Args) (routing.RouteMatchInterface, *routing.Route, *phparray.Array, *phparray.Array) {
	route := newRoute(a.Get(1, nil).(testkit.New))
	parameters := testkit.ToArray(a.Get(2, nil))
	expected := testkit.ToArray(a.Get(3, nil))
	var routeMatch routing.RouteMatchInterface
	switch testkit.Class(t) {
	case "CurrentRouteMatchTest":
		routeMatch = CurrentRouteMatchTest_getRouteMatch("test_route", route, parameters, parameters)
	default:
		routeMatch = RouteMatchTest_getRouteMatch("test_route", route, parameters, parameters)
	}
	return routeMatch, route, parameters, expected
}

// newRoute builds a provider's `new Route($path, $defaults, $requirements, $options, $host,
// $schemes, $methods)`.
func newRoute(n testkit.New) *routing.Route {
	route := routing.NewRoute(n.Args.Str(0))
	route.AddDefaults(testkit.ToArray(n.Args.Get(1, nil)))
	route.AddRequirements(testkit.ToArray(n.Args.Get(2, nil)))
	route.AddOptions(testkit.ToArray(n.Args.Get(3, nil)))
	if n.Args.Has(4) {
		route.SetHost(n.Args.Str(4))
	}
	if n.Args.Has(5) {
		route.SetSchemes(n.Args.Strings(5)...)
	}
	if n.Args.Has(6) {
		route.SetMethods(n.Args.Strings(6)...)
	}
	return route
}

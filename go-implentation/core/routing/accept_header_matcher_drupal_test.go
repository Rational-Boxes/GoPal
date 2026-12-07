// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/AcceptHeaderMatcherTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AcceptHeaderMatcherTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->fixtures = new RoutingFixtures();
//	  $this->matcher = new AcceptHeaderMatcher();
//	}
func AcceptHeaderMatcherTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	ahmMatcher = acceptHeaderMatcher{}
}

// AcceptHeaderMatcherTest_testAcceptFiltering ports:
//
//	#[DataProvider('acceptFilterProvider')]
//	public function testAcceptFiltering($accept_header, $format, $included_route, $excluded_route): void {
//	  $collection = $this->fixtures->sampleRouteCollection();
//
//	  $request = Request::create('path/two', 'GET');
//	  $request->headers->set('Accept', $accept_header);
//	  $request->setRequestFormat($format);
//	  $routes = $this->matcher->filter($collection, $request);
//	  $this->assertCount(4, $routes, 'The correct number of routes was found.');
//	  $this->assertNotNull($routes->get($included_route), "Route $included_route was found when matching $accept_header.");
//	  $this->assertNull($routes->get($excluded_route), "Route $excluded_route was not found when matching $accept_header.");
//	  foreach ($routes as $name => $route) {
//	    $this->assertEquals($name, $included_route, "Route $included_route is the first one in the collection when matching $accept_header.");
//	    break;
//	  }
//	}
func AcceptHeaderMatcherTest_testAcceptFiltering(t *testing.T, a testkit.Args) {
	acceptHeader, format, includedRoute, excludedRoute := a.Str(0), a.Str(1), a.Str(2), a.Str(3)
	collection := sampleRouteCollection()

	request := mustCreateRequest(t, "path/two", "GET", nil)
	request.Headers.Set("Accept", acceptHeader)
	request.SetRequestFormat(format)
	routes, err := ahmMatcher.Filter(context.Background(), collection, request)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 4, routes.Count(), "The correct number of routes was found.")
	assert.True(t, routes.Get(includedRoute) != nil, "Route "+includedRoute+" was found when matching "+acceptHeader+".")
	assert.True(t, routes.Get(excludedRoute) == nil, "Route "+excludedRoute+" was not found when matching "+acceptHeader+".")
	for name := range routes.All() {
		assert.Equal(t, name, includedRoute, "Route "+includedRoute+" is the first one in the collection when matching "+acceptHeader+".")
		break
	}
}

// AcceptHeaderMatcherTest_testNoRouteFound ports:
//
//	public function testNoRouteFound(): void {
//	  // Remove the sample routes that would match any method.
//	  $routes = $this->fixtures->sampleRouteCollection();
//	  $routes->remove('route_a');
//	  $routes->remove('route_b');
//	  $routes->remove('route_c');
//	  $routes->remove('route_d');
//
//	  $request = Request::create('path/two', 'GET');
//	  $request->headers->set('Accept', 'application/json, text/xml;q=0.9');
//	  $request->setRequestFormat('json');
//	  $this->expectException(NotAcceptableHttpException::class);
//	  $this->expectExceptionMessage('No route found for the specified formats application/json text/xml');
//	  $this->matcher->filter($routes, $request);
//	}
func AcceptHeaderMatcherTest_testNoRouteFound(t *testing.T) {
	// Remove the sample routes that would match any method.
	routes := sampleRouteCollection()
	routes.Remove("route_a")
	routes.Remove("route_b")
	routes.Remove("route_c")
	routes.Remove("route_d")

	request := mustCreateRequest(t, "path/two", "GET", nil)
	request.Headers.Set("Accept", "application/json, text/xml;q=0.9")
	request.SetRequestFormat("json")
	_, err := ahmMatcher.Filter(context.Background(), routes, request)
	assert.ErrorIs(t, err, routing.ErrNotAcceptable)
	assert.ErrorContains(t, err, "No route found for the specified formats application/json text/xml")
}

// ahmMatcher is AcceptHeaderMatcherTest's $this->matcher.
var ahmMatcher acceptHeaderMatcher

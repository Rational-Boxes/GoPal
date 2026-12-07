// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/ContentTypeHeaderMatcherTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ContentTypeHeaderMatcherTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->fixtures = new RoutingFixtures();
//	  $this->matcher = new ContentTypeHeaderMatcher();
//	}
func ContentTypeHeaderMatcherTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	chmMatcher = routing.ContentTypeHeaderMatcher{}
}

// ContentTypeHeaderMatcherTest_testSafeRequestFilter ports:
//
//	#[DataProvider('providerTestSafeRequestFilter')]
//	public function testSafeRequestFilter($method): void {
//	  $collection = $this->fixtures->sampleRouteCollection();
//	  $collection->addCollection($this->fixtures->contentRouteCollection());
//
//	  $request = Request::create('path/two', $method);
//	  $routes = $this->matcher->filter($collection, $request);
//	  $this->assertCount(7, $routes, 'The correct number of routes was found.');
//	}
func ContentTypeHeaderMatcherTest_testSafeRequestFilter(t *testing.T, a testkit.Args) {
	collection := sampleRouteCollection()
	collection.AddCollection(contentRouteCollection())

	request := mustCreateRequest(t, "path/two", a.Str(0), nil)
	routes, err := chmMatcher.Filter(context.Background(), collection, request)
	if assert.NoError(t, err) {
		assert.Equal(t, 7, routes.Count(), "The correct number of routes was found.")
	}
}

// ContentTypeHeaderMatcherTest_testJsonRequest ports:
//
//	public function testJsonRequest(): void {
//	  $collection = $this->fixtures->sampleRouteCollection();
//	  $collection->addCollection($this->fixtures->contentRouteCollection());
//
//	  $request = Request::create('path/two', 'POST');
//	  $request->headers->set('Content-type', 'application/json');
//	  $routes = $this->matcher->filter($collection, $request);
//	  $this->assertCount(6, $routes, 'The correct number of routes was found.');
//	  $this->assertNotNull($routes->get('route_f'), 'The json route was found.');
//	  $this->assertNull($routes->get('route_g'), 'The xml route was not found.');
//	  foreach ($routes as $name => $route) {
//	    $this->assertEquals('route_f', $name, 'The json route is the first one in the collection.');
//	    break;
//	  }
//	}
func ContentTypeHeaderMatcherTest_testJsonRequest(t *testing.T) {
	collection := sampleRouteCollection()
	collection.AddCollection(contentRouteCollection())

	request := mustCreateRequest(t, "path/two", "POST", nil)
	request.Headers.Set("Content-type", "application/json")
	routes, err := chmMatcher.Filter(context.Background(), collection, request)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 6, routes.Count(), "The correct number of routes was found.")
	assert.True(t, routes.Get("route_f") != nil, "The json route was found.")
	assert.True(t, routes.Get("route_g") == nil, "The xml route was not found.")
	for name := range routes.All() {
		assert.Equal(t, "route_f", name, "The json route is the first one in the collection.")
		break
	}
}

// ContentTypeHeaderMatcherTest_testPostForm ports:
//
//	public function testPostForm(): void {
//	  $collection = $this->fixtures->sampleRouteCollection();
//	  $collection->addCollection($this->fixtures->contentRouteCollection());
//
//	  // Test that all XML and JSON restricted routes get filtered out on a POST
//	  // form submission.
//	  $request = Request::create('path/two', 'POST');
//	  $request->headers->set('Content-type', 'application/www-form-urlencoded');
//	  $routes = $this->matcher->filter($collection, $request);
//	  $this->assertCount(5, $routes, 'The correct number of routes was found.');
//	  $this->assertNull($routes->get('route_f'), 'The json route was found.');
//	  $this->assertNull($routes->get('route_g'), 'The xml route was not found.');
//	}
func ContentTypeHeaderMatcherTest_testPostForm(t *testing.T) {
	collection := sampleRouteCollection()
	collection.AddCollection(contentRouteCollection())

	// Test that all XML and JSON restricted routes get filtered out on a POST form
	// submission.
	request := mustCreateRequest(t, "path/two", "POST", nil)
	request.Headers.Set("Content-type", "application/www-form-urlencoded")
	routes, err := chmMatcher.Filter(context.Background(), collection, request)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 5, routes.Count(), "The correct number of routes was found.")
	assert.True(t, routes.Get("route_f") == nil, "The json route was found.")
	assert.True(t, routes.Get("route_g") == nil, "The xml route was not found.")
}

// ContentTypeHeaderMatcherTest_testNoRouteFound ports:
//
//	public function testNoRouteFound(): void {
//	  $matcher = new ContentTypeHeaderMatcher();
//
//	  $routes = $this->fixtures->contentRouteCollection();
//	  $request = Request::create('path/two', 'POST');
//	  $request->headers->set('Content-type', 'text/html');
//	  $this->expectException(UnsupportedMediaTypeHttpException::class);
//	  $this->expectExceptionMessage('No route found that matches "Content-Type: text/html"');
//	  $matcher->filter($routes, $request);
//	}
func ContentTypeHeaderMatcherTest_testNoRouteFound(t *testing.T) {
	matcher := routing.ContentTypeHeaderMatcher{}

	routes := contentRouteCollection()
	request := mustCreateRequest(t, "path/two", "POST", nil)
	request.Headers.Set("Content-type", "text/html")
	_, err := matcher.Filter(context.Background(), routes, request)
	assert.ErrorIs(t, err, routing.ErrUnsupportedMediaType)
	assert.ErrorContains(t, err, `No route found that matches "Content-Type: text/html"`)
}

// ContentTypeHeaderMatcherTest_testContentTypeRequestHeaderMissing ports:
//
//	public function testContentTypeRequestHeaderMissing(): void {
//	  $matcher = new ContentTypeHeaderMatcher();
//
//	  $routes = $this->fixtures->contentRouteCollection();
//	  $request = Request::create('path/two', 'POST');
//	  // Delete all request headers that Request::create() sets by default.
//	  $request->headers = new HeaderBag();
//	  $this->expectException(UnsupportedMediaTypeHttpException::class);
//	  $this->expectExceptionMessage('No "Content-Type" request header specified');
//	  $matcher->filter($routes, $request);
//	}
func ContentTypeHeaderMatcherTest_testContentTypeRequestHeaderMissing(t *testing.T) {
	matcher := routing.ContentTypeHeaderMatcher{}

	routes := contentRouteCollection()
	request := mustCreateRequest(t, "path/two", "POST", nil)
	// Delete all request headers that Request::create() sets by default.
	request.Headers = http.Header{}
	_, err := matcher.Filter(context.Background(), routes, request)
	assert.ErrorIs(t, err, routing.ErrUnsupportedMediaType)
	assert.ErrorContains(t, err, `No "Content-Type" request header specified`)
}

// chmMatcher is ContentTypeHeaderMatcherTest's $this->matcher.
var chmMatcher routing.ContentTypeHeaderMatcher

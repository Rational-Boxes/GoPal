// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/MethodFilterTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// MethodFilterTest_testWithAllowedMethod ports:
//
//	public function testWithAllowedMethod(): void {
//	  $request = Request::create('/test', 'GET');
//	  $collection = new RouteCollection();
//	  $collection->add('test_route.get', new Route('/test', [], [], [], '', [], ['GET']));
//	  $collection_before = clone $collection;
//
//	  $method_filter = new MethodFilter();
//	  $result_collection = $method_filter->filter($collection, $request);
//
//	  $this->assertEquals($collection_before, $result_collection);
//	}
func MethodFilterTest_testWithAllowedMethod(t *testing.T) {
	request := mustCreateRequest(t, "/test", "GET", nil)
	collection := routing.NewRouteCollection()
	collection.Add("test_route.get", routing.NewRoute("/test").SetMethods("GET"))
	collectionBefore := collection.Clone()

	resultCollection, err := routing.MethodFilter{}.Filter(context.Background(), collection, request)

	assert.NoError(t, err)
	assert.True(t, collectionBefore.Equal(resultCollection))
}

// MethodFilterTest_testWithAllowedMethodAndMultipleMatchingRoutes ports:
//
//	public function testWithAllowedMethodAndMultipleMatchingRoutes(): void {
//	  $request = Request::create('/test', 'GET');
//	  $collection = new RouteCollection();
//	  $collection->add('test_route.get', new Route('/test', [], [], [], '', [], ['GET']));
//	  $collection->add('test_route2.get', new Route('/test', [], [], [], '', [], ['GET']));
//	  $collection->add('test_route3.get', new Route('/test', [], [], [], '', [], ['GET']));
//
//	  $collection_before = clone $collection;
//
//	  $method_filter = new MethodFilter();
//	  $result_collection = $method_filter->filter($collection, $request);
//
//	  $this->assertEquals($collection_before, $result_collection);
//	}
func MethodFilterTest_testWithAllowedMethodAndMultipleMatchingRoutes(t *testing.T) {
	request := mustCreateRequest(t, "/test", "GET", nil)
	collection := routing.NewRouteCollection()
	collection.Add("test_route.get", routing.NewRoute("/test").SetMethods("GET"))
	collection.Add("test_route2.get", routing.NewRoute("/test").SetMethods("GET"))
	collection.Add("test_route3.get", routing.NewRoute("/test").SetMethods("GET"))

	collectionBefore := collection.Clone()

	resultCollection, err := routing.MethodFilter{}.Filter(context.Background(), collection, request)

	assert.NoError(t, err)
	assert.True(t, collectionBefore.Equal(resultCollection))
}

// MethodFilterTest_testMethodNotAllowedException ports:
//
//	public function testMethodNotAllowedException(): void {
//	  $request = Request::create('/test', 'PATCH');
//	  $collection = new RouteCollection();
//	  $collection->add('test_route.get', new Route('/test', [], [], [], '', [], ['GET']));
//
//	  $this->expectException(MethodNotAllowedException::class);
//
//	  $method_filter = new MethodFilter();
//	  $method_filter->filter($collection, $request);
//	}
func MethodFilterTest_testMethodNotAllowedException(t *testing.T) {
	request := mustCreateRequest(t, "/test", "PATCH", nil)
	collection := routing.NewRouteCollection()
	collection.Add("test_route.get", routing.NewRoute("/test").SetMethods("GET"))

	_, err := routing.MethodFilter{}.Filter(context.Background(), collection, request)
	var notAllowed *routing.MethodNotAllowedError
	assert.True(t, errors.As(err, &notAllowed), "MethodNotAllowedException")
}

// MethodFilterTest_testMethodNotAllowedExceptionWithMultipleRoutes ports:
//
//	public function testMethodNotAllowedExceptionWithMultipleRoutes(): void {
//	  $request = Request::create('/test', 'PATCH');
//	  $collection = new RouteCollection();
//	  $collection->add('test_route.get', new Route('/test', [], [], [], '', [], ['GET']));
//	  $collection->add('test_route2.get', new Route('/test', [], [], [], '', [], ['GET']));
//	  $collection->add('test_route3.get', new Route('/test', [], [], [], '', [], ['GET']));
//
//	  $this->expectException(MethodNotAllowedException::class);
//
//	  $method_filter = new MethodFilter();
//	  $method_filter->filter($collection, $request);
//	}
func MethodFilterTest_testMethodNotAllowedExceptionWithMultipleRoutes(t *testing.T) {
	request := mustCreateRequest(t, "/test", "PATCH", nil)
	collection := routing.NewRouteCollection()
	collection.Add("test_route.get", routing.NewRoute("/test").SetMethods("GET"))
	collection.Add("test_route2.get", routing.NewRoute("/test").SetMethods("GET"))
	collection.Add("test_route3.get", routing.NewRoute("/test").SetMethods("GET"))

	_, err := routing.MethodFilter{}.Filter(context.Background(), collection, request)
	var notAllowed *routing.MethodNotAllowedError
	assert.True(t, errors.As(err, &notAllowed), "MethodNotAllowedException")
}

// MethodFilterTest_testFilteredMethods ports:
//
//	public function testFilteredMethods(): void {
//	  $request = Request::create('/test', 'PATCH');
//	  $collection = new RouteCollection();
//	  $collection->add('test_route.get', new Route('/test', [], [], [], '', [], ['GET']));
//	  $collection->add('test_route2.get', new Route('/test', [], [], [], '', [], ['PATCH']));
//	  $collection->add('test_route3.get', new Route('/test', [], [], [], '', [], ['POST']));
//
//	  $expected_collection = new RouteCollection();
//	  $expected_collection->add('test_route2.get', new Route('/test', [], [], [], '', [], ['PATCH']));
//
//	  $method_filter = new MethodFilter();
//	  $result_collection = $method_filter->filter($collection, $request);
//
//	  $this->assertEquals($expected_collection, $result_collection);
//	}
func MethodFilterTest_testFilteredMethods(t *testing.T) {
	request := mustCreateRequest(t, "/test", "PATCH", nil)
	collection := routing.NewRouteCollection()
	collection.Add("test_route.get", routing.NewRoute("/test").SetMethods("GET"))
	collection.Add("test_route2.get", routing.NewRoute("/test").SetMethods("PATCH"))
	collection.Add("test_route3.get", routing.NewRoute("/test").SetMethods("POST"))

	expectedCollection := routing.NewRouteCollection()
	expectedCollection.Add("test_route2.get", routing.NewRoute("/test").SetMethods("PATCH"))

	resultCollection, err := routing.MethodFilter{}.Filter(context.Background(), collection, request)

	assert.NoError(t, err)
	assert.True(t, expectedCollection.Equal(resultCollection))
}

// MethodFilterTest_testCollectionOrder ports:
//
//	public function testCollectionOrder(): void {
//	  $request = Request::create('/test', 'GET');
//
//	  $collection = new RouteCollection();
//	  $collection->add('entity.taxonomy_term.canonical', new Route('/test'));
//	  $collection->add('views.view.taxonomy_term_page', new Route('/test', [], [], [], '', [], ['GET', 'POST']));
//
//	  $method_filter = new MethodFilter();
//	  $result_collection = $method_filter->filter($collection, $request);
//
//	  $this->assertEquals(['entity.taxonomy_term.canonical', 'views.view.taxonomy_term_page'], array_keys($result_collection->all()));
//	}
func MethodFilterTest_testCollectionOrder(t *testing.T) {
	request := mustCreateRequest(t, "/test", "GET", nil)

	collection := routing.NewRouteCollection()
	collection.Add("entity.taxonomy_term.canonical", routing.NewRoute("/test"))
	collection.Add("views.view.taxonomy_term_page", routing.NewRoute("/test").SetMethods("GET", "POST"))

	resultCollection, err := routing.MethodFilter{}.Filter(context.Background(), collection, request)

	if assert.NoError(t, err) {
		assert.Equal(t, []string{"entity.taxonomy_term.canonical", "views.view.taxonomy_term_page"}, resultCollection.Names())
	}
}

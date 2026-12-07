// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/RouterTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RouterTest_testMatchesWithDifferentFitOrder ports:
//
//	public function testMatchesWithDifferentFitOrder(): void {
//	  $route_provider = $this->prophesize(RouteProviderInterface::class);
//
//	  $route_collection = new RouteCollection();
//
//	  $route = new Route('/user/{user}');
//	  $route->setOption('compiler_class', RouteCompiler::class);
//	  $route_collection->add('user_view', $route);
//
//	  $route = new Route('/user/login');
//	  $route->setOption('compiler_class', RouteCompiler::class);
//	  $route_collection->add('user_login', $route);
//
//	  $route_provider->getRouteCollectionForRequest(Argument::any())
//	    ->willReturn($route_collection);
//
//	  $current_path_stack = $this->prophesize(CurrentPathStack::class);
//	  $router = new Router($route_provider->reveal(), $current_path_stack->reveal());
//
//	  $request_context = $this->createMock(RequestContext::class);
//	  $request_context->expects($this->any())
//	    ->method('getScheme')
//	    ->willReturn('http');
//	  $router->setContext($request_context);
//
//	  $current_path_stack->getPath(Argument::any())->willReturn('/user/1');
//	  $result = $router->match('/user/1');
//
//	  $this->assertEquals('user_view', $result['_route']);
//
//	  $current_path_stack->getPath(Argument::any())->willReturn('/user/login');
//	  $result = $router->match('/user/login');
//
//	  $this->assertEquals('user_login', $result['_route']);
//
//	  $this->expectException(ResourceNotFoundException::class);
//	  $router->match('/user/login ');
//	}
func RouterTest_testMatchesWithDifferentFitOrder(t *testing.T) {
	routeCollection := routing.NewRouteCollection()

	route := routing.NewRoute("/user/{user}")
	route.SetOption("compiler_class", routing.RouteCompilerClass)
	routeCollection.Add("user_view", route)

	route = routing.NewRoute("/user/login")
	route.SetOption("compiler_class", routing.RouteCompilerClass)
	routeCollection.Add("user_login", route)

	routeProvider := &fakeRouteProvider{collection: routeCollection}

	currentPathStack := &fakeCurrentPath{}
	router := routing.NewCoreRouter(routeProvider, currentPathStack)

	// adapt: the mocked RequestContext only answers getScheme().
	router.SetContext(&routing.RequestContext{Scheme: "http"})

	ctx := context.Background()
	currentPathStack.path = "/user/1"
	result, err := router.Match(ctx, "/user/1")
	if assert.NoError(t, err) {
		assert.Equal(t, "user_view", phparray.ScalarString(result.Value("_route")))
	}

	currentPathStack.path = "/user/login"
	result, err = router.Match(ctx, "/user/login")
	if assert.NoError(t, err) {
		assert.Equal(t, "user_login", phparray.ScalarString(result.Value("_route")))
	}

	_, err = router.Match(ctx, "/user/login ")
	assert.ErrorIs(t, err, routing.ErrNotFound)
}

// fakeRouteProvider is the prophesized RouteProviderInterface: every request gets collection.
type fakeRouteProvider struct {
	collection *routing.RouteCollection
	routes     map[string]*routing.Route
	// byNamesCalls counts getRoutesByNames() calls.
	byNamesCalls int
}

func (p *fakeRouteProvider) RouteCollectionForRequest(context.Context, *routing.Request) (*routing.RouteCollection, error) {
	return p.collection, nil
}

func (p *fakeRouteProvider) RouteByName(name string) (*routing.Route, error) {
	if r, ok := p.routes[name]; ok {
		return r, nil
	}
	return nil, routing.ErrRouteNotFound
}

func (p *fakeRouteProvider) RoutesByNames(names []string) *routing.RouteCollection {
	p.byNamesCalls++
	return p.collection
}

// fakeCurrentPath is the prophesized CurrentPathStack: getPath() returns path.
type fakeCurrentPath struct{ path string }

func (c *fakeCurrentPath) Path(*routing.Request) string { return c.path }

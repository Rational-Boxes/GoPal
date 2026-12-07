// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/RouterUnsupportedTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RouterUnsupportedTest_testGenerateUnsupported ports:
//
//	public function testGenerateUnsupported(): void {
//	  $this->expectException(\BadMethodCallException::class);
//	  $route_provider = $this->prophesize(RouteProviderInterface::class);
//	  $current_path_stack = $this->prophesize(CurrentPathStack::class);
//	  $route_name = 'test.route';
//	  $router = new Router($route_provider->reveal(), $current_path_stack->reveal());
//	  $router->generate($route_name);
//	}
func RouterUnsupportedTest_testGenerateUnsupported(t *testing.T) {
	routeProvider := &fakeRouteProvider{}
	currentPathStack := &fakeCurrentPath{}
	routeName := "test.route"
	router := routing.NewCoreRouter(routeProvider, currentPathStack)
	_, err := router.Generate(routeName)
	assert.ErrorIs(t, err, routing.ErrBadMethodCall)
}

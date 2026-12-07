// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/PathChangedHelperTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PathChangedHelperTest_testPathChangedHelperException ports:
//
//	public function testPathChangedHelperException(): void {
//	  $route_match = $this->prophesize(RouteMatchInterface::class);
//	  $route_match->getRouteName()->willReturn('path.changed.not-bc');
//
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage('Drupal\Core\Routing\PathChangedHelper expects a route name that ends with ".bc".');
//	  new PathChangedHelper($route_match->reveal(), new Request());
//	}
func PathChangedHelperTest_testPathChangedHelperException(t *testing.T) {
	routeMatch := routing.NewRouteMatch("path.changed.not-bc", routing.NewRoute("/"), nil, nil)

	_, err := routing.NewPathChangedHelper(routeMatch, routing.NewRequest())
	assert.ErrorIs(t, err, routing.ErrInvalidArgument)
	assert.ErrorContains(t, err, `Drupal\Core\Routing\PathChangedHelper expects a route name that ends with ".bc".`)
}

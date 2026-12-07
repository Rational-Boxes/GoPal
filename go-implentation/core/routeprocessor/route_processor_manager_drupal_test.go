// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/RouteProcessor/RouteProcessorManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routeprocessor_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routeprocessor"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RouteProcessorManagerTest_testRouteProcessorManager ports:
//
//	public function testRouteProcessorManager(): void {
//	  $route = new Route('');
//	  $parameters = ['test' => 'test'];
//	  $route_name = 'test_name';
//
//	  $processorManager = new RouteProcessorManager([
//	    $this->getMockProcessor($route_name, $route, $parameters),
//	    $this->getMockProcessor($route_name, $route, $parameters),
//	    $this->getMockProcessor($route_name, $route, $parameters),
//	  ]);
//
//	  $bubbleable_metadata = new BubbleableMetadata();
//	  $processorManager->processOutbound($route_name, $route, $parameters, $bubbleable_metadata);
//	  // Default cacheability is: permanently cacheable, no cache tags/contexts.
//	  $this->assertEquals((new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT), $bubbleable_metadata);
//	}
func RouteProcessorManagerTest_testRouteProcessorManager(t *testing.T) {
	route := routing.NewRoute("")
	parameters := phparray.Of("test", "test")
	routeName := "test_name"

	processorManager := routeprocessor.NewRouteProcessorManager(
		rpmMockProcessor(t, routeName, route, parameters),
		rpmMockProcessor(t, routeName, route, parameters),
		rpmMockProcessor(t, routeName, route, parameters),
	)

	bubbleableMetadata := render.NewBubbleableMetadata()
	processorManager.ProcessOutbound(context.Background(), routeName, route, parameters, bubbleableMetadata)
	// Default cacheability is: permanently cacheable, no cache tags/contexts.
	want := render.NewBubbleableMetadata()
	want.SetCacheMaxAge(cache.Permanent)
	assert.Equal(t, want, bubbleableMetadata)
}

// rpmProcessor is the mocked OutboundRouteProcessorInterface of getMockProcessor(): it must
// be called once, with the route name, route and parameters given.
type rpmProcessor struct {
	t          *testing.T
	routeName  string
	route      *routing.Route
	parameters *phparray.Array
	calls      int
}

func (p *rpmProcessor) ProcessOutbound(_ context.Context, routeName string, route *routing.Route, parameters *phparray.Array, _ *render.BubbleableMetadata) {
	p.calls++
	if routeName != p.routeName || route != p.route || !p.parameters.Equal(parameters) {
		p.t.Errorf("processOutbound(%q, %v, %v) was not called with the expected arguments", routeName, route, parameters)
	}
}

// rpmMockProcessor ports:
//
//	protected function getMockProcessor($route_name, $route, $parameters) {
//	  $processor = $this->createMock('Drupal\Core\RouteProcessor\OutboundRouteProcessorInterface');
//	  $processor->expects($this->once())
//	    ->method('processOutbound')
//	    ->with($route_name, $route, $parameters);
//
//	  return $processor;
//	}
func rpmMockProcessor(t *testing.T, routeName string, route *routing.Route, parameters *phparray.Array) routing.OutboundRouteProcessor {
	p := &rpmProcessor{t: t, routeName: routeName, route: route, parameters: parameters.Copy()}
	t.Cleanup(func() {
		if p.calls != 1 {
			t.Errorf("processOutbound() was called %d times, expected once", p.calls)
		}
	})
	return p
}

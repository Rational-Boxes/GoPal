package routeprocessor

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// RouteProcessorManager is Drupal\Core\RouteProcessor\RouteProcessorManager: the outbound
// route processors, run in order (the container sorts them by priority).
type RouteProcessorManager struct {
	Outbound []routing.OutboundRouteProcessor
}

var _ routing.OutboundRouteProcessor = (*RouteProcessorManager)(nil)

// NewRouteProcessorManager is new RouteProcessorManager($outbound_processors).
func NewRouteProcessorManager(outbound ...routing.OutboundRouteProcessor) *RouteProcessorManager {
	return &RouteProcessorManager{Outbound: outbound}
}

// ProcessOutbound is processOutbound(): every processor may change parameters.
func (m *RouteProcessorManager) ProcessOutbound(ctx context.Context, routeName string, route *routing.Route, parameters *phparray.Array, bubbleableMetadata *render.BubbleableMetadata) {
	for _, p := range m.Outbound {
		p.ProcessOutbound(ctx, routeName, route, parameters, bubbleableMetadata)
	}
}

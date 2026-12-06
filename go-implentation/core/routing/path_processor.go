package routing

import (
	"context"
	"net/http"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// OutboundPathProcessor is Drupal\Core\PathProcessor\OutboundPathProcessorInterface. options
// is PHP's &$options: a processor may change it. request is the current request, or nil.
type OutboundPathProcessor interface {
	ProcessOutbound(ctx context.Context, path string, options *phparray.Array, request *http.Request, bubbleableMetadata *render.BubbleableMetadata) string
}

// PathProcessorManager is Drupal\Core\PathProcessor\PathProcessorManager's outbound half:
// the processors in order (the service container sorts them by priority).
type PathProcessorManager struct {
	Outbound []OutboundPathProcessor
}

var _ OutboundPathProcessor = (*PathProcessorManager)(nil)

// ProcessOutbound is processOutbound(): each processor's result is the next one's path.
func (m *PathProcessorManager) ProcessOutbound(ctx context.Context, path string, options *phparray.Array, request *http.Request, bubbleableMetadata *render.BubbleableMetadata) string {
	for _, p := range m.Outbound {
		path = p.ProcessOutbound(ctx, path, options, request, bubbleableMetadata)
	}
	return path
}

// OutboundRouteProcessor is Drupal\Core\RouteProcessor\OutboundRouteProcessorInterface.
// parameters is PHP's &$parameters: a processor may change it.
type OutboundRouteProcessor interface {
	ProcessOutbound(ctx context.Context, routeName string, route *Route, parameters *phparray.Array, bubbleableMetadata *render.BubbleableMetadata)
}

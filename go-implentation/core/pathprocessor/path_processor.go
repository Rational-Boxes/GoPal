package pathprocessor

import (
	"context"
	"net/http"
	"net/url"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// InboundPathProcessor is Drupal\Core\PathProcessor\InboundPathProcessorInterface: it turns
// the requested path into the system path.
type InboundPathProcessor interface {
	ProcessInbound(ctx context.Context, path string, request *routing.Request) (string, error)
}

// ErrNotFoundHTTP is NotFoundHttpException; match it with errors.Is.
var ErrNotFoundHTTP = &routing.HTTPException{Status: http.StatusNotFound}

// PathProcessorManager is Drupal\Core\PathProcessor\PathProcessorManager: the inbound and
// the outbound processors, each run in order (the container sorts them by priority).
// (core/routing's PathProcessorManager is its outbound half alone.)
type PathProcessorManager struct {
	Inbound  []InboundPathProcessor
	Outbound []routing.OutboundPathProcessor
}

var (
	_ InboundPathProcessor          = (*PathProcessorManager)(nil)
	_ routing.OutboundPathProcessor = (*PathProcessorManager)(nil)
)

// NewPathProcessorManager is new PathProcessorManager($inbound, $outbound).
func NewPathProcessorManager(inbound []InboundPathProcessor, outbound []routing.OutboundPathProcessor) *PathProcessorManager {
	return &PathProcessorManager{Inbound: inbound, Outbound: outbound}
}

// ProcessInbound is processInbound(): each processor's result is the next one's path.
func (m *PathProcessorManager) ProcessInbound(ctx context.Context, path string, request *routing.Request) (string, error) {
	for _, p := range m.Inbound {
		var err error
		if path, err = p.ProcessInbound(ctx, path, request); err != nil {
			return "", err
		}
	}
	return path, nil
}

// ProcessOutbound is processOutbound().
func (m *PathProcessorManager) ProcessOutbound(ctx context.Context, path string, options *phparray.Array, request *http.Request, bubbleableMetadata *render.BubbleableMetadata) string {
	for _, p := range m.Outbound {
		path = p.ProcessOutbound(ctx, path, options, request, bubbleableMetadata)
	}
	return path
}

// PathProcessorDecode is Drupal\Core\PathProcessor\PathProcessorDecode: the path
// urldecode()d.
type PathProcessorDecode struct{}

// ProcessInbound is processInbound().
func (PathProcessorDecode) ProcessInbound(_ context.Context, path string, _ *routing.Request) (string, error) {
	return phpURLDecode(path), nil
}

// phpURLDecode is urldecode(): "+" is a space and invalid escapes stay as they are.
func phpURLDecode(s string) string {
	if d, err := url.QueryUnescape(s); err == nil {
		return d
	}
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '+':
			b = append(b, ' ')
		case c == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]):
			b = append(b, unhex(s[i+1])<<4|unhex(s[i+2]))
			i += 2
		default:
			b = append(b, c)
		}
	}
	return string(b)
}

func isHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func unhex(c byte) byte {
	switch {
	case c >= 'a':
		return c - 'a' + 10
	case c >= 'A':
		return c - 'A' + 10
	}
	return c - '0'
}

// ConfigFactory is the part of ConfigFactoryInterface PathProcessorFront uses;
// *config.Factory is one.
type ConfigFactory interface {
	Get(ctx context.Context, name string) (*config.Config, error)
}

// PathProcessorFront is Drupal\Core\PathProcessor\PathProcessorFront: "/" becomes the front
// page path (system.site:page.front), whose query is merged into the request's.
type PathProcessorFront struct {
	config ConfigFactory
}

var _ InboundPathProcessor = (*PathProcessorFront)(nil)

// NewPathProcessorFront is new PathProcessorFront($config).
func NewPathProcessorFront(config ConfigFactory) *PathProcessorFront {
	return &PathProcessorFront{config: config}
}

// ProcessInbound is processInbound(): ErrNotFoundHTTP when the front page is not configured.
func (p *PathProcessorFront) ProcessInbound(ctx context.Context, path string, request *routing.Request) (string, error) {
	if path != "/" {
		return path, nil
	}
	site, err := p.config.Get(ctx, "system.site")
	if err != nil {
		return "", err
	}
	front := site.Get("page.front")
	if !phparray.ToBool(front) {
		// We have to return a valid path but / does not have a route and config might be
		// broken so stop execution.
		return "", &routing.HTTPException{Status: http.StatusNotFound}
	}
	components, _ := utility.ParseURLPHP(phparray.ScalarString(front))
	// Remove query string and fragment.
	path = components.Path
	// Merge query parameters from front page configuration value with URL query, so that
	// actual URL takes precedence.
	if components.Query != "" && components.Query != "0" {
		parameters := utility.ParseStr(components.Query)
		for k, v := range request.Query.All() {
			parameters.Set(k, v)
		}
		request.Query = parameters
	}
	return path, nil
}

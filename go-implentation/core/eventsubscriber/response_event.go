package eventsubscriber

import (
	"context"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// ResponseEvent is Symfony's ResponseEvent (KernelEvents::RESPONSE): the request, whether it
// is the main request, and the response, which a listener may replace.
type ResponseEvent struct {
	request  *routing.Request
	main     bool
	response httpfoundation.ResponseInterface
	stopped  bool
}

// NewResponseEvent is new ResponseEvent($kernel, $request, $request_type, $response), with
// HttpKernelInterface::MAIN_REQUEST when main is true.
func NewResponseEvent(request *routing.Request, main bool, response httpfoundation.ResponseInterface) *ResponseEvent {
	return &ResponseEvent{request: request, main: main, response: response}
}

// Request is getRequest().
func (e *ResponseEvent) Request() *routing.Request { return e.request }

// IsMainRequest is isMainRequest().
func (e *ResponseEvent) IsMainRequest() bool { return e.main }

// Response is getResponse().
func (e *ResponseEvent) Response() httpfoundation.ResponseInterface { return e.response }

// SetResponse is setResponse().
func (e *ResponseEvent) SetResponse(response httpfoundation.ResponseInterface) { e.response = response }

// StopPropagation is stopPropagation().
func (e *ResponseEvent) StopPropagation() { e.stopped = true }

// IsPropagationStopped is isPropagationStopped().
func (e *ResponseEvent) IsPropagationStopped() bool { return e.stopped }

// ResponseListener is a kernel.response listener with its priority.
type ResponseListener struct {
	// Name identifies the listener (its service and method, for debugging).
	Name     string
	Priority int
	Listener func(ctx context.Context, event *ResponseEvent) error
}

// DispatchResponse is EventDispatcher::dispatch() of a kernel.response event: the listeners
// by priority, highest first (in registration order for equal priorities). A listener's
// error stops the dispatch.
func DispatchResponse(ctx context.Context, listeners []ResponseListener, event *ResponseEvent) error {
	sorted := append([]ResponseListener(nil), listeners...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Priority > sorted[j].Priority })
	for _, l := range sorted {
		if event.IsPropagationStopped() {
			break
		}
		if err := l.Listener(ctx, event); err != nil {
			return err
		}
	}
	return nil
}

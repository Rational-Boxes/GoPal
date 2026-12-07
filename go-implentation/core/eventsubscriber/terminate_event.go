package eventsubscriber

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// TerminateEvent is Symfony's TerminateEvent (KernelEvents::TERMINATE): dispatched once the
// response has been sent, with the request and the response.
//
// adapt: PHP listeners test PHP_SAPI for the command line; the event says whether it comes
// from the command line (CLI). RequestTime is the request's REQUEST_TIME
// (datetime.time->getRequestTime()).
type TerminateEvent struct {
	request     *routing.Request
	response    httpfoundation.ResponseInterface
	RequestTime int64
	CLI         bool
}

// NewTerminateEvent is new TerminateEvent($kernel, $request, $response).
func NewTerminateEvent(request *routing.Request, response httpfoundation.ResponseInterface, requestTime int64, cli bool) *TerminateEvent {
	return &TerminateEvent{request: request, response: response, RequestTime: requestTime, CLI: cli}
}

// Request is getRequest().
func (e *TerminateEvent) Request() *routing.Request { return e.request }

// Response is getResponse().
func (e *TerminateEvent) Response() httpfoundation.ResponseInterface { return e.response }

// KernelTerminate is KernelEvents::TERMINATE, which sdk modules subscribe to with
// sdk.Subscribe.
var KernelTerminate = sdk.DefineEvent[*TerminateEvent]("kernel.terminate")

// DispatchTerminate runs the kernel.terminate listeners in order. Like Symfony's dispatcher
// it stops at the first error.
func DispatchTerminate(ctx context.Context, listeners []sdk.Subscriber[*TerminateEvent], event *TerminateEvent) error {
	for _, l := range listeners {
		if err := l.Fn(ctx, event); err != nil {
			return err
		}
	}
	return nil
}

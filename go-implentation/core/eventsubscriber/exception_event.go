package eventsubscriber

import (
	"context"
	"errors"
	"net/http"
	"sort"
	"strconv"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// ExceptionEvent is Symfony's ExceptionEvent (KernelEvents::EXCEPTION): the request, the
// throwable being handled and the response a subscriber sets. Setting a response stops the
// propagation, as in Symfony.
type ExceptionEvent struct {
	request   *routing.Request
	throwable error
	response  any
	stopped   bool
}

// NewExceptionEvent is new ExceptionEvent($kernel, $request, $request_type, $throwable).
func NewExceptionEvent(request *routing.Request, throwable error) *ExceptionEvent {
	return &ExceptionEvent{request: request, throwable: throwable}
}

// Request is getRequest().
func (e *ExceptionEvent) Request() *routing.Request { return e.request }

// Throwable is getThrowable().
func (e *ExceptionEvent) Throwable() error { return e.throwable }

// SetThrowable is setThrowable(): later subscribers see the new throwable.
func (e *ExceptionEvent) SetThrowable(err error) { e.throwable = err }

// Response is getResponse(): nil until a subscriber sets one.
func (e *ExceptionEvent) Response() any { return e.response }

// SetResponse is setResponse(): it also stops the propagation.
func (e *ExceptionEvent) SetResponse(response any) {
	e.response = response
	e.stopped = true
}

// IsPropagationStopped is isPropagationStopped().
func (e *ExceptionEvent) IsPropagationStopped() bool { return e.stopped }

// RedirectResponse is Symfony's RedirectResponse: a redirect to TargetURL (302 unless set).
type RedirectResponse struct {
	TargetURL string
	Status    int
}

// NewRedirectResponse is new RedirectResponse($url).
func NewRedirectResponse(url string) *RedirectResponse {
	return &RedirectResponse{TargetURL: url, Status: http.StatusFound}
}

// URLGenerator is what Url::fromRoute()->toString() needs: the URL of a route.
type URLGenerator interface {
	GenerateFromRoute(ctx context.Context, name string, parameters, options *phparray.Array) (string, error)
}

// ExceptionListener is a kernel.exception listener with its priority.
type ExceptionListener struct {
	// Name identifies the listener (its service and method, for debugging).
	Name     string
	Priority int
	Listener func(ctx context.Context, event *ExceptionEvent) error
}

// DispatchException is EventDispatcher::dispatch() of a kernel.exception event: the
// listeners by priority, highest first (in registration order for equal priorities), until
// one sets a response. A listener's error stops the dispatch.
func DispatchException(ctx context.Context, listeners []ExceptionListener, event *ExceptionEvent) error {
	sorted := append([]ExceptionListener(nil), listeners...)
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

// HTTPStatus is the status code of an HttpExceptionInterface; ok is false for other errors.
func HTTPStatus(err error) (int, bool) {
	var h sdk.HTTPError
	if errors.As(err, &h) {
		return h.StatusCode(), true
	}
	return 0, false
}

// wrapperFormat is MainContentViewSubscriber::WRAPPER_FORMAT.
const wrapperFormat = "_wrapper_format"

// HTTPExceptionHandlers are the on<code> and on<digit>xx methods of an
// HttpExceptionSubscriberBase subclass, by name ("on403", "on4xx").
type HTTPExceptionHandlers map[string]func(ctx context.Context, event *ExceptionEvent) error

// HTTPExceptionSubscriber is HttpExceptionSubscriberBase: a subscriber with handled formats
// and per-status handlers.
type HTTPExceptionSubscriber struct {
	// HandledFormats is getHandledFormats(); empty handles every format.
	HandledFormats []string
	// Priority is getPriority() (0 by default).
	Priority int
	// Handlers are the subclass's on<code> methods.
	Handlers HTTPExceptionHandlers
}

// OnException is onException().
func (s HTTPExceptionSubscriber) OnException(ctx context.Context, event *ExceptionEvent) error {
	exception := event.Throwable()
	// Make the exception available for example when rendering a block.
	request := event.Request()
	request.Attributes.Set("exception", exception)
	format := request.GetRequestFormat("html")
	if v, ok := request.Query.Get(wrapperFormat); ok && v != nil {
		format = phparray.ScalarString(v)
	}
	status, ok := HTTPStatus(exception)
	if !ok || !(len(s.HandledFormats) == 0 || contains(s.HandledFormats, format)) {
		return nil
	}
	code := strconv.Itoa(status)
	// Keep just the leading number of the status code to produce either a 400 or a 500
	// method callback.
	if h, ok := s.Handlers["on"+code]; ok {
		return h(ctx, event)
	}
	if h, ok := s.Handlers["on"+code[:1]+"xx"]; ok {
		return h(ctx, event)
	}
	return nil
}

// Listener is getSubscribedEvents(): onException at the subscriber's priority.
func (s HTTPExceptionSubscriber) Listener(name string) ExceptionListener {
	return ExceptionListener{Name: name, Priority: s.Priority, Listener: s.OnException}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

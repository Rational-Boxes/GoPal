package eventsubscriber

import (
	"context"
	"net/http"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
)

// LoggerFactory is the part of logger.factory the logging subscriber uses.
type LoggerFactory interface {
	Get(channel string) *logger.Channel
}

// ExceptionLoggingSubscriber is Drupal\Core\EventSubscriber\ExceptionLoggingSubscriber for
// HTTP client errors (priority 50): 403s on the "access denied" channel, 404s on "page not
// found", other 4xx on "client error".
//
// adapt: Gopal's other errors are logged by the site when it answers 500 (onError), and
// Error::DEFAULT_ERROR_MESSAGE ("%type: @message in %function (line %line of %file).") is
// logged without the PHP function, file and line, which Go errors do not carry.
type ExceptionLoggingSubscriber struct {
	Loggers LoggerFactory
}

// ExceptionLoggingPriority is the listener's priority.
const ExceptionLoggingPriority = 50

// Listener is getSubscribedEvents().
func (s ExceptionLoggingSubscriber) Listener() ExceptionListener {
	return ExceptionListener{Name: "exception.logger:onException", Priority: ExceptionLoggingPriority, Listener: s.OnException}
}

// OnException is onException(): HTTP client errors only (see the type's adapt note).
func (s ExceptionLoggingSubscriber) OnException(ctx context.Context, event *ExceptionEvent) error {
	status, ok := HTTPStatus(event.Throwable())
	switch {
	case !ok:
	case status == http.StatusForbidden:
		s.on403(ctx, event)
	case status == http.StatusNotFound:
		s.on404(ctx, event)
	case status >= 400 && status < 500:
		s.onClientError(ctx, event, status)
	}
	return nil
}

// on403 is on403(): the exception with the page where it happened.
func (s ExceptionLoggingSubscriber) on403(ctx context.Context, event *ExceptionEvent) {
	e := decodeException(event.Throwable())
	e.Set("@uri", requestURI(event))
	s.Loggers.Get("access denied").Log(ctx, logger.Warning, "Path: @uri. %type: @message", e)
}

// on404 is on404().
func (s ExceptionLoggingSubscriber) on404(ctx context.Context, event *ExceptionEvent) {
	s.Loggers.Get("page not found").Log(ctx, logger.Warning, "@uri", phparray.Of("@uri", requestURI(event)))
}

// onClientError is onClientError().
func (s ExceptionLoggingSubscriber) onClientError(ctx context.Context, event *ExceptionEvent, status int) {
	e := decodeException(event.Throwable())
	e.Set("status_code", int64(status))
	s.Loggers.Get("client error").Log(ctx, logger.Warning, "%type: @message", e)
}

// symfonyExceptions are the HttpException subclasses by status, for %type.
var symfonyExceptions = map[int]string{
	http.StatusBadRequest:           `Symfony\Component\HttpKernel\Exception\BadRequestHttpException`,
	http.StatusForbidden:            `Symfony\Component\HttpKernel\Exception\AccessDeniedHttpException`,
	http.StatusNotFound:             `Symfony\Component\HttpKernel\Exception\NotFoundHttpException`,
	http.StatusMethodNotAllowed:     `Symfony\Component\HttpKernel\Exception\MethodNotAllowedHttpException`,
	http.StatusNotAcceptable:        `Symfony\Component\HttpKernel\Exception\NotAcceptableHttpException`,
	http.StatusUnsupportedMediaType: `Symfony\Component\HttpKernel\Exception\UnsupportedMediaTypeHttpException`,
}

// decodeException is Error::decodeException() without the backtrace and source location.
func decodeException(err error) *phparray.Array {
	status, _ := HTTPStatus(err)
	typ, ok := symfonyExceptions[status]
	if !ok {
		typ = `Symfony\Component\HttpKernel\Exception\HttpException`
	}
	message := ""
	if s, ok := err.(interface{ Message() string }); ok {
		message = s.Message()
	} else if err != nil && err.Error() != http.StatusText(status) {
		message = err.Error()
	}
	return phparray.Of("%type", typ, "@message", message)
}

// requestURI is getRequestUri().
func requestURI(event *ExceptionEvent) string {
	r := event.Request()
	if r.HTTP != nil {
		return r.HTTP.URL.RequestURI()
	}
	if r.QueryString != "" {
		return r.PathInfo + "?" + r.QueryString
	}
	return r.PathInfo
}

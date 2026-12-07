package eventsubscriber

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// CsrfExceptionSubscriber is Drupal\Core\EventSubscriber\CsrfExceptionSubscriber: it
// redirects CSRF 403 exceptions to a route's _csrf_confirm_form_route.
type CsrfExceptionSubscriber struct {
	// URLs generates Url::fromRoute()->toString().
	URLs URLGenerator
}

// Subscriber is the HttpExceptionSubscriberBase part: HTML only, priority 0.
func (c CsrfExceptionSubscriber) Subscriber() HTTPExceptionSubscriber {
	return HTTPExceptionSubscriber{HandledFormats: []string{"html"}, Handlers: HTTPExceptionHandlers{"on403": c.On403}}
}

// On403 is on403(): a route with a CSRF token requirement and a confirm form route
// redirects to the confirm form.
func (c CsrfExceptionSubscriber) On403(ctx context.Context, event *ExceptionEvent) error {
	route := routing.RouteMatchFromRequest(event.Request()).RouteObject()
	if route == nil || !route.HasRequirement("_csrf_token") || !phparray.ToBool(route.Option("_csrf_confirm_form_route")) {
		return nil
	}
	u, err := c.URLs.GenerateFromRoute(ctx, phparray.ScalarString(route.Option("_csrf_confirm_form_route")), nil, nil)
	if err != nil {
		return err
	}
	event.SetResponse(NewRedirectResponse(u))
	return nil
}

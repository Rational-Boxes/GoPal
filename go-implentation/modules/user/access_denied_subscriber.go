package user

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// AccessDeniedSubscriber is Drupal\user\EventSubscriber\AccessDeniedSubscriber
// (user_access_denied_subscriber): it redirects users when access is denied. Anonymous
// users are taken to the login page from /user and to the front page from the logout
// routes; authenticated users are redirected from the login form to their profile page and
// from the registration form to their profile edit form.
type AccessDeniedSubscriber struct {
	// Account is the current user.
	Account sdk.Account
	// URLs generates Url::fromRoute()->toString().
	URLs eventsubscriber.URLGenerator
}

// AccessDeniedSubscriberPriority is getPriority(): higher than ExceptionLoggingSubscriber's,
// because there's no need to log the exception if we can redirect.
const AccessDeniedSubscriberPriority = 75

// Subscriber is the HttpExceptionSubscriberBase part: HTML only, priority 75.
func (s AccessDeniedSubscriber) Subscriber() eventsubscriber.HTTPExceptionSubscriber {
	return eventsubscriber.HTTPExceptionSubscriber{
		HandledFormats: []string{"html"},
		Priority:       AccessDeniedSubscriberPriority,
		Handlers:       eventsubscriber.HTTPExceptionHandlers{"on403": s.On403},
	}
}

// On403 is on403(): redirects users when access is denied.
func (s AccessDeniedSubscriber) On403(ctx context.Context, event *eventsubscriber.ExceptionEvent) error {
	routeName := routing.RouteMatchFromRequest(event.Request()).RouteName()
	var route string
	var parameters *phparray.Array
	if s.Account.IsAuthenticated() {
		switch routeName {
		case "user.login":
			// Redirect an authenticated user to the profile page.
			route, parameters = "entity.user.canonical", phparray.Of("user", s.Account.ID())
		case "user.register":
			// Redirect an authenticated user to the profile form.
			route, parameters = "entity.user.edit_form", phparray.Of("user", s.Account.ID())
		}
	} else if routeName == "user.page" {
		route = "user.login"
	} else if routeName == "user.logout" || routeName == "user.logout.confirm" {
		route = "<front>"
	}
	if route == "" {
		return nil
	}
	u, err := s.URLs.GenerateFromRoute(ctx, route, parameters, phparray.Of("absolute", true))
	if err != nil {
		return err
	}
	event.SetResponse(eventsubscriber.NewRedirectResponse(u))
	return nil
}

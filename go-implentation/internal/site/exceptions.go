package site

import (
	"context"
	"net/http"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// This file is the kernel.exception event of Drupal's HttpKernel with the subscribers of
// core and the ported modules, by priority:
//
//	 75 route_enhancer.param_conversion  ParamNotConvertedException becomes a 404
//	 75 user_access_denied_subscriber    user module redirects (login, register, logout, /user)
//	 50 exception.logger                 access denied / page not found / client error logs
//	  0 CsrfExceptionSubscriber          _csrf_confirm_form_route redirect
//	-128 exception.default_html          the system.4xx subrequest page
//	-250 exception.final (on4xx)         a plain text response for what nobody handled
//
// Not ported, because they change nothing on a Gopal site: exception.fast_404_html (200;
// for file paths only), exception.enforced_form_response (128; forms are handled in the
// form controller), exception.custom_page_html (-50; system.site page.403/404 are empty)
// and the JSON subscribers.

// handleException is HttpKernel::handleThrowable(): the kernel.exception subscribers, then
// the response one of them set. An error no subscriber answers is returned (a 500).
func (s *Site) handleException(ctx context.Context, req *sdk.Request, request *routing.Request, err error) (*response, error) {
	event := eventsubscriber.NewExceptionEvent(request, err)
	if err := eventsubscriber.DispatchException(ctx, s.exceptionListeners(req), event); err != nil {
		return nil, err
	}
	switch r := event.Response().(type) {
	case *eventsubscriber.RedirectResponse:
		return &response{redirect: r.TargetURL, redirectStatus: r.Status}, nil
	case *response:
		return r, nil
	}
	// FinalExceptionSubscriber::on4xx(): a 4xx nobody handled is a plain text response.
	if status, ok := eventsubscriber.HTTPStatus(event.Throwable()); ok && status >= 400 && status < 500 {
		resp := &response{status: status, plain: event.Throwable().Error()}
		if h, ok := event.Throwable().(*routing.HTTPException); ok {
			resp.headers = h.Headers
		}
		return resp, nil
	}
	return nil, event.Throwable()
}

// exceptionListeners are the kernel.exception listeners for a request (the user module's
// subscriber gets the request's current user).
func (s *Site) exceptionListeners(req *sdk.Request) []eventsubscriber.ExceptionListener {
	return []eventsubscriber.ExceptionListener{
		{Name: "route_enhancer.param_conversion:onException", Priority: 75, Listener: func(_ context.Context, event *eventsubscriber.ExceptionEvent) error {
			event.SetThrowable(s.paramConversion.OnException(event.Throwable()))
			return nil
		}},
		user.AccessDeniedSubscriber{Account: req.User, URLs: s.URLs}.Subscriber().Listener("user_access_denied_subscriber:onException"),
		eventsubscriber.ExceptionLoggingSubscriber{Loggers: s.Loggers}.Listener(),
		eventsubscriber.CsrfExceptionSubscriber{URLs: s.URLs}.Subscriber().Listener("CsrfExceptionSubscriber:onException"),
		s.defaultExceptionHTML().Listener("exception.default_html:onException"),
	}
}

// defaultExceptionHTML is DefaultExceptionHtmlSubscriber (priority -128): the HTML page of
// a 4xx is a subrequest to Http4xxController's route.
func (s *Site) defaultExceptionHTML() eventsubscriber.HTTPExceptionSubscriber {
	sub := func(path string, status int) func(context.Context, *eventsubscriber.ExceptionEvent) error {
		return func(ctx context.Context, event *eventsubscriber.ExceptionEvent) error {
			s.makeSubrequest(ctx, event, path, status)
			return nil
		}
	}
	return eventsubscriber.HTTPExceptionSubscriber{
		HandledFormats: []string{"html"},
		Priority:       -128,
		Handlers: eventsubscriber.HTTPExceptionHandlers{
			"on401": sub("/system/401", http.StatusUnauthorized),
			"on403": sub("/system/403", http.StatusForbidden),
			"on404": sub("/system/404", http.StatusNotFound),
			"on4xx": func(ctx context.Context, event *eventsubscriber.ExceptionEvent) error {
				// Avoid making a subrequest for 400 errors because the same conditions that
				// caused the 400 error could also happen in the subrequest. This allows 400
				// exceptions to fall through to FinalExceptionSubscriber::on4xx.
				if status, ok := eventsubscriber.HTTPStatus(event.Throwable()); ok && status > 400 {
					s.makeSubrequest(ctx, event, "/system/4xx", status)
				}
				return nil
			},
		},
	}
}

// makeSubrequest is makeSubrequest(): the same request with the routing of path, handled as
// a subrequest; its successful response gets the exception's status code and headers.
//
// The subrequest's page is built with its own route match (system.4xx: no local tasks,
// libraries of a non-admin route), while drupalSettings.path still describes the main
// request: Drupal processes the attachments of the response in the main request, whose
// route match is the original route (none for a 404 or a parameter not converted).
//
// adapt: the destination and _exception_statuscode query parameters the subrequest gets
// are not added; no page Gopal renders reads them yet.
func (s *Site) makeSubrequest(ctx context.Context, event *eventsubscriber.ExceptionEvent, path string, status int) {
	match, err := s.Router.Match(http.MethodGet, path)
	if err == nil {
		if req := sdk.FromContext(ctx); req != nil && req.Error == nil {
			// The exception request attribute, which blocks such as the help block check.
			req.Error = event.Throwable()
		}
		subCtx := routing.WithMatch(withMainRouteMatch(ctx, routing.CurrentMatch(ctx)), match)
		subCtx = withRouteParameters(subCtx, nil)
		var resp *response
		if resp, err = s.callController(subCtx, match); err == nil {
			if resp.redirect == "" && (resp.status == 0 || resp.status/100 == 2) {
				resp.status = status
			}
			if h, ok := event.Throwable().(*routing.HTTPException); ok && len(h.Headers) > 0 {
				resp.headers = h.Headers
			}
			resp.ctx = subCtx
			event.SetResponse(resp)
			return
		}
	}
	// If an error happened in the subrequest we can't do much else. Instead, just log it.
	// The FinalExceptionSubscriber will catch the original exception and handle it normally.
	s.logger("php").Log(ctx, logger.Error, "%type: @message", phparray.Of("%type", "Exception", "@message", err.Error()))
}

// http4xx is an Http4xxController method: the page's message.
func http4xx(message string) controller {
	return func(context.Context, *routing.Match) (*response, error) {
		return &response{main: phparray.Of("#markup", render.NewFormattableMarkup(message, nil))}, nil
	}
}

type routeParametersKey struct{}

// withRouteParameters returns ctx carrying the request's routing attributes after the
// route enhancers (the upcast parameters).
func withRouteParameters(ctx context.Context, parameters *phparray.Array) context.Context {
	return context.WithValue(ctx, routeParametersKey{}, parameters)
}

// routeParameter is the request's upcast route parameter name, or nil.
func routeParameter(ctx context.Context, name string) any {
	p, _ := ctx.Value(routeParametersKey{}).(*phparray.Array)
	return p.Value(name)
}

type mainRouteMatchKey struct{}

type mainRouteMatch struct{ match *routing.Match }

// withMainRouteMatch returns ctx of a subrequest carrying the main request's route match
// (nil when it was not routed).
func withMainRouteMatch(ctx context.Context, m *routing.Match) context.Context {
	return context.WithValue(ctx, mainRouteMatchKey{}, mainRouteMatch{m})
}

// mainMatch is the main request's route match: the current one outside a subrequest.
func mainMatch(ctx context.Context) *routing.Match {
	if m, ok := ctx.Value(mainRouteMatchKey{}).(mainRouteMatch); ok {
		return m.match
	}
	return routing.CurrentMatch(ctx)
}

// uniqueStrings is array_unique() of a list of strings.
func uniqueStrings(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range list {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

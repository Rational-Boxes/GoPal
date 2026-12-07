package site

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/pagecache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk/mw"
)

// response is what a controller returns: a page (main content and title), or a redirect.
type response struct {
	main     *phparray.Array
	title    any
	status   int
	redirect string
	// redirectStatus is the redirect's status: 302 (RedirectResponse) when 0.
	redirectStatus int
	// headers are added to the response (an HTTP exception's headers).
	headers map[string]string
	// plain is a text/plain body (FinalExceptionSubscriber), when not empty.
	plain string
	// ctx is the context to render the page in when it is not the request's: the
	// subrequest of an exception page.
	ctx context.Context
	// raw is a Response object the controller returned (CronController::run()'s 204).
	raw httpfoundation.ResponseInterface
}

type controller func(ctx context.Context, m *routing.Match) (*response, error)

// staticTypes are the file types served from the Drupal root.
var staticTypes = map[string]string{
	".css": "text/css; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".svg": "image/svg+xml",
	".png": "image/png", ".gif": "image/gif", ".jpg": "image/jpeg", ".ico": "image/vnd.microsoft.icon",
	".woff": "font/woff", ".woff2": "font/woff2", ".ttf": "font/ttf", ".map": "application/json",
}

// serveStatic serves CSS, JavaScript, images and fonts under /core from the Drupal root.
func (s *Site) serveStatic(w http.ResponseWriter, r *http.Request) bool {
	if !strings.HasPrefix(r.URL.Path, "/core/") || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		return false
	}
	ctype, ok := staticTypes[strings.ToLower(path.Ext(r.URL.Path))]
	if !ok {
		return false
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	data, err := fs.ReadFile(s.root, name)
	if err != nil {
		http.NotFound(w, r)
		return true
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "max-age=31536000, public")
	http.ServeContent(w, r, name, time.Time{}, strings.NewReader(string(data)))
	return true
}

// storedMessage is a message kept in the session between requests.
type storedMessage struct {
	Type   string `json:"type"`
	Text   string `json:"text"`
	Markup bool   `json:"markup"`
}

// ServeHTTP handles a request: static files, or a page from a route.
func (s *Site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.serveStatic(w, r) {
		return
	}
	if s.serveAggregateFile(w, r) {
		return
	}
	// Everything else goes through the site's middlewares to the kernel (serve).
	s.resetCacheTags()
	s.handler.ServeHTTP(w, r)
}

// serve handles a request that has passed the middlewares: a page from a route (Drupal's
// HttpKernel, with the session middleware's part).
func (s *Site) serve(w http.ResponseWriter, r *http.Request) {
	if s.serveAggregateRoute(w, r) {
		return
	}
	ctx := r.Context()
	if s.Sessions.CookieName == "" {
		s.Sessions.CookieName = session.CookieNameFor(r.Host, r.TLS != nil)
	}
	sess, err := s.Sessions.Load(ctx, r)
	if err != nil {
		s.fail(w, err)
		return
	}
	// The current user (current_user) is anonymous until authentication sets the account.
	req := &sdk.Request{HTTP: r, Session: sess, CurrentPath: r.URL.Path, FrontPage: r.URL.Path == "/"}
	ctx = sdk.NewContext(ctx, req)
	// REQUEST_TIME, and the session handler's write switch (cron.go).
	ctx = withRequestTime(ctx, time.Now().Unix())
	writable := &session.WritableFlag{}
	ctx = withSessionWritable(ctx, writable)
	current := s.newCurrentUser(ctx)
	req.User = current
	ctx = render.WithHTMLIDs(ctx, utility.NewHTMLIDs())
	bag := &messenger.Bag{}
	var stored []storedMessage
	if sess.Get("messages", &stored) {
		for _, m := range stored {
			var text any = m.Text
			if m.Markup {
				text = render.CreateMarkup(m.Text)
			}
			messenger.Messenger{}.AddMessage(messenger.WithBag(ctx, bag), text, m.Type)
		}
	}
	ctx = messenger.WithBag(ctx, bag)
	if err := s.authenticate(ctx, r, current); err != nil {
		s.fail(w, err)
		return
	}

	var resp *response
	ctx, resp, err = s.handle(ctx, req)
	if err != nil {
		s.fail(w, err)
		return
	}
	response, err := s.buildResponse(ctx, resp)
	if err != nil {
		s.fail(w, err)
		return
	}
	// KernelEvents::RESPONSE, before the session middleware saves the session (the user
	// module's addCheckToUrl() changes it).
	event := eventsubscriber.NewResponseEvent(routing.RequestFromHTTP(r), true, response)
	if err := eventsubscriber.DispatchResponse(ctx, s.responseListeners(ctx), event); err != nil {
		s.fail(w, err)
		return
	}
	// Messages not shown yet stay for the next page.
	stored = stored[:0]
	for _, m := range bag.Messages() {
		_, isMarkup := m.Text.(crender.Markup)
		stored = append(stored, storedMessage{Type: m.Type, Text: stringOf(m.Text), Markup: isMarkup})
	}
	if len(stored) > 0 {
		_ = sess.Set("messages", stored)
	} else {
		sess.Remove("messages")
	}
	// WriteSafeSessionHandler: no write while the account switcher has turned it off.
	if writable.IsSessionWritable() {
		if err := s.Sessions.Save(ctx, w, r, sess); err != nil {
			s.fail(w, err)
			return
		}
	}
	final := event.Response().HTTPResponse()
	final.Prepare(r)
	final.Send(w, r)
	// HttpKernel::terminate(): kernel.terminate once the response is sent.
	s.terminate(ctx, w, r, event.Response())
}

// buildResponse is the Response object of a controller's result: a RedirectResponse, a
// plain text Response (FinalExceptionSubscriber) or the HTML page (HtmlRenderer's
// HtmlResponse, a CacheableResponse), with the exception's headers.
func (s *Site) buildResponse(ctx context.Context, resp *response) (httpfoundation.ResponseInterface, error) {
	var response httpfoundation.ResponseInterface
	switch {
	case resp.raw != nil:
		response = resp.raw
	case resp.redirect != "":
		status := resp.redirectStatus
		if status == 0 {
			status = http.StatusFound
		}
		redirect, err := httpfoundation.NewRedirectResponse(resp.redirect, status)
		if err != nil {
			return nil, err
		}
		response = redirect
	case resp.plain != "":
		status := resp.status
		if status == 0 {
			status = http.StatusOK
		}
		// new Response($message, $status_code, ['Content-Type' => 'text/plain']).
		plain := httpfoundation.NewResponse(resp.plain, status)
		plain.Headers.Set("Content-Type", "text/plain")
		response = plain
	default:
		renderCtx := ctx
		if resp.ctx != nil {
			renderCtx = resp.ctx
		}
		page, err := s.HTML.RenderPage(renderCtx, resp.main, resp.title)
		if err != nil {
			return nil, err
		}
		status := resp.status
		if status == 0 {
			status = http.StatusOK
		}
		html := cache.NewCacheableResponse(page.Content, status)
		html.Headers.Set("Content-Type", "text/html; charset=utf-8")
		// HtmlResponseAttachmentsProcessor::setHeaders().
		for _, h := range page.Headers {
			if strings.ToLower(h.Name) == "status" {
				if code, err := strconv.Atoi(h.Value); err == nil {
					html.SetStatusCode(code)
				}
				continue
			}
			html.Headers.SetValues(h.Name, []string{h.Value}, h.Replace)
		}
		response = html
	}
	// The HTTP exception's headers ($response->headers->add($exception->getHeaders())).
	for _, k := range slices.Sorted(maps.Keys(resp.headers)) {
		response.HTTPResponse().Headers.Set(k, resp.headers[k])
	}
	return response, nil
}

// responseListeners are the kernel.response listeners of the services Gopal has: the user
// module's cookie provider (addCheckToUrl), FinishResponseSubscriber and
// ResponseGeneratorSubscriber.
//
// Not ported, because they only add cacheability metadata, which is not exposed while
// http.response.debug_cacheability_headers is off and no page cache stores responses:
// ClientErrorResponseSubscriber, AnonymousUserResponseSubscriber and
// RouteAccessResponseSubscriber. RedirectResponseSubscriber (the destination query
// parameter) is not ported yet: the login form handles destination itself. The page_cache,
// dynamic_page_cache and big_pipe modules (X-Drupal-Cache, X-Drupal-Dynamic-Cache,
// Surrogate-Control, X-Accel-Buffering) are not ported.
func (s *Site) responseListeners(ctx context.Context) []eventsubscriber.ResponseListener {
	listeners := append([]eventsubscriber.ResponseListener{}, s.finishResponseSubscriber(ctx).Listeners()...)
	listeners = append(listeners, eventsubscriber.ResponseGeneratorSubscriber{}.Listener())
	if s.cookieAuth != nil {
		listeners = append(listeners, s.cookieAuth.AddCheckToURLListener())
	}
	return listeners
}

// finishResponseSubscriber is finish_response_subscriber for the request: the language is
// English (the language module is not ported), page_cache_request_policy is
// DefaultRequestPolicy and page_cache_response_policy has core's rules (the kill switch,
// the no_cache route option of the current route and server errors).
func (s *Site) finishResponseSubscriber(ctx context.Context) *eventsubscriber.FinishResponseSubscriber {
	var routeMatch routing.RouteMatchInterface = routing.NullRouteMatch{}
	if m := routing.CurrentMatch(ctx); m != nil {
		routeMatch = routing.NewRouteMatch(m.RouteName(), m.Route, m.ParamsArray(), m.ParamsArray())
	}
	responsePolicy := &pagecache.ChainResponsePolicy{}
	responsePolicy.AddPolicy(s.pageCacheKillSwitch)
	responsePolicy.AddPolicy(&pagecache.DenyNoCacheRoutes{RouteMatch: routeMatch})
	responsePolicy.AddPolicy(pagecache.NoServerError{})
	maxAge := 0
	if s.cfg.Performance != nil {
		maxAge = s.cfg.Performance.PageMaxAge
	}
	return &eventsubscriber.FinishResponseSubscriber{
		CurrentLanguage: func(context.Context) string { return "en" },
		MaxAge:          maxAge,
		RequestPolicy:   pagecache.NewDefaultRequestPolicy(session.NewSessionConfiguration(nil)),
		ResponsePolicy:  responsePolicy,
		RequestTime:     time.Now,
	}
}

func (s *Site) fail(w http.ResponseWriter, err error) {
	s.cfg.Logger.Error("request failed", "channel", "php", "error", err)
	http.Error(w, "The website encountered an unexpected error. Try again later.", http.StatusInternalServerError)
}

// handle matches the route, checks access and runs the controller.
// The returned context carries the route match.
func (s *Site) handle(ctx context.Context, req *sdk.Request) (context.Context, *response, error) {
	resp, err := s.route(&ctx, req)
	return ctx, resp, err
}

// route is HttpKernel::handle() for a page: the router (route match, enhancers, access
// check, as AccessAwareRouter::matchRequest()), then the controller. An exception is
// handled by the kernel.exception subscribers (exceptions.go).
func (s *Site) route(ctxp *context.Context, req *sdk.Request) (*response, error) {
	request := routing.RequestFromHTTP(req.HTTP)
	resp, err := s.handleRaw(ctxp, req, request)
	if err != nil {
		return s.handleException(*ctxp, req, request, err)
	}
	return resp, nil
}

// handleRaw is HttpKernel::handleRaw(): routing, access and the controller; HTTP errors are
// returned as errors (HttpExceptionInterface).
func (s *Site) handleRaw(ctxp *context.Context, req *sdk.Request, request *routing.Request) (*response, error) {
	ctx := *ctxp
	r := req.HTTP
	match, err := s.Router.Match(r.Method, r.URL.Path)
	var notAllowed *routing.MethodNotAllowedError
	switch {
	case errors.As(err, &notAllowed):
		// MethodFilter: a route that allows GET allows HEAD. RouterListener turns the
		// MethodNotAllowedException into a MethodNotAllowedHttpException with the Allow
		// header.
		allowed := notAllowed.Allowed
		if slices.Contains(allowed, http.MethodGet) {
			allowed = append(allowed, http.MethodHead)
		}
		allow := strings.Join(uniqueStrings(allowed), ", ")
		return nil, &routing.HTTPException{Status: http.StatusMethodNotAllowed, Headers: map[string]string{"Allow": allow},
			Message: fmt.Sprintf(`No route found for "%s %s": Method Not Allowed (Allow: %s)`, r.Method, r.URL.RequestURI(), allow)}
	case err != nil:
		// NotFoundHttpException (RouterListener).
		return nil, &routing.HTTPException{Status: http.StatusNotFound, Message: fmt.Sprintf(`No route found for "%s %s"`, r.Method, r.URL.RequestURI())}
	}
	// The route enhancers (route_enhancer.param_conversion): the raw parameters are kept in
	// _raw_variables and the parameters upcast. A parameter that cannot be converted throws
	// before the request has a route.
	defaults := match.Route.Defaults.Copy()
	for name, v := range match.Parameters {
		defaults.Set(name, v)
	}
	defaults.Set(routing.RouteNameAttribute, match.RouteName())
	// The server tier's metrics and access log report the main request's route (doc 13).
	if mw.Route(ctx) == "" {
		mw.SetRoute(ctx, match.RouteName())
	}
	defaults.Set(routing.RouteObjectAttribute, match.Route)
	if defaults, err = s.paramConversion.Enhance(ctx, defaults, request); err != nil {
		return nil, err
	}
	for k, v := range defaults.All() {
		request.Attributes.Set(k, v)
	}
	ctx = withRouteParameters(routing.WithMatch(ctx, match), defaults)
	*ctxp = ctx
	// AccessAwareRouter::checkAccess(): the access manager with the request (so the CSRF
	// check runs too).
	raw, _ := defaults.Value(routing.RawVariablesAttribute).(*phparray.Array)
	routeMatch := access.NewRouteMatch(match.RouteName(), match.Route, defaults, raw)
	result, err := s.Access.Check(ctx, routeMatch, req.User, r)
	if err != nil {
		return nil, err
	}
	request.Attributes.Set(routing.AccessResultAttribute, result)
	if !result.IsAllowed() {
		reason := ""
		if rr, ok := result.(interface{ Reason() string }); ok {
			reason = rr.Reason()
		}
		// AccessDeniedHttpException.
		return nil, &routing.HTTPException{Status: http.StatusForbidden, Message: reason}
	}
	return s.callController(ctx, match)
}

// callController runs the route's controller and resolves the page title.
func (s *Site) callController(ctx context.Context, match *routing.Match) (*response, error) {
	key := match.Route.Default("_form")
	if key == "" {
		key = match.Route.Default("_controller")
	}
	if key == "" {
		key = match.Route.Default("_entity_view")
	}
	if key == "" {
		key = match.RouteName()
	}
	c, ok := s.controllers[strings.TrimPrefix(key, `\`)]
	if !ok {
		return s.errorPage(ctx, http.StatusNotImplemented, "Not available yet",
			"Gopal does not implement this page yet.")
	}
	resp, err := c(ctx, match)
	if err != nil || resp.redirect != "" || resp.plain != "" || resp.raw != nil {
		return resp, err
	}
	if resp.title == nil {
		if t, ok := resp.main.Get("#title"); ok && t != nil {
			resp.title = t
		} else if resp.title, err = s.Titles.Title(ctx, match); err != nil {
			return nil, err
		}
	}
	return resp, nil
}

// errorPage is a page of Gopal's own (501, for a route whose controller is not ported).
func (s *Site) errorPage(ctx context.Context, status int, title, message string) (*response, error) {
	if req := sdk.FromContext(ctx); req != nil && req.Error == nil {
		// The exception request attribute, which blocks such as the help block check.
		req.Error = &form.HTTPException{Status: status}
	}
	return &response{status: status, title: t(title, nil), main: phparray.Of("#markup", t(message, nil))}, nil
}

// buildControllers maps the routes' _form, _controller and _entity_view values (and
// route names for routes without one) to Go controllers.
func (s *Site) buildControllers() map[string]controller {
	controllers := map[string]controller{
		`Drupal\user\Form\UserLoginForm`:     s.formController(s.Login),
		`Drupal\user\Form\UserLogoutConfirm`: s.formController(s.Logout),
		`Drupal\user\Form\UserPasswordForm`:  s.formController(s.Password),
		`Drupal\user\Controller\UserController::logout`: func(ctx context.Context, m *routing.Match) (*response, error) {
			if req := sdk.FromContext(ctx); req.User.IsAuthenticated() {
				if err := s.logout(ctx); err != nil {
					return nil, err
				}
			}
			return s.redirectTo(ctx, "<front>", nil)
		},
		`Drupal\user\Controller\UserController::userPage`: func(ctx context.Context, m *routing.Match) (*response, error) {
			return s.redirectTo(ctx, "entity.user.canonical", phparray.Of("user", sdk.FromContext(ctx).User.ID()))
		},
		// EntityViewController::view() of the upcast {user}.
		"user.full": func(ctx context.Context, m *routing.Match) (*response, error) {
			u, ok := routeParameter(ctx, "user").(*user.User)
			if !ok {
				return nil, errors.New("site: user.full without a user entity")
			}
			account, err := s.Users.AccountOf(ctx, u)
			if err != nil {
				return nil, err
			}
			return &response{main: user.View(account, time.Now().Unix())}, nil
		},
		// Http4xxController: the pages of the exception subrequests.
		`Drupal\system\Controller\Http4xxController::on4xx`: http4xx("A client error happened"),
		`Drupal\system\Controller\Http4xxController::on401`: http4xx("Log in to access this page."),
		`Drupal\system\Controller\Http4xxController::on403`: http4xx("You are not authorized to access this page."),
		`Drupal\system\Controller\Http4xxController::on404`: http4xx("The requested page could not be found."),
		// The front page: Drupal shows the frontpage view of the node module, which is not
		// ported; its text for a site without content is shown.
		"<front>": func(ctx context.Context, m *routing.Match) (*response, error) {
			return &response{main: phparray.Of("#markup", t("<p>No front page content has been created yet.</p>", nil))}, nil
		},
	}
	// SystemController's administrative pages (menu.go).
	for k, c := range s.menuControllers() {
		controllers[k] = c
	}
	// UserController's one-time login routes (user_controller.go).
	for k, c := range s.userControllerRoutes() {
		controllers[k] = c
	}
	return controllers
}

func (s *Site) redirectTo(ctx context.Context, route string, params *phparray.Array) (*response, error) {
	u, err := s.URLs.GenerateFromRoute(ctx, route, params, phparray.Of("absolute", true))
	if err != nil {
		return nil, err
	}
	return &response{redirect: u}, nil
}

// formController is HtmlFormController: the form built for the request; a submitted form's
// redirect, or the flood control page.
func (s *Site) formController(f form.Form) controller {
	return func(ctx context.Context, m *routing.Match) (*response, error) {
		built, err := s.Forms.GetForm(ctx, f)
		if _, ok := eventsubscriber.HTTPStatus(err); ok {
			// A NotFoundHttpException (or another HTTP exception) from the form: the
			// kernel.exception subscribers handle it.
			return nil, err
		}
		if resp, ok := form.AsEnforcedResponse(err); ok {
			if resp.Redirect != "" {
				// FormSubmitter::redirectForm(): 303 See Other.
				return &response{redirect: resp.Redirect, redirectStatus: http.StatusSeeOther}, nil
			}
			if blocked, ok := resp.Response.(*user.FloodBlocked); ok {
				return &response{status: http.StatusForbidden, title: blocked.Title, main: phparray.Of("#markup", blocked.Message)}, nil
			}
			return nil, errors.New("site: unsupported form response")
		}
		if err != nil {
			return nil, err
		}
		return &response{main: built}, nil
	}
}

// loginFinalize is user_login_finalize().
func (s *Site) loginFinalize(ctx context.Context, account *user.Account) error {
	currentUser(ctx).SetAccount(s.accountWithPermissions(ctx, account.UserSession()))
	s.logger("user").Log(ctx, logger.Info, "Session opened for %name.", phparray.Of("%name", account.Name))
	if err := s.Users.UpdateLastLoginTimestamp(ctx, account.UID, time.Now().Unix()); err != nil {
		return err
	}
	sess := session.FromContext(ctx)
	sess.Migrate()
	if err := sess.Set("uid", account.UID); err != nil {
		return err
	}
	return sess.Set("check_logged_in", true)
}

// logout is user_logout().
func (s *Site) logout(ctx context.Context) error {
	current := currentUser(ctx)
	s.logger("user").Log(ctx, logger.Info, "Session closed for %name.", phparray.Of("%name", current.AccountName()))
	session.FromContext(ctx).Invalidate()
	current.SetAccount(s.anonymous(ctx))
	return nil
}

func clientIP(ctx context.Context) string {
	if req := sdk.FromContext(ctx); req != nil && req.HTTP != nil {
		if host, _, err := net.SplitHostPort(req.HTTP.RemoteAddr); err == nil {
			return host
		}
		return req.HTTP.RemoteAddr
	}
	return ""
}

func stringOf(v any) string {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	return phparray.ScalarString(v)
}

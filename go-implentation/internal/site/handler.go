package site

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// response is what a controller returns: a page (main content and title), or a redirect.
type response struct {
	main     *phparray.Array
	title    any
	status   int
	redirect string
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
	var body string
	if resp.redirect == "" {
		if body, err = s.HTML.Render(ctx, resp.main, resp.title); err != nil {
			s.fail(w, err)
			return
		}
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
	if err := s.Sessions.Save(ctx, w, r, sess); err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Cache-Control", "must-revalidate, no-cache, private")
	w.Header().Set("X-Generator", "Gopal (Drupal 11 compatible)")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	if resp.redirect != "" {
		http.Redirect(w, r, resp.redirect, http.StatusSeeOther)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Language", "en")
	status := resp.status
	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(body))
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

func (s *Site) route(ctxp *context.Context, req *sdk.Request) (*response, error) {
	ctx := *ctxp
	r := req.HTTP
	match, err := s.Router.Match(r.Method, r.URL.Path)
	var notAllowed *routing.MethodNotAllowedError
	switch {
	case errors.As(err, &notAllowed):
		return s.errorPage(ctx, http.StatusMethodNotAllowed, "Method not allowed", "The request method is not supported for this page.")
	case err != nil:
		return s.errorPage(ctx, http.StatusNotFound, "Page not found", "The requested page could not be found.")
	}
	ctx = routing.WithMatch(ctx, match)
	*ctxp = ctx
	// AccessAwareRouter::checkAccess(): the access manager with the request (so the CSRF
	// check runs too).
	routeMatch := access.NewRouteMatch(match.RouteName(), match.Route, match.ParamsArray(), match.ParamsArray())
	result, err := s.Access.Check(ctx, routeMatch, req.User, r)
	if err != nil {
		return nil, err
	}
	if !result.IsAllowed() {
		// CsrfExceptionSubscriber: a _csrf_token route with a confirm form falls back to it.
		// adapt: only when the CSRF token is what denies access (the checks without the
		// request allow it); Drupal redirects on any 403 of such a route, after
		// AccessDeniedSubscriber, which is not ported, had its turn.
		if confirm := phparray.ScalarString(match.Route.Option("_csrf_confirm_form_route")); confirm != "" && match.Route.GetRequirements().Has("_csrf_token") {
			withoutRequest, err := s.Access.Check(ctx, routeMatch, req.User, nil)
			if err != nil {
				return nil, err
			}
			if withoutRequest.IsAllowed() {
				u, err := s.URLs.GenerateFromRoute(ctx, confirm, nil, nil)
				if err != nil {
					return nil, err
				}
				return &response{redirect: u}, nil
			}
		}
		if _, needsUser := match.Route.Requirement("_user_is_logged_in"); needsUser && !req.User.IsAuthenticated() && match.RouteName() == "user.page" {
			// UserController::userPage for anonymous users: the login form.
			u, err := s.URLs.GenerateFromRoute(ctx, "user.login", nil, nil)
			if err != nil {
				return nil, err
			}
			return &response{redirect: u}, nil
		}
		return s.errorPage(ctx, http.StatusForbidden, "Access denied", "You are not authorized to access this page.")
	}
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
	if err != nil || resp.redirect != "" {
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

// errorPage is the HTML page of a 4xx error (Http4xxController).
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
	return map[string]controller{
		`Drupal\user\Form\UserLoginForm`:     s.formController(s.Login),
		`Drupal\user\Form\UserLogoutConfirm`: s.formController(s.Logout),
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
		"user.full": func(ctx context.Context, m *routing.Match) (*response, error) {
			account, err := s.Users.Load(ctx, phparray.ToInt(m.Parameters["user"]))
			if err != nil {
				return nil, err
			}
			if account == nil {
				return s.errorPage(ctx, http.StatusNotFound, "Page not found", "The requested page could not be found.")
			}
			return &response{main: user.View(account, time.Now().Unix())}, nil
		},
		// SystemController::systemAdminMenuBlockPage() with no menu links below the page:
		// the menu link tree is not ported, so the page lists nothing yet.
		`Drupal\system\Controller\SystemController::systemAdminMenuBlockPage`: func(ctx context.Context, m *routing.Match) (*response, error) {
			return &response{main: phparray.Of("#markup", t("You do not have any administrative items.", nil))}, nil
		},
		// The front page: Drupal shows the frontpage view of the node module, which is not
		// ported; its text for a site without content is shown.
		"<front>": func(ctx context.Context, m *routing.Match) (*response, error) {
			return &response{main: phparray.Of("#markup", t("<p>No front page content has been created yet.</p>", nil))}, nil
		},
	}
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
		if status, ok := httpErrorStatus(err); ok {
			// A NotFoundHttpException (or another HTTP exception) from the form: the
			// exception subscriber's error page.
			return s.httpErrorPage(ctx, status)
		}
		if resp, ok := form.AsEnforcedResponse(err); ok {
			if resp.Redirect != "" {
				return &response{redirect: resp.Redirect}, nil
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

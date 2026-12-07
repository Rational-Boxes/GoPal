package user

import (
	"context"
	"net/http"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/authentication"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// CookieProviderID is the ID of the cookie authentication provider (user.authentication.cookie,
// provider_id: cookie, priority 0, global).
const CookieProviderID = "cookie"

// Loader loads a user account by ID: nil when there is none.
type Loader interface {
	Load(ctx context.Context, uid int64) (*Account, error)
}

// Cookie is Drupal\user\Authentication\Provider\Cookie: the account whose ID the session
// holds.
//
// adapt: PHP reads the session from the request; Go finds it, and the messenger, in the
// request's context (r.Context() carries the request scope, sdk.FromContext). PHP queries
// users_field_data and user__roles; Go loads the account through the user storage.
type Cookie struct {
	SessionConfiguration *session.SessionConfiguration
	Users                Loader
	Messenger            messenger.Messenger
}

var _ authentication.Provider = (*Cookie)(nil)

// Applies is applies(): whether the request has a session cookie. Without one, a request
// back from the login form (check_logged_in) tells the user that cookies are needed.
func (c *Cookie) Applies(r *http.Request) bool {
	applies := c.SessionConfiguration.HasSession(r)
	if !applies && r.URL.Query().Has("check_logged_in") {
		domain := strings.TrimLeft(phpString(c.SessionConfiguration.Options(r).Value("cookie_domain")), ".")
		if domain == "" {
			domain = r.Host
		}
		c.Messenger.AddMessage(r.Context(), crender.NewFormattableMarkup("To log in to this site, your browser must accept cookies from the domain %domain.", crender.Args{"%domain": domain}), messenger.TypeError)
	}
	return applies
}

// Authenticate is authenticate(): the session's active user as a UserSession, or nil for an
// anonymous session.
func (c *Cookie) Authenticate(r *http.Request) (sdk.Account, error) {
	return c.userFromSession(r.Context(), session.FromContext(r.Context()))
}

// userFromSession is getUserFromSession().
func (c *Cookie) userFromSession(ctx context.Context, s *session.Session) (sdk.Account, error) {
	var uid int64
	if s != nil && s.Get("uid", &uid) && uid != 0 {
		account, err := c.Users.Load(ctx, uid)
		if err != nil {
			return nil, err
		}
		// Check if the user data was found and the user is active.
		if account != nil && account.Status {
			return account.UserSession(), nil
		}
	}
	// This is an anonymous session.
	return nil, nil
}

// AddCheckToURL is addCheckToUrl() (kernel.response, priority -1000): a redirect after
// user_login_finalize() (the session has check_logged_in) gets check_logged_in=1 in its
// query, so that the next request can tell the user when the browser refused the cookie.
//
// adapt: the session is the request's (session.FromContext). Gopal's redirects are
// httpfoundation.RedirectResponses; TrustedRedirectResponse's trusted URL list has no
// counterpart on them.
func (c *Cookie) AddCheckToURL(ctx context.Context, event *eventsubscriber.ResponseEvent) error {
	response, ok := event.Response().(*httpfoundation.RedirectResponse)
	if !ok {
		return nil
	}
	s := session.FromContext(ctx)
	if s == nil || !s.Has("check_logged_in") {
		return nil
	}
	s.Remove("check_logged_in")
	options := utility.ParseURL(response.TargetURL())
	options.Query.Set("check_logged_in", "1")
	url := options.Path + "?" + utility.BuildQuery(options.Query, "")
	if options.Fragment != "" {
		url += "#" + options.Fragment
	}
	return response.SetTargetURL(url)
}

// AddCheckToURLListener is the kernel.response listener of AddCheckToURL.
func (c *Cookie) AddCheckToURLListener() eventsubscriber.ResponseListener {
	return eventsubscriber.ResponseListener{Name: "user.authentication.cookie:addCheckToUrl", Priority: -1000, Listener: c.AddCheckToURL}
}

// UserSession is the account as `new UserSession($values)` with the values the cookie
// provider reads: uid, name, mail and the roles, "authenticated" first.
func (a *Account) UserSession() *session.UserSession {
	return &session.UserSession{UID: a.UID, Name: a.Name, Mail: a.Mail, RoleIDs: a.Roles()}
}

func phpString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

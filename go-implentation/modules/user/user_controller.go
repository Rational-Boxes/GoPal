package user

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/datetime"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/flood"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// DefaultPasswordResetTimeout is user.settings password_reset_timeout as the user module
// installs it: one day, in seconds.
const DefaultPasswordResetTimeout = 86400

// Session is the request's session as the user controller uses it
// ($request->getSession()).
type Session interface {
	Get(key string, v any) bool
	Set(key string, v any) error
	Remove(key string)
}

// AccountLoader is the user storage's load().
type AccountLoader interface {
	// Load is load(): nil when there is none.
	Load(ctx context.Context, uid int64) (*Account, error)
}

// ControllerResponse is what a UserController method returns: a RedirectResponse, or a
// form to build (getForm()).
type ControllerResponse struct {
	// Redirect is the RedirectResponse's absolute target URL; its status is 302.
	Redirect string
	// Form is the form for $this->formBuilder()->getForm().
	Form form.Form
}

// UserController is Drupal\user\Controller\UserController's one-time login routes
// (user.reset, user.reset.form, user.reset.login) and userEditPage().
type UserController struct {
	// Storage is the user storage.
	Storage AccountLoader
	// DateFormatter is date.formatter.
	DateFormatter *datetime.DateFormatter
	// Flood is flood; FloodConfig the user.flood configuration.
	Flood       flood.Backend
	FloodConfig FloodConfig
	// OneTimeAuthentication verifies the links' codes.
	OneTimeAuthentication *OneTimeAuthentication
	// RequestTime is the time service's getRequestTime().
	RequestTime func() int64
	// PasswordResetTimeout is user.settings password_reset_timeout, in seconds.
	PasswordResetTimeout int64
	// Logger is the "user" logger channel.
	Logger    logger.Logger
	Messenger messenger.Messenger
	// URL is Url::fromRoute($route, $parameters, $options)->toString().
	URL func(ctx context.Context, route string, parameters, options *phparray.Array) (string, error)
	// Session is $request->getSession().
	Session func(ctx context.Context) Session
	// ClientIP is $request->getClientIP().
	ClientIP func(ctx context.Context) string
	// Logout is user_logout(); LoginFinalize user_login_finalize().
	Logout        func(ctx context.Context) error
	LoginFinalize func(ctx context.Context, account *Account) error
}

// TypeError is PHP's \TypeError: a route parameter that cannot be passed to an int
// parameter (determineErrorRedirect()'s $timestamp). Drupal answers it with a 500.
type TypeError struct{ Message string }

func (e *TypeError) Error() string { return e.Message }

// accessDenied is AccessDeniedHttpException.
func accessDenied() error { return &routing.HTTPException{Status: 403} }

// accountNamer is the current user's getAccountName().
type accountNamer interface{ AccountName() string }

// redirect is ControllerBase::redirect(): a 302 to the route's absolute URL.
func (c *UserController) redirect(ctx context.Context, route string, parameters, options *phparray.Array) (*ControllerResponse, error) {
	if options == nil {
		options = phparray.New()
	}
	options.Set("absolute", true)
	u, err := c.URL(ctx, route, parameters, options)
	if err != nil {
		return nil, err
	}
	return &ControllerResponse{Redirect: u}, nil
}

// ResetPass is resetPass($request, $uid, $timestamp, $hash): the one-time login link
// (user.reset). In order to never disclose a reset link via a referrer header this
// controller must always return a redirect response. The parameters are the path's raw
// strings.
func (c *UserController) ResetPass(ctx context.Context, uid, timestamp, hash string) (*ControllerResponse, error) {
	var account sdk.Account = Anonymous()
	if req := sdk.FromContext(ctx); req != nil && req.User != nil {
		account = req.User
	}
	// When processing the one-time login link, we have to make sure that a user isn't
	// already logged in.
	if account.IsAuthenticated() {
		// The current user is already logged in.
		if phparray.LooseEqual(account.ID(), uid) {
			if err := c.Logout(ctx); err != nil {
				return nil, err
			}
			// We need to begin the redirect process again because logging out will
			// destroy the session.
			return c.redirect(ctx, "user.reset", phparray.Of(
				"uid", uid,
				"timestamp", timestamp,
				"hash", hash,
			), nil)
		}
		// A different user is already logged in on the computer.
		resetLinkUser, err := c.load(ctx, uid)
		if err != nil {
			return nil, err
		}
		valid := false
		if resetLinkUser != nil {
			ts, err := phpIntArgument(timestamp)
			if err != nil {
				return nil, err
			}
			valid = c.OneTimeAuthentication.VerifyHmac(resetLinkUser, ts, hash, 0)
		}
		if valid {
			logout, err := c.URL(ctx, "user.logout", nil, nil)
			if err != nil {
				return nil, err
			}
			otherUser := account.DisplayName()
			if n, ok := account.(accountNamer); ok {
				otherUser = n.AccountName()
			}
			c.Messenger.AddMessage(ctx, t(`Another user (%other_user) is already logged into the site on this computer, but you tried to use a one-time link for user %resetting_user. <a href=":logout">Log out</a> and try using the link again.`, crender.Args{
				"%other_user":     otherUser,
				"%resetting_user": resetLinkUser.Name,
				":logout":         logout,
			}), messenger.TypeWarning)
		} else {
			// Invalid one-time link specifies an unknown user.
			c.Messenger.AddMessage(ctx, t("The one-time login link you clicked is invalid.", nil), messenger.TypeError)
		}
		return c.redirect(ctx, "<front>", nil, nil)
	}

	resetLinkUser, err := c.load(ctx, uid)
	if err != nil {
		return nil, err
	}
	ts, err := phpIntArgument(timestamp)
	if err != nil {
		return nil, err
	}
	if redirect, err := c.determineErrorRedirect(ctx, resetLinkUser, ts, hash); redirect != nil || err != nil {
		return redirect, err
	}

	session := c.Session(ctx)
	if err := session.Set("pass_reset_hash", hash); err != nil {
		return nil, err
	}
	if err := session.Set("pass_reset_timeout", timestamp); err != nil {
		return nil, err
	}
	return c.redirect(ctx, "user.reset.form", phparray.Of("uid", uid), nil)
}

// GetResetPassForm is getResetPassForm($request, $uid): the confirm page (user.reset.form),
// with the hash and timestamp resetPass() put in the session.
func (c *UserController) GetResetPassForm(ctx context.Context, uid string) (*ControllerResponse, error) {
	session := c.Session(ctx)
	var timestamp, hash string
	session.Get("pass_reset_timeout", &timestamp)
	session.Get("pass_reset_hash", &hash)
	// As soon as the session variables are used they are removed to prevent the hash and
	// timestamp from being leaked unexpectedly. This could occur if the user does not
	// click on the log in button on the form.
	session.Remove("pass_reset_timeout")
	session.Remove("pass_reset_hash")
	if phpEmpty(hash) || phpEmpty(timestamp) {
		return nil, accessDenied()
	}

	account, err := c.load(ctx, uid)
	if err != nil {
		return nil, err
	}
	if account == nil || account.IsBlocked() {
		// Blocked or invalid user ID, so deny access. The parameters will be in the
		// watchdog's URL for the administrator to check.
		return nil, accessDenied()
	}

	// Time out, in seconds, until login URL expires.
	timeout := c.PasswordResetTimeout
	expirationDate := ""
	if account.Login != 0 {
		// $timestamp + $timeout: the session holds the path's numeric string.
		expirationDate = c.DateFormatter.Format(phparray.ToInt(timestamp)+timeout, "medium", "", "", "")
	}
	return &ControllerResponse{Form: &PasswordResetForm{
		User:           account,
		ExpirationDate: expirationDate,
		Timestamp:      timestamp,
		Hash:           hash,
		URL: func(ctx context.Context, route string, parameters *phparray.Array) (string, error) {
			return c.URL(ctx, route, parameters, nil)
		},
	}}, nil
}

// ResetPassLogin is resetPassLogin($uid, $timestamp, $hash, $request) (user.reset.login):
// validates the user, hash and timestamp and logs the user in; a redirect to the user edit
// form with the pass-reset-token query argument, or to user.pass with an error.
func (c *UserController) ResetPassLogin(ctx context.Context, uid, timestamp, hash string) (*ControllerResponse, error) {
	account, err := c.load(ctx, uid)
	if err != nil {
		return nil, err
	}
	ts, err := phpIntArgument(timestamp)
	if err != nil {
		return nil, err
	}
	if redirect, err := c.determineErrorRedirect(ctx, account, ts, hash); redirect != nil || err != nil {
		return redirect, err
	}

	identifier := strconv.FormatInt(account.UID, 10)
	if !c.FloodConfig.UIDOnly {
		identifier += "-" + c.ClientIP(ctx)
	}
	if err := c.Flood.Clear(ctx, "user.failed_login_user", identifier); err != nil {
		return nil, err
	}
	if err := c.Flood.Clear(ctx, "user.http_login", identifier); err != nil {
		return nil, err
	}

	if err := c.LoginFinalize(ctx, account); err != nil {
		return nil, err
	}
	if c.Logger != nil {
		c.Logger.Log(ctx, logger.Info, "User %name used one-time login link at time %timestamp.",
			phparray.Of("%name", account.DisplayName(), "%timestamp", timestamp))
	}
	c.Messenger.AddMessage(ctx, t("You have used a one-time login link. You can set your new password now.", nil), messenger.TypeStatus)
	// Let the user's password be changed without the current password check.
	token := utility.RandomBytesBase64(55)
	if err := c.Session(ctx).Set(PassResetSessionKey(account.UID), token); err != nil {
		return nil, err
	}
	// Clear any flood events for this user.
	if err := c.Flood.Clear(ctx, "user.password_request_user", uid); err != nil {
		return nil, err
	}
	return c.redirect(ctx, "entity.user.edit_form", phparray.Of("user", account.UID),
		phparray.Of("query", phparray.Of("pass-reset-token", token)))
}

// determineErrorRedirect is determineErrorRedirect($user, $timestamp, $hash): nil when the
// link is valid, else the redirect to user.pass with the error message; a 403 for an
// unknown or blocked user.
func (c *UserController) determineErrorRedirect(ctx context.Context, account *Account, timestamp int64, hash string) (*ControllerResponse, error) {
	// The current user is not logged in, so check the parameters.
	current := c.RequestTime()
	// Verify that the user exists and is active.
	if account == nil || account.IsBlocked() {
		// Blocked or invalid user ID, so deny access. The parameters will be in the
		// watchdog's URL for the administrator to check.
		return nil, accessDenied()
	}

	// Time out, in seconds, until login URL expires.
	timeout := c.PasswordResetTimeout
	// No time out for first time login.
	if account.Login != 0 && current-timestamp > timeout {
		c.Messenger.AddMessage(ctx, t("You have tried to use a one-time login link that has expired. Request a new one using the form below.", nil), messenger.TypeError)
		return c.redirect(ctx, "user.pass", nil, nil)
	} else if account.IsAuthenticated() && c.OneTimeAuthentication.VerifyHmac(account, timestamp, hash, timeout) {
		// The information provided is valid.
		return nil, nil
	}

	c.Messenger.AddMessage(ctx, t("You have tried to use a one-time login link that has either been used or is no longer valid. Request a new one using the form below.", nil), messenger.TypeError)
	return c.redirect(ctx, "user.pass", nil, nil)
}

// UserEditPage is userEditPage(): a 302 to the current user's edit form.
func (c *UserController) UserEditPage(ctx context.Context) (*ControllerResponse, error) {
	var id int64
	if req := sdk.FromContext(ctx); req != nil && req.User != nil {
		id = req.User.ID()
	}
	return c.redirect(ctx, "entity.user.edit_form", phparray.Of("user", id), nil)
}

// load is $this->userStorage->load($uid) of a path parameter: only an ID PHP keeps as an
// integer array key loads an account (ContentEntityStorageBase::cleanIds() casts "01" to 1,
// but load() then looks the result up under "01").
func (c *UserController) load(ctx context.Context, uid string) (*Account, error) {
	key, _ := phparray.NormalizeKey(uid)
	id, ok := key.(int64)
	if !ok {
		return nil, nil
	}
	return c.Storage.Load(ctx, id)
}

// PassResetSessionKey is the session key of the token that lets the account change its
// password without the current one ('pass_reset_' . $user->id()), which AccountForm checks
// against the pass-reset-token query argument.
func PassResetSessionKey(uid int64) string {
	return "pass_reset_" + strconv.FormatInt(uid, 10)
}

// IsPassReset is AccountForm::form()'s check: whether token (the pass-reset-token query
// argument) is the one resetPassLogin() stored for the account.
func IsPassReset(session Session, uid int64, token string) bool {
	if token == "" {
		return false
	}
	var value string
	if !session.Get(PassResetSessionKey(uid), &value) {
		return false
	}
	return hashEquals(value, token)
}

// ClearPassReset is AccountForm::save()'s removal of the token once the account is saved.
func ClearPassReset(session Session, uid int64) {
	session.Remove(PassResetSessionKey(uid))
}

// phpEmpty is !$value for a string: "" and "0" are false.
func phpEmpty(s string) bool { return s == "" || s == "0" }

// phpIntArgument is a string passed to an int parameter in PHP's coercive typing mode
// (UserController has no strict_types): a numeric string (leading and trailing white space
// allowed) is converted; a float string is truncated (PHP 8.1 deprecates the fractional
// part but accepts it); anything else, a leading-numeric string such as "12abc" included,
// or a float outside the int range, is a \TypeError.
func phpIntArgument(s string) (int64, error) {
	typeError := &TypeError{Message: `Drupal\user\Controller\UserController::determineErrorRedirect(): Argument #2 ($timestamp) must be of type int, string given`}
	if !phparray.IsNumeric(s) {
		return 0, typeError
	}
	trimmed := strings.Trim(s, " \t\n\r\v\f")
	if n, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		return n, nil
	}
	f, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f >= 9223372036854775808 || f < -9223372036854775808 {
		return 0, typeError
	}
	return int64(f), nil
}

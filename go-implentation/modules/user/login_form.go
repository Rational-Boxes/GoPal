package user

import (
	"context"
	"log/slog"
	"strconv"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/flood"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// UsernameMaxLength is UserInterface::USERNAME_MAX_LENGTH.
const UsernameMaxLength = 60

// Account is a user entity: the fields the login and account pages use.
type Account struct {
	UID    int64
	Name   string
	Mail   string
	Pass   string
	Status bool
	// RoleIDs are the account's roles besides "authenticated".
	RoleIDs []string
	// Permissions are the permissions the account's roles grant; Admin is a role with
	// is_admin.
	Permissions map[string]bool
	Admin       bool
	Created     int64
	Login       int64
	// Entity is the user entity the account was loaded from (nil for accounts built by
	// hand, such as Anonymous()).
	Entity *User
}

var _ sdk.Account = (*Account)(nil)

// ID is id().
func (a *Account) ID() int64 { return a.UID }

// Roles is getRoles(): "anonymous", or "authenticated" and the account's roles.
func (a *Account) Roles() []string {
	if a.UID == 0 {
		return []string{"anonymous"}
	}
	return append([]string{"authenticated"}, a.RoleIDs...)
}

// IsAuthenticated is isAuthenticated().
func (a *Account) IsAuthenticated() bool { return a.UID > 0 }

// HasPermission is hasPermission(): user 1 and admin roles have every permission.
func (a *Account) HasPermission(permission string) bool {
	return a.UID == 1 || a.Admin || a.Permissions[permission]
}

// DisplayName is getDisplayName(): the account name, "Anonymous" for user 0.
func (a *Account) DisplayName() string {
	if a.UID == 0 {
		return "Anonymous"
	}
	return a.Name
}

// IsBlocked is isBlocked().
func (a *Account) IsBlocked() bool { return !a.Status }

// Anonymous is the anonymous user (AnonymousUserSession).
func Anonymous() *Account { return &Account{UID: 0} }

// Storage is the user entity storage's part the login form uses.
type Storage interface {
	// LoadByName is loadByProperties(['name' => $name]): nil when there is none.
	LoadByName(ctx context.Context, name string) (*Account, error)
	// Load is load(): nil when there is none.
	Load(ctx context.Context, uid int64) (*Account, error)
	// SetPassword saves a new password hash (setPassword() and save()).
	SetPassword(ctx context.Context, uid int64, hash string) error
}

// FloodConfig is the user.flood configuration.
type FloodConfig struct {
	UIDOnly    bool
	IPLimit    int
	IPWindow   int
	UserLimit  int
	UserWindow int
}

// DefaultFloodConfig is user.flood as the user module installs it.
var DefaultFloodConfig = FloodConfig{IPLimit: 50, IPWindow: 3600, UserLimit: 5, UserWindow: 21600}

// FloodBlocked is the 403 page UserLoginForm::validateFinal() renders with
// renderBarePage() when flood control blocks a login.
type FloodBlocked struct {
	Message any
	Title   any
}

// LoginForm is Drupal\user\Form\UserLoginForm.
type LoginForm struct {
	Storage Storage
	Flood   flood.Backend
	// FloodConfig is the user.flood configuration.
	FloodConfig FloodConfig
	Passwords   password.Hasher
	// Finalize is user_login_finalize(): it sets the current user, regenerates the session
	// and stores the uid in it, and records the login time.
	Finalize func(ctx context.Context, account *Account) error
	// URL generates a route's URL (user.pass in messages).
	URL    func(ctx context.Context, route string) string
	Logger *slog.Logger
}

var _ form.Form = (*LoginForm)(nil)

// FormID is getFormId().
func (f *LoginForm) FormID() string { return "user_login_form" }

func t(s string, args crender.Args) any { return crender.NewFormattableMarkup(s, args) }

// BuildForm is buildForm(). The system.site cacheable dependency is not added: config
// cache tags are not wired into rendering yet.
func (f *LoginForm) BuildForm(ctx context.Context, fm *phparray.Array, state *form.State) (*phparray.Array, error) {
	fm.Set("name", phparray.Of(
		"#type", "textfield",
		"#title", t("Username", nil),
		"#size", int64(60),
		"#maxlength", int64(UsernameMaxLength),
		"#required", true,
		"#attributes", phparray.Of(
			"autocorrect", "none",
			"autocapitalize", "none",
			"spellcheck", "false",
			"autofocus", "autofocus",
			"autocomplete", "username",
		),
	))
	fm.Set("pass", phparray.Of(
		"#type", "password",
		"#title", t("Password", nil),
		"#size", int64(60),
		"#required", true,
		"#attributes", phparray.Of("autocomplete", "current-password"),
	))
	fm.Set("actions", phparray.Of(
		"#type", "actions",
		"submit", phparray.Of("#type", "submit", "#value", t("Log in", nil)),
	))
	validate, ok := fm.Value("#validate").(*phparray.Array)
	if !ok {
		validate = phparray.New()
		fm.Set("#validate", validate)
	}
	validate.Append("::validateAuthentication")
	validate.Append("::validateFinal")
	return fm, nil
}

// Handlers are the form's other handlers.
func (f *LoginForm) Handlers() map[string]form.Handler {
	return map[string]form.Handler{
		"validateAuthentication": f.validateAuthentication,
		"validateFinal":          f.validateFinal,
	}
}

// ValidateForm is FormBase::validateForm(): nothing.
func (f *LoginForm) ValidateForm(ctx context.Context, fm *phparray.Array, state *form.State) error {
	return nil
}

// SubmitForm is submitForm().
func (f *LoginForm) SubmitForm(ctx context.Context, fm *phparray.Array, state *form.State) error {
	uid, _ := state.Get("uid").(int64)
	if uid == 0 {
		return nil
	}
	account, err := f.Storage.Load(ctx, uid)
	if err != nil || account == nil {
		return err
	}
	destination := ""
	if req := sdk.FromContext(ctx); req != nil && req.HTTP != nil {
		destination = req.HTTP.PostForm.Get("destination")
	}
	if destination == "" {
		state.SetRedirect("entity.user.canonical", phparray.Of("user", account.UID), nil)
	} else {
		// $request->query->set('destination', ...): RedirectResponseSubscriber sends the user
		// there. Gopal redirects there directly, keeping it on this site.
		if strings.HasPrefix(destination, "/") && !strings.HasPrefix(destination, "//") {
			state.SetResponseRedirect(destination)
		}
	}
	return f.Finalize(ctx, account)
}

func clientIP(ctx context.Context) string {
	if req := sdk.FromContext(ctx); req != nil && req.HTTP != nil {
		host := req.HTTP.RemoteAddr
		if i := strings.LastIndex(host, ":"); i >= 0 {
			host = host[:i]
		}
		return strings.Trim(host, "[]")
	}
	return ""
}

// validateAuthentication is validateAuthentication().
func (f *LoginForm) validateAuthentication(ctx context.Context, fm *phparray.Array, state *form.State) error {
	pass := strings.TrimSpace(phparray.ScalarString(state.Value("pass", "")))
	if state.IsValueEmpty("name") || len(pass) == 0 {
		return nil
	}
	cfg := f.FloodConfig
	allowed, err := f.Flood.IsAllowed(ctx, "user.failed_login_ip", cfg.IPLimit, cfg.IPWindow, "")
	if err != nil {
		return err
	}
	if !allowed {
		state.Set("flood_control_triggered", "ip")
		return nil
	}
	name := phparray.ScalarString(state.Value("name", ""))
	account, err := f.Storage.LoadByName(ctx, name)
	if err != nil {
		return err
	}
	switch {
	case account != nil && account.IsBlocked():
		state.SetErrorByName("name", t("The username %name has not been activated or is blocked.", crender.Args{"%name": name}))
	case account != nil:
		identifier := strconv.FormatInt(account.UID, 10)
		if !cfg.UIDOnly {
			identifier += "-" + clientIP(ctx)
		}
		state.Set("flood_control_user_identifier", identifier)
		once, err := f.Flood.IsAllowed(ctx, "user.failed_login_user", 1, cfg.UserWindow, identifier)
		if err != nil {
			return err
		}
		if !once {
			ok, err := f.Flood.IsAllowed(ctx, "user.failed_login_user", cfg.UserLimit, cfg.UserWindow, identifier)
			if err != nil {
				return err
			}
			if !ok {
				state.Set("flood_control_triggered", "user")
				return nil
			}
		} else {
			state.Set("flood_control_skip_clear", "user")
		}
		authenticated, err := f.authenticateAccount(ctx, account, pass)
		if err != nil {
			return err
		}
		if authenticated {
			state.Set("uid", account.UID)
		} else {
			state.Set("uid", false)
		}
	}
	return nil
}

// authenticateAccount is UserAuthentication::authenticateAccount().
func (f *LoginForm) authenticateAccount(ctx context.Context, account *Account, pass string) (bool, error) {
	if !f.Passwords.Check(pass, account.Pass) {
		return false, nil
	}
	if f.Passwords.NeedsRehash(account.Pass) {
		if hash, ok := f.Passwords.Hash(pass); ok {
			if err := f.Storage.SetPassword(ctx, account.UID, hash); err != nil {
				return false, err
			}
		}
	}
	return true, nil
}

// validateFinal is validateFinal().
func (f *LoginForm) validateFinal(ctx context.Context, fm *phparray.Array, state *form.State) error {
	cfg := f.FloodConfig
	uid, _ := state.Get("uid").(int64)
	identifier, _ := state.Get("flood_control_user_identifier").(string)
	if uid == 0 {
		if err := f.Flood.Register(ctx, "user.failed_login_ip", cfg.IPWindow, ""); err != nil {
			return err
		}
		if identifier != "" {
			if err := f.Flood.Register(ctx, "user.failed_login_user", cfg.UserWindow, identifier); err != nil {
				return err
			}
		}
		passURL := f.URL(ctx, "user.pass")
		if triggered, _ := state.Get("flood_control_triggered").(string); triggered != "" {
			var message any
			if triggered == "user" {
				if cfg.UserLimit == 1 {
					message = t(`There has been more than one failed login attempt for this account. It is temporarily blocked. Try again later or <a href=":url">request a new password</a>.`, crender.Args{":url": passURL})
				} else {
					message = t(`There have been more than @count failed login attempts for this account. It is temporarily blocked. Try again later or <a href=":url">request a new password</a>.`, crender.Args{"@count": cfg.UserLimit, ":url": passURL})
				}
			} else {
				message = t(`Too many failed login attempts from your IP address. This IP address is temporarily blocked. Try again later or <a href=":url">request a new password</a>.`, crender.Args{":url": passURL})
			}
			state.SetResponse(&FloodBlocked{Message: message, Title: t("Login failed", nil)})
			return nil
		}
		state.SetErrorByName("name", t(`Unrecognized username or password. <a href=":password">Forgot your password?</a>`, crender.Args{":password": passURL}))
		if f.Logger != nil {
			name := phparray.ScalarString(state.Value("name", ""))
			if account, _ := f.Storage.LoadByName(ctx, name); account != nil {
				f.Logger.Info("Login attempt failed for "+name+".", "channel", "user")
			} else {
				f.Logger.Info("Login attempt failed from "+clientIP(ctx)+".", "channel", "user")
			}
		}
		return nil
	}
	if skip, _ := state.Get("flood_control_skip_clear").(string); skip == "" && identifier != "" {
		return f.Flood.Clear(ctx, "user.failed_login_user", identifier)
	}
	return nil
}

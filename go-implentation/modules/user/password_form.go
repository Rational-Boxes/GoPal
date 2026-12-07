package user

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/flood"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// EmailMaxLength is Email::EMAIL_MAX_LENGTH.
const EmailMaxLength = 254

// AccountFinder is the user storage's loadByProperties() by mail and by name.
type AccountFinder interface {
	LoadByName(ctx context.Context, name string) (*Account, error)
	LoadByMail(ctx context.Context, mail string) (*Account, error)
}

// PasswordForm is Drupal\user\Form\UserPasswordForm: the user.pass form, which mails a
// one-time login link to an account.
type PasswordForm struct {
	Storage AccountFinder
	Flood   flood.Backend
	// FloodConfig is the user.flood configuration.
	FloodConfig   FloodConfig
	NameValidator UserNameValidator
	// Notify is _user_mail_notify().
	Notify func(ctx context.Context, op string, account *Account) (*bool, error)
	// Logger is the "user" logger channel.
	Logger    logger.Logger
	Messenger messenger.Messenger
}

var _ form.Form = (*PasswordForm)(nil)

// FormID is getFormId().
func (f *PasswordForm) FormID() string { return "user_pass" }

// emailAccount is the current user's getEmail().
type emailAccount interface {
	Email() string
}

// BuildForm is buildForm().
func (f *PasswordForm) BuildForm(ctx context.Context, fm *phparray.Array, state *form.State) (*phparray.Array, error) {
	name := phparray.Of(
		"#type", "textfield",
		"#title", t("Username or email address", nil),
		"#size", int64(60),
		"#maxlength", int64(max(UsernameMaxLength, EmailMaxLength)),
		"#required", true,
		"#attributes", phparray.Of(
			"autocorrect", "off",
			"autocapitalize", "off",
			"spellcheck", "false",
			"autofocus", "autofocus",
			"autocomplete", "username",
		),
	)
	fm.Set("name", name)
	// Allow logged in users to request this also.
	req := sdk.FromContext(ctx)
	if req != nil && req.User != nil && req.User.IsAuthenticated() {
		email := ""
		if a, ok := req.User.(emailAccount); ok {
			email = a.Email()
		}
		name.Set("#type", "value")
		name.Set("#value", email)
		fm.Set("mail", phparray.Of(
			"#prefix", "<p>",
			"#markup", t("Password reset instructions will be mailed to %email. You must log out to use the password reset link in the email.", crender.Args{"%email": email}),
			"#suffix", "</p>",
		))
	} else {
		fm.Set("mail", phparray.Of(
			"#prefix", "<p>",
			"#markup", t("Password reset instructions will be sent to your registered email address.", nil),
			"#suffix", "</p>",
		))
		var query any
		if req != nil && req.HTTP != nil {
			query, _ = phparray.ParseQuery(req.HTTP.URL.RawQuery).Get("name")
		}
		name.Set("#default_value", query)
	}
	fm.Set("actions", phparray.Of(
		"#type", "actions",
		"submit", phparray.Of("#type", "submit", "#value", t("Submit", nil)),
	))
	cacheMetadata, ok := fm.Value("#cache").(*phparray.Array)
	if !ok {
		cacheMetadata = phparray.New()
		fm.Set("#cache", cacheMetadata)
	}
	contexts, ok := cacheMetadata.Value("contexts").(*phparray.Array)
	if !ok {
		contexts = phparray.New()
		cacheMetadata.Set("contexts", contexts)
	}
	contexts.Append("url.query_args")
	return fm, nil
}

// ValidateForm is validateForm().
func (f *PasswordForm) ValidateForm(ctx context.Context, fm *phparray.Array, state *form.State) error {
	cfg := f.FloodConfig
	allowed, err := f.Flood.IsAllowed(ctx, "user.password_request_ip", cfg.IPLimit, cfg.IPWindow, "")
	if err != nil {
		return err
	}
	if !allowed {
		_, err := state.SetErrorByName("name", t("Too many password recovery requests from your IP address. It is temporarily blocked. Try again later or contact the site administrator.", nil))
		return err
	}
	if err := f.Flood.Register(ctx, "user.password_request_ip", cfg.IPWindow, ""); err != nil {
		return err
	}
	// First, see if the input is possibly valid as a username.
	name := strings.Trim(phparray.ScalarString(state.Value("name", "")), " \t\n\r\x00\x0B")
	violations := f.NameValidator.ValidateName(name)
	// Usernames have a maximum length shorter than email addresses. Only print this error
	// if the input is not valid as a username or email address.
	if len(violations) > 0 && !utility.IsValidEmail(name) {
		_, err := state.SetErrorByName("name", t("The username or email address is invalid.", nil))
		return err
	}

	// Try to load by email.
	account, err := f.Storage.LoadByMail(ctx, name)
	if err != nil {
		return err
	}
	if account == nil {
		// No success, try to load by name.
		if account, err = f.Storage.LoadByName(ctx, name); err != nil {
			return err
		}
	}
	// Blocked accounts cannot request a new password.
	if account != nil && account.UID != 0 && !account.IsBlocked() {
		// Register flood events based on the uid only, so they apply for any IP address.
		// This allows them to be cleared on successful reset (from any IP).
		identifier := phparray.ScalarString(account.UID)
		allowed, err := f.Flood.IsAllowed(ctx, "user.password_request_user", cfg.UserLimit, cfg.UserWindow, identifier)
		if err != nil || !allowed {
			return err
		}
		if err := f.Flood.Register(ctx, "user.password_request_user", cfg.UserWindow, identifier); err != nil {
			return err
		}
		state.SetValueForElement(phparray.Of("#parents", phparray.List("account")), account)
	}
	return nil
}

// SubmitForm is submitForm().
func (f *PasswordForm) SubmitForm(ctx context.Context, fm *phparray.Array, state *form.State) error {
	if account, ok := state.Value("account", nil).(*Account); ok && account != nil {
		// Mail one time login URL and instructions using current language.
		result, err := f.Notify(ctx, "password_reset", account)
		if err != nil {
			return err
		}
		if result != nil && *result && f.Logger != nil {
			f.Logger.Log(ctx, logger.Info, "Password reset instructions mailed to %name at %email.",
				phparray.Of("%name", account.Name, "%email", account.Mail))
		}
	} else if f.Logger != nil {
		f.Logger.Log(ctx, logger.Info, "Password reset form was submitted with an unknown or inactive account: %name.",
			phparray.Of("%name", state.Value("name", nil)))
	}
	// Make sure the status text is displayed even if no email was sent. This message is
	// deliberately the same as the success message for privacy.
	f.Messenger.AddMessage(ctx, t("If %identifier is a valid account, an email will be sent with instructions to reset your password.",
		crender.Args{"%identifier": state.Value("name", nil)}), messenger.TypeStatus)

	state.SetRedirect("<front>", nil, nil)
	return nil
}

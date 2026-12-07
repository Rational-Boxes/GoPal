package user

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
)

// PasswordResetForm is Drupal\user\Form\UserPasswordResetForm: the confirm page of a
// one-time login link, whose button submits to user.reset.login. The fields are
// buildForm()'s extra arguments ($user, $expiration_date, $timestamp, $hash).
type PasswordResetForm struct {
	// User is the account requesting the reset.
	User *Account
	// ExpirationDate is the formatted expiration date of the link, or "" (NULL) when the
	// link does not expire (first login).
	ExpirationDate string
	// Timestamp and Hash are the link's, as they were in its path.
	Timestamp, Hash string
	// URL is Url::fromRoute($route, $parameters)->toString().
	URL func(ctx context.Context, route string, parameters *phparray.Array) (string, error)
}

var _ form.Form = (*PasswordResetForm)(nil)

// FormID is getFormId().
func (f *PasswordResetForm) FormID() string { return "user_pass_reset" }

// BuildForm is buildForm().
func (f *PasswordResetForm) BuildForm(ctx context.Context, fm *phparray.Array, state *form.State) (*phparray.Array, error) {
	if f.ExpirationDate != "" {
		fm.Set("message", phparray.Of(
			"#markup", t("<p>This is a one-time login for %user_name and will expire on %expiration_date.</p><p>Click on this button to log in to the site and change your password.</p>", crender.Args{
				"%user_name":       f.User.Name,
				"%expiration_date": f.ExpirationDate,
			}),
		))
		fm.Set("#title", t("Reset password", nil))
	} else {
		// No expiration for first time login.
		fm.Set("message", phparray.Of("#markup", t("<p>This is a one-time login for %user_name.</p><p>Click on this button to log in to the site and change your password.</p>", crender.Args{"%user_name": f.User.Name})))
		fm.Set("#title", t("Set password", nil))
	}

	fm.Set("help", phparray.Of("#markup", "<p>"+crender.NewFormattableMarkup("This login can be used only once.", nil).String()+"</p>"))
	fm.Set("actions", phparray.Of(
		"#type", "actions",
		"submit", phparray.Of(
			"#type", "submit",
			"#value", t("Log in", nil),
		),
	))
	action, err := f.URL(ctx, "user.reset.login", phparray.Of(
		"uid", f.User.UID,
		"timestamp", f.Timestamp,
		"hash", f.Hash,
	))
	if err != nil {
		return nil, err
	}
	fm.Set("#action", action)
	return fm, nil
}

// ValidateForm is FormBase::validateForm(): nothing.
func (f *PasswordResetForm) ValidateForm(ctx context.Context, fm *phparray.Array, state *form.State) error {
	return nil
}

// SubmitForm is submitForm(): nothing. This form works by submitting the hash and timestamp
// to the user.reset route with a 'login' action.
func (f *PasswordResetForm) SubmitForm(ctx context.Context, fm *phparray.Array, state *form.State) error {
	return nil
}

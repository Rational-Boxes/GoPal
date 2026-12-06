package user

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// LogoutConfirmForm is Drupal\user\Form\UserLogoutConfirm on ConfirmFormBase: the form
// /user/logout falls back to when its CSRF token is missing.
type LogoutConfirmForm struct {
	// Logout is user_logout().
	Logout func(ctx context.Context) error
}

var _ form.Form = (*LogoutConfirmForm)(nil)

// FormID is getFormId().
func (f *LogoutConfirmForm) FormID() string { return "user_logout_confirm" }

// BuildForm is ConfirmFormBase::buildForm() with the form's question, confirm text and
// cancel URL. A destination query argument for the cancel link is not supported.
func (f *LogoutConfirmForm) BuildForm(ctx context.Context, fm *phparray.Array, state *form.State) (*phparray.Array, error) {
	fm.Set("#title", t("Are you sure you want to log out?", nil))
	attrs, _ := fm.Value("#attributes").(*phparray.Array)
	if attrs == nil {
		attrs = phparray.New()
		fm.Set("#attributes", attrs)
	}
	classes, _ := attrs.Value("class").(*phparray.Array)
	if classes == nil {
		classes = phparray.New()
		attrs.Set("class", classes)
	}
	classes.Append("confirmation")
	fm.Set("description", phparray.Of("#markup", t("", nil)))
	fm.Set("confirm", phparray.Of("#type", "hidden", "#value", int64(1)))
	fm.Set("actions", phparray.Of(
		"#type", "actions",
		"submit", phparray.Of("#type", "submit", "#value", t("Log out", nil), "#button_type", "primary"),
		"cancel", phparray.Of(
			"#type", "link",
			"#title", t("Cancel", nil),
			"#attributes", phparray.Of("class", phparray.List("button", "dialog-cancel")),
			"#url", routing.FromRoute("<front>", nil, nil),
			"#cache", phparray.Of("contexts", phparray.List("url.query_args:destination")),
		),
	))
	if !fm.Has("#theme") {
		fm.Set("#theme", "confirm_form")
	}
	return fm, nil
}

// ValidateForm is FormBase::validateForm(): nothing.
func (f *LogoutConfirmForm) ValidateForm(ctx context.Context, fm *phparray.Array, state *form.State) error {
	return nil
}

// SubmitForm is submitForm().
func (f *LogoutConfirmForm) SubmitForm(ctx context.Context, fm *phparray.Array, state *form.State) error {
	if err := f.Logout(ctx); err != nil {
		return err
	}
	state.SetRedirect("<front>", nil, nil)
	return nil
}

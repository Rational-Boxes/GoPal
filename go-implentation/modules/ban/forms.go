package ban

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// AdminForm is Drupal\ban\Form\BanAdmin: the list of banned addresses and a field to ban one.
type AdminForm struct {
	Manager IPManager
}

var _ form.Form = (*AdminForm)(nil)

// FormID is getFormId().
func (f *AdminForm) FormID() string { return "ban_ip_form" }

// BuildForm is buildForm() with $default_ip from the route (ban.admin_page's {default_ip}),
// as HtmlFormController passes route parameters to buildForm()'s extra arguments.
func (f *AdminForm) BuildForm(ctx context.Context, fm *phparray.Array, state *form.State) (*phparray.Array, error) {
	defaultIP := ""
	if m := routing.CurrentMatch(ctx); m != nil {
		defaultIP = m.Parameters["default_ip"]
	}
	return f.Build(ctx, fm, state, defaultIP)
}

// Build is buildForm($form, $form_state, $default_ip).
func (f *AdminForm) Build(ctx context.Context, fm *phparray.Array, state *form.State, defaultIP string) (*phparray.Array, error) {
	rows := phparray.New()
	header := phparray.List(t("banned IP addresses", nil), t("Operations", nil))
	bans, err := f.Manager.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	for _, ban := range bans {
		links := phparray.Of("delete", phparray.Of(
			"title", t("Delete", nil),
			"url", routing.FromRoute("ban.delete", phparray.Of("ban_id", ban.IID), nil),
		))
		rows.Append(phparray.List(
			ban.IP,
			phparray.Of("data", phparray.Of(
				"#type", "operations",
				"#links", links,
			)),
		))
	}

	fm.Set("ip", phparray.Of(
		"#title", t("IP address", nil),
		"#type", "textfield",
		"#size", int64(48),
		"#maxlength", int64(40),
		"#default_value", defaultIP,
		"#description", t("Enter a valid IP address.", nil),
	))
	fm.Set("actions", phparray.Of(
		"#type", "actions",
		"submit", phparray.Of(
			"#type", "submit",
			"#value", t("Add", nil),
		),
	))
	fm.Set("ban_ip_banning_table", phparray.Of(
		"#type", "table",
		"#header", header,
		"#rows", rows,
		"#empty", t("No blocked IP addresses available.", nil),
		"#weight", int64(120),
	))
	return fm, nil
}

// trimPHP is PHP's trim() with its default characters. trim(NULL) is the empty string.
func trimPHP(v any) string {
	if v == nil {
		return ""
	}
	return strings.Trim(phparray.ScalarString(v), " \t\n\r\x00\x0B")
}

// ValidateForm is validateForm(). PHP compares the address with the client's with ==; two
// IP addresses are never numeric strings, so that is plain string equality.
func (f *AdminForm) ValidateForm(ctx context.Context, fm *phparray.Array, state *form.State) error {
	ip := trimPHP(state.Value("ip", nil))
	banned, err := f.Manager.IsBanned(ctx, ip)
	if err != nil {
		return err
	}
	switch {
	case banned:
		_, err = state.SetErrorByName("ip", t("This IP address is already banned.", nil))
	case ip == requestClientIP(ctx):
		_, err = state.SetErrorByName("ip", t("You may not ban your own IP address.", nil))
	case !validIPNoReservedRange(ip):
		_, err = state.SetErrorByName("ip", t("Enter a valid IP address.", nil))
	}
	return err
}

// SubmitForm is submitForm().
func (f *AdminForm) SubmitForm(ctx context.Context, fm *phparray.Array, state *form.State) error {
	ip := trimPHP(state.Value("ip", nil))
	if err := f.Manager.BanIP(ctx, ip); err != nil {
		return err
	}
	messenger.Messenger{}.AddMessage(ctx, t("The IP address %ip has been banned.", crender.Args{"%ip": ip}), messenger.TypeStatus)
	state.SetRedirect("ban.admin_page", nil, nil)
	return nil
}

// requestClientIP is $this->getRequest()->getClientIP().
func requestClientIP(ctx context.Context) string {
	if req := sdk.FromContext(ctx); req != nil {
		return ClientIP(req.HTTP)
	}
	return ""
}

// DeleteForm is Drupal\ban\Form\BanDelete, a confirmation form (ConfirmFormBase).
type DeleteForm struct {
	Manager IPManager
	// Logger is $this->logger('user').
	Logger *slog.Logger
}

var _ form.Form = (*DeleteForm)(nil)

// banIPKey is where the form state keeps $this->banIp: Go form objects are shared between
// requests, so the address found by buildForm() lives in the form state.
const banIPKey = "ban_ip"

// FormID is getFormId().
func (f *DeleteForm) FormID() string { return "ban_ip_delete_form" }

// BuildForm is buildForm() with $ban_id from the route (ban.delete's {ban_id}).
func (f *DeleteForm) BuildForm(ctx context.Context, fm *phparray.Array, state *form.State) (*phparray.Array, error) {
	banID := ""
	if m := routing.CurrentMatch(ctx); m != nil {
		banID = m.Parameters["ban_id"]
	}
	return f.Build(ctx, fm, state, banID)
}

// Build is buildForm($form, $form_state, $ban_id): ConfirmFormBase::buildForm() for the
// banned address, or a 404 when there is none.
func (f *DeleteForm) Build(ctx context.Context, fm *phparray.Array, state *form.State, banID string) (*phparray.Array, error) {
	ip, found, err := f.Manager.FindByID(ctx, banID)
	if err != nil {
		return nil, err
	}
	if !found {
		// throw new NotFoundHttpException().
		return nil, &form.HTTPException{Status: http.StatusNotFound}
	}
	state.Set(banIPKey, ip)
	c := &deleteConfirm{DeleteForm: f, banIP: ip}

	fm.Set("#title", c.Question())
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
	fm.Set("description", phparray.Of("#markup", c.Description()))
	fm.Set(c.FormName(), phparray.Of("#type", "hidden", "#value", int64(1)))
	var request *http.Request
	if req := sdk.FromContext(ctx); req != nil {
		request = req.HTTP
	}
	if request == nil {
		request, _ = http.NewRequest(http.MethodGet, "/", nil)
	}
	fm.Set("actions", phparray.Of(
		"#type", "actions",
		"submit", phparray.Of(
			"#type", "submit",
			"#value", c.ConfirmText(),
			"#button_type", "primary",
		),
		// No path validator: a ?destination= cancel link falls back to the cancel URL.
		"cancel", form.BuildCancelLink(c, request, nil),
	))
	if !fm.Has("#theme") {
		fm.Set("#theme", "confirm_form")
	}
	return fm, nil
}

// ValidateForm is FormBase::validateForm(): nothing.
func (f *DeleteForm) ValidateForm(ctx context.Context, fm *phparray.Array, state *form.State) error {
	return nil
}

// SubmitForm is submitForm().
func (f *DeleteForm) SubmitForm(ctx context.Context, fm *phparray.Array, state *form.State) error {
	ip := phparray.ScalarString(state.Get(banIPKey))
	if err := f.Manager.UnbanIP(ctx, ip); err != nil {
		return err
	}
	if f.Logger != nil {
		f.Logger.Info(t("Deleted %ip", crender.Args{"%ip": ip}).String(), "channel", "user", "severity", "notice")
	}
	messenger.Messenger{}.AddMessage(ctx, t("The IP address %ip was deleted.", crender.Args{"%ip": ip}), messenger.TypeStatus)
	state.SetRedirectURL((&deleteConfirm{DeleteForm: f}).CancelURL())
	return nil
}

// deleteConfirm is BanDelete's ConfirmFormInterface for one request: the form with the
// address buildForm() found ($this->banIp).
type deleteConfirm struct {
	*DeleteForm
	banIP string
}

var _ form.ConfirmForm = (*deleteConfirm)(nil)

// Question is getQuestion().
func (c *deleteConfirm) Question() any {
	return t("Are you sure you want to unblock %ip?", crender.Args{"%ip": c.banIP})
}

// ConfirmText is getConfirmText().
func (c *deleteConfirm) ConfirmText() any { return t("Delete", nil) }

// CancelURL is getCancelUrl().
func (c *deleteConfirm) CancelURL() *routing.URL {
	return routing.FromRoute("ban.admin_page", nil, nil)
}

// Description is ConfirmFormBase::getDescription().
func (c *deleteConfirm) Description() any { return t("This action cannot be undone.", nil) }

// CancelText is ConfirmFormBase::getCancelText().
func (c *deleteConfirm) CancelText() any { return t("Cancel", nil) }

// FormName is ConfirmFormBase::getFormName().
func (c *deleteConfirm) FormName() string { return "confirm" }

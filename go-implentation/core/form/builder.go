package form

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Form is FormInterface: a form's ID, its build, validation and submission. A handler named
// "::name" in #validate or #submit is the form's method of that name: ValidateForm and
// SubmitForm, or one of Handlers().
type Form interface {
	FormID() string
	BuildForm(ctx context.Context, form *phparray.Array, state *State) (*phparray.Array, error)
	ValidateForm(ctx context.Context, form *phparray.Array, state *State) error
	SubmitForm(ctx context.Context, form *phparray.Array, state *State) error
}

// HandlerProvider is a form with other "::name" handlers (validateAuthentication, ...).
type HandlerProvider interface {
	Handlers() map[string]Handler
}

// ProcessProvider is a form with "::name" #process or #after_build callbacks.
type ProcessProvider interface {
	ProcessCallbacks() map[string]ProcessFunc
}

// Handler is a form validate or submit handler.
type Handler func(ctx context.Context, form *phparray.Array, state *State) error

// ProcessFunc is an element #process or #after_build callback.
type ProcessFunc func(ctx context.Context, element *phparray.Array, state *State, completeForm *phparray.Array) (*phparray.Array, error)

// ValueFunc is an element #value_callback: the element's value from input, or from its
// defaults when input is false. nil means "no value from the callback".
type ValueFunc func(ctx context.Context, element *phparray.Array, input any, state *State) (any, error)

// ElementValidateFunc is an #element_validate callback.
type ElementValidateFunc func(ctx context.Context, element *phparray.Array, state *State, completeForm *phparray.Array) error

// CSRFToken is the csrf_token service.
type CSRFToken interface {
	Get(ctx context.Context, value string) string
	Validate(ctx context.Context, token, value string) bool
}

// Messenger is the messenger service's addMessage().
type Messenger interface {
	AddMessage(ctx context.Context, message any, typ string)
}

// URLGenerator generates the URL of a route (url_generator's generateFromRoute()).
type URLGenerator interface {
	GenerateFromRoute(ctx context.Context, name string, parameters, options *phparray.Array) (string, error)
}

// EnforcedResponse is EnforcedResponseException: building the form produced a response (a
// redirect after a successful submission), which the caller sends instead of the page.
type EnforcedResponse struct {
	// Redirect is the URL to redirect to with 303 See Other, when the response is a redirect.
	Redirect string
	// Response is the response set by the form (FormState::setResponse()): getResponse().
	Response any
}

func (e *EnforcedResponse) Error() string { return "form: enforced response" }

// AsEnforcedResponse reports whether err is an EnforcedResponse.
func AsEnforcedResponse(err error) (*EnforcedResponse, bool) {
	var e *EnforcedResponse
	ok := errors.As(err, &e)
	return e, ok
}

// Builder is Drupal\Core\Form\FormBuilder with FormValidator, FormSubmitter and
// FormErrorHandler. Not ported yet: batches, file uploads and HTMX's out-of-band build ID
// swap.
type Builder struct {
	ElementInfo render.ElementInfo
	// Callbacks resolves callbacks named by strings (#process, #value_callback,
	// #element_validate, #validate, #submit); the renderer uses the same map.
	Callbacks map[string]any
	CSRF      CSRFToken
	Messenger Messenger
	URLs      URLGenerator
	// FormCache is the form_cache service. Without one, forms are never cached.
	FormCache CacheInterface
	// Classes resolves forms given by class name (ClassResolverInterface). Without one, no
	// class exists.
	Classes ClassResolver
	// FileUploadMaxSize is getFileUploadMaxSize(); nil is Environment::getUploadMaxSize()
	// with PHP's default ini settings.
	FileUploadMaxSize func() int64
	// HTML5Validation is Settings::get('enable_html5_validation', TRUE).
	HTML5Validation bool
	// FormAlter holds hook_form_alter implementations, called with the hooks "form",
	// "form_BASE_FORM_ID" and "form_FORM_ID" as ModuleHandler::alter() does.
	FormAlter []func(ctx context.Context, hook string, form *phparray.Array, state *State, formID string) error
	Logger    *slog.Logger
}

// ClassResolver is ClassResolverInterface for forms given by class name: ClassExists() is
// PHP's class_exists() and InstanceFromDefinition() getInstanceFromDefinition().
type ClassResolver interface {
	ClassExists(class string) bool
	InstanceFromDefinition(class string) (any, error)
}

// placeholderFormAction is FormBuilder's form action placeholder.
const placeholderFormAction = "form_action_p_pvdeGsVG5zNF_XLGPTvYSKCf43t8qZYSwcfZl2uzM"

// defaultUploadMaxSize is Environment::getUploadMaxSize() with PHP's default
// upload_max_filesize (2M), which is below its default post_max_size (8M).
const defaultUploadMaxSize = 2 * 1024 * 1024

// GetFormID is getFormId(): formArg is a Form or the name of a form class, which Classes
// instantiates. The form object is set on state.
func (b *Builder) GetFormID(formArg any, state *State) (string, error) {
	className := ""
	if name, ok := formArg.(string); ok && b.Classes != nil && b.Classes.ClassExists(name) {
		instance, err := b.Classes.InstanceFromDefinition(name)
		if err != nil {
			return "", err
		}
		className = strings.TrimPrefix(name, `\`)
		formArg = instance
	}
	if name, ok := formArg.(string); ok || formArg == nil {
		return "", newException(ErrInvalidArgument, "The form class %s could not be found or loaded.", name)
	}
	f, ok := formArg.(Form)
	if !ok {
		if className == "" {
			className = fmt.Sprintf("%T", formArg)
		}
		return "", newException(ErrInvalidArgument, `The form argument %s must be an instance of \Drupal\Core\Form\FormInterface.`, className)
	}
	state.SetFormObject(f)
	if base, ok := f.(interface{ BaseFormID() string }); ok {
		state.AddBuildInfo("base_form_id", base.BaseFormID())
	}
	return f.FormID(), nil
}

// GetForm is getForm(): the form built for the current request, processing its submission.
// A successful submission returns an *EnforcedResponse error with the redirect.
func (b *Builder) GetForm(ctx context.Context, formArg any, args ...any) (*phparray.Array, error) {
	state := NewState()
	list := phparray.New()
	for _, a := range args {
		list.Append(a)
	}
	state.AddBuildInfo("args", list)
	return b.BuildForm(ctx, formArg, state)
}

// BuildForm is buildForm(). state is changed in place, as PHP's by-reference $form_state;
// when the form comes from the cache it is replaced by the state before retrieval with the
// cached state merged in.
//
// The batch_form_state session key (a form rebuilt after a batch) is not ported: Gopal has
// no batches yet.
func (b *Builder) BuildForm(ctx context.Context, formArg any, state *State) (*phparray.Array, error) {
	formID, err := b.GetFormID(formArg, state)
	if err != nil {
		return nil, err
	}
	req := sdk.FromContext(ctx)
	var httpReq *http.Request
	if req != nil {
		httpReq = req.HTTP
	}
	method := "GET"
	if httpReq != nil {
		method = httpReq.Method
	}
	state.SetRequestMethod(method)
	input := state.UserInput()
	if input == nil {
		input = requestInput(req, state.IsMethodType("get"))
		state.SetUserInput(input)
	}

	checkCache := input.Has("form_id") && input.Value("form_id") != nil &&
		phparray.LooseEqual(input.Value("form_id"), formID) && phparray.ToBool(input.Value("form_build_id"))
	var form *phparray.Array
	if checkCache {
		form, err = b.GetCache(ctx, phparray.ScalarString(input.Value("form_build_id")), state)
		if err != nil {
			return nil, err
		}
	}
	if form == nil {
		var before *State
		if checkCache {
			before = cloneState(state)
		}
		form, err = b.RetrieveForm(ctx, formID, state)
		if err != nil {
			return nil, err
		}
		if err := b.PrepareForm(ctx, formID, form, state); err != nil {
			return nil, err
		}
		if checkCache {
			cacheFormState := state.CacheableArray()
			cacheFormState.Set("always_process", state.AlwaysProcess())
			cacheFormState.Set("temporary", state.Temporary())
			*state = *before
			state.SetFormState(cacheFormState)
		}
	}

	query := url.Values{}
	if httpReq != nil {
		query = httpReq.URL.Query()
	}
	ajaxFormRequest := query.Has(AjaxFormRequest)
	if ajaxFormRequest || (httpReq != nil && httpReq.Header.Get(HTMXRequest) != "") {
		state.DisableRedirect(true)
	}

	response, err := b.ProcessForm(ctx, formID, form, state)
	if err != nil {
		return nil, err
	}

	var requestFormID any
	if query.Has("form_id") {
		requestFormID = query.Get("form_id")
	} else if httpReq != nil {
		if httpReq.PostForm == nil {
			_ = httpReq.ParseForm()
		}
		if v, ok := httpReq.PostForm["form_id"]; ok && len(v) > 0 {
			requestFormID = v[0]
		}
	}
	if ajaxFormRequest && !phparray.ToBool(requestFormID) {
		size := int64(defaultUploadMaxSize)
		if b.FileUploadMaxSize != nil {
			size = b.FileUploadMaxSize()
		}
		return nil, &BrokenPostRequestException{Size: size}
	}
	if ajaxFormRequest && state.IsProcessingInput() && phparray.LooseEqual(requestFormID, formID) {
		return nil, &AjaxException{Form: form, State: state}
	}
	if response != nil {
		enforced := &EnforcedResponse{Response: response}
		if r, ok := response.(RedirectResponse); ok {
			enforced.Redirect = r.TargetURL()
		}
		return nil, enforced
	}
	return form, nil
}

// RebuildForm is rebuildForm(): the form built again from the form object, for the next
// step of a multistep form or after an Ajax submission. oldForm may be nil.
func (b *Builder) RebuildForm(ctx context.Context, formID string, state *State, oldForm *phparray.Array) (*phparray.Array, error) {
	form, err := b.RetrieveForm(ctx, formID, state)
	if err != nil {
		return nil, err
	}
	if state.IsMethodType("POST") {
		if _, err := state.SetCached(true); err != nil {
			return nil, err
		}
	}
	if !state.HasAnyErrors() {
		render.HTMLIDs(ctx).Reset()
	}
	rebuildInfo := state.RebuildInfo()
	copyInfo, _ := rebuildInfo.Value("copy").(*phparray.Array)
	enforceOldBuildID := oldForm != nil && isset(oldForm, "#build_id") && copyInfo != nil && phparray.ToBool(copyInfo.Value("#build_id"))
	oldFormIsMutableCopy := oldForm != nil && isset(oldForm, "#build_id_old")
	if enforceOldBuildID || oldFormIsMutableCopy {
		form.Set("#build_id", oldForm.Value("#build_id"))
		if oldFormIsMutableCopy {
			form.Set("#build_id_old", oldForm.Value("#build_id_old"))
		}
	} else {
		if oldForm != nil && isset(oldForm, "#build_id") {
			form.Set("#build_id_old", oldForm.Value("#build_id"))
		}
		form.Set("#build_id", "form-"+utility.RandomBytesBase64(32))
	}
	if oldForm != nil && isset(oldForm, "#action") && copyInfo != nil && phparray.ToBool(copyInfo.Value("#action")) {
		form.Set("#action", oldForm.Value("#action"))
	}
	if err := b.PrepareForm(ctx, formID, form, state); err != nil {
		return nil, err
	}
	state.SetGroups(phparray.New())
	unprocessed := form.Copy()
	form, err = b.DoBuildForm(ctx, formID, form, state)
	if err != nil {
		return nil, err
	}
	if state.IsCached() {
		if err := b.SetCache(ctx, phparray.ScalarString(form.Value("#build_id")), unprocessed, state); err != nil {
			return nil, err
		}
	}
	return form, nil
}

// GetCache is getCache().
func (b *Builder) GetCache(ctx context.Context, formBuildID string, state *State) (*phparray.Array, error) {
	if b.FormCache == nil {
		return nil, nil
	}
	return b.FormCache.GetCache(ctx, formBuildID, state)
}

// SetCache is setCache().
func (b *Builder) SetCache(ctx context.Context, formBuildID string, form *phparray.Array, state *State) error {
	if b.FormCache == nil {
		return nil
	}
	return b.FormCache.SetCache(ctx, formBuildID, form, state)
}

// DeleteCache is deleteCache().
func (b *Builder) DeleteCache(ctx context.Context, formBuildID string) error {
	if b.FormCache == nil {
		return nil
	}
	return b.FormCache.DeleteCache(ctx, formBuildID)
}

// SubmitForm is submitForm(): a programmatic submission of formArg with state's values.
func (b *Builder) SubmitForm(ctx context.Context, formArg any, state *State, args ...any) error {
	if list, ok := state.BuildInfo().Value("args").(*phparray.Array); !ok || list.Len() == 0 {
		l := phparray.New()
		for _, a := range args {
			l.Append(a)
		}
		state.AddBuildInfo("args", l)
	}
	state.SetUserInput(state.Values())
	state.SetProgrammed(true)
	formID, err := b.GetFormID(formArg, state)
	if err != nil {
		return err
	}
	form, err := b.RetrieveForm(ctx, formID, state)
	if err != nil {
		return err
	}
	state.SetSubmitted()
	state.SetValidationEnforced(true)
	state.ClearErrors()
	if err := b.PrepareForm(ctx, formID, form, state); err != nil {
		return err
	}
	_, err = b.ProcessForm(ctx, formID, form, state)
	return err
}

// requestInput is $request->query->all() or $request->request->all().
func requestInput(req *sdk.Request, get bool) *phparray.Array {
	if req == nil || req.HTTP == nil {
		return phparray.New()
	}
	if get {
		return phparray.ParseQuery(req.HTTP.URL.RawQuery)
	}
	if req.HTTP.PostForm == nil {
		if err := req.HTTP.ParseForm(); err != nil {
			return phparray.New()
		}
	}
	return phparray.ParseQuery(req.HTTP.PostForm.Encode())
}

// RetrieveForm is retrieveForm(): the form object's buildForm().
func (b *Builder) RetrieveForm(ctx context.Context, formID string, state *State) (*phparray.Array, error) {
	state.AddBuildInfo("form_id", formID)
	form := phparray.New()
	classes := phparray.List(utility.GetClass(formID))
	if base, ok := state.BuildInfo().Value("base_form_id").(string); ok {
		classes.Append(utility.GetClass(base))
	}
	form.Set("#attributes", phparray.Of("class", classes))
	out, err := state.FormObject().BuildForm(ctx, form, state)
	if err != nil {
		return nil, err
	}
	if out == nil {
		out = phparray.New()
	}
	out.Set("#form_id", formID)
	return out, nil
}

// PrepareForm is prepareForm().
func (b *Builder) PrepareForm(ctx context.Context, formID string, form *phparray.Array, state *State) error {
	ids := render.HTMLIDs(ctx)
	form.Set("#type", "form")
	if !isset(form, "#action") {
		attached := ensure(form, "#attached")
		ensure(attached, "placeholders").Set(placeholderFormAction, phparray.Of(
			"#lazy_builder", phparray.List("form_builder:renderPlaceholderFormAction", phparray.New()),
		))
		form.Set("#action", placeholderFormAction)
	}
	if state.IsMethodType("get") && !isset(form, "#method") {
		form.Set("#method", "get")
	}
	if form.Value("#method") == "get" && !form.Has("#token") {
		form.Set("#token", false)
	}
	if !isset(form, "#build_id") {
		form.Set("#build_id", "form-"+utility.RandomBytesBase64(32))
	}
	form.Set("form_build_id", phparray.Of(
		"#type", "hidden",
		"#value", form.Value("#build_id"),
		"#id", form.Value("#build_id"),
		"#name", "form_build_id",
		"#parents", phparray.List("form_build_id"),
		"#attributes", phparray.Of("autocomplete", "off"),
	))
	if state.IsProgrammed() || (form.Has("#token") && form.Value("#token") == false) {
		form.Delete("#token")
	} else {
		ensure(ensure(form, "#cache"), "contexts").Append("user.roles:authenticated")
		if req := sdk.FromContext(ctx); req != nil && req.User != nil && req.User.IsAuthenticated() {
			placeholder := "form_token_placeholder_" + utility.HashBase64(formID)
			form.Set("#token", placeholder)
			token := phparray.Of(
				"#id", ids.UniqueID("edit-"+formID+"-form-token"),
				"#type", "token",
				"#default_value", placeholder,
				"#parents", phparray.List("form_token"),
				"#attached", phparray.Of("placeholders", phparray.Of(placeholder, phparray.Of(
					"#lazy_builder", phparray.List("form_builder:renderFormTokenPlaceholder", phparray.List(placeholder)),
				))),
			)
			if !isset(arrayOf(form.Value("#cache")), "max-age") {
				token.Set("#cache", phparray.Of("max-age", int64(0)))
			}
			form.Set("form_token", token)
		}
	}
	form.Set("form_id", phparray.Of(
		"#type", "hidden",
		"#value", formID,
		"#id", ids.UniqueID("edit-"+formID),
		"#parents", phparray.List("form_id"),
	))
	if !isset(form, "#id") {
		form.Set("#id", ids.UniqueID(formID))
		ensure(form, "#attributes").Set("data-drupal-selector", utility.GetID(formID))
	}
	addDefaults(form, b.ElementInfo.Info(ctx, "form"))
	addDefaults(form, phparray.Of("#tree", false, "#parents", phparray.New()))
	ensure(form, "#validate").Append("::validateForm")
	ensure(form, "#submit").Append("::submitForm")
	if !isset(form, "#theme") {
		theme := phparray.List(formID)
		if base, ok := state.BuildInfo().Value("base_form_id").(string); ok {
			theme.Append(base)
		}
		form.Set("#theme", theme)
	}
	ensure(ensure(form, "#cache"), "tags").Append("CACHE_MISS_IF_UNCACHEABLE_HTTP_METHOD:form")
	hooks := []string{"form"}
	if base, ok := state.BuildInfo().Value("base_form_id").(string); ok {
		hooks = append(hooks, "form_"+base)
	}
	hooks = append(hooks, "form_"+formID)
	// ModuleHandler::alter() with several hooks calls, per module, each hook in turn; Gopal's
	// alters are functions that look at the hook name.
	for _, alter := range b.FormAlter {
		for _, hook := range hooks {
			if err := alter(ctx, hook, form, state, formID); err != nil {
				return err
			}
		}
	}
	return nil
}

// RenderPlaceholderFormAction is renderPlaceholderFormAction(): the form action is the
// current request URI, without the Ajax and wrapper format query arguments.
func (b *Builder) RenderPlaceholderFormAction(ctx context.Context, args []any) (*phparray.Array, error) {
	return phparray.Of(
		"#type", "markup",
		"#markup", buildFormAction(ctx),
		"#cache", phparray.Of("contexts", phparray.List("url.path", "url.query_args")),
	), nil
}

// RenderFormTokenPlaceholder is renderFormTokenPlaceholder().
func (b *Builder) RenderFormTokenPlaceholder(ctx context.Context, args []any) (*phparray.Array, error) {
	value := ""
	if len(args) > 0 {
		value = fmt.Sprint(args[0])
	}
	return phparray.Of(
		"#markup", b.CSRF.Get(ctx, value),
		"#cache", phparray.Of("contexts", phparray.List("session")),
	), nil
}

// buildFormAction is buildFormAction().
func buildFormAction(ctx context.Context) string {
	req := sdk.FromContext(ctx)
	if req == nil || req.HTTP == nil {
		return "/"
	}
	query := phparray.ParseQuery(req.HTTP.URL.RawQuery)
	query.Delete("ajax_form")
	query.Delete("_wrapper_format")
	action := req.HTTP.URL.EscapedPath()
	if query.Len() > 0 {
		action += "?" + utility.BuildQuery(query, "")
	}
	return utility.FilterBadProtocol(action, nil)
}

// ProcessForm is processForm(): form is built, its input validated and submitted, and it is
// rebuilt or cached as needed. form is changed in place, as PHP's by-reference $form; the
// result is the response the submission produced, or nil.
func (b *Builder) ProcessForm(ctx context.Context, formID string, form *phparray.Array, state *State) (any, error) {
	state.SetValues(phparray.New())
	if state.IsMethodType("get") && state.AlwaysProcess() {
		input := state.UserInput()
		if input == nil {
			input = phparray.New()
		}
		if !isset(input, "form_build_id") {
			input.Set("form_build_id", form.Value("#build_id"))
		}
		if !isset(input, "form_id") {
			input.Set("form_id", formID)
		}
		if !isset(input, "form_token") && isset(form, "#token") {
			input.Set("form_token", b.CSRF.Get(ctx, phparray.ScalarString(form.Value("#token"))))
		}
		state.SetUserInput(input)
	}
	unprocessed := form.Copy()
	built, err := b.DoBuildForm(ctx, formID, form, state)
	if err != nil {
		return nil, err
	}
	replaceContents(form, built)
	if state.IsProcessingInput() {
		buttons := state.Buttons()
		if state.IsProgrammed() && state.TriggeringElement() == nil && len(buttons) == 1 {
			state.SetTriggeringElement(buttons[0])
		}
		if err := b.validateForm(ctx, formID, form, state); err != nil {
			return nil, err
		}
		if !state.IsRebuilding() && !state.HasAnyErrors() {
			submitted := state.IsSubmitted()
			if err := b.doSubmitForm(ctx, form, state); err != nil {
				return nil, err
			}
			// FormSubmitter::doSubmitForm() returns the response, if any, of a submitted
			// form.
			var submitResponse any
			if submitted {
				submitResponse = state.Response()
			}
			if state.IsCached() {
				if err := b.DeleteCache(ctx, phparray.ScalarString(form.Value("#build_id"))); err != nil {
					return nil, err
				}
			}
			if submitResponse != nil {
				return submitResponse, nil
			}
		}
		if state.IsProgrammed() {
			return nil, nil
		}
		if (state.IsRebuilding() || !state.IsExecuted()) && !state.HasAnyErrors() {
			state.SetRebuild(true)
			rebuilt, err := b.RebuildForm(ctx, formID, state, form)
			if err != nil {
				return nil, err
			}
			replaceContents(form, rebuilt)
		}
	}
	if !state.IsRebuilding() && state.IsCached() {
		if err := b.SetCache(ctx, phparray.ScalarString(form.Value("#build_id")), unprocessed, state); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

// DoBuildForm is doBuildForm(): element defaults, ids, input values and #process for the
// element and, recursively, its children.
func (b *Builder) DoBuildForm(ctx context.Context, formID string, element *phparray.Array, state *State) (*phparray.Array, error) {
	ids := render.HTMLIDs(ctx)
	element.Set("#processed", false)
	if t, ok := element.Value("#type").(string); ok && !phparray.ToBool(element.Value("#defaults_loaded")) {
		if info := b.ElementInfo.Info(ctx, t); info.Len() > 0 {
			addDefaults(element, info)
			element.Set("#defaults_loaded", true)
		}
	}
	addDefaults(element, phparray.Of(
		"#required", false,
		"#attributes", phparray.New(),
		"#title_display", "before",
		"#description_display", "after",
		"#errors", nil,
	))
	isForm := element.Value("#type") == "form"
	if isForm {
		state.SetCompleteForm(element)
		input := state.UserInput()
		if state.IsProgrammed() || (input != nil && input.Len() > 0 && input.Has("form_id") && phparray.LooseEqual(input.Value("form_id"), formID)) {
			state.SetProcessInput(true)
			if isset(element, "#token") {
				token := phparray.ScalarString(input.Value("form_token"))
				if token == "" || b.CSRF == nil || !b.CSRF.Validate(ctx, token, phparray.ScalarString(element.Value("#token"))) {
					b.setInvalidTokenError(state)
					state.SetInvalidToken(true)
					state.SetUserInput(phparray.New())
					if req := sdk.FromContext(ctx); req != nil && req.HTTP != nil {
						// The request's POST data and files are emptied too. PHP also overrides
						// $_POST and $_FILES, which Go does not have.
						req.HTTP.PostForm = url.Values{}
						req.HTTP.Form = req.HTTP.URL.Query()
						req.HTTP.MultipartForm = nil
					}
				}
			}
		} else {
			state.SetProcessInput(false)
		}
		element.Set("#array_parents", phparray.New())
	}
	attrs := ensure(element, "#attributes")
	if !isset(element, "#id") {
		var parts []string
		for _, p := range keysOf(element.Value("#parents")) {
			parts = append(parts, phparray.ScalarString(p))
		}
		unprocessed := "edit-" + strings.Join(parts, "-")
		element.Set("#id", ids.UniqueID(unprocessed))
		attrs.Set("data-drupal-selector", utility.GetID(unprocessed))
	} else {
		attrs.Set("data-drupal-selector", utility.GetID(phparray.ScalarString(element.Value("#id"))))
	}
	if phparray.ToBool(element.Value("#description")) {
		attrs.Set("aria-describedby", phparray.ScalarString(element.Value("#id"))+"--description")
	}
	if phparray.ToBool(element.Value("#input")) {
		if err := b.handleInputElement(ctx, formID, element, state); err != nil {
			return nil, err
		}
	}
	if process, ok := element.Value("#process").(*phparray.Array); ok && !phparray.ToBool(element.Value("#processed")) {
		for _, cb := range process.Values() {
			fn, err := b.processFunc(cb, state)
			if err != nil {
				return nil, err
			}
			out, err := fn(ctx, element, state, state.CompleteForm())
			if err != nil {
				return nil, err
			}
			replaceContents(element, out)
		}
		element.Set("#processed", true)
	}
	element.Set("#sorted", true)
	var inheritedAccess any
	if access, ok := element.Get("#access"); ok && access != nil {
		if a, isResult := access.(render.AccessResult); (isResult && !a.IsAllowed()) || access == false {
			inheritedAccess = access
		}
	}
	children, err := render.Children(element, false)
	if err != nil {
		return nil, err
	}
	count := 0
	for _, key := range children {
		child, ok := element.Value(key).(*phparray.Array)
		if !ok {
			continue
		}
		if t, ok := child.Value("#type").(string); ok && !phparray.ToBool(child.Value("#defaults_loaded")) {
			if info := b.ElementInfo.Info(ctx, t); info.Len() > 0 {
				addDefaults(child, info)
				child.Set("#defaults_loaded", true)
			}
		}
		if !isset(child, "#tree") {
			child.Set("#tree", element.Value("#tree"))
		}
		if inheritedAccess != nil {
			child.Set("#access", inheritedAccess)
		}
		for _, property := range []string{"#disabled", "#allow_focus"} {
			if isset(element, property) && !isset(child, property) {
				child.Set(property, element.Value(property))
			}
		}
		if !isset(child, "#parents") {
			if phparray.ToBool(child.Value("#tree")) && phparray.ToBool(element.Value("#tree")) {
				parents := arrayOf(element.Value("#parents")).Copy()
				parents.Append(key)
				child.Set("#parents", parents)
			} else {
				child.Set("#parents", phparray.List(key))
			}
		}
		arrayParents := arrayOf(element.Value("#array_parents")).Copy()
		arrayParents.Append(key)
		child.Set("#array_parents", arrayParents)
		if !isset(child, "#weight") {
			child.Set("#weight", float64(count)/1000)
		} else {
			element.Delete("#sorted")
		}
		built, err := b.DoBuildForm(ctx, formID, child, state)
		if err != nil {
			return nil, err
		}
		element.Set(key, built)
		count++
	}
	if after, ok := element.Value("#after_build").(*phparray.Array); ok && !isset(element, "#after_build_done") {
		for _, cb := range after.Values() {
			fn, err := b.processFunc(cb, state)
			if err != nil {
				return nil, err
			}
			out, err := fn(ctx, element, state, nil)
			if err != nil {
				return nil, err
			}
			replaceContents(element, out)
		}
		element.Set("#after_build_done", true)
	}
	if element.Value("#type") == "file" {
		state.SetHasFileElement(true)
	}
	if isForm {
		if state.HasFileElement() {
			ensure(element, "#attributes").Set("enctype", "multipart/form-data")
		}
		settings := ensure(ensure(element, "#attached"), "drupalSettings")
		ensure(settings, "ajaxTrustedUrl").Set(phparray.ScalarString(element.Value("#action")), true)
		buttons := state.Buttons()
		if !state.IsProgrammed() && state.TriggeringElement() == nil && len(buttons) > 0 {
			state.SetTriggeringElement(buttons[0])
		}
		if te := state.TriggeringElement(); te != nil {
			if v, ok := te.Value("#validate").(*phparray.Array); ok {
				state.SetValidateHandlers(v.Values())
			}
			if s, ok := te.Value("#submit").(*phparray.Array); ok {
				state.SetSubmitHandlers(s.Values())
			}
			if phparray.ToBool(te.Value("#executes_submit_callback")) {
				state.SetSubmitted()
			}
			if phparray.ToBool(te.Value("#is_button")) {
				state.SetValue(phparray.ScalarString(te.Value("#name")), te.Value("#value"))
			}
		}
	}
	return element, nil
}

// handleInputElement is handleInputElement().
func (b *Builder) handleInputElement(ctx context.Context, formID string, element *phparray.Array, state *State) error {
	if !isset(element, "#name") {
		parents := keysOf(element.Value("#parents"))
		name := ""
		if len(parents) > 0 {
			name = phparray.ScalarString(parents[0])
		}
		full := name
		if element.Value("#type") == "file" {
			full = "files[" + name + "]"
		} else if len(parents) > 1 {
			var rest []string
			for _, p := range parents[1:] {
				rest = append(rest, phparray.ScalarString(p))
			}
			full += "[" + strings.Join(rest, "][") + "]"
		}
		element.Set("#name", full)
	}
	if phparray.ToBool(element.Value("#disabled")) {
		if phparray.ToBool(element.Value("#allow_focus")) {
			ensure(element, "#attributes").Set("readonly", "readonly")
		} else {
			ensure(element, "#attributes").Set("disabled", "disabled")
		}
	}
	t := element.Value("#type")
	processInput := !phparray.ToBool(element.Value("#disabled")) && t != "item" && t != "value" &&
		((state.IsProgrammed() && state.IsBypassingProgrammedAccessChecks()) ||
			(state.IsProcessingInput() && isElementAccessible(element)))
	if !element.Has("#value") {
		valueFn, valueCallable, err := b.valueFunc(element.Value("#value_callback"))
		if err != nil {
			return err
		}
		if processInput {
			parents := keysOf(element.Value("#parents"))
			input, exists := utility.GetValue(state.UserInput(), parents)
			if !exists && !state.IsRebuilding() && !state.IsProgrammed() {
				utility.SetValue(state.UserInput(), parents, nil, true)
				exists = true
			}
			if exists {
				if !state.HasInvalidToken() || b.valueCallableIsSafe(valueCallable) {
					v, err := valueFn(ctx, element, input, state)
					if err != nil {
						return err
					}
					if v != nil {
						element.Set("#value", v)
					}
				} else {
					input = nil
				}
				if !isset(element, "#value") && input != nil {
					element.Set("#value", input)
				}
			}
			if isset(element, "#value") || phparray.ToBool(element.Value("#required")) {
				element.Set("#needs_validation", true)
			}
		}
		if !isset(element, "#value") {
			v, err := valueFn(ctx, element, false, state)
			if err != nil {
				return err
			}
			if v != nil {
				element.Set("#value", v)
			} else if !phparray.ToBool(element.Value("#has_garbage_value")) {
				if d, ok := element.Get("#default_value"); ok && d != nil {
					element.Set("#value", d)
				} else {
					element.Set("#value", "")
				}
			}
		}
	}
	if processInput {
		if elementTriggeredScriptedSubmission(element, state) {
			state.SetTriggeringElement(element)
		}
		if phparray.ToBool(element.Value("#is_button")) {
			state.SetButtons(append(state.Buttons(), element))
			if buttonWasClicked(element, state) && state.TriggeringElement() == nil {
				state.SetTriggeringElement(element)
			}
		}
	}
	if !utility.KeyExists(state.Values(), keysOf(element.Value("#parents"))) {
		state.SetValueForElement(element, element.Value("#value"))
	}
	return nil
}

func elementTriggeredScriptedSubmission(element *phparray.Array, state *State) bool {
	input := state.UserInput()
	if input == nil {
		return false
	}
	name := input.Value("_triggering_element_name")
	if phparray.ToBool(name) && phparray.LooseEqual(element.Value("#name"), name) {
		v := input.Value("_triggering_element_value")
		return !phparray.ToBool(v) || phparray.LooseEqual(v, element.Value("#value"))
	}
	return false
}

func buttonWasClicked(element *phparray.Array, state *State) bool {
	input := state.UserInput()
	name := phparray.ScalarString(element.Value("#name"))
	if input != nil && isset(input, name) && phparray.LooseEqual(input.Value(name), utility.DecodeEntities(stringOf(element.Value("#value")))) {
		return true
	}
	return phparray.ToBool(element.Value("#has_garbage_value")) && isset(element, "#value") && element.Value("#value") != ""
}

func isElementAccessible(element *phparray.Array) bool {
	access, ok := element.Get("#access")
	if !ok || access == nil {
		return true
	}
	if a, ok := access.(render.AccessResult); ok {
		return a.IsAllowed()
	}
	return access == true
}

// ---- callbacks ----------------------------------------------------------------------------

func (b *Builder) lookup(cb any) any {
	// A [class, method] callable array is the same callable as "class::method".
	if arr, ok := cb.(*phparray.Array); ok && arr.Len() == 2 {
		class, cok := arr.Value(int64(0)).(string)
		method, mok := arr.Value(int64(1)).(string)
		if cok && mok {
			cb = class + "::" + method
		}
	}
	if name, ok := cb.(string); ok {
		if fn, found := b.Callbacks[name]; found {
			return fn
		}
		return nil
	}
	return cb
}

func (b *Builder) processFunc(cb any, state *State) (ProcessFunc, error) {
	// "::name" is the form object's method (FormState::prepareCallback()).
	if name, ok := cb.(string); ok && strings.HasPrefix(name, "::") && state != nil {
		if pp, ok := state.FormObject().(ProcessProvider); ok {
			if fn, ok := pp.ProcessCallbacks()[name[2:]]; ok {
				return fn, nil
			}
		}
	}
	switch fn := b.lookup(cb).(type) {
	case ProcessFunc:
		return fn, nil
	case func(context.Context, *phparray.Array, *State, *phparray.Array) (*phparray.Array, error):
		return fn, nil
	}
	return nil, fmt.Errorf("form: unknown #process callback %v", cb)
}

// defaultValueCallback is FormElementBase::valueCallback(): no value.
func defaultValueCallback(ctx context.Context, element *phparray.Array, input any, state *State) (any, error) {
	return nil, nil
}

func (b *Builder) valueFunc(cb any) (ValueFunc, any, error) {
	if cb == nil {
		return defaultValueCallback, defaultValueCallable, nil
	}
	switch fn := b.lookup(cb).(type) {
	case ValueFunc:
		return fn, cb, nil
	case func(context.Context, *phparray.Array, any, *State) (any, error):
		return fn, cb, nil
	case nil:
		// is_callable() fails: FormElementBase::valueCallback.
		return defaultValueCallback, defaultValueCallable, nil
	}
	return nil, nil, fmt.Errorf("form: unknown #value_callback %v", cb)
}

// handler resolves a #validate or #submit callback: "::name" is the form object's method
// (FormState::prepareCallback()).
func (b *Builder) handler(cb any, state *State) (Handler, error) {
	if name, ok := cb.(string); ok && strings.HasPrefix(name, "::") {
		f := state.FormObject()
		switch name {
		case "::validateForm":
			return f.ValidateForm, nil
		case "::submitForm":
			return f.SubmitForm, nil
		}
		if hp, ok := f.(HandlerProvider); ok {
			if h, ok := hp.Handlers()[name[2:]]; ok {
				return h, nil
			}
		}
		return nil, fmt.Errorf("form: %s has no handler %s", f.FormID(), name)
	}
	switch fn := b.lookup(cb).(type) {
	case Handler:
		return fn, nil
	case func(context.Context, *phparray.Array, *State) error:
		return fn, nil
	}
	return nil, fmt.Errorf("form: unknown handler %v", cb)
}

// ---- helpers ------------------------------------------------------------------------------

func addDefaults(a, defaults *phparray.Array) {
	if defaults == nil {
		return
	}
	for k, v := range defaults.All() {
		if !a.Has(k) {
			if arr, ok := v.(*phparray.Array); ok {
				v = arr.Copy()
			}
			a.Set(k, v)
		}
	}
}

// replaceContents makes dst hold exactly src's entries ($element = $callable(...)).
func replaceContents(dst, src *phparray.Array) {
	if dst == src || src == nil {
		return
	}
	snapshot := src.Copy()
	for _, k := range dst.Keys() {
		dst.Delete(k)
	}
	for k, v := range snapshot.All() {
		dst.Set(k, v)
	}
}

func stringOf(v any) string {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	return phparray.ScalarString(v)
}

// defaultValueCallable is the value callback of elements without a callable one.
const defaultValueCallable = `\Drupal\Core\Render\Element\FormElementBase::valueCallback`

// safeCoreValueCallables is $safeCoreValueCallables: the value callbacks that are safe to
// call with the input of a form whose token is invalid.
var safeCoreValueCallables = []string{
	`Drupal\Core\Render\Element\Checkbox::valueCallback`,
	`Drupal\Core\Render\Element\Checkboxes::valueCallback`,
	`Drupal\Core\Render\Element\Email::valueCallback`,
	`Drupal\Core\Render\Element\FormElementBase::valueCallback`,
	`Drupal\Core\Render\Element\MachineName::valueCallback`,
	`Drupal\Core\Render\Element\Number::valueCallback`,
	`Drupal\Core\Render\Element\PathElement::valueCallback`,
	`Drupal\Core\Render\Element\Password::valueCallback`,
	`Drupal\Core\Render\Element\PasswordConfirm::valueCallback`,
	`Drupal\Core\Render\Element\Radio::valueCallback`,
	`Drupal\Core\Render\Element\Radios::valueCallback`,
	`Drupal\Core\Render\Element\Range::valueCallback`,
	`Drupal\Core\Render\Element\Search::valueCallback`,
	`Drupal\Core\Render\Element\Select::valueCallback`,
	`Drupal\Core\Render\Element\Tableselect::valueCallback`,
	`Drupal\Core\Render\Element\Table::valueCallback`,
	`Drupal\Core\Render\Element\Tel::valueCallback`,
	`Drupal\Core\Render\Element\Textarea::valueCallback`,
	`Drupal\Core\Render\Element\Textfield::valueCallback`,
	`Drupal\Core\Render\Element\Token::valueCallback`,
	`Drupal\Core\Render\Element\Url::valueCallback`,
	`Drupal\Core\Render\Element\Weight::valueCallback`,
}

// valueCallableIsSafe is valueCallableIsSafe(): whether the callable, by its PHP callable
// name ("Class::method" or [class, method]), is one of the safe core value callbacks. A Go
// function, like a PHP closure, has no such name and is never safe.
func (b *Builder) valueCallableIsSafe(callable any) bool {
	var name string
	switch c := callable.(type) {
	case string:
		name = c
	case *phparray.Array:
		class, cok := c.Value(int64(0)).(string)
		method, mok := c.Value(int64(1)).(string)
		if c.Len() != 2 || !cok || !mok {
			return false
		}
		name = class + "::" + method
	default:
		return false
	}
	return slices.Contains(safeCoreValueCallables, strings.TrimLeft(name, `\`))
}

// cloneState is `clone $form_state`: a copy whose arrays are copies, as PHP's arrays are
// values.
func cloneState(s *State) *State {
	c := *s
	c.SetBuildInfo(s.BuildInfo().Copy())
	c.SetRebuildInfo(s.RebuildInfo().Copy())
	c.SetStorage(s.Storage().Copy())
	c.SetTemporary(s.Temporary().Copy())
	c.SetGroups(s.Groups().Copy())
	c.SetCleanValueKeys(s.CleanValueKeys().Copy())
	c.AssignValues(s.Values().Copy())
	c.SetUserInput(s.UserInput().Copy())
	return &c
}

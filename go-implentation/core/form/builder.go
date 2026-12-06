package form

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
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
	// Response is another response set by the form (FormState::setResponse()).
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
// FormErrorHandler. Not ported yet: the form cache (rebuilds, multistep and Ajax forms),
// batches, HTMX and file uploads.
type Builder struct {
	ElementInfo render.ElementInfo
	// Callbacks resolves callbacks named by strings (#process, #value_callback,
	// #element_validate, #validate, #submit); the renderer uses the same map.
	Callbacks map[string]any
	CSRF      CSRFToken
	Messenger Messenger
	URLs      URLGenerator
	// HTML5Validation is Settings::get('enable_html5_validation', TRUE).
	HTML5Validation bool
	// FormAlter holds hook_form_alter implementations, called with the hooks "form",
	// "form_BASE_FORM_ID" and "form_FORM_ID" as ModuleHandler::alter() does.
	FormAlter []func(ctx context.Context, hook string, form *phparray.Array, state *State, formID string) error
	Logger    *slog.Logger
}

// placeholderFormAction is FormBuilder's form action placeholder.
const placeholderFormAction = "form_action_p_pvdeGsVG5zNF_XLGPTvYSKCf43t8qZYSwcfZl2uzM"

// GetForm is getForm(): the form built for the current request, processing its submission.
// A successful submission returns an *EnforcedResponse error with the redirect.
func (b *Builder) GetForm(ctx context.Context, f Form, args ...any) (*phparray.Array, error) {
	state := NewState()
	list := phparray.New()
	for _, a := range args {
		list.Append(a)
	}
	state.AddBuildInfo("args", list)
	return b.BuildForm(ctx, f, state)
}

// BuildForm is buildForm().
func (b *Builder) BuildForm(ctx context.Context, f Form, state *State) (*phparray.Array, error) {
	formID := b.getFormID(f, state)
	req := sdk.FromContext(ctx)
	method := "GET"
	if req != nil && req.HTTP != nil {
		method = req.HTTP.Method
	}
	state.SetRequestMethod(method)
	if state.UserInput() == nil {
		state.SetUserInput(requestInput(req, state.IsMethodType("get")))
	}
	form, err := b.RetrieveForm(ctx, formID, state)
	if err != nil {
		return nil, err
	}
	if err := b.PrepareForm(ctx, formID, form, state); err != nil {
		return nil, err
	}
	form, err = b.ProcessForm(ctx, formID, form, state)
	if err != nil {
		return nil, err
	}
	if r := state.Response(); r != nil {
		if url, ok := r.(redirectURL); ok {
			return nil, &EnforcedResponse{Redirect: string(url)}
		}
		return nil, &EnforcedResponse{Response: r}
	}
	return form, nil
}

// requestInput is $request->query->all() or $request->request->all().
func requestInput(req *sdk.Request, get bool) *phparray.Array {
	if req == nil || req.HTTP == nil {
		return phparray.New()
	}
	if get {
		return phparray.ParseQuery(req.HTTP.URL.RawQuery)
	}
	if err := req.HTTP.ParseForm(); err != nil {
		return phparray.New()
	}
	return phparray.ParseQuery(req.HTTP.PostForm.Encode())
}

func (b *Builder) getFormID(f Form, state *State) string {
	state.SetFormObject(f)
	if base, ok := f.(interface{ BaseFormID() string }); ok {
		state.AddBuildInfo("base_form_id", base.BaseFormID())
	}
	return f.FormID()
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

// ProcessForm is processForm().
func (b *Builder) ProcessForm(ctx context.Context, formID string, form *phparray.Array, state *State) (*phparray.Array, error) {
	state.SetValues(phparray.New())
	form, err := b.DoBuildForm(ctx, formID, form, state)
	if err != nil {
		return nil, err
	}
	if !state.IsProcessingInput() {
		return form, nil
	}
	buttons := state.Buttons()
	if state.IsProgrammed() && state.TriggeringElement() == nil && len(buttons) == 1 {
		state.SetTriggeringElement(buttons[0])
	}
	if err := b.validateForm(ctx, formID, form, state); err != nil {
		return nil, err
	}
	if !state.IsRebuilding() && !state.HasAnyErrors() {
		if err := b.doSubmitForm(ctx, form, state); err != nil {
			return nil, err
		}
		if state.Response() != nil {
			return form, nil
		}
	}
	if state.IsProgrammed() {
		return form, nil
	}
	if (state.IsRebuilding() || !state.IsExecuted()) && !state.HasAnyErrors() {
		// rebuildForm() needs the form cache, which is not ported.
		return nil, fmt.Errorf("form: %s needs a rebuild, which Gopal does not support yet", formID)
	}
	return form, nil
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
		state.SetHasFileElement()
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
		valueFn, err := b.valueFunc(element.Value("#value_callback"))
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
				if !state.HasInvalidToken() {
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

func (b *Builder) valueFunc(cb any) (ValueFunc, error) {
	if cb == nil {
		return defaultValueCallback, nil
	}
	switch fn := b.lookup(cb).(type) {
	case ValueFunc:
		return fn, nil
	case func(context.Context, *phparray.Array, any, *State) (any, error):
		return fn, nil
	case nil:
		// is_callable() fails: FormElementBase::valueCallback.
		return defaultValueCallback, nil
	}
	return nil, fmt.Errorf("form: unknown #value_callback %v", cb)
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

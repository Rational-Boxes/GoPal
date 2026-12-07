package form

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// RedirectResponse is Symfony's RedirectResponse: getTargetUrl() and getStatusCode().
type RedirectResponse interface {
	TargetURL() string
	StatusCode() int
}

// redirectURL is a redirect response a form produced: RedirectResponse($url, 303).
type redirectURL string

// TargetURL is getTargetUrl().
func (r redirectURL) TargetURL() string { return string(r) }

// StatusCode is getStatusCode(): 303 See Other.
func (r redirectURL) StatusCode() int { return http.StatusSeeOther }

// t is $this->t(): the string formatted with its arguments. Translation is not wired into
// the form API yet, so the string stays English.
func t(s string, args map[string]any) any {
	return crender.NewFormattableMarkup(s, crender.Args(args))
}

// CallableResolver is Drupal\Core\Utility\CallableResolver: it turns a callback definition
// (a name, a [object, method] pair, a Go function, or a form method from PrepareCallback)
// into something callable.
type CallableResolver interface {
	CallableFromDefinition(definition any) (any, error)
}

// formMethod is FormState::prepareCallback()'s [$form_object, $method] array: the form and
// the method name, or ok false.
func formMethod(definition any) (f Form, method string, ok bool) {
	a, isArray := definition.(*phparray.Array)
	if !isArray || a.Len() != 2 {
		return nil, "", false
	}
	values := a.Values()
	f, fok := values[0].(Form)
	method, mok := values[1].(string)
	return f, method, fok && mok
}

// stateHandler is a #validate or #submit handler that takes any form state.
type stateHandler func(ctx context.Context, form *phparray.Array, state StateInterface) error

// asHandler is a resolved #validate or #submit callable. A handler that takes a *State
// needs one.
func asHandler(c any) (stateHandler, bool) {
	switch f := c.(type) {
	case stateHandler:
		return f, true
	case func(context.Context, *phparray.Array, StateInterface) error:
		return f, true
	case Handler:
		return func(ctx context.Context, form *phparray.Array, state StateInterface) error {
			s, ok := state.(*State)
			if !ok {
				return fmt.Errorf("form: handler needs a *State, got %T", state)
			}
			return f(ctx, form, s)
		}, true
	case func(context.Context, *phparray.Array, *State) error:
		return asHandler(Handler(f))
	}
	return nil, false
}

// elementValidator is an #element_validate callback that takes any form state.
type elementValidator func(ctx context.Context, element *phparray.Array, state StateInterface, completeForm *phparray.Array) error

// asElementValidate is a resolved #element_validate callable. A callback that takes a
// *State needs one.
func asElementValidate(c any) (elementValidator, bool) {
	switch f := c.(type) {
	case func(context.Context, *phparray.Array, StateInterface, *phparray.Array) error:
		return f, true
	case ElementValidateFunc:
		return func(ctx context.Context, element *phparray.Array, state StateInterface, completeForm *phparray.Array) error {
			s, ok := state.(*State)
			if !ok {
				return fmt.Errorf("form: #element_validate callback needs a *State, got %T", state)
			}
			return f(ctx, element, s, completeForm)
		}, true
	case func(context.Context, *phparray.Array, *State, *phparray.Array) error:
		return asElementValidate(ElementValidateFunc(f))
	}
	return nil, false
}

// builderResolver resolves callbacks through the Builder's callback map, and form methods
// through the form object.
type builderResolver struct{ b *Builder }

func (r builderResolver) CallableFromDefinition(definition any) (any, error) {
	if f, method, ok := formMethod(definition); ok {
		switch method {
		case "validateForm":
			return Handler(f.ValidateForm), nil
		case "submitForm":
			return Handler(f.SubmitForm), nil
		}
		if hp, ok := f.(HandlerProvider); ok {
			if h, ok := hp.Handlers()[method]; ok {
				return h, nil
			}
		}
		return nil, fmt.Errorf("form: %s has no handler ::%s", f.FormID(), method)
	}
	if fn := r.b.lookup(definition); fn != nil {
		return fn, nil
	}
	return nil, fmt.Errorf("form: unknown callback %v", definition)
}

// ---- FormValidator -------------------------------------------------------------------------

// ErrorHandler is FormErrorHandlerInterface.
type ErrorHandler interface {
	HandleFormErrors(ctx context.Context, form *phparray.Array, state StateInterface)
}

// FormValidator is Drupal\Core\Form\FormValidator. Translation is not wired into the form
// API yet, so messages stay English.
type FormValidator struct {
	CSRF         CSRFToken
	Logger       *slog.Logger
	ErrorHandler ErrorHandler
	Resolver     CallableResolver

	// Test seams standing in for PHPUnit partial mocks of the protected methods.
	doValidateFormHook          func(ctx context.Context, elements *phparray.Array, state StateInterface, formID string) error
	executeValidateHandlersHook func(ctx context.Context, form *phparray.Array, state StateInterface) error
}

// ExecuteValidateHandlers is executeValidateHandlers().
func (v *FormValidator) ExecuteValidateHandlers(ctx context.Context, form *phparray.Array, state StateInterface) error {
	if v.executeValidateHandlersHook != nil {
		return v.executeValidateHandlersHook(ctx, form, state)
	}
	// If there was a button pressed, use its handlers.
	handlers := state.ValidateHandlers()
	// Otherwise, check for a form-level handler.
	if len(handlers) == 0 && isset(form, "#validate") {
		if a, ok := form.Value("#validate").(*phparray.Array); ok {
			handlers = a.Values()
		}
	}
	for _, callback := range handlers {
		c, err := v.Resolver.CallableFromDefinition(state.PrepareCallback(callback))
		if err != nil {
			return err
		}
		h, ok := asHandler(c)
		if !ok {
			return errUnknownCallback("#validate", callback)
		}
		if err := h(ctx, form, state); err != nil {
			return err
		}
	}
	return nil
}

// ValidateForm is validateForm().
func (v *FormValidator) ValidateForm(ctx context.Context, formID string, form *phparray.Array, state StateInterface) error {
	// If this form is flagged to always validate, ensure that previous runs of validation
	// are ignored.
	if state.IsValidationEnforced() {
		state.SetValidationComplete(false)
	}
	// If this form has completed validation, do not validate again.
	if state.IsValidationComplete() {
		return nil
	}
	// If the session token was set by prepareForm(), ensure that it matches the current
	// user's session.
	if isset(form, "#token") {
		token := phparray.ScalarString(state.Value("form_token", nil))
		if v.CSRF == nil || !v.CSRF.Validate(ctx, token, phparray.ScalarString(form.Value("#token"))) || state.HasInvalidToken() {
			if err := v.SetInvalidTokenError(state); err != nil {
				return err
			}
			// Stop here and don't run any further validation handlers.
			v.finalizeValidation(ctx, form, state)
			return nil
		}
	}
	// Recursively validate each form element.
	if err := v.doValidateForm(ctx, form, state, formID); err != nil {
		return err
	}
	v.finalizeValidation(ctx, form, state)
	v.handleErrorsWithLimitedValidation(state)
	return nil
}

// SetInvalidTokenError is setInvalidTokenError().
func (v *FormValidator) SetInvalidTokenError(state StateInterface) error {
	_, err := state.SetErrorByName("form_token", t("The form has become outdated. Press the back button, copy any unsaved work in the form, and then reload the page.", nil))
	return err
}

// handleErrorsWithLimitedValidation is handleErrorsWithLimitedValidation(): with limited
// validation, only the values that passed validation are left for submit callbacks.
func (v *FormValidator) handleErrorsWithLimitedValidation(state StateInterface) {
	te := state.TriggeringElement()
	if te == nil {
		return
	}
	limit, ok := te.Get("#limit_validation_errors")
	if !ok || limit == nil || limit == false {
		return
	}
	values := phparray.New()
	if sections, ok := limit.(*phparray.Array); ok {
		for _, section := range sections.Values() {
			// If the section exists within the values, even if the value is NULL, copy it.
			parents := keysOf(section)
			if value, exists := utility.GetValue(state.Values(), parents); exists {
				utility.SetValue(values, parents, copyValue(value), false)
			}
		}
	}
	// A button's #value does not require validation, so the value of the clicked button is
	// retained in its normal locations.
	if phparray.ToBool(te.Value("#is_button")) {
		buttonValue := te.Value("#value")
		parents := keysOf(te.Value("#parents"))
		if !utility.KeyExists(values, parents) {
			if got, _ := utility.GetValue(state.Values(), parents); phparray.Identical(got, buttonValue) {
				utility.SetValue(values, parents, buttonValue, false)
			}
		}
		name := te.Value("#name")
		if !isset(values, name) && phparray.Identical(state.Value(name, nil), buttonValue) {
			values.Set(name, buttonValue)
		}
	}
	state.SetValues(values)
}

func copyValue(v any) any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Copy()
	}
	return v
}

// finalizeValidation is finalizeValidation().
func (v *FormValidator) finalizeValidation(ctx context.Context, form *phparray.Array, state StateInterface) {
	// Delegate handling of form errors to a service.
	if v.ErrorHandler != nil {
		v.ErrorHandler.HandleFormErrors(ctx, form, state)
	}
	// Mark this form as validated.
	state.SetValidationComplete(true)
}

// doValidateForm is doValidateForm(); formID is "" for elements below the form (NULL).
func (v *FormValidator) doValidateForm(ctx context.Context, elements *phparray.Array, state StateInterface, formID string) error {
	if v.doValidateFormHook != nil {
		return v.doValidateFormHook(ctx, elements, state, formID)
	}
	return v.validateElements(ctx, elements, state, formID, true)
}

func (v *FormValidator) validateElements(ctx context.Context, elements *phparray.Array, state StateInterface, formID string, isForm bool) error {
	// Recurse through all children, sorting a copy so that the order of error messages
	// matches the order of elements in the form.
	children, err := render.Children(elements.Copy(), true)
	if err != nil {
		return err
	}
	for _, key := range children {
		if child, ok := elements.Value(key).(*phparray.Array); ok && child.Len() > 0 {
			if err := v.validateElements(ctx, child, state, "", false); err != nil {
				return err
			}
		}
	}

	// Validate the current input.
	if !phparray.ToBool(elements.Value("#validated")) {
		// The following errors are always shown.
		if isset(elements, "#needs_validation") {
			if err := v.performRequiredValidation(elements, state); err != nil {
				return err
			}
		}

		// Set up the limited validation for errors.
		state.SetLimitValidationErrors(determineLimitValidationErrors(state))

		// Make sure a value is passed when the field is required.
		checked, empty := false, false
		if isset(elements, "#needs_validation") && phparray.ToBool(elements.Value("#required")) {
			checked = true
			switch x := elements.Value("#value").(type) {
			case nil:
				empty = true
			case *phparray.Array:
				empty = x.Len() == 0
			case string:
				empty = utf8.RuneCountInString(strings.Trim(x, " \t\n\r\x00\x0B")) == 0
			case int64:
				empty = x == 0
			}
			if empty {
				// Flag this element as #required_but_empty to allow #element_validate
				// handlers to set a custom required error message.
				elements.Set("#required_but_empty", true)
			}
		}

		if isForm {
			// Call user-defined form level validators.
			if err := v.ExecuteValidateHandlers(ctx, elements, state); err != nil {
				return err
			}
		} else if isset(elements, "#element_validate") {
			// Call any element-specific validators.
			if ev, ok := elements.Value("#element_validate").(*phparray.Array); ok {
				for _, callback := range ev.Values() {
					completeForm := state.CompleteForm()
					c, err := v.Resolver.CallableFromDefinition(state.PrepareCallback(callback))
					if err != nil {
						return err
					}
					fn, ok := asElementValidate(c)
					if !ok {
						return errUnknownCallback("#element_validate", callback)
					}
					if err := fn(ctx, elements, state, completeForm); err != nil {
						return err
					}
				}
			}
		}

		// Ensure that a #required form error is thrown, regardless of whether
		// #element_validate handlers changed any properties.
		if checked && empty {
			var err error
			switch {
			case isset(elements, "#required_error"):
				_, err = state.SetError(elements, elements.Value("#required_error"))
			case isset(elements, "#title"):
				_, err = state.SetError(elements, t("@name field is required.", map[string]any{"@name": elements.Value("#title")}))
			default:
				_, err = state.SetError(elements, "")
			}
			if err != nil {
				return err
			}
		}
		elements.Set("#validated", true)
	}

	// Done validating this element, so turn off error suppression.
	state.SetLimitValidationErrors(nil)
	return nil
}

// performRequiredValidation is performRequiredValidation().
func (v *FormValidator) performRequiredValidation(elements *phparray.Array, state StateInterface) error {
	// Verify that the value is not longer than #maxlength.
	if isset(elements, "#maxlength") {
		value := stringOf(elements.Value("#value"))
		if length := int64(utf8.RuneCountInString(value)); phparray.Compare(length, elements.Value("#maxlength")) > 0 {
			if _, err := state.SetError(elements, t("@name cannot be longer than %max characters but is currently %length characters long.", map[string]any{
				"@name": elementName(elements), "%max": elements.Value("#maxlength"), "%length": length,
			})); err != nil {
				return err
			}
		}
	}

	if isset(elements, "#options") && isset(elements, "#value") {
		name := elementName(elements)
		var options *phparray.Array
		if phparray.LooseEqual(elements.Value("#type"), "select") {
			options = FlattenOptions(arrayOf(elements.Value("#options")))
		} else {
			options = arrayOf(elements.Value("#options"))
		}
		value := elements.Value("#value")
		if arr, ok := value.(*phparray.Array); ok {
			list := arr.Values()
			if typ := elements.Value("#type"); phparray.LooseEqual(typ, "checkboxes") || phparray.LooseEqual(typ, "tableselect") {
				list = arr.Keys()
			}
			for _, item := range list {
				if !isScalar(item) {
					args := map[string]any{"%name": name, "%type": gettype(item)}
					if _, err := state.SetError(elements, t("The submitted value type %type in the %name element is not allowed.", args)); err != nil {
						return err
					}
					v.logError("The submitted value type %type in the %name element is not allowed.", args)
					continue
				}
				if !isset(options, item) {
					args := map[string]any{"%name": name, "%choice": item}
					if _, err := state.SetError(elements, t("The submitted value %choice in the %name element is not allowed.", args)); err != nil {
						return err
					}
					v.logError("The submitted value %choice in the %name element is not allowed.", args)
				}
			}
		} else if phparray.LooseEqual(elements.Value("#type"), "select") && !phparray.ToBool(elements.Value("#multiple")) &&
			phparray.ToBool(elements.Value("#required")) && !isset(elements, "#default_value") &&
			phparray.Identical(value, elements.Value("#empty_value")) {
			// Required select fields without a #default_value get an empty first option; its
			// value is reset to NULL to trigger the regular #required handling.
			elements.Set("#value", nil)
			state.SetValueForElement(elements, nil)
		} else if !isset(options, value) {
			args := map[string]any{"%name": name, "%choice": value}
			if _, err := state.SetError(elements, t("The submitted value %choice in the %name element is not allowed.", args)); err != nil {
				return err
			}
			v.logError("The submitted value %choice in the %name element is not allowed.", args)
		}
	}
	return nil
}

// elementName is empty($elements['#title']) ? $elements['#parents'][0] : $elements['#title'].
func elementName(elements *phparray.Array) any {
	if title := elements.Value("#title"); phparray.ToBool(title) {
		return title
	}
	if p := keysOf(elements.Value("#parents")); len(p) > 0 {
		return p[0]
	}
	return nil
}

// logError is $this->logger->error($message, $context).
func (v *FormValidator) logError(message string, args map[string]any) {
	if v.Logger == nil {
		return
	}
	attrs := make([]any, 0, 2*len(args))
	for _, k := range []string{"%name", "%type", "%choice"} {
		if a, ok := args[k]; ok {
			attrs = append(attrs, k, a)
		}
	}
	v.Logger.Error(message, attrs...)
}

func isScalar(v any) bool {
	switch v.(type) {
	case string, int64, int, float64, bool:
		return true
	}
	return false
}

// gettype is PHP's gettype() for the values a form holds.
func gettype(v any) string {
	switch v.(type) {
	case nil:
		return "NULL"
	case *phparray.Array:
		return "array"
	case string:
		return "string"
	case int64, int:
		return "integer"
	case float64:
		return "double"
	case bool:
		return "boolean"
	}
	return "object"
}

// determineLimitValidationErrors is determineLimitValidationErrors().
func determineLimitValidationErrors(state StateInterface) *phparray.Array {
	te := state.TriggeringElement()
	if te == nil {
		return nil
	}
	if limit, ok := te.Get("#limit_validation_errors"); ok && limit != nil && limit != false &&
		!(state.IsSubmitted() && !isset(te, "#submit")) {
		a, _ := limit.(*phparray.Array)
		return a
	}
	if !isset(te, "#limit_validation_errors") && !state.IsSubmitted() {
		return phparray.New()
	}
	return nil
}

// ---- FormSubmitter -------------------------------------------------------------------------

// FormSubmitter is Drupal\Core\Form\FormSubmitter. Batches are not ported.
type FormSubmitter struct {
	URLs     URLGenerator
	Resolver CallableResolver
}

// DoSubmitForm is doSubmitForm(): the response to send, if any.
//
// The response is a Response or a RedirectResponse.
func (s *FormSubmitter) DoSubmitForm(ctx context.Context, form *phparray.Array, state StateInterface) (any, error) {
	if !state.IsSubmitted() {
		return nil, nil
	}
	// Execute form submit handlers.
	if err := s.ExecuteSubmitHandlers(ctx, form, state); err != nil {
		return nil, err
	}
	// Set a flag to indicate the form has been processed and executed.
	state.SetExecuted()

	// If no response has been set, process the form redirect.
	if state.Response() == nil {
		redirect, err := s.RedirectForm(ctx, state)
		if err != nil {
			return nil, err
		}
		if redirect != nil {
			state.SetResponse(redirect)
		}
	}
	// If a response was set, return it instead of continuing.
	switch r := state.Response().(type) {
	case Response, RedirectResponse:
		return r, nil
	}
	return nil, nil
}

// ExecuteSubmitHandlers is executeSubmitHandlers().
func (s *FormSubmitter) ExecuteSubmitHandlers(ctx context.Context, form *phparray.Array, state StateInterface) error {
	// If there was a button pressed, use its handlers.
	handlers := state.SubmitHandlers()
	// Otherwise, check for a form-level handler.
	if len(handlers) == 0 {
		if a, ok := form.Value("#submit").(*phparray.Array); ok && a.Len() > 0 {
			handlers = a.Values()
		}
	}
	for _, callback := range handlers {
		c, err := s.Resolver.CallableFromDefinition(state.PrepareCallback(callback))
		if err != nil {
			return err
		}
		h, ok := asHandler(c)
		if !ok {
			return errUnknownCallback("#submit", callback)
		}
		if err := h(ctx, form, state); err != nil {
			return err
		}
	}
	return nil
}

// RedirectForm is redirectForm(): the redirect response for the form's redirect, nil when
// there is none. RedirectResponseSubscriber::setIgnoreDestination() is not ported.
func (s *FormSubmitter) RedirectForm(ctx context.Context, state StateInterface) (RedirectResponse, error) {
	redirect := state.Redirect()
	// Allow using redirect responses directly if needed.
	if r, ok := redirect.(RedirectResponse); ok {
		return r, nil
	}
	url := ""
	switch r := redirect.(type) {
	case *routing.URL:
		// Check for a route-based redirection: $redirect->setAbsolute()->toString().
		r.SetOption("absolute", true)
		if r.IsExternal() {
			u, err := r.ToString(ctx)
			if err != nil {
				return nil, err
			}
			url = u
		} else {
			u, err := s.URLs.GenerateFromRoute(ctx, r.RouteName(), r.RouteParameters(), r.Options())
			if err != nil {
				return nil, err
			}
			url = u
		}
	case nil:
		// If no redirect was specified, redirect to the current path.
		query := phparray.New()
		if req := requestOf(ctx); req != nil {
			query = phparray.ParseQuery(req.URL.RawQuery)
		}
		u, err := s.URLs.GenerateFromRoute(ctx, "<current>", phparray.New(), phparray.Of("query", query, "absolute", true))
		if err != nil {
			return nil, err
		}
		url = u
	}
	if url != "" {
		// According to RFC 7231, 303 See Other must be used.
		return redirectURL(url), nil
	}
	return nil, nil
}

// ---- Builder glue --------------------------------------------------------------------------

// validator is the form_validator service the Builder uses.
func (b *Builder) validator() *FormValidator {
	return &FormValidator{
		CSRF:         b.CSRF,
		Logger:       b.Logger,
		ErrorHandler: &FormErrorHandler{Messenger: b.Messenger},
		Resolver:     builderResolver{b},
	}
}

// submitter is the form_submitter service the Builder uses.
func (b *Builder) submitter() *FormSubmitter {
	return &FormSubmitter{URLs: b.URLs, Resolver: builderResolver{b}}
}

// setInvalidTokenError is FormValidator::setInvalidTokenError().
func (b *Builder) setInvalidTokenError(state StateInterface) {
	b.validator().SetInvalidTokenError(state)
}

// validateForm is FormValidator::validateForm().
func (b *Builder) validateForm(ctx context.Context, formID string, form *phparray.Array, state StateInterface) error {
	return b.validator().ValidateForm(ctx, formID, form, state)
}

// doSubmitForm is FormSubmitter::doSubmitForm().
func (b *Builder) doSubmitForm(ctx context.Context, form *phparray.Array, state StateInterface) error {
	_, err := b.submitter().DoSubmitForm(ctx, form, state)
	return err
}

func errUnknownCallback(kind string, cb any) error {
	return fmt.Errorf("form: unknown %s callback %v", kind, cb)
}

// requestOf is the current HTTP request.
func requestOf(ctx context.Context) *http.Request {
	if r := sdk.FromContext(ctx); r != nil {
		return r.HTTP
	}
	return nil
}

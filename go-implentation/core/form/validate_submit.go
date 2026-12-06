package form

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// redirectURL is a redirect response a form produced: RedirectResponse($url, 303).
type redirectURL string

// t is $this->t(): the string formatted with its arguments. Translation is not wired into
// the form API yet, so the string stays English.
func t(s string, args map[string]any) any {
	return crender.NewFormattableMarkup(s, crender.Args(args))
}

// setInvalidTokenError is FormValidator::setInvalidTokenError().
func (b *Builder) setInvalidTokenError(state *State) {
	state.SetErrorByName("form_token", t("The form has become outdated. Press the back button, copy any unsaved work in the form, and then reload the page.", nil))
}

// validateForm is FormValidator::validateForm().
func (b *Builder) validateForm(ctx context.Context, formID string, form *phparray.Array, state *State) error {
	if state.IsValidationEnforced() {
		state.SetValidationComplete(false)
	}
	if state.IsValidationComplete() {
		return nil
	}
	if isset(form, "#token") {
		token := phparray.ScalarString(state.Value("form_token", ""))
		if b.CSRF == nil || !b.CSRF.Validate(ctx, token, phparray.ScalarString(form.Value("#token"))) || state.HasInvalidToken() {
			b.setInvalidTokenError(state)
			b.finalizeValidation(ctx, form, state)
			return nil
		}
	}
	if err := b.doValidateForm(ctx, form, state, formID); err != nil {
		return err
	}
	b.finalizeValidation(ctx, form, state)
	// handleErrorsWithLimitedValidation() only matters for #limit_validation_errors buttons,
	// which Gopal's forms do not use yet.
	return nil
}

// finalizeValidation is finalizeValidation() with FormErrorHandler::handleFormErrors().
func (b *Builder) finalizeValidation(ctx context.Context, form *phparray.Array, state *State) {
	if state.Errors().Len() > 0 {
		if b.Messenger != nil {
			for _, e := range state.Errors().Values() {
				b.Messenger.AddMessage(ctx, e, "error")
			}
		}
		b.setElementErrorsFromFormState(form, state, form)
	}
	state.SetValidationComplete(true)
}

// setElementErrorsFromFormState is FormErrorHandler::setElementErrorsFromFormState(),
// without #group handling.
func (b *Builder) setElementErrorsFromFormState(form *phparray.Array, state *State, elements *phparray.Array) {
	children, _ := render.Children(elements, false)
	for _, key := range children {
		child, ok := elements.Value(key).(*phparray.Array)
		if !ok || child.Len() == 0 {
			continue
		}
		b.setElementErrorsFromFormState(form, state, child)
		childrenErrors := phparray.New()
		if ce, ok := child.Value("#children_errors").(*phparray.Array); ok {
			childrenErrors = ce.Copy()
		}
		if e := child.Value("#errors"); phparray.ToBool(e) {
			var parts []string
			for _, p := range keysOf(child.Value("#array_parents")) {
				parts = append(parts, phparray.ScalarString(p))
			}
			childrenErrors.Set(strings.Join(parts, "]["), e)
		}
		if existing, ok := elements.Value("#children_errors").(*phparray.Array); ok && existing.Len() > 0 {
			addDefaults(existing, childrenErrors)
		} else {
			elements.Set("#children_errors", childrenErrors)
		}
	}
	elements.Set("#errors", state.Error(elements))
}

// doValidateForm is FormValidator::doValidateForm().
func (b *Builder) doValidateForm(ctx context.Context, elements *phparray.Array, state *State, formID string) error {
	children, err := render.Children(elements.Copy(), true)
	if err != nil {
		return err
	}
	for _, key := range children {
		if child, ok := elements.Value(key).(*phparray.Array); ok && child.Len() > 0 {
			if err := b.doValidateForm(ctx, child, state, ""); err != nil {
				return err
			}
		}
	}
	if !phparray.ToBool(elements.Value("#validated")) {
		if elements.Has("#needs_validation") {
			b.performRequiredValidation(elements, state)
		}
		state.SetLimitValidationErrors(determineLimitValidationErrors(state))
		empty := false
		checked := false
		if elements.Has("#needs_validation") && phparray.ToBool(elements.Value("#required")) {
			checked = true
			v := elements.Value("#value")
			switch x := v.(type) {
			case nil:
				empty = true
			case *phparray.Array:
				empty = x.Len() == 0
			case string:
				empty = utf8.RuneCountInString(strings.TrimSpace(x)) == 0
			case int64:
				empty = x == 0
			case int:
				empty = x == 0
			}
			if empty {
				elements.Set("#required_but_empty", true)
			}
		}
		if formID != "" {
			if err := b.executeValidateHandlers(ctx, elements, state); err != nil {
				return err
			}
		} else if ev, ok := elements.Value("#element_validate").(*phparray.Array); ok {
			for _, cb := range ev.Values() {
				var fn ElementValidateFunc
				switch f := b.lookup(cb).(type) {
				case ElementValidateFunc:
					fn = f
				case func(context.Context, *phparray.Array, *State, *phparray.Array) error:
					fn = f
				default:
					return errUnknownCallback("#element_validate", cb)
				}
				if err := fn(ctx, elements, state, state.CompleteForm()); err != nil {
					return err
				}
			}
		}
		if checked && empty {
			switch {
			case isset(elements, "#required_error"):
				state.SetError(elements, elements.Value("#required_error"))
			case isset(elements, "#title"):
				state.SetError(elements, t("@name field is required.", map[string]any{"@name": elements.Value("#title")}))
			default:
				state.SetError(elements, "")
			}
		}
		elements.Set("#validated", true)
	}
	state.SetLimitValidationErrors(nil)
	return nil
}

// performRequiredValidation is performRequiredValidation(): #maxlength (#options are not
// ported yet).
func (b *Builder) performRequiredValidation(elements *phparray.Array, state *State) {
	if max, ok := elements.Get("#maxlength"); ok && max != nil {
		value := stringOf(elements.Value("#value"))
		if length := int64(utf8.RuneCountInString(value)); length > phparray.ToInt(max) {
			name := elements.Value("#title")
			if !phparray.ToBool(name) {
				name = keysOf(elements.Value("#parents"))[0]
			}
			state.SetError(elements, t("@name cannot be longer than %max characters but is currently %length characters long.", map[string]any{
				"@name": name, "%max": max, "%length": length,
			}))
		}
	}
}

// determineLimitValidationErrors is determineLimitValidationErrors().
func determineLimitValidationErrors(state *State) *phparray.Array {
	te := state.TriggeringElement()
	if te == nil {
		return nil
	}
	if limit, ok := te.Get("#limit_validation_errors"); ok && limit != nil && limit != false &&
		!(state.IsSubmitted() && !isset(te, "#submit")) {
		a, _ := limit.(*phparray.Array)
		return a
	}
	if !te.Has("#limit_validation_errors") && !state.IsSubmitted() {
		return phparray.New()
	}
	return nil
}

// executeValidateHandlers is FormValidator::executeValidateHandlers().
func (b *Builder) executeValidateHandlers(ctx context.Context, form *phparray.Array, state *State) error {
	handlers := state.ValidateHandlers()
	if len(handlers) == 0 {
		if v, ok := form.Value("#validate").(*phparray.Array); ok {
			handlers = v.Values()
		}
	}
	for _, cb := range handlers {
		h, err := b.handler(cb, state)
		if err != nil {
			return err
		}
		if err := h(ctx, form, state); err != nil {
			return err
		}
	}
	return nil
}

// doSubmitForm is FormSubmitter::doSubmitForm() and redirectForm().
func (b *Builder) doSubmitForm(ctx context.Context, form *phparray.Array, state *State) error {
	if !state.IsSubmitted() {
		return nil
	}
	handlers := state.SubmitHandlers()
	if len(handlers) == 0 {
		if s, ok := form.Value("#submit").(*phparray.Array); ok {
			handlers = s.Values()
		}
	}
	for _, cb := range handlers {
		h, err := b.handler(cb, state)
		if err != nil {
			return err
		}
		if err := h(ctx, form, state); err != nil {
			return err
		}
	}
	state.SetExecuted()
	if state.Response() == nil && !state.IsRedirectDisabled() {
		url, err := b.redirectForm(ctx, state)
		if err != nil {
			return err
		}
		if url != "" {
			state.SetResponse(redirectURL(url))
		}
	}
	return nil
}

// redirectForm is FormSubmitter::redirectForm(): the absolute URL to redirect to, the
// current page when the form set none.
func (b *Builder) redirectForm(ctx context.Context, state *State) (string, error) {
	r := state.RedirectTarget()
	options := phparray.Of("absolute", true)
	if r == nil {
		if req := requestOf(ctx); req != nil {
			options.Set("query", phparray.ParseQuery(req.URL.RawQuery))
		}
		return b.URLs.GenerateFromRoute(ctx, "<current>", phparray.New(), options)
	}
	if r.Options != nil {
		for k, v := range r.Options.All() {
			options.Set(k, v)
		}
	}
	params := r.Parameters
	if params == nil {
		params = phparray.New()
	}
	return b.URLs.GenerateFromRoute(ctx, r.Route, params, options)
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

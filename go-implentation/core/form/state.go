package form

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// State is Drupal\Core\Form\FormState: everything about one build and submission of a form.
// Ported so far: what FormBuilder, FormValidator and FormSubmitter use for forms without
// caching, batches or Ajax.
type State struct {
	buildInfo     *phparray.Array
	formObject    Form
	method        string
	requestMethod string
	userInput     *phparray.Array
	values        *phparray.Array
	storage       *phparray.Array
	errors        *phparray.Array

	alwaysProcess, processInput, programmed, bypassProgrammedAccessChecks        bool
	submitted, executed, rebuild, cached, validationEnforced, validationComplete bool
	invalidToken, hasFileElement, disableRedirect                                bool

	completeForm      *phparray.Array
	groups            *phparray.Array
	buttons           []*phparray.Array
	triggeringElement *phparray.Array
	validateHandlers  []any
	submitHandlers    []any
	limitErrors       *phparray.Array
	limitErrorsSet    bool

	redirect *Redirect
	response any
}

// Redirect is where a submitted form redirects to: a route and its parameters
// (FormState::setRedirect()).
type Redirect struct {
	Route      string
	Parameters *phparray.Array
	Options    *phparray.Array
}

// NewState is new FormState().
func NewState() *State {
	return &State{
		buildInfo: phparray.Of("args", phparray.New(), "files", phparray.New()),
		values:    phparray.New(),
		storage:   phparray.New(),
		errors:    phparray.New(),
		groups:    phparray.New(),
		// $method defaults to 'POST', $requestMethod to 'GET'.
		method:        "POST",
		requestMethod: "GET",
	}
}

// BuildInfo is getBuildInfo().
func (s *State) BuildInfo() *phparray.Array { return s.buildInfo }

// AddBuildInfo is addBuildInfo().
func (s *State) AddBuildInfo(key string, value any) { s.buildInfo.Set(key, value) }

// FormObject is getFormObject().
func (s *State) FormObject() Form { return s.formObject }

// SetFormObject is setFormObject(): it also sets build info callback_object.
func (s *State) SetFormObject(f Form) {
	s.formObject = f
	s.buildInfo.Set("callback_object", f)
}

// SetRequestMethod is setRequestMethod().
func (s *State) SetRequestMethod(method string) { s.requestMethod = strings.ToUpper(method) }

// SetMethod is setMethod(): the form's method.
func (s *State) SetMethod(method string) { s.method = strings.ToUpper(method) }

// IsMethodType is isMethodType(): whether the form's method (not the request's) is method.
func (s *State) IsMethodType(method string) bool { return strings.ToUpper(method) == s.method }

// IsRequestMethodSafe is isRequestMethodSafe().
func (s *State) IsRequestMethodSafe() bool {
	return s.requestMethod == "GET" || s.requestMethod == "HEAD"
}

// UserInput is getUserInput(): nil until set.
func (s *State) UserInput() *phparray.Array { return s.userInput }

// SetUserInput is setUserInput().
func (s *State) SetUserInput(input *phparray.Array) { s.userInput = input }

// Values is getValues().
func (s *State) Values() *phparray.Array { return s.values }

// SetValues is setValues().
func (s *State) SetValues(v *phparray.Array) { s.values = v }

// Value is getValue(): the value at key, a name or a list of parents, or def.
func (s *State) Value(key any, def any) any {
	v, ok := utility.GetValue(s.values, parentsOf(key))
	if !ok {
		return def
	}
	return v
}

// SetValue is setValue().
func (s *State) SetValue(key any, value any) {
	utility.SetValue(s.values, parentsOf(key), value, false)
}

// IsValueEmpty is isValueEmpty().
func (s *State) IsValueEmpty(key any) bool {
	v, ok := utility.GetValue(s.values, parentsOf(key))
	return !ok || !phparray.ToBool(v)
}

// SetValueForElement is setValueForElement(): the value at the element's #parents.
func (s *State) SetValueForElement(element *phparray.Array, value any) {
	utility.SetValue(s.values, keysOf(element.Value("#parents")), value, true)
}

func parentsOf(key any) []any {
	if a, ok := key.(*phparray.Array); ok {
		return a.Values()
	}
	return []any{key}
}

func keysOf(v any) []any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Values()
	}
	return nil
}

// Get is get(): a value from the form's storage.
func (s *State) Get(key any) any {
	v, _ := utility.GetValue(s.storage, parentsOf(key))
	return v
}

// Set is set().
func (s *State) Set(key any, value any) { utility.SetValue(s.storage, parentsOf(key), value, false) }

// Flags.

func (s *State) AlwaysProcess() bool     { return s.alwaysProcess }
func (s *State) SetAlwaysProcess(v bool) { s.alwaysProcess = v }
func (s *State) IsProcessingInput() bool { return s.processInput }
func (s *State) SetProcessInput(v bool)  { s.processInput = v }
func (s *State) IsProgrammed() bool      { return s.programmed }
func (s *State) SetProgrammed(v bool)    { s.programmed = v }
func (s *State) IsBypassingProgrammedAccessChecks() bool {
	return s.bypassProgrammedAccessChecks
}
func (s *State) IsSubmitted() bool                 { return s.submitted }
func (s *State) SetSubmitted()                     { s.submitted = true }
func (s *State) IsExecuted() bool                  { return s.executed }
func (s *State) SetExecuted()                      { s.executed = true }
func (s *State) IsRebuilding() bool                { return s.rebuild }
func (s *State) SetRebuild(v bool)                 { s.rebuild = v }
func (s *State) IsCached() bool                    { return s.cached }
func (s *State) IsValidationEnforced() bool        { return s.validationEnforced }
func (s *State) IsValidationComplete() bool        { return s.validationComplete }
func (s *State) SetValidationComplete(v bool)      { s.validationComplete = v }
func (s *State) HasInvalidToken() bool             { return s.invalidToken }
func (s *State) SetInvalidToken(v bool)            { s.invalidToken = v }
func (s *State) HasFileElement() bool              { return s.hasFileElement }
func (s *State) SetHasFileElement()                { s.hasFileElement = true }
func (s *State) DisableRedirect()                  { s.disableRedirect = true }
func (s *State) IsRedirectDisabled() bool          { return s.disableRedirect }
func (s *State) CompleteForm() *phparray.Array     { return s.completeForm }
func (s *State) SetCompleteForm(f *phparray.Array) { s.completeForm = f }
func (s *State) Groups() *phparray.Array           { return s.groups }
func (s *State) Buttons() []*phparray.Array        { return s.buttons }
func (s *State) SetButtons(b []*phparray.Array)    { s.buttons = b }
func (s *State) TriggeringElement() *phparray.Array {
	return s.triggeringElement
}
func (s *State) SetTriggeringElement(e *phparray.Array) { s.triggeringElement = e }
func (s *State) ValidateHandlers() []any                { return s.validateHandlers }
func (s *State) SetValidateHandlers(h []any)            { s.validateHandlers = h }
func (s *State) SubmitHandlers() []any                  { return s.submitHandlers }
func (s *State) SetSubmitHandlers(h []any)              { s.submitHandlers = h }

// SetRedirect is setRedirect($route_name, $route_parameters, $options).
func (s *State) SetRedirect(route string, parameters, options *phparray.Array) {
	s.redirect = &Redirect{Route: route, Parameters: parameters, Options: options}
}

// RedirectTarget is getRedirect(): nil when the redirect is the current page.
func (s *State) RedirectTarget() *Redirect { return s.redirect }

// Response is getResponse().
func (s *State) Response() any { return s.response }

// SetResponse is setResponse().
func (s *State) SetResponse(r any) { s.response = r }

// LimitValidationErrors is getLimitValidationErrors(): nil when every error counts.
func (s *State) LimitValidationErrors() *phparray.Array { return s.limitErrors }

// SetLimitValidationErrors is setLimitValidationErrors().
func (s *State) SetLimitValidationErrors(sections *phparray.Array) { s.limitErrors = sections }

// SetErrorByName is setErrorByName(): an error on the element named name ("parent][child").
// Only the first error for a name is kept; with limited validation, errors outside the
// sections are dropped.
func (s *State) SetErrorByName(name string, message any) {
	if s.limitErrors != nil {
		parts := strings.Split(name, "][")
		keep := false
		for _, section := range s.limitErrors.Values() {
			sec, _ := section.(*phparray.Array)
			if sec == nil {
				continue
			}
			list := sec.Values()
			if len(list) <= len(parts) {
				match := true
				for i, p := range list {
					if phparray.ScalarString(p) != parts[i] {
						match = false
						break
					}
				}
				if match {
					keep = true
					break
				}
			}
		}
		if !keep {
			return
		}
	}
	if !s.errors.Has(name) {
		s.errors.Set(name, message)
	}
}

// SetError is setError(): an error on the element ($element['#parents']).
func (s *State) SetError(element *phparray.Array, message any) {
	var parts []string
	for _, p := range keysOf(element.Value("#parents")) {
		parts = append(parts, phparray.ScalarString(p))
	}
	s.SetErrorByName(strings.Join(parts, "]["), message)
}

// Errors is getErrors().
func (s *State) Errors() *phparray.Array { return s.errors }

// HasAnyErrors is FormState::hasAnyErrors() for this form. PHP keeps the flag in a static
// shared by every form of the request; Gopal builds one form per request so far.
func (s *State) HasAnyErrors() bool { return s.errors.Len() > 0 }

// ClearErrors is clearErrors().
func (s *State) ClearErrors() { s.errors = phparray.New() }

// Error is getError(): the error of the element or of its nearest parent with one.
func (s *State) Error(element *phparray.Array) any {
	if s.errors.Len() == 0 {
		return nil
	}
	parents := keysOf(element.Value("#parents"))
	for i := len(parents); i > 0; i-- {
		var parts []string
		for _, p := range parents[:i] {
			parts = append(parts, phparray.ScalarString(p))
		}
		if e, ok := s.errors.Get(strings.Join(parts, "][")); ok {
			return e
		}
	}
	return nil
}

// SetResponseRedirect sets a redirect response to url (setResponse(new RedirectResponse())).
func (s *State) SetResponseRedirect(url string) { s.response = redirectURL(url) }

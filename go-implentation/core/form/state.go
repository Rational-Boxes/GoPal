package form

import (
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// State is Drupal\Core\Form\FormState: everything about one build and submission of a form.
// It implements StateInterface.
type State struct {
	completeForm      *phparray.Array
	buildInfo         *phparray.Array
	rebuildInfo       *phparray.Array
	rebuild           bool
	invalidToken      bool
	response          any
	ignoreDestination bool
	// redirect is a *routing.URL (setRedirect(), setRedirectUrl()), or whatever
	// setFormState() put there (a response).
	redirect       any
	noRedirect     bool
	method         string
	requestMethod  string
	cache          bool
	noCache        bool
	values         *phparray.Array
	cleanValueKeys *phparray.Array
	userInput      *phparray.Array

	alwaysProcess, mustValidate, programmed, programmedBypassAccessCheck  bool
	processInput, submitted, executed, hasFileElement, validationComplete bool

	triggeringElement *phparray.Array
	groups            *phparray.Array
	storage           *phparray.Array
	buttons           []*phparray.Array
	temporary         *phparray.Array
	errors            *phparray.Array
	limitErrors       *phparray.Array
	validateHandlers  []any
	submitHandlers    []any

	// ModuleLoadInclude is the protected moduleLoadInclude(): PHP calls
	// \Drupal::moduleHandler()->loadInclude(). Go has no container, so whoever makes the
	// form state sets it; nil includes nothing (FALSE).
	ModuleLoadInclude func(module, typ, name string) any
}

// Redirect is where a submitted form redirects to: a route and its parameters
// (FormState::setRedirect()), as RedirectTarget() returns it.
type Redirect struct {
	Route      string
	Parameters *phparray.Array
	Options    *phparray.Array
}

// NewState is new FormState().
func NewState() *State {
	return &State{
		buildInfo:      phparray.Of("args", phparray.New(), "files", phparray.New()),
		rebuildInfo:    phparray.New(),
		values:         phparray.New(),
		cleanValueKeys: phparray.List("form_id", "form_token", "form_build_id", "op"),
		groups:         phparray.New(),
		storage:        phparray.New(),
		temporary:      phparray.New(),
		errors:         phparray.New(),
		// $method defaults to 'POST', $requestMethod to 'GET'.
		method:                      "POST",
		requestMethod:               "GET",
		programmedBypassAccessCheck: true,
	}
}

// arrayOrNil is a PHP array property's value: the array, or nil (NULL).
func arrayOrNil(v any) *phparray.Array {
	a, _ := v.(*phparray.Array)
	return a
}

// SetFormState is setFormState(): a key naming a FormState property sets it, any other key
// is set in the storage.
func (s *State) SetFormState(additions *phparray.Array) StateInterface {
	for key, value := range additions.All() {
		k, _ := key.(string)
		switch k {
		case "complete_form":
			s.completeForm = arrayOrNil(value)
		case "build_info":
			s.buildInfo = arrayOrNil(value)
		case "rebuild_info":
			s.rebuildInfo = arrayOrNil(value)
		case "rebuild":
			s.rebuild = phparray.ToBool(value)
		case "invalidToken":
			s.invalidToken = phparray.ToBool(value)
		case "response":
			s.response = value
		case "ignoreDestination":
			s.ignoreDestination = phparray.ToBool(value)
		case "redirect":
			s.redirect = value
		case "no_redirect":
			s.noRedirect = phparray.ToBool(value)
		case "method":
			s.method = phparray.ScalarString(value)
		case "requestMethod":
			s.requestMethod = phparray.ScalarString(value)
		case "cache":
			s.cache = phparray.ToBool(value)
		case "no_cache":
			s.noCache = phparray.ToBool(value)
		case "values":
			s.values = arrayOrNil(value)
		case "cleanValueKeys":
			s.cleanValueKeys = arrayOrNil(value)
		case "input":
			s.userInput = arrayOrNil(value)
		case "always_process":
			s.alwaysProcess = phparray.ToBool(value)
		case "must_validate":
			s.mustValidate = phparray.ToBool(value)
		case "programmed":
			s.programmed = phparray.ToBool(value)
		case "programmed_bypass_access_check":
			s.programmedBypassAccessCheck = phparray.ToBool(value)
		case "process_input":
			s.processInput = phparray.ToBool(value)
		case "submitted":
			s.submitted = phparray.ToBool(value)
		case "executed":
			s.executed = phparray.ToBool(value)
		case "triggering_element":
			s.triggeringElement = arrayOrNil(value)
		case "has_file_element":
			s.hasFileElement = phparray.ToBool(value)
		case "groups":
			s.groups = arrayOrNil(value)
		case "storage":
			s.storage = arrayOrNil(value)
		case "buttons":
			s.buttons = nil
			if a := arrayOrNil(value); a != nil {
				for _, b := range a.Values() {
					if e, ok := b.(*phparray.Array); ok {
						s.buttons = append(s.buttons, e)
					}
				}
			}
		case "temporary":
			s.temporary = arrayOrNil(value)
		case "validation_complete":
			s.validationComplete = phparray.ToBool(value)
		case "errors":
			s.errors = arrayOrNil(value)
		case "limit_validation_errors":
			s.limitErrors = arrayOrNil(value)
		case "validate_handlers":
			s.validateHandlers = nil
			if a := arrayOrNil(value); a != nil {
				s.validateHandlers = a.Values()
			}
		case "submit_handlers":
			s.submitHandlers = nil
			if a := arrayOrNil(value); a != nil {
				s.submitHandlers = a.Values()
			}
		case "anyErrors":
			// The static $anyErrors: Gopal keeps errors per form state (see HasAnyErrors).
		default:
			s.Set(key, value)
		}
	}
	return s
}

// SetAlwaysProcess is setAlwaysProcess().
func (s *State) SetAlwaysProcess(alwaysProcess bool) StateInterface {
	s.alwaysProcess = alwaysProcess
	return s
}

// AlwaysProcess is getAlwaysProcess().
func (s *State) AlwaysProcess() bool { return s.alwaysProcess }

// SetButtons is setButtons().
func (s *State) SetButtons(buttons []*phparray.Array) StateInterface {
	s.buttons = buttons
	return s
}

// Buttons is getButtons().
func (s *State) Buttons() []*phparray.Array { return s.buttons }

// SetCached is setCached(): persisting the form state is a side effect that GET and HEAD
// requests must not have.
func (s *State) SetCached(cache bool) (StateInterface, error) {
	if cache && s.IsRequestMethodSafe() {
		return nil, newException(ErrLogic, "Form state caching on %s requests is not allowed.", s.requestMethod)
	}
	s.cache = cache
	return s, nil
}

// IsCached is isCached().
func (s *State) IsCached() bool { return !s.noCache && s.cache }

// DisableCache is disableCache().
func (s *State) DisableCache() StateInterface {
	s.noCache = true
	return s
}

// SetExecuted is setExecuted().
func (s *State) SetExecuted() StateInterface {
	s.executed = true
	return s
}

// IsExecuted is isExecuted().
func (s *State) IsExecuted() bool { return s.executed }

// SetGroups is setGroups().
func (s *State) SetGroups(groups *phparray.Array) StateInterface {
	s.groups = groups
	return s
}

// Groups is &getGroups().
func (s *State) Groups() *phparray.Array { return s.groups }

// SetHasFileElement is setHasFileElement().
func (s *State) SetHasFileElement(hasFileElement bool) StateInterface {
	s.hasFileElement = hasFileElement
	return s
}

// HasFileElement is hasFileElement().
func (s *State) HasFileElement() bool { return s.hasFileElement }

// SetLimitValidationErrors is setLimitValidationErrors(): nil (NULL) means every error counts.
func (s *State) SetLimitValidationErrors(limitValidationErrors *phparray.Array) StateInterface {
	s.limitErrors = limitValidationErrors
	return s
}

// LimitValidationErrors is getLimitValidationErrors().
func (s *State) LimitValidationErrors() *phparray.Array { return s.limitErrors }

// SetMethod is setMethod(): the form's method.
func (s *State) SetMethod(method string) StateInterface {
	s.method = strings.ToUpper(method)
	return s
}

// IsMethodType is isMethodType(): whether the form's method (not the request's) is method.
func (s *State) IsMethodType(methodType string) bool {
	return s.method == strings.ToUpper(methodType)
}

// SetRequestMethod is setRequestMethod().
func (s *State) SetRequestMethod(method string) StateInterface {
	s.requestMethod = strings.ToUpper(method)
	return s
}

// IsRequestMethodSafe is the protected isRequestMethodSafe().
func (s *State) IsRequestMethodSafe() bool {
	return s.requestMethod == "GET" || s.requestMethod == "HEAD"
}

// SetValidationEnforced is setValidationEnforced().
func (s *State) SetValidationEnforced(mustValidate bool) StateInterface {
	s.mustValidate = mustValidate
	return s
}

// IsValidationEnforced is isValidationEnforced().
func (s *State) IsValidationEnforced() bool { return s.mustValidate }

// DisableRedirect is disableRedirect().
func (s *State) DisableRedirect(noRedirect bool) StateInterface {
	s.noRedirect = noRedirect
	return s
}

// IsRedirectDisabled is isRedirectDisabled().
func (s *State) IsRedirectDisabled() bool { return s.noRedirect }

// SetProcessInput is setProcessInput().
func (s *State) SetProcessInput(processInput bool) StateInterface {
	s.processInput = processInput
	return s
}

// IsProcessingInput is isProcessingInput().
func (s *State) IsProcessingInput() bool { return s.processInput }

// SetProgrammed is setProgrammed().
func (s *State) SetProgrammed(programmed bool) StateInterface {
	s.programmed = programmed
	return s
}

// IsProgrammed is isProgrammed().
func (s *State) IsProgrammed() bool { return s.programmed }

// SetProgrammedBypassAccessCheck is setProgrammedBypassAccessCheck().
func (s *State) SetProgrammedBypassAccessCheck(bypass bool) StateInterface {
	s.programmedBypassAccessCheck = bypass
	return s
}

// IsBypassingProgrammedAccessChecks is isBypassingProgrammedAccessChecks(): TRUE by default.
func (s *State) IsBypassingProgrammedAccessChecks() bool { return s.programmedBypassAccessCheck }

// SetRebuildInfo is setRebuildInfo().
func (s *State) SetRebuildInfo(rebuildInfo *phparray.Array) StateInterface {
	s.rebuildInfo = rebuildInfo
	return s
}

// RebuildInfo is getRebuildInfo().
func (s *State) RebuildInfo() *phparray.Array { return s.rebuildInfo }

// AddRebuildInfo is addRebuildInfo().
func (s *State) AddRebuildInfo(property string, value any) StateInterface {
	info := s.RebuildInfo()
	if info == nil {
		info = phparray.New()
	}
	info.Set(property, value)
	return s.SetRebuildInfo(info)
}

// SetStorage is setStorage().
func (s *State) SetStorage(storage *phparray.Array) StateInterface {
	s.storage = storage
	return s
}

// Storage is &getStorage().
func (s *State) Storage() *phparray.Array { return s.storage }

// SetSubmitHandlers is setSubmitHandlers().
func (s *State) SetSubmitHandlers(submitHandlers []any) StateInterface {
	s.submitHandlers = submitHandlers
	return s
}

// SubmitHandlers is getSubmitHandlers().
func (s *State) SubmitHandlers() []any { return s.submitHandlers }

// SetSubmitted is setSubmitted().
func (s *State) SetSubmitted() StateInterface {
	s.submitted = true
	return s
}

// IsSubmitted is isSubmitted().
func (s *State) IsSubmitted() bool { return s.submitted }

// SetTemporary is setTemporary().
func (s *State) SetTemporary(temporary *phparray.Array) StateInterface {
	s.temporary = temporary
	return s
}

// Temporary is getTemporary().
func (s *State) Temporary() *phparray.Array { return s.temporary }

// TemporaryValue is &getTemporaryValue().
func (s *State) TemporaryValue(key any) any {
	v, _ := getValue(s.temporary, keyParents(key))
	return v
}

// SetTemporaryValue is setTemporaryValue().
func (s *State) SetTemporaryValue(key, value any) StateInterface {
	if s.temporary == nil {
		s.temporary = phparray.New()
	}
	setNested(&s.temporary, keyParents(key), value)
	return s
}

// HasTemporaryValue is hasTemporaryValue().
func (s *State) HasTemporaryValue(key any) bool {
	_, ok := getValue(s.temporary, keyParents(key))
	return ok
}

// setNested is NestedArray::setValue($array, $parents, $value, TRUE); with no parents the
// array itself is replaced.
func setNested(array **phparray.Array, parents []any, value any) {
	if len(parents) == 0 {
		a, _ := value.(*phparray.Array)
		if a == nil {
			a = phparray.New()
		}
		*array = a
		return
	}
	_ = utility.SetValue(*array, parents, value, true)
}

// SetTriggeringElement is setTriggeringElement().
func (s *State) SetTriggeringElement(triggeringElement *phparray.Array) StateInterface {
	s.triggeringElement = triggeringElement
	return s
}

// TriggeringElement is &getTriggeringElement().
func (s *State) TriggeringElement() *phparray.Array { return s.triggeringElement }

// SetValidateHandlers is setValidateHandlers().
func (s *State) SetValidateHandlers(validateHandlers []any) StateInterface {
	s.validateHandlers = validateHandlers
	return s
}

// ValidateHandlers is getValidateHandlers().
func (s *State) ValidateHandlers() []any { return s.validateHandlers }

// SetValidationComplete is setValidationComplete().
func (s *State) SetValidationComplete(validationComplete bool) StateInterface {
	s.validationComplete = validationComplete
	return s
}

// IsValidationComplete is isValidationComplete().
func (s *State) IsValidationComplete() bool { return s.validationComplete }

// LoadInclude is loadInclude(): includes the file once, and records it in the build info's
// files. The result is the include's (a file name), or false.
func (s *State) LoadInclude(module, typ, name string) any {
	if name == "" {
		name = module
	}
	buildInfo := s.BuildInfo()
	if buildInfo == nil {
		buildInfo = phparray.New()
	}
	files, _ := buildInfo.Value("files").(*phparray.Array)
	key := module + ":" + name + "." + typ
	if files == nil || files.Value(key) == nil {
		// Only add successfully included files to the form state.
		if s.ModuleLoadInclude != nil {
			if result := s.ModuleLoadInclude(module, typ, name); phparray.ToBool(result) {
				if files == nil {
					files = phparray.New()
					buildInfo.Set("files", files)
				}
				files.Set(key, phparray.Of("type", typ, "module", module, "name", name))
				s.SetBuildInfo(buildInfo)
				return result
			}
		}
	}
	return false
}

// CacheableArray is getCacheableArray(): what the form cache stores of the form state.
func (s *State) CacheableArray() *phparray.Array {
	return phparray.Of(
		"build_info", s.BuildInfo(),
		"response", s.Response(),
		"programmed", s.IsProgrammed(),
		"programmed_bypass_access_check", s.IsBypassingProgrammedAccessChecks(),
		"process_input", s.IsProcessingInput(),
		"has_file_element", s.HasFileElement(),
		"storage", s.Storage(),
		// Use the properties directly, since isCached() combines them and cannot be relied
		// upon.
		"cache", s.cache,
		"no_cache", s.noCache,
	)
}

// SetCompleteForm is setCompleteForm().
func (s *State) SetCompleteForm(completeForm *phparray.Array) StateInterface {
	s.completeForm = completeForm
	return s
}

// CompleteForm is &getCompleteForm().
func (s *State) CompleteForm() *phparray.Array { return s.completeForm }

// Get is &get(): a value from the form's storage.
func (s *State) Get(property any) any {
	v, _ := getValue(s.storage, keyParents(property))
	return v
}

// Set is set().
func (s *State) Set(property, value any) StateInterface {
	if s.storage == nil {
		s.storage = phparray.New()
	}
	setNested(&s.storage, keyParents(property), value)
	return s
}

// Has is has().
func (s *State) Has(property any) bool {
	_, ok := getValue(s.storage, keyParents(property))
	return ok
}

// SetBuildInfo is setBuildInfo().
func (s *State) SetBuildInfo(buildInfo *phparray.Array) StateInterface {
	s.buildInfo = buildInfo
	return s
}

// BuildInfo is getBuildInfo().
func (s *State) BuildInfo() *phparray.Array { return s.buildInfo }

// AddBuildInfo is addBuildInfo().
func (s *State) AddBuildInfo(property string, value any) StateInterface {
	info := s.BuildInfo()
	if info == nil {
		info = phparray.New()
	}
	info.Set(property, value)
	return s.SetBuildInfo(info)
}

// UserInput is &getUserInput(): nil until set.
func (s *State) UserInput() *phparray.Array { return s.userInput }

// SetUserInput is setUserInput().
func (s *State) SetUserInput(userInput *phparray.Array) StateInterface {
	s.userInput = userInput
	return s
}

// Values is &getValues().
func (s *State) Values() *phparray.Array { return s.values }

// AssignValues assigns to $this->values (ValuesHost).
func (s *State) AssignValues(values *phparray.Array) { s.values = values }

func (s *State) valuesTrait() FormStateValuesTrait { return NewFormStateValuesTrait(s) }

// Value is &getValue() (FormStateValuesTrait).
func (s *State) Value(key, def any) any { return s.valuesTrait().Value(key, def) }

// SetValues is setValues() (FormStateValuesTrait).
func (s *State) SetValues(values *phparray.Array) StateInterface {
	s.valuesTrait().SetValues(values)
	return s
}

// SetValue is setValue() (FormStateValuesTrait).
func (s *State) SetValue(key, value any) StateInterface {
	s.valuesTrait().SetValue(key, value)
	return s
}

// UnsetValue is unsetValue() (FormStateValuesTrait).
func (s *State) UnsetValue(key any) StateInterface {
	s.valuesTrait().UnsetValue(key)
	return s
}

// HasValue is hasValue() (FormStateValuesTrait).
func (s *State) HasValue(key any) bool { return s.valuesTrait().HasValue(key) }

// IsValueEmpty is isValueEmpty() (FormStateValuesTrait).
func (s *State) IsValueEmpty(key any) bool { return s.valuesTrait().IsValueEmpty(key) }

// SetValueForElement is setValueForElement() (FormStateValuesTrait).
func (s *State) SetValueForElement(element *phparray.Array, value any) StateInterface {
	return s.SetValue(element.Value("#parents"), value)
}

// SetResponse is setResponse().
func (s *State) SetResponse(response any) StateInterface {
	s.response = response
	return s
}

// Response is getResponse().
func (s *State) Response() any { return s.response }

// SetRedirect is setRedirect(): new Url($route_name, $route_parameters, $options).
func (s *State) SetRedirect(routeName string, routeParameters, options *phparray.Array) StateInterface {
	return s.SetRedirectURL(routing.FromRoute(routeName, routeParameters, options))
}

// SetRedirectURL is setRedirectUrl().
func (s *State) SetRedirectURL(url *routing.URL) StateInterface {
	s.redirect = url
	return s
}

// Redirect is getRedirect(): false for programmed or rebuilt forms and when redirection is
// disabled, otherwise the redirect set (nil if none).
func (s *State) Redirect() any {
	// Skip redirection for form submissions invoked via FormBuilderInterface::submitForm().
	if s.IsProgrammed() {
		return false
	}
	// Skip redirection if rebuild is activated.
	if s.IsRebuilding() {
		return false
	}
	// Skip redirection if it was explicitly disallowed.
	if s.IsRedirectDisabled() {
		return false
	}
	return s.redirect
}

// RedirectTarget is the routed redirect set with setRedirect() or setRedirectUrl(),
// whatever the flags getRedirect() checks: nil when none is set (redirect to the current
// page), or when it is not a routed Url.
func (s *State) RedirectTarget() *Redirect {
	u, ok := s.redirect.(*routing.URL)
	if !ok || u == nil || !u.IsRouted() {
		return nil
	}
	return &Redirect{Route: u.RouteName(), Parameters: u.RouteParameters(), Options: u.Options()}
}

// SetResponseRedirect sets a redirect response to url (setResponse(new RedirectResponse())).
func (s *State) SetResponseRedirect(url string) { s.response = redirectURL(url) }

// SetIgnoreDestination is setIgnoreDestination().
func (s *State) SetIgnoreDestination(status bool) StateInterface {
	s.ignoreDestination = status
	return s
}

// IgnoreDestination is getIgnoreDestination().
func (s *State) IgnoreDestination() bool { return s.ignoreDestination }

// HasAnyErrors is FormState::hasAnyErrors(). PHP keeps the flag in a static shared by every
// form of the request (set by setErrorByName(), cleared by clearErrors()); Gopal keeps it
// per form state, as it builds one form per request so far.
func (s *State) HasAnyErrors() bool { return s.errors.Len() > 0 }

// SetErrorByName is setErrorByName(): an error on the element named name ("parent][child").
// Only the first error for a name is kept; with limited validation, errors outside the
// sections are dropped. Errors cannot be set once validation is complete.
func (s *State) SetErrorByName(name string, message any) (StateInterface, error) {
	if s.IsValidationComplete() {
		return nil, newException(ErrLogic, "Form errors cannot be set after form validation has finished.")
	}
	if s.errors == nil {
		s.errors = phparray.New()
	}
	if s.errors.Value(name) != nil {
		return s, nil
	}
	record := true
	if limit := s.LimitValidationErrors(); limit != nil {
		record = false
		parts := strings.Split(name, "][")
		for _, section := range limit.Values() {
			// Exploding by '][' reconstructs the element's #parents. If they begin with the
			// section's keys, the element's values are within the part of the values that
			// the clicked button requires to be valid, so its errors are recorded.
			sec, _ := section.(*phparray.Array)
			if sec == nil {
				continue
			}
			list := sec.Values()
			if len(list) > len(parts) {
				continue
			}
			match := true
			for i, p := range list {
				if phparray.ScalarString(p) != parts[i] {
					match = false
					break
				}
			}
			if match {
				record = true
				break
			}
		}
	}
	if record {
		s.errors.Set(name, message)
	}
	return s, nil
}

// SetError is setError(): an error on the element ($element['#parents']).
func (s *State) SetError(element *phparray.Array, message any) (StateInterface, error) {
	if _, err := s.SetErrorByName(joinParents(element.Value("#parents")), message); err != nil {
		return nil, err
	}
	return s, nil
}

// joinParents is implode('][', $parents).
func joinParents(parents any) string {
	var parts []string
	for _, p := range keyParents(parents) {
		parts = append(parts, phparray.ScalarString(p))
	}
	return strings.Join(parts, "][")
}

// ClearErrors is clearErrors().
func (s *State) ClearErrors() { s.errors = phparray.New() }

// Errors is getErrors().
func (s *State) Errors() *phparray.Array { return s.errors }

// Error is getError(): the error of the element's outermost parent (or the element itself)
// that has one.
func (s *State) Error(element *phparray.Array) any {
	if s.errors.Len() == 0 {
		return nil
	}
	var parents []string
	for _, p := range keyParents(element.Value("#parents")) {
		parents = append(parents, phparray.ScalarString(p))
		if e := s.errors.Value(strings.Join(parents, "][")); e != nil {
			return e
		}
	}
	return nil
}

// SetRebuild is setRebuild().
func (s *State) SetRebuild(rebuild bool) StateInterface {
	s.rebuild = rebuild
	return s
}

// IsRebuilding is isRebuilding().
func (s *State) IsRebuilding() bool { return s.rebuild }

// PrepareCallback is prepareCallback(): "::method" becomes [form object, "method"].
func (s *State) PrepareCallback(callback any) any {
	if name, ok := callback.(string); ok && strings.HasPrefix(name, "::") {
		return phparray.List(s.FormObject(), name[2:])
	}
	return callback
}

// SetFormObject is setFormObject(): build info callback_object.
func (s *State) SetFormObject(formObject Form) StateInterface {
	return s.AddBuildInfo("callback_object", formObject)
}

// FormObject is getFormObject().
func (s *State) FormObject() Form {
	f, _ := s.BuildInfo().Value("callback_object").(Form)
	return f
}

// CleanValueKeys is getCleanValueKeys().
func (s *State) CleanValueKeys() *phparray.Array { return s.cleanValueKeys }

// SetCleanValueKeys is setCleanValueKeys().
func (s *State) SetCleanValueKeys(keys *phparray.Array) StateInterface {
	s.cleanValueKeys = keys
	return s
}

// AddCleanValueKey is addCleanValueKey().
func (s *State) AddCleanValueKey(key any) StateInterface {
	keys := phparray.New()
	for _, k := range s.CleanValueKeys().Values() {
		keys.Append(k)
	}
	keys.Append(key)
	return s.SetCleanValueKeys(keys)
}

// CleanValues is cleanValues(): removes the internal values (form_id, form_token, ...) and
// the values of the buttons.
func (s *State) CleanValues() StateInterface {
	for _, key := range s.CleanValueKeys().Values() {
		s.UnsetValue(key)
	}
	// Remove each button's value from the submitted values: the value at its #parents.
	for _, button := range s.Buttons() {
		parents := keyParents(button.Value("#parents"))
		if len(parents) == 0 {
			continue
		}
		last := parents[len(parents)-1]
		values, exists := getValue(s.Values(), parents[:len(parents)-1])
		if a, ok := values.(*phparray.Array); exists && ok {
			a.Delete(last)
		}
	}
	return s
}

// SetInvalidToken is setInvalidToken().
func (s *State) SetInvalidToken(invalidToken bool) StateInterface {
	s.invalidToken = invalidToken
	return s
}

// HasInvalidToken is hasInvalidToken().
func (s *State) HasInvalidToken() bool { return s.invalidToken }

// keysOf is the values of v when it is an array (a #parents list), else none.
func keysOf(v any) []any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Values()
	}
	return nil
}

// Clone is `clone $form_state`: PHP copies the array properties (they are values) and shares
// the objects.
func (s *State) Clone() *State {
	c := *s
	for _, a := range []**phparray.Array{
		&c.completeForm, &c.buildInfo, &c.rebuildInfo, &c.values, &c.cleanValueKeys,
		&c.userInput, &c.triggeringElement, &c.groups, &c.storage, &c.temporary, &c.errors,
		&c.limitErrors,
	} {
		*a = (*a).Copy()
	}
	c.buttons = append([]*phparray.Array(nil), s.buttons...)
	for i, b := range c.buttons {
		c.buttons[i] = b.Copy()
	}
	c.validateHandlers = append([]any(nil), s.validateHandlers...)
	c.submitHandlers = append([]any(nil), s.submitHandlers...)
	return &c
}

package form

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// StateInterface is Drupal\Core\Form\FormStateInterface. *State implements it, and so do
// the decorators (FormStateDecoratorBase, SubformState).
//
// Go names drop PHP's "get" prefix (getValues() is Values()). Setters return the object they
// were called on, as PHP's `return $this`. PHP's optional boolean arguments ($x = TRUE) are
// required. A method that throws a \LogicException in PHP also returns an error.
type StateInterface interface {
	// CompleteForm is &getCompleteForm().
	CompleteForm() *phparray.Array
	// SetCompleteForm is setCompleteForm().
	SetCompleteForm(completeForm *phparray.Array) StateInterface
	// LoadInclude is loadInclude(): the result of the module's include (a file name), or
	// false. An empty name is NULL (the module name).
	LoadInclude(module, typ, name string) any
	// CacheableArray is getCacheableArray().
	CacheableArray() *phparray.Array
	// SetFormState is setFormState(): sets properties by their PHP names, and storage for
	// other keys.
	SetFormState(additions *phparray.Array) StateInterface
	// SetResponse is setResponse().
	SetResponse(response any) StateInterface
	// Response is getResponse().
	Response() any
	// SetRedirect is setRedirect(): a redirect to a route.
	SetRedirect(routeName string, routeParameters, options *phparray.Array) StateInterface
	// SetRedirectURL is setRedirectUrl().
	SetRedirectURL(url *routing.URL) StateInterface
	// Redirect is getRedirect(): the redirect (a *routing.URL or a response), nil, or false
	// when the form must not redirect.
	Redirect() any
	// SetIgnoreDestination is setIgnoreDestination().
	SetIgnoreDestination(status bool) StateInterface
	// IgnoreDestination is getIgnoreDestination().
	IgnoreDestination() bool
	// SetStorage is setStorage().
	SetStorage(storage *phparray.Array) StateInterface
	// Storage is &getStorage().
	Storage() *phparray.Array
	// Get is &get(): a value from the storage, by key or list of parents.
	Get(property any) any
	// Set is set().
	Set(property, value any) StateInterface
	// Has is has().
	Has(property any) bool
	// SetBuildInfo is setBuildInfo().
	SetBuildInfo(buildInfo *phparray.Array) StateInterface
	// BuildInfo is getBuildInfo().
	BuildInfo() *phparray.Array
	// AddBuildInfo is addBuildInfo().
	AddBuildInfo(property string, value any) StateInterface
	// UserInput is &getUserInput().
	UserInput() *phparray.Array
	// SetUserInput is setUserInput().
	SetUserInput(userInput *phparray.Array) StateInterface
	// Values is &getValues().
	Values() *phparray.Array
	// Value is &getValue(): the value at key (a name, a list of parents, or nil for all
	// values), or def.
	Value(key, def any) any
	// SetValues is setValues().
	SetValues(values *phparray.Array) StateInterface
	// SetValue is setValue().
	SetValue(key, value any) StateInterface
	// UnsetValue is unsetValue().
	UnsetValue(key any) StateInterface
	// HasValue is hasValue().
	HasValue(key any) bool
	// IsValueEmpty is isValueEmpty().
	IsValueEmpty(key any) bool
	// SetValueForElement is setValueForElement().
	SetValueForElement(element *phparray.Array, value any) StateInterface
	// SetErrorByName is setErrorByName(). It fails (\LogicException) once validation is
	// complete.
	SetErrorByName(name string, message any) (StateInterface, error)
	// SetError is setError().
	SetError(element *phparray.Array, message any) (StateInterface, error)
	// ClearErrors is clearErrors().
	ClearErrors()
	// Errors is getErrors().
	Errors() *phparray.Array
	// Error is getError().
	Error(element *phparray.Array) any
	// SetRebuild is setRebuild().
	SetRebuild(rebuild bool) StateInterface
	// IsRebuilding is isRebuilding().
	IsRebuilding() bool
	// SetInvalidToken is setInvalidToken().
	SetInvalidToken(invalidToken bool) StateInterface
	// HasInvalidToken is hasInvalidToken().
	HasInvalidToken() bool
	// PrepareCallback is prepareCallback().
	PrepareCallback(callback any) any
	// FormObject is getFormObject().
	FormObject() Form
	// SetFormObject is setFormObject().
	SetFormObject(formObject Form) StateInterface
	// SetAlwaysProcess is setAlwaysProcess().
	SetAlwaysProcess(alwaysProcess bool) StateInterface
	// AlwaysProcess is getAlwaysProcess().
	AlwaysProcess() bool
	// SetButtons is setButtons().
	SetButtons(buttons []*phparray.Array) StateInterface
	// Buttons is getButtons().
	Buttons() []*phparray.Array
	// SetCached is setCached(). It fails (\LogicException) on a GET or HEAD request.
	SetCached(cache bool) (StateInterface, error)
	// IsCached is isCached().
	IsCached() bool
	// DisableCache is disableCache().
	DisableCache() StateInterface
	// SetExecuted is setExecuted().
	SetExecuted() StateInterface
	// IsExecuted is isExecuted().
	IsExecuted() bool
	// SetGroups is setGroups().
	SetGroups(groups *phparray.Array) StateInterface
	// Groups is &getGroups().
	Groups() *phparray.Array
	// SetHasFileElement is setHasFileElement().
	SetHasFileElement(hasFileElement bool) StateInterface
	// HasFileElement is hasFileElement().
	HasFileElement() bool
	// SetLimitValidationErrors is setLimitValidationErrors(): nil is NULL.
	SetLimitValidationErrors(limitValidationErrors *phparray.Array) StateInterface
	// LimitValidationErrors is getLimitValidationErrors().
	LimitValidationErrors() *phparray.Array
	// SetMethod is setMethod().
	SetMethod(method string) StateInterface
	// SetRequestMethod is setRequestMethod().
	SetRequestMethod(method string) StateInterface
	// IsMethodType is isMethodType().
	IsMethodType(methodType string) bool
	// SetValidationEnforced is setValidationEnforced().
	SetValidationEnforced(mustValidate bool) StateInterface
	// IsValidationEnforced is isValidationEnforced().
	IsValidationEnforced() bool
	// DisableRedirect is disableRedirect().
	DisableRedirect(noRedirect bool) StateInterface
	// IsRedirectDisabled is isRedirectDisabled().
	IsRedirectDisabled() bool
	// SetProcessInput is setProcessInput().
	SetProcessInput(processInput bool) StateInterface
	// IsProcessingInput is isProcessingInput().
	IsProcessingInput() bool
	// SetProgrammed is setProgrammed().
	SetProgrammed(programmed bool) StateInterface
	// IsProgrammed is isProgrammed().
	IsProgrammed() bool
	// SetProgrammedBypassAccessCheck is setProgrammedBypassAccessCheck().
	SetProgrammedBypassAccessCheck(bypass bool) StateInterface
	// IsBypassingProgrammedAccessChecks is isBypassingProgrammedAccessChecks().
	IsBypassingProgrammedAccessChecks() bool
	// SetRebuildInfo is setRebuildInfo().
	SetRebuildInfo(rebuildInfo *phparray.Array) StateInterface
	// RebuildInfo is getRebuildInfo().
	RebuildInfo() *phparray.Array
	// AddRebuildInfo is addRebuildInfo().
	AddRebuildInfo(property string, value any) StateInterface
	// SetSubmitHandlers is setSubmitHandlers().
	SetSubmitHandlers(submitHandlers []any) StateInterface
	// SubmitHandlers is getSubmitHandlers().
	SubmitHandlers() []any
	// SetSubmitted is setSubmitted().
	SetSubmitted() StateInterface
	// IsSubmitted is isSubmitted().
	IsSubmitted() bool
	// SetTemporary is setTemporary().
	SetTemporary(temporary *phparray.Array) StateInterface
	// Temporary is getTemporary().
	Temporary() *phparray.Array
	// TemporaryValue is &getTemporaryValue().
	TemporaryValue(key any) any
	// SetTemporaryValue is setTemporaryValue().
	SetTemporaryValue(key, value any) StateInterface
	// HasTemporaryValue is hasTemporaryValue().
	HasTemporaryValue(key any) bool
	// SetTriggeringElement is setTriggeringElement().
	SetTriggeringElement(triggeringElement *phparray.Array) StateInterface
	// TriggeringElement is &getTriggeringElement().
	TriggeringElement() *phparray.Array
	// SetValidateHandlers is setValidateHandlers().
	SetValidateHandlers(validateHandlers []any) StateInterface
	// ValidateHandlers is getValidateHandlers().
	ValidateHandlers() []any
	// SetValidationComplete is setValidationComplete().
	SetValidationComplete(validationComplete bool) StateInterface
	// IsValidationComplete is isValidationComplete().
	IsValidationComplete() bool
	// CleanValueKeys is getCleanValueKeys().
	CleanValueKeys() *phparray.Array
	// SetCleanValueKeys is setCleanValueKeys().
	SetCleanValueKeys(keys *phparray.Array) StateInterface
	// AddCleanValueKey is addCleanValueKey().
	AddCleanValueKey(key any) StateInterface
	// CleanValues is cleanValues().
	CleanValues() StateInterface
}

// SubformStateInterface is Drupal\Core\Form\SubformStateInterface.
type SubformStateInterface interface {
	StateInterface
	// CompleteFormState is getCompleteFormState().
	CompleteFormState() StateInterface
}

var (
	_ StateInterface        = (*State)(nil)
	_ StateInterface        = (*FormStateDecoratorBase)(nil)
	_ SubformStateInterface = (*SubformState)(nil)
)

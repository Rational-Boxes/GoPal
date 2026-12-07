package form

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// FormStateDecoratorBase is Drupal\Core\Form\FormStateDecoratorBase: a form state that
// forwards every call to the form state it decorates. The setters return the decorator, as
// PHP's `return $this`: a type that embeds it calls InitFormStateDecorator with itself, so
// they return the outer object.
type FormStateDecoratorBase struct {
	// decoratedFormState is the protected $decoratedFormState.
	decoratedFormState StateInterface
	self               StateInterface
}

// InitFormStateDecorator sets the decorated form state, and the object the setters return
// (the embedding type; nil is the base itself).
func (d *FormStateDecoratorBase) InitFormStateDecorator(decorated, self StateInterface) {
	d.decoratedFormState = decorated
	d.self = self
}

// DecoratedFormState is the protected $decoratedFormState.
func (d *FormStateDecoratorBase) DecoratedFormState() StateInterface { return d.decoratedFormState }

func (d *FormStateDecoratorBase) this() StateInterface {
	if d.self != nil {
		return d.self
	}
	return d
}

// CompleteForm is &getCompleteForm(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) CompleteForm() *phparray.Array {
	return d.decoratedFormState.CompleteForm()
}

// SetCompleteForm is setCompleteForm(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetCompleteForm(completeForm *phparray.Array) StateInterface {
	d.decoratedFormState.SetCompleteForm(completeForm)
	return d.this()
}

// LoadInclude is loadInclude(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) LoadInclude(module, typ, name string) any {
	return d.decoratedFormState.LoadInclude(module, typ, name)
}

// CacheableArray is getCacheableArray(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) CacheableArray() *phparray.Array {
	return d.decoratedFormState.CacheableArray()
}

// SetFormState is setFormState(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetFormState(additions *phparray.Array) StateInterface {
	d.decoratedFormState.SetFormState(additions)
	return d.this()
}

// SetResponse is setResponse(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetResponse(response any) StateInterface {
	d.decoratedFormState.SetResponse(response)
	return d.this()
}

// Response is getResponse(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Response() any {
	return d.decoratedFormState.Response()
}

// SetRedirect is setRedirect(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetRedirect(routeName string, routeParameters, options *phparray.Array) StateInterface {
	d.decoratedFormState.SetRedirect(routeName, routeParameters, options)
	return d.this()
}

// SetRedirectURL is setRedirectUrl(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetRedirectURL(url *routing.URL) StateInterface {
	d.decoratedFormState.SetRedirectURL(url)
	return d.this()
}

// Redirect is getRedirect(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Redirect() any {
	return d.decoratedFormState.Redirect()
}

// SetIgnoreDestination is setIgnoreDestination(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetIgnoreDestination(status bool) StateInterface {
	d.decoratedFormState.SetIgnoreDestination(status)
	return d.this()
}

// IgnoreDestination is getIgnoreDestination(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IgnoreDestination() bool {
	return d.decoratedFormState.IgnoreDestination()
}

// SetStorage is setStorage(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetStorage(storage *phparray.Array) StateInterface {
	d.decoratedFormState.SetStorage(storage)
	return d.this()
}

// Storage is &getStorage(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Storage() *phparray.Array {
	return d.decoratedFormState.Storage()
}

// Get is &get(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Get(property any) any {
	return d.decoratedFormState.Get(property)
}

// Set is set(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Set(property, value any) StateInterface {
	d.decoratedFormState.Set(property, value)
	return d.this()
}

// Has is has(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Has(property any) bool {
	return d.decoratedFormState.Has(property)
}

// SetBuildInfo is setBuildInfo(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetBuildInfo(buildInfo *phparray.Array) StateInterface {
	d.decoratedFormState.SetBuildInfo(buildInfo)
	return d.this()
}

// BuildInfo is getBuildInfo(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) BuildInfo() *phparray.Array {
	return d.decoratedFormState.BuildInfo()
}

// AddBuildInfo is addBuildInfo(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) AddBuildInfo(property string, value any) StateInterface {
	d.decoratedFormState.AddBuildInfo(property, value)
	return d.this()
}

// UserInput is &getUserInput(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) UserInput() *phparray.Array {
	return d.decoratedFormState.UserInput()
}

// SetUserInput is setUserInput(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetUserInput(userInput *phparray.Array) StateInterface {
	d.decoratedFormState.SetUserInput(userInput)
	return d.this()
}

// Values is &getValues(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Values() *phparray.Array {
	return d.decoratedFormState.Values()
}

// Value is &getValue(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Value(key, def any) any {
	return d.decoratedFormState.Value(key, def)
}

// SetValues is setValues(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetValues(values *phparray.Array) StateInterface {
	d.decoratedFormState.SetValues(values)
	return d.this()
}

// SetValue is setValue(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetValue(key, value any) StateInterface {
	d.decoratedFormState.SetValue(key, value)
	return d.this()
}

// UnsetValue is unsetValue(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) UnsetValue(key any) StateInterface {
	d.decoratedFormState.UnsetValue(key)
	return d.this()
}

// HasValue is hasValue(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) HasValue(key any) bool {
	return d.decoratedFormState.HasValue(key)
}

// IsValueEmpty is isValueEmpty(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IsValueEmpty(key any) bool {
	return d.decoratedFormState.IsValueEmpty(key)
}

// SetValueForElement is setValueForElement(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetValueForElement(element *phparray.Array, value any) StateInterface {
	d.decoratedFormState.SetValueForElement(element, value)
	return d.this()
}

// SetErrorByName is setErrorByName(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetErrorByName(name string, message any) (StateInterface, error) {
	if _, err := d.decoratedFormState.SetErrorByName(name, message); err != nil {
		return nil, err
	}
	return d.this(), nil
}

// SetError is setError(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetError(element *phparray.Array, message any) (StateInterface, error) {
	if _, err := d.decoratedFormState.SetError(element, message); err != nil {
		return nil, err
	}
	return d.this(), nil
}

// ClearErrors is clearErrors(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) ClearErrors() {
	d.decoratedFormState.ClearErrors()
}

// Errors is getErrors(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Errors() *phparray.Array {
	return d.decoratedFormState.Errors()
}

// Error is getError(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Error(element *phparray.Array) any {
	return d.decoratedFormState.Error(element)
}

// SetRebuild is setRebuild(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetRebuild(rebuild bool) StateInterface {
	d.decoratedFormState.SetRebuild(rebuild)
	return d.this()
}

// IsRebuilding is isRebuilding(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IsRebuilding() bool {
	return d.decoratedFormState.IsRebuilding()
}

// SetInvalidToken is setInvalidToken(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetInvalidToken(invalidToken bool) StateInterface {
	d.decoratedFormState.SetInvalidToken(invalidToken)
	return d.this()
}

// HasInvalidToken is hasInvalidToken(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) HasInvalidToken() bool {
	return d.decoratedFormState.HasInvalidToken()
}

// PrepareCallback is prepareCallback(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) PrepareCallback(callback any) any {
	return d.decoratedFormState.PrepareCallback(callback)
}

// FormObject is getFormObject(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) FormObject() Form {
	return d.decoratedFormState.FormObject()
}

// SetFormObject is setFormObject(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetFormObject(formObject Form) StateInterface {
	d.decoratedFormState.SetFormObject(formObject)
	return d.this()
}

// SetAlwaysProcess is setAlwaysProcess(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetAlwaysProcess(alwaysProcess bool) StateInterface {
	d.decoratedFormState.SetAlwaysProcess(alwaysProcess)
	return d.this()
}

// AlwaysProcess is getAlwaysProcess(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) AlwaysProcess() bool {
	return d.decoratedFormState.AlwaysProcess()
}

// SetButtons is setButtons(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetButtons(buttons []*phparray.Array) StateInterface {
	d.decoratedFormState.SetButtons(buttons)
	return d.this()
}

// Buttons is getButtons(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Buttons() []*phparray.Array {
	return d.decoratedFormState.Buttons()
}

// SetCached is setCached(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetCached(cache bool) (StateInterface, error) {
	if _, err := d.decoratedFormState.SetCached(cache); err != nil {
		return nil, err
	}
	return d.this(), nil
}

// IsCached is isCached(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IsCached() bool {
	return d.decoratedFormState.IsCached()
}

// DisableCache is disableCache(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) DisableCache() StateInterface {
	d.decoratedFormState.DisableCache()
	return d.this()
}

// SetExecuted is setExecuted(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetExecuted() StateInterface {
	d.decoratedFormState.SetExecuted()
	return d.this()
}

// IsExecuted is isExecuted(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IsExecuted() bool {
	return d.decoratedFormState.IsExecuted()
}

// SetGroups is setGroups(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetGroups(groups *phparray.Array) StateInterface {
	d.decoratedFormState.SetGroups(groups)
	return d.this()
}

// Groups is &getGroups(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Groups() *phparray.Array {
	return d.decoratedFormState.Groups()
}

// SetHasFileElement is setHasFileElement(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetHasFileElement(hasFileElement bool) StateInterface {
	d.decoratedFormState.SetHasFileElement(hasFileElement)
	return d.this()
}

// HasFileElement is hasFileElement(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) HasFileElement() bool {
	return d.decoratedFormState.HasFileElement()
}

// SetLimitValidationErrors is setLimitValidationErrors(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetLimitValidationErrors(limitValidationErrors *phparray.Array) StateInterface {
	d.decoratedFormState.SetLimitValidationErrors(limitValidationErrors)
	return d.this()
}

// LimitValidationErrors is getLimitValidationErrors(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) LimitValidationErrors() *phparray.Array {
	return d.decoratedFormState.LimitValidationErrors()
}

// SetMethod is setMethod(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetMethod(method string) StateInterface {
	d.decoratedFormState.SetMethod(method)
	return d.this()
}

// SetRequestMethod is setRequestMethod(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetRequestMethod(method string) StateInterface {
	d.decoratedFormState.SetRequestMethod(method)
	return d.this()
}

// IsMethodType is isMethodType(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IsMethodType(methodType string) bool {
	return d.decoratedFormState.IsMethodType(methodType)
}

// SetValidationEnforced is setValidationEnforced(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetValidationEnforced(mustValidate bool) StateInterface {
	d.decoratedFormState.SetValidationEnforced(mustValidate)
	return d.this()
}

// IsValidationEnforced is isValidationEnforced(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IsValidationEnforced() bool {
	return d.decoratedFormState.IsValidationEnforced()
}

// DisableRedirect is disableRedirect(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) DisableRedirect(noRedirect bool) StateInterface {
	d.decoratedFormState.DisableRedirect(noRedirect)
	return d.this()
}

// IsRedirectDisabled is isRedirectDisabled(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IsRedirectDisabled() bool {
	return d.decoratedFormState.IsRedirectDisabled()
}

// SetProcessInput is setProcessInput(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetProcessInput(processInput bool) StateInterface {
	d.decoratedFormState.SetProcessInput(processInput)
	return d.this()
}

// IsProcessingInput is isProcessingInput(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IsProcessingInput() bool {
	return d.decoratedFormState.IsProcessingInput()
}

// SetProgrammed is setProgrammed(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetProgrammed(programmed bool) StateInterface {
	d.decoratedFormState.SetProgrammed(programmed)
	return d.this()
}

// IsProgrammed is isProgrammed(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IsProgrammed() bool {
	return d.decoratedFormState.IsProgrammed()
}

// SetProgrammedBypassAccessCheck is setProgrammedBypassAccessCheck(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetProgrammedBypassAccessCheck(bypass bool) StateInterface {
	d.decoratedFormState.SetProgrammedBypassAccessCheck(bypass)
	return d.this()
}

// IsBypassingProgrammedAccessChecks is isBypassingProgrammedAccessChecks(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IsBypassingProgrammedAccessChecks() bool {
	return d.decoratedFormState.IsBypassingProgrammedAccessChecks()
}

// SetRebuildInfo is setRebuildInfo(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetRebuildInfo(rebuildInfo *phparray.Array) StateInterface {
	d.decoratedFormState.SetRebuildInfo(rebuildInfo)
	return d.this()
}

// RebuildInfo is getRebuildInfo(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) RebuildInfo() *phparray.Array {
	return d.decoratedFormState.RebuildInfo()
}

// AddRebuildInfo is addRebuildInfo(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) AddRebuildInfo(property string, value any) StateInterface {
	d.decoratedFormState.AddRebuildInfo(property, value)
	return d.this()
}

// SetSubmitHandlers is setSubmitHandlers(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetSubmitHandlers(submitHandlers []any) StateInterface {
	d.decoratedFormState.SetSubmitHandlers(submitHandlers)
	return d.this()
}

// SubmitHandlers is getSubmitHandlers(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SubmitHandlers() []any {
	return d.decoratedFormState.SubmitHandlers()
}

// SetSubmitted is setSubmitted(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetSubmitted() StateInterface {
	d.decoratedFormState.SetSubmitted()
	return d.this()
}

// IsSubmitted is isSubmitted(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IsSubmitted() bool {
	return d.decoratedFormState.IsSubmitted()
}

// SetTemporary is setTemporary(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetTemporary(temporary *phparray.Array) StateInterface {
	d.decoratedFormState.SetTemporary(temporary)
	return d.this()
}

// Temporary is getTemporary(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) Temporary() *phparray.Array {
	return d.decoratedFormState.Temporary()
}

// TemporaryValue is &getTemporaryValue(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) TemporaryValue(key any) any {
	return d.decoratedFormState.TemporaryValue(key)
}

// SetTemporaryValue is setTemporaryValue(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetTemporaryValue(key, value any) StateInterface {
	d.decoratedFormState.SetTemporaryValue(key, value)
	return d.this()
}

// HasTemporaryValue is hasTemporaryValue(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) HasTemporaryValue(key any) bool {
	return d.decoratedFormState.HasTemporaryValue(key)
}

// SetTriggeringElement is setTriggeringElement(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetTriggeringElement(triggeringElement *phparray.Array) StateInterface {
	d.decoratedFormState.SetTriggeringElement(triggeringElement)
	return d.this()
}

// TriggeringElement is &getTriggeringElement(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) TriggeringElement() *phparray.Array {
	return d.decoratedFormState.TriggeringElement()
}

// SetValidateHandlers is setValidateHandlers(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetValidateHandlers(validateHandlers []any) StateInterface {
	d.decoratedFormState.SetValidateHandlers(validateHandlers)
	return d.this()
}

// ValidateHandlers is getValidateHandlers(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) ValidateHandlers() []any {
	return d.decoratedFormState.ValidateHandlers()
}

// SetValidationComplete is setValidationComplete(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetValidationComplete(validationComplete bool) StateInterface {
	d.decoratedFormState.SetValidationComplete(validationComplete)
	return d.this()
}

// IsValidationComplete is isValidationComplete(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) IsValidationComplete() bool {
	return d.decoratedFormState.IsValidationComplete()
}

// CleanValueKeys is getCleanValueKeys(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) CleanValueKeys() *phparray.Array {
	return d.decoratedFormState.CleanValueKeys()
}

// SetCleanValueKeys is setCleanValueKeys(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) SetCleanValueKeys(keys *phparray.Array) StateInterface {
	d.decoratedFormState.SetCleanValueKeys(keys)
	return d.this()
}

// AddCleanValueKey is addCleanValueKey(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) AddCleanValueKey(key any) StateInterface {
	d.decoratedFormState.AddCleanValueKey(key)
	return d.this()
}

// CleanValues is cleanValues(), forwarded to the decorated form state.
func (d *FormStateDecoratorBase) CleanValues() StateInterface {
	d.decoratedFormState.CleanValues()
	return d.this()
}

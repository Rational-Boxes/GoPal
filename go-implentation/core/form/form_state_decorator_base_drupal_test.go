// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormStateDecoratorBaseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// fakeFormState is the FormStateInterface test double (Prophecy's prophesize() and
// PHPUnit's createMock()): it records every call and returns what willReturn() set (zero
// values otherwise; setters return nil, as an unconfigured prophecy returns NULL).
type fakeFormState struct {
	calls   []fakeFormStateCall
	returns map[string]any
	throws  map[string]error
}

type fakeFormStateCall struct {
	method string
	args   []any
}

func newFakeFormState() *fakeFormState {
	return &fakeFormState{returns: map[string]any{}, throws: map[string]error{}}
}

func (f *fakeFormState) record(method string, args ...any) any {
	f.calls = append(f.calls, fakeFormStateCall{method: method, args: args})
	return f.returns[method]
}

// willReturn is ->willReturn(): method returns value.
func (f *fakeFormState) willReturn(method string, value any) *fakeFormState {
	f.returns[method] = value
	return f
}

// willThrow is ->willThrow(): method fails with err.
func (f *fakeFormState) willThrow(method string, err error) *fakeFormState {
	f.throws[method] = err
	return f
}

// count is the number of calls to method with args (all calls when args is nil).
func (f *fakeFormState) count(method string, args []any) int {
	n := 0
	for _, c := range f.calls {
		if c.method == method && (args == nil || fakeArgsEqual(args, c.args)) {
			n++
		}
	}
	return n
}

// shouldBeCalled is ->shouldBeCalled(): checked when the test ends, method must have been
// called with args at least once.
func (f *fakeFormState) shouldBeCalled(t *testing.T, method string, args ...any) {
	t.Helper()
	if args == nil {
		args = []any{}
	}
	t.Cleanup(func() {
		if f.count(method, args) == 0 {
			t.Errorf("%s(%v) was not called; calls: %v", method, args, f.calls)
		}
	})
}

// expectsOnce is ->expects($this->once())->method(method)->with(args...): exactly one call
// (with args, if any are given).
func (f *fakeFormState) expectsOnce(t *testing.T, method string, args ...any) {
	t.Helper()
	t.Cleanup(func() {
		if n := f.count(method, nil); n != 1 {
			t.Errorf("%s() was called %d times, want 1", method, n)
		} else if args != nil && f.count(method, args) != 1 {
			t.Errorf("%s() was not called with %v; calls: %v", method, args, f.calls)
		}
	})
}

// fakeArgsEqual compares call arguments: arrays and values by equality, functions by identity
// (Argument::is()).
func fakeArgsEqual(want, got []any) bool {
	if len(want) != len(got) {
		return false
	}
	for i := range want {
		if !fakeValueIs(want[i], got[i]) {
			return false
		}
	}
	return true
}

// fakeValueIs is ===, with functions the same when they are the same function value.
func fakeValueIs(want, got any) bool {
	if want == nil || got == nil {
		return isNil(want) && isNil(got)
	}
	wv, gv := reflect.ValueOf(want), reflect.ValueOf(got)
	if wv.Kind() == reflect.Func {
		return gv.Kind() == reflect.Func && wv.Pointer() == gv.Pointer()
	}
	if a, ok := want.(*phparray.Array); ok {
		return a.Identical(got)
	}
	return wv.Type() == gv.Type() && reflect.DeepEqual(want, got)
}

func isNil(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Interface:
		return rv.IsNil()
	}
	return false
}

// assertSameObject is assertSame() on objects: the same instance.
func assertSameObject(t *testing.T, want, got any) {
	t.Helper()
	if !fakeValueIs(want, got) || (!isNil(want) && reflect.ValueOf(want).Kind() == reflect.Pointer && want != got) {
		t.Errorf("assertSame failed: not the same object\n want: %#v\n  got: %#v", want, got)
	}
}

func (f *fakeFormState) CompleteForm() *phparray.Array {
	r, _ := f.record("CompleteForm").(*phparray.Array)
	return r
}

func (f *fakeFormState) SetCompleteForm(completeForm *phparray.Array) form.StateInterface {
	f.record("SetCompleteForm", completeForm)
	return nil
}

func (f *fakeFormState) LoadInclude(module, typ, name string) any {
	return f.record("LoadInclude", module, typ, name)
}

func (f *fakeFormState) CacheableArray() *phparray.Array {
	r, _ := f.record("CacheableArray").(*phparray.Array)
	return r
}

func (f *fakeFormState) SetFormState(additions *phparray.Array) form.StateInterface {
	f.record("SetFormState", additions)
	return nil
}

func (f *fakeFormState) SetResponse(response any) form.StateInterface {
	f.record("SetResponse", response)
	return nil
}

func (f *fakeFormState) Response() any {
	return f.record("Response")
}

func (f *fakeFormState) SetRedirect(routeName string, routeParameters, options *phparray.Array) form.StateInterface {
	f.record("SetRedirect", routeName, routeParameters, options)
	return nil
}

func (f *fakeFormState) SetRedirectURL(url *routing.URL) form.StateInterface {
	f.record("SetRedirectURL", url)
	return nil
}

func (f *fakeFormState) Redirect() any {
	return f.record("Redirect")
}

func (f *fakeFormState) SetIgnoreDestination(status bool) form.StateInterface {
	f.record("SetIgnoreDestination", status)
	return nil
}

func (f *fakeFormState) IgnoreDestination() bool {
	r, _ := f.record("IgnoreDestination").(bool)
	return r
}

func (f *fakeFormState) SetStorage(storage *phparray.Array) form.StateInterface {
	f.record("SetStorage", storage)
	return nil
}

func (f *fakeFormState) Storage() *phparray.Array {
	r, _ := f.record("Storage").(*phparray.Array)
	return r
}

func (f *fakeFormState) Get(property any) any {
	return f.record("Get", property)
}

func (f *fakeFormState) Set(property, value any) form.StateInterface {
	f.record("Set", property, value)
	return nil
}

func (f *fakeFormState) Has(property any) bool {
	r, _ := f.record("Has", property).(bool)
	return r
}

func (f *fakeFormState) SetBuildInfo(buildInfo *phparray.Array) form.StateInterface {
	f.record("SetBuildInfo", buildInfo)
	return nil
}

func (f *fakeFormState) BuildInfo() *phparray.Array {
	r, _ := f.record("BuildInfo").(*phparray.Array)
	return r
}

func (f *fakeFormState) AddBuildInfo(property string, value any) form.StateInterface {
	f.record("AddBuildInfo", property, value)
	return nil
}

func (f *fakeFormState) UserInput() *phparray.Array {
	r, _ := f.record("UserInput").(*phparray.Array)
	return r
}

func (f *fakeFormState) SetUserInput(userInput *phparray.Array) form.StateInterface {
	f.record("SetUserInput", userInput)
	return nil
}

func (f *fakeFormState) Values() *phparray.Array {
	r, _ := f.record("Values").(*phparray.Array)
	return r
}

func (f *fakeFormState) Value(key, def any) any {
	return f.record("Value", key, def)
}

func (f *fakeFormState) SetValues(values *phparray.Array) form.StateInterface {
	f.record("SetValues", values)
	return nil
}

func (f *fakeFormState) SetValue(key, value any) form.StateInterface {
	f.record("SetValue", key, value)
	return nil
}

func (f *fakeFormState) UnsetValue(key any) form.StateInterface {
	f.record("UnsetValue", key)
	return nil
}

func (f *fakeFormState) HasValue(key any) bool {
	r, _ := f.record("HasValue", key).(bool)
	return r
}

func (f *fakeFormState) IsValueEmpty(key any) bool {
	r, _ := f.record("IsValueEmpty", key).(bool)
	return r
}

func (f *fakeFormState) SetValueForElement(element *phparray.Array, value any) form.StateInterface {
	f.record("SetValueForElement", element, value)
	return nil
}

func (f *fakeFormState) SetErrorByName(name string, message any) (form.StateInterface, error) {
	f.record("SetErrorByName", name, message)
	return nil, f.throws["SetErrorByName"]
}

func (f *fakeFormState) SetError(element *phparray.Array, message any) (form.StateInterface, error) {
	f.record("SetError", element, message)
	return nil, f.throws["SetError"]
}

func (f *fakeFormState) ClearErrors() {
	f.record("ClearErrors")
}

func (f *fakeFormState) Errors() *phparray.Array {
	r, _ := f.record("Errors").(*phparray.Array)
	return r
}

func (f *fakeFormState) Error(element *phparray.Array) any {
	return f.record("Error", element)
}

func (f *fakeFormState) SetRebuild(rebuild bool) form.StateInterface {
	f.record("SetRebuild", rebuild)
	return nil
}

func (f *fakeFormState) IsRebuilding() bool {
	r, _ := f.record("IsRebuilding").(bool)
	return r
}

func (f *fakeFormState) SetInvalidToken(invalidToken bool) form.StateInterface {
	f.record("SetInvalidToken", invalidToken)
	return nil
}

func (f *fakeFormState) HasInvalidToken() bool {
	r, _ := f.record("HasInvalidToken").(bool)
	return r
}

func (f *fakeFormState) PrepareCallback(callback any) any {
	return f.record("PrepareCallback", callback)
}

func (f *fakeFormState) FormObject() form.Form {
	r, _ := f.record("FormObject").(form.Form)
	return r
}

func (f *fakeFormState) SetFormObject(formObject form.Form) form.StateInterface {
	f.record("SetFormObject", formObject)
	return nil
}

func (f *fakeFormState) SetAlwaysProcess(alwaysProcess bool) form.StateInterface {
	f.record("SetAlwaysProcess", alwaysProcess)
	return nil
}

func (f *fakeFormState) AlwaysProcess() bool {
	r, _ := f.record("AlwaysProcess").(bool)
	return r
}

func (f *fakeFormState) SetButtons(buttons []*phparray.Array) form.StateInterface {
	f.record("SetButtons", buttons)
	return nil
}

func (f *fakeFormState) Buttons() []*phparray.Array {
	r, _ := f.record("Buttons").([]*phparray.Array)
	return r
}

func (f *fakeFormState) SetCached(cache bool) (form.StateInterface, error) {
	f.record("SetCached", cache)
	return nil, f.throws["SetCached"]
}

func (f *fakeFormState) IsCached() bool {
	r, _ := f.record("IsCached").(bool)
	return r
}

func (f *fakeFormState) DisableCache() form.StateInterface {
	f.record("DisableCache")
	return nil
}

func (f *fakeFormState) SetExecuted() form.StateInterface {
	f.record("SetExecuted")
	return nil
}

func (f *fakeFormState) IsExecuted() bool {
	r, _ := f.record("IsExecuted").(bool)
	return r
}

func (f *fakeFormState) SetGroups(groups *phparray.Array) form.StateInterface {
	f.record("SetGroups", groups)
	return nil
}

func (f *fakeFormState) Groups() *phparray.Array {
	r, _ := f.record("Groups").(*phparray.Array)
	return r
}

func (f *fakeFormState) SetHasFileElement(hasFileElement bool) form.StateInterface {
	f.record("SetHasFileElement", hasFileElement)
	return nil
}

func (f *fakeFormState) HasFileElement() bool {
	r, _ := f.record("HasFileElement").(bool)
	return r
}

func (f *fakeFormState) SetLimitValidationErrors(limitValidationErrors *phparray.Array) form.StateInterface {
	f.record("SetLimitValidationErrors", limitValidationErrors)
	return nil
}

func (f *fakeFormState) LimitValidationErrors() *phparray.Array {
	r, _ := f.record("LimitValidationErrors").(*phparray.Array)
	return r
}

func (f *fakeFormState) SetMethod(method string) form.StateInterface {
	f.record("SetMethod", method)
	return nil
}

func (f *fakeFormState) SetRequestMethod(method string) form.StateInterface {
	f.record("SetRequestMethod", method)
	return nil
}

func (f *fakeFormState) IsMethodType(methodType string) bool {
	r, _ := f.record("IsMethodType", methodType).(bool)
	return r
}

func (f *fakeFormState) SetValidationEnforced(mustValidate bool) form.StateInterface {
	f.record("SetValidationEnforced", mustValidate)
	return nil
}

func (f *fakeFormState) IsValidationEnforced() bool {
	r, _ := f.record("IsValidationEnforced").(bool)
	return r
}

func (f *fakeFormState) DisableRedirect(noRedirect bool) form.StateInterface {
	f.record("DisableRedirect", noRedirect)
	return nil
}

func (f *fakeFormState) IsRedirectDisabled() bool {
	r, _ := f.record("IsRedirectDisabled").(bool)
	return r
}

func (f *fakeFormState) SetProcessInput(processInput bool) form.StateInterface {
	f.record("SetProcessInput", processInput)
	return nil
}

func (f *fakeFormState) IsProcessingInput() bool {
	r, _ := f.record("IsProcessingInput").(bool)
	return r
}

func (f *fakeFormState) SetProgrammed(programmed bool) form.StateInterface {
	f.record("SetProgrammed", programmed)
	return nil
}

func (f *fakeFormState) IsProgrammed() bool {
	r, _ := f.record("IsProgrammed").(bool)
	return r
}

func (f *fakeFormState) SetProgrammedBypassAccessCheck(bypass bool) form.StateInterface {
	f.record("SetProgrammedBypassAccessCheck", bypass)
	return nil
}

func (f *fakeFormState) IsBypassingProgrammedAccessChecks() bool {
	r, _ := f.record("IsBypassingProgrammedAccessChecks").(bool)
	return r
}

func (f *fakeFormState) SetRebuildInfo(rebuildInfo *phparray.Array) form.StateInterface {
	f.record("SetRebuildInfo", rebuildInfo)
	return nil
}

func (f *fakeFormState) RebuildInfo() *phparray.Array {
	r, _ := f.record("RebuildInfo").(*phparray.Array)
	return r
}

func (f *fakeFormState) AddRebuildInfo(property string, value any) form.StateInterface {
	f.record("AddRebuildInfo", property, value)
	return nil
}

func (f *fakeFormState) SetSubmitHandlers(submitHandlers []any) form.StateInterface {
	f.record("SetSubmitHandlers", submitHandlers)
	return nil
}

func (f *fakeFormState) SubmitHandlers() []any {
	r, _ := f.record("SubmitHandlers").([]any)
	return r
}

func (f *fakeFormState) SetSubmitted() form.StateInterface {
	f.record("SetSubmitted")
	return nil
}

func (f *fakeFormState) IsSubmitted() bool {
	r, _ := f.record("IsSubmitted").(bool)
	return r
}

func (f *fakeFormState) SetTemporary(temporary *phparray.Array) form.StateInterface {
	f.record("SetTemporary", temporary)
	return nil
}

func (f *fakeFormState) Temporary() *phparray.Array {
	r, _ := f.record("Temporary").(*phparray.Array)
	return r
}

func (f *fakeFormState) TemporaryValue(key any) any {
	return f.record("TemporaryValue", key)
}

func (f *fakeFormState) SetTemporaryValue(key, value any) form.StateInterface {
	f.record("SetTemporaryValue", key, value)
	return nil
}

func (f *fakeFormState) HasTemporaryValue(key any) bool {
	r, _ := f.record("HasTemporaryValue", key).(bool)
	return r
}

func (f *fakeFormState) SetTriggeringElement(triggeringElement *phparray.Array) form.StateInterface {
	f.record("SetTriggeringElement", triggeringElement)
	return nil
}

func (f *fakeFormState) TriggeringElement() *phparray.Array {
	r, _ := f.record("TriggeringElement").(*phparray.Array)
	return r
}

func (f *fakeFormState) SetValidateHandlers(validateHandlers []any) form.StateInterface {
	f.record("SetValidateHandlers", validateHandlers)
	return nil
}

func (f *fakeFormState) ValidateHandlers() []any {
	r, _ := f.record("ValidateHandlers").([]any)
	return r
}

func (f *fakeFormState) SetValidationComplete(validationComplete bool) form.StateInterface {
	f.record("SetValidationComplete", validationComplete)
	return nil
}

func (f *fakeFormState) IsValidationComplete() bool {
	r, _ := f.record("IsValidationComplete").(bool)
	return r
}

func (f *fakeFormState) CleanValueKeys() *phparray.Array {
	r, _ := f.record("CleanValueKeys").(*phparray.Array)
	return r
}

func (f *fakeFormState) SetCleanValueKeys(keys *phparray.Array) form.StateInterface {
	f.record("SetCleanValueKeys", keys)
	return nil
}

func (f *fakeFormState) AddCleanValueKey(key any) form.StateInterface {
	f.record("AddCleanValueKey", key)
	return nil
}

func (f *fakeFormState) CleanValues() form.StateInterface {
	f.record("CleanValues")
	return nil
}

// nonAbstractFormStateDecoratorBase is NonAbstractFormStateDecoratorBase.
type nonAbstractFormStateDecoratorBase struct {
	form.FormStateDecoratorBase
}

func newNonAbstractFormStateDecoratorBase(decoratedFormState form.StateInterface) *nonAbstractFormStateDecoratorBase {
	d := &nonAbstractFormStateDecoratorBase{}
	d.InitFormStateDecorator(decoratedFormState, d)
	return d
}

// The test case's $decoratedFormState and $formStateDecoratorBase, set by setUp().
var (
	decoratedFormState     *fakeFormState
	formStateDecoratorBase *nonAbstractFormStateDecoratorBase
)

// setUpCreateMock is `$decorated_form_state = $this->createMock(FormStateInterface::class);
// $this->formStateDecoratorBase = new NonAbstractFormStateDecoratorBase($decorated_form_state);`.
func setUpCreateMock() *fakeFormState {
	decorated := newFakeFormState()
	formStateDecoratorBase = newNonAbstractFormStateDecoratorBase(decorated)
	return decorated
}

// formStateDecoratorBaseTestFile is __FILE__ in the providers.
const formStateDecoratorBaseTestFile = "core/tests/Drupal/Tests/Core/Form/FormStateDecoratorBaseTest.php"

// formStateDecoratorBaseTestValue resolves the PHP expressions providerLoadInclude() and
// providerPrepareCallback() leave for run time. closure is providerPrepareCallback()'s
// $closure, one function value for both arguments.
func formStateDecoratorBaseTestValue(t *testing.T, v any, closure func()) any {
	t.Helper()
	switch x := v.(type) {
	case testkit.PHP:
		switch x.Source {
		case "__FILE__":
			return formStateDecoratorBaseTestFile
		case "__FUNCTION__":
			return "providerPrepareCallback"
		case "__CLASS__":
			return `Drupal\Tests\Core\Form\FormStateDecoratorBaseTest`
		case "__METHOD__":
			return `Drupal\Tests\Core\Form\FormStateDecoratorBaseTest::providerPrepareCallback`
		case "function (): void {}":
			return closure
		case "new static('test')":
			return &formStateDecoratorBaseTestCase{name: "test"}
		}
		t.Fatalf("unsupported PHP expression %q", x.Source)
	case testkit.List:
		a := phparray.New()
		for _, e := range x {
			a.Append(formStateDecoratorBaseTestValue(t, e, closure))
		}
		return a
	}
	return formTestValue(v)
}

// formStateDecoratorBaseTestCase is `new static('test')`: an instance of the test case.
type formStateDecoratorBaseTestCase struct{ name string }

// testResponse is $this->createMock(Response::class).
type testResponse struct{ statusCode int }

// FormStateDecoratorBaseTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->decoratedFormState = $this->prophesize(FormStateInterface::class);
//
//	  $this->formStateDecoratorBase = new NonAbstractFormStateDecoratorBase($this->decoratedFormState->reveal());
//	}
func FormStateDecoratorBaseTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)

	decoratedFormState = newFakeFormState()

	formStateDecoratorBase = newNonAbstractFormStateDecoratorBase(decoratedFormState)
}

// FormStateDecoratorBaseTest_testSetFormState ports:
//
//	public function testSetFormState(): void {
//	  $form_state_additions = [
//	    'foo' => 'bar',
//	  ];
//
//	  $this->decoratedFormState->setFormState($form_state_additions)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setFormState($form_state_additions));
//	}
func FormStateDecoratorBaseTest_testSetFormState(t *testing.T) {
	formStateAdditions := phparray.Of(
		"foo", "bar",
	)

	decoratedFormState.shouldBeCalled(t, "SetFormState", formStateAdditions)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetFormState(formStateAdditions))
}

// FormStateDecoratorBaseTest_testSetAlwaysProcess ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testSetAlwaysProcess($always_process): void {
//	  $this->decoratedFormState->setAlwaysProcess($always_process)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setAlwaysProcess($always_process));
//	}
func FormStateDecoratorBaseTest_testSetAlwaysProcess(t *testing.T, a testkit.Args) {
	alwaysProcess := a.Bool(0)

	decoratedFormState.shouldBeCalled(t, "SetAlwaysProcess", alwaysProcess)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetAlwaysProcess(alwaysProcess))
}

// FormStateDecoratorBaseTest_testGetAlwaysProcess ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testGetAlwaysProcess($always_process): void {
//	  $this->decoratedFormState->getAlwaysProcess()
//	    ->willReturn($always_process)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($always_process, $this->formStateDecoratorBase->getAlwaysProcess());
//	}
func FormStateDecoratorBaseTest_testGetAlwaysProcess(t *testing.T, a testkit.Args) {
	alwaysProcess := a.Bool(0)

	decoratedFormState.willReturn("AlwaysProcess", alwaysProcess)
	decoratedFormState.shouldBeCalled(t, "AlwaysProcess")

	assert.Same(t, alwaysProcess, formStateDecoratorBase.AlwaysProcess())
}

// FormStateDecoratorBaseTest_testSetButtons ports:
//
//	public function testSetButtons(): void {
//	  $buttons = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->setButtons($buttons)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setButtons($buttons));
//	}
func FormStateDecoratorBaseTest_testSetButtons(t *testing.T) {
	// adapt: buttons are a list of elements in Go ([]*phparray.Array), so ['FOO' => 'BAR']
	// is one element.
	buttons := []*phparray.Array{phparray.Of(
		"FOO", "BAR",
	)}

	decoratedFormState.shouldBeCalled(t, "SetButtons", buttons)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetButtons(buttons))
}

// FormStateDecoratorBaseTest_testGetButtons ports:
//
//	public function testGetButtons(): void {
//	  $buttons = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->getButtons()
//	    ->willReturn($buttons)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($buttons, $this->formStateDecoratorBase->getButtons());
//	}
func FormStateDecoratorBaseTest_testGetButtons(t *testing.T) {
	// adapt: buttons are a list of elements in Go ([]*phparray.Array), so ['FOO' => 'BAR']
	// is one element.
	buttons := []*phparray.Array{phparray.Of(
		"FOO", "BAR",
	)}

	decoratedFormState.willReturn("Buttons", buttons)
	decoratedFormState.shouldBeCalled(t, "Buttons")

	assert.Same(t, buttons, formStateDecoratorBase.Buttons())
}

// FormStateDecoratorBaseTest_testSetCached ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testSetCached($cache): void {
//	  $this->decoratedFormState->setCached($cache)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setCached($cache));
//	}
func FormStateDecoratorBaseTest_testSetCached(t *testing.T, a testkit.Args) {
	cache := a.Bool(0)
	decoratedFormState.shouldBeCalled(t, "SetCached", cache)

	got, err := formStateDecoratorBase.SetCached(cache)
	assert.NoError(t, err)
	assertSameObject(t, formStateDecoratorBase, got)
}

// FormStateDecoratorBaseTest_testIsCached ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testIsCached($cache): void {
//	  $this->decoratedFormState->isCached()
//	    ->willReturn($cache)
//	    ->shouldBeCalled();
//	  $this->assertSame($cache, $this->formStateDecoratorBase->isCached());
//	}
func FormStateDecoratorBaseTest_testIsCached(t *testing.T, a testkit.Args) {
	cache := a.Bool(0)

	decoratedFormState.willReturn("IsCached", cache)
	decoratedFormState.shouldBeCalled(t, "IsCached")

	assert.Same(t, cache, formStateDecoratorBase.IsCached())
}

// FormStateDecoratorBaseTest_testSetCachedWithLogicException ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testSetCachedWithLogicException($cache): void {
//	  $this->decoratedFormState->setCached($cache)
//	    ->willThrow(\LogicException::class);
//	  $this->expectException(\LogicException::class);
//	  $this->formStateDecoratorBase->setCached($cache);
//	}
func FormStateDecoratorBaseTest_testSetCachedWithLogicException(t *testing.T, a testkit.Args) {
	cache := a.Bool(0)
	decoratedFormState.willThrow("SetCached", fmt.Errorf("%w", form.ErrLogic))
	_, err := formStateDecoratorBase.SetCached(cache)
	assert.ErrorIs(t, err, form.ErrLogic)
}

// FormStateDecoratorBaseTest_testDisableCache ports:
//
//	public function testDisableCache(): void {
//	  $this->decoratedFormState->disableCache()
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->disableCache());
//	}
func FormStateDecoratorBaseTest_testDisableCache(t *testing.T) {
	decoratedFormState.shouldBeCalled(t, "DisableCache")

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.DisableCache())
}

// FormStateDecoratorBaseTest_testSetExecuted ports:
//
//	public function testSetExecuted(): void {
//	  $this->decoratedFormState->setExecuted()
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setExecuted());
//	}
func FormStateDecoratorBaseTest_testSetExecuted(t *testing.T) {
	decoratedFormState.shouldBeCalled(t, "SetExecuted")

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetExecuted())
}

// FormStateDecoratorBaseTest_testIsExecuted ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testIsExecuted($executed): void {
//	  $this->decoratedFormState->isExecuted()
//	    ->willReturn($executed)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($executed, $this->formStateDecoratorBase->isExecuted());
//	}
func FormStateDecoratorBaseTest_testIsExecuted(t *testing.T, a testkit.Args) {
	executed := a.Bool(0)

	decoratedFormState.willReturn("IsExecuted", executed)
	decoratedFormState.shouldBeCalled(t, "IsExecuted")

	assert.Same(t, executed, formStateDecoratorBase.IsExecuted())
}

// FormStateDecoratorBaseTest_testSetGroups ports:
//
//	public function testSetGroups(): void {
//	  $groups = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->setGroups($groups)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setGroups($groups));
//	}
func FormStateDecoratorBaseTest_testSetGroups(t *testing.T) {
	groups := phparray.Of(
		"FOO", "BAR",
	)

	decoratedFormState.shouldBeCalled(t, "SetGroups", groups)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetGroups(groups))
}

// FormStateDecoratorBaseTest_testGetGroups ports:
//
//	public function testGetGroups(): void {
//	  $groups = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  // Use PHPUnit for mocking, because Prophecy cannot mock methods that return
//	  // by reference. See \Prophecy\Doubler\Generator\Node::getCode().
//	  $decorated_form_state = $this->createMock(FormStateInterface::class);
//	  $decorated_form_state->expects($this->once())
//	    ->method('getGroups')
//	    ->willReturn($groups);
//
//	  $this->formStateDecoratorBase = new NonAbstractFormStateDecoratorBase($decorated_form_state);
//
//	  $this->assertSame($groups, $this->formStateDecoratorBase->getGroups());
//	}
func FormStateDecoratorBaseTest_testGetGroups(t *testing.T) {
	groups := phparray.Of(
		"FOO", "BAR",
	)

	// Use PHPUnit for mocking, because Prophecy cannot mock methods that return by
	// reference. See \Prophecy\Doubler\Generator\Node::getCode().
	decorated := setUpCreateMock()
	decorated.expectsOnce(t, "Groups")
	decorated.willReturn("Groups", groups)

	assert.Same(t, groups, formStateDecoratorBase.Groups())
}

// FormStateDecoratorBaseTest_testSetHasFileElement ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testSetHasFileElement($has_file_element): void {
//	  $this->decoratedFormState->setHasFileElement($has_file_element)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setHasFileElement($has_file_element));
//	}
func FormStateDecoratorBaseTest_testSetHasFileElement(t *testing.T, a testkit.Args) {
	hasFileElement := a.Bool(0)

	decoratedFormState.shouldBeCalled(t, "SetHasFileElement", hasFileElement)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetHasFileElement(hasFileElement))
}

// FormStateDecoratorBaseTest_testHasFileElement ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testHasFileElement($has_file_element): void {
//	  $this->decoratedFormState->hasFileElement()
//	    ->willReturn($has_file_element)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($has_file_element, $this->formStateDecoratorBase->hasFileElement());
//	}
func FormStateDecoratorBaseTest_testHasFileElement(t *testing.T, a testkit.Args) {
	hasFileElement := a.Bool(0)

	decoratedFormState.willReturn("HasFileElement", hasFileElement)
	decoratedFormState.shouldBeCalled(t, "HasFileElement")

	assert.Same(t, hasFileElement, formStateDecoratorBase.HasFileElement())
}

// FormStateDecoratorBaseTest_testSetLimitValidationErrors ports:
//
//	#[DataProvider('providerLimitValidationErrors')]
//	public function testSetLimitValidationErrors($limit_validation_errors): void {
//	  $this->decoratedFormState->setLimitValidationErrors($limit_validation_errors)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setLimitValidationErrors($limit_validation_errors));
//	}
func FormStateDecoratorBaseTest_testSetLimitValidationErrors(t *testing.T, a testkit.Args) {
	var limitValidationErrors *phparray.Array
	if !a.IsNull(0) {
		limitValidationErrors = testkit.ToArray(a.Get(0, nil))
	}

	decoratedFormState.shouldBeCalled(t, "SetLimitValidationErrors", limitValidationErrors)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetLimitValidationErrors(limitValidationErrors))
}

// FormStateDecoratorBaseTest_testGetLimitValidationErrors ports:
//
//	#[DataProvider('providerLimitValidationErrors')]
//	public function testGetLimitValidationErrors($limit_validation_errors): void {
//	  $this->decoratedFormState->getLimitValidationErrors()
//	    ->willReturn($limit_validation_errors)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($limit_validation_errors, $this->formStateDecoratorBase->getLimitValidationErrors());
//	}
func FormStateDecoratorBaseTest_testGetLimitValidationErrors(t *testing.T, a testkit.Args) {
	var limitValidationErrors *phparray.Array
	if !a.IsNull(0) {
		limitValidationErrors = testkit.ToArray(a.Get(0, nil))
	}

	decoratedFormState.willReturn("LimitValidationErrors", limitValidationErrors)
	decoratedFormState.shouldBeCalled(t, "LimitValidationErrors")

	assert.Same(t, limitValidationErrors, formStateDecoratorBase.LimitValidationErrors())
}

// FormStateDecoratorBaseTest_testSetMethod ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testSetMethod($method): void {
//	  $this->decoratedFormState->setMethod($method)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setMethod($method));
//	}
func FormStateDecoratorBaseTest_testSetMethod(t *testing.T, a testkit.Args) {
	// adapt: the provider passes booleans; Go's setMethod() takes a string, (string) $method.
	method := phparray.ScalarString(a.Get(0, nil))

	decoratedFormState.shouldBeCalled(t, "SetMethod", method)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetMethod(method))
}

// FormStateDecoratorBaseTest_testIsMethodType ports:
//
//	#[DataProvider('providerIsMethodType')]
//	public function testIsMethodType($expected_return_value, $method_type): void {
//	  $this->decoratedFormState->isMethodType($method_type)
//	    ->willReturn($expected_return_value)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($expected_return_value, $this->formStateDecoratorBase->isMethodType($method_type));
//	}
func FormStateDecoratorBaseTest_testIsMethodType(t *testing.T, a testkit.Args) {
	expectedReturnValue := a.Bool(0)
	methodType := a.Str(1)

	decoratedFormState.willReturn("IsMethodType", expectedReturnValue)
	decoratedFormState.shouldBeCalled(t, "IsMethodType", methodType)

	assert.Same(t, expectedReturnValue, formStateDecoratorBase.IsMethodType(methodType))
}

// FormStateDecoratorBaseTest_testSetRequestMethod ports:
//
//	#[DataProvider('providerSetRequestMethod')]
//	public function testSetRequestMethod($method): void {
//	  $this->decoratedFormState->setRequestMethod($method)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setRequestMethod($method));
//	}
func FormStateDecoratorBaseTest_testSetRequestMethod(t *testing.T, a testkit.Args) {
	method := a.Str(0)

	decoratedFormState.shouldBeCalled(t, "SetRequestMethod", method)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetRequestMethod(method))
}

// FormStateDecoratorBaseTest_testSetValidationEnforced ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testSetValidationEnforced($must_validate): void {
//	  $this->decoratedFormState->setValidationEnforced($must_validate)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setValidationEnforced($must_validate));
//	}
func FormStateDecoratorBaseTest_testSetValidationEnforced(t *testing.T, a testkit.Args) {
	mustValidate := a.Bool(0)

	decoratedFormState.shouldBeCalled(t, "SetValidationEnforced", mustValidate)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetValidationEnforced(mustValidate))
}

// FormStateDecoratorBaseTest_testIsValidationEnforced ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testIsValidationEnforced($must_validate): void {
//	  $this->decoratedFormState->isValidationEnforced()
//	    ->willReturn($must_validate)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($must_validate, $this->formStateDecoratorBase->isValidationEnforced());
//	}
func FormStateDecoratorBaseTest_testIsValidationEnforced(t *testing.T, a testkit.Args) {
	mustValidate := a.Bool(0)

	decoratedFormState.willReturn("IsValidationEnforced", mustValidate)
	decoratedFormState.shouldBeCalled(t, "IsValidationEnforced")

	assert.Same(t, mustValidate, formStateDecoratorBase.IsValidationEnforced())
}

// FormStateDecoratorBaseTest_testDisableRedirect ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testDisableRedirect($no_redirect): void {
//	  $this->decoratedFormState->disableRedirect($no_redirect)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->disableRedirect($no_redirect));
//	}
func FormStateDecoratorBaseTest_testDisableRedirect(t *testing.T, a testkit.Args) {
	noRedirect := a.Bool(0)

	decoratedFormState.shouldBeCalled(t, "DisableRedirect", noRedirect)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.DisableRedirect(noRedirect))
}

// FormStateDecoratorBaseTest_testIsRedirectDisabled ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testIsRedirectDisabled($no_redirect): void {
//	  $this->decoratedFormState->isRedirectDisabled()
//	    ->willReturn($no_redirect)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($no_redirect, $this->formStateDecoratorBase->isRedirectDisabled());
//	}
func FormStateDecoratorBaseTest_testIsRedirectDisabled(t *testing.T, a testkit.Args) {
	noRedirect := a.Bool(0)

	decoratedFormState.willReturn("IsRedirectDisabled", noRedirect)
	decoratedFormState.shouldBeCalled(t, "IsRedirectDisabled")

	assert.Same(t, noRedirect, formStateDecoratorBase.IsRedirectDisabled())
}

// FormStateDecoratorBaseTest_testSetProcessInput ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testSetProcessInput($process_input): void {
//	  $this->decoratedFormState->setProcessInput($process_input)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setProcessInput($process_input));
//	}
func FormStateDecoratorBaseTest_testSetProcessInput(t *testing.T, a testkit.Args) {
	processInput := a.Bool(0)

	decoratedFormState.shouldBeCalled(t, "SetProcessInput", processInput)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetProcessInput(processInput))
}

// FormStateDecoratorBaseTest_testIsProcessingInput ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testIsProcessingInput($process_input): void {
//	  $this->decoratedFormState->isProcessingInput()
//	    ->willReturn($process_input)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($process_input, $this->formStateDecoratorBase->isProcessingInput());
//	}
func FormStateDecoratorBaseTest_testIsProcessingInput(t *testing.T, a testkit.Args) {
	processInput := a.Bool(0)

	decoratedFormState.willReturn("IsProcessingInput", processInput)
	decoratedFormState.shouldBeCalled(t, "IsProcessingInput")

	assert.Same(t, processInput, formStateDecoratorBase.IsProcessingInput())
}

// FormStateDecoratorBaseTest_testSetProgrammed ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testSetProgrammed($programmed): void {
//	  $this->decoratedFormState->setProgrammed($programmed)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setProgrammed($programmed));
//	}
func FormStateDecoratorBaseTest_testSetProgrammed(t *testing.T, a testkit.Args) {
	programmed := a.Bool(0)

	decoratedFormState.shouldBeCalled(t, "SetProgrammed", programmed)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetProgrammed(programmed))
}

// FormStateDecoratorBaseTest_testIsProgrammed ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testIsProgrammed($programmed): void {
//	  $this->decoratedFormState->isProgrammed()
//	    ->willReturn($programmed)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($programmed, $this->formStateDecoratorBase->isProgrammed());
//	}
func FormStateDecoratorBaseTest_testIsProgrammed(t *testing.T, a testkit.Args) {
	programmed := a.Bool(0)

	decoratedFormState.willReturn("IsProgrammed", programmed)
	decoratedFormState.shouldBeCalled(t, "IsProgrammed")

	assert.Same(t, programmed, formStateDecoratorBase.IsProgrammed())
}

// FormStateDecoratorBaseTest_testSetProgrammedBypassAccessCheck ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testSetProgrammedBypassAccessCheck($programmed_bypass_access_check): void {
//	  $this->decoratedFormState->setProgrammedBypassAccessCheck($programmed_bypass_access_check)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setProgrammedBypassAccessCheck($programmed_bypass_access_check));
//	}
func FormStateDecoratorBaseTest_testSetProgrammedBypassAccessCheck(t *testing.T, a testkit.Args) {
	programmedBypassAccessCheck := a.Bool(0)

	decoratedFormState.shouldBeCalled(t, "SetProgrammedBypassAccessCheck", programmedBypassAccessCheck)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetProgrammedBypassAccessCheck(programmedBypassAccessCheck))
}

// FormStateDecoratorBaseTest_testIsBypassingProgrammedAccessChecks ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testIsBypassingProgrammedAccessChecks($programmed_bypass_access_check): void {
//	  $this->decoratedFormState->isBypassingProgrammedAccessChecks()
//	    ->willReturn($programmed_bypass_access_check)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($programmed_bypass_access_check, $this->formStateDecoratorBase->isBypassingProgrammedAccessChecks());
//	}
func FormStateDecoratorBaseTest_testIsBypassingProgrammedAccessChecks(t *testing.T, a testkit.Args) {
	programmedBypassAccessCheck := a.Bool(0)

	decoratedFormState.willReturn("IsBypassingProgrammedAccessChecks", programmedBypassAccessCheck)
	decoratedFormState.shouldBeCalled(t, "IsBypassingProgrammedAccessChecks")

	assert.Same(t, programmedBypassAccessCheck, formStateDecoratorBase.IsBypassingProgrammedAccessChecks())
}

// FormStateDecoratorBaseTest_testSetRebuildInfo ports:
//
//	public function testSetRebuildInfo(): void {
//	  $rebuild_info = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->setRebuildInfo($rebuild_info)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setRebuildInfo($rebuild_info));
//	}
func FormStateDecoratorBaseTest_testSetRebuildInfo(t *testing.T) {
	rebuildInfo := phparray.Of(
		"FOO", "BAR",
	)

	decoratedFormState.shouldBeCalled(t, "SetRebuildInfo", rebuildInfo)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetRebuildInfo(rebuildInfo))
}

// FormStateDecoratorBaseTest_testGetRebuildInfo ports:
//
//	public function testGetRebuildInfo(): void {
//	  $rebuild_info = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->getRebuildInfo()
//	    ->willReturn($rebuild_info)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($rebuild_info, $this->formStateDecoratorBase->getRebuildInfo());
//	}
func FormStateDecoratorBaseTest_testGetRebuildInfo(t *testing.T) {
	rebuildInfo := phparray.Of(
		"FOO", "BAR",
	)

	decoratedFormState.willReturn("RebuildInfo", rebuildInfo)
	decoratedFormState.shouldBeCalled(t, "RebuildInfo")

	assert.Same(t, rebuildInfo, formStateDecoratorBase.RebuildInfo())
}

// FormStateDecoratorBaseTest_testAddRebuildInfo ports:
//
//	public function testAddRebuildInfo(): void {
//	  $property = 'FOO';
//	  $value = 'BAR';
//
//	  $this->decoratedFormState->addRebuildInfo($property, $value);
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->addRebuildInfo($property, $value));
//	}
func FormStateDecoratorBaseTest_testAddRebuildInfo(t *testing.T) {
	property := "FOO"
	value := "BAR"

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.AddRebuildInfo(property, value))
}

// FormStateDecoratorBaseTest_testSetStorage ports:
//
//	public function testSetStorage(): void {
//	  $storage = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->setStorage($storage)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setStorage($storage));
//	}
func FormStateDecoratorBaseTest_testSetStorage(t *testing.T) {
	storage := phparray.Of(
		"FOO", "BAR",
	)

	decoratedFormState.shouldBeCalled(t, "SetStorage", storage)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetStorage(storage))
}

// FormStateDecoratorBaseTest_testGetStorage ports:
//
//	public function testGetStorage(): void {
//	  $storage = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  // Use PHPUnit for mocking, because Prophecy cannot mock methods that return
//	  // by reference. See \Prophecy\Doubler\Generator\Node::getCode().
//	  $decorated_form_state = $this->createMock(FormStateInterface::class);
//	  $decorated_form_state->expects($this->once())
//	    ->method('getStorage')
//	    ->willReturn($storage);
//
//	  $this->formStateDecoratorBase = new NonAbstractFormStateDecoratorBase($decorated_form_state);
//
//	  $this->assertSame($storage, $this->formStateDecoratorBase->getStorage());
//	}
func FormStateDecoratorBaseTest_testGetStorage(t *testing.T) {
	storage := phparray.Of(
		"FOO", "BAR",
	)

	// Use PHPUnit for mocking, because Prophecy cannot mock methods that return by
	// reference. See \Prophecy\Doubler\Generator\Node::getCode().
	decorated := setUpCreateMock()
	decorated.expectsOnce(t, "Storage")
	decorated.willReturn("Storage", storage)

	assert.Same(t, storage, formStateDecoratorBase.Storage())
}

// FormStateDecoratorBaseTest_testSetSubmitHandlers ports:
//
//	public function testSetSubmitHandlers(): void {
//	  $submit_handlers = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->setSubmitHandlers($submit_handlers)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setSubmitHandlers($submit_handlers));
//	}
func FormStateDecoratorBaseTest_testSetSubmitHandlers(t *testing.T) {
	// adapt: handlers are a list in Go ([]any), so ['FOO' => 'BAR'] keeps its value only.
	submitHandlers := []any{
		"BAR",
	}

	decoratedFormState.shouldBeCalled(t, "SetSubmitHandlers", submitHandlers)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetSubmitHandlers(submitHandlers))
}

// FormStateDecoratorBaseTest_testGetSubmitHandlers ports:
//
//	public function testGetSubmitHandlers(): void {
//	  $submit_handlers = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->getSubmitHandlers()
//	    ->willReturn($submit_handlers)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($submit_handlers, $this->formStateDecoratorBase->getSubmitHandlers());
//	}
func FormStateDecoratorBaseTest_testGetSubmitHandlers(t *testing.T) {
	// adapt: handlers are a list in Go ([]any), so ['FOO' => 'BAR'] keeps its value only.
	submitHandlers := []any{
		"BAR",
	}

	decoratedFormState.willReturn("SubmitHandlers", submitHandlers)
	decoratedFormState.shouldBeCalled(t, "SubmitHandlers")

	assert.Same(t, submitHandlers, formStateDecoratorBase.SubmitHandlers())
}

// FormStateDecoratorBaseTest_testSetSubmitted ports:
//
//	public function testSetSubmitted(): void {
//	  $this->decoratedFormState->setSubmitted()
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setSubmitted());
//	}
func FormStateDecoratorBaseTest_testSetSubmitted(t *testing.T) {
	decoratedFormState.shouldBeCalled(t, "SetSubmitted")

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetSubmitted())
}

// FormStateDecoratorBaseTest_testIsSubmitted ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testIsSubmitted($submitted): void {
//	  $this->decoratedFormState->isSubmitted()
//	    ->willReturn($submitted);
//
//	  $this->assertSame($submitted, $this->formStateDecoratorBase->isSubmitted());
//	}
func FormStateDecoratorBaseTest_testIsSubmitted(t *testing.T, a testkit.Args) {
	submitted := a.Bool(0)
	decoratedFormState.willReturn("IsSubmitted", submitted)

	assert.Same(t, submitted, formStateDecoratorBase.IsSubmitted())
}

// FormStateDecoratorBaseTest_testSetTemporary ports:
//
//	public function testSetTemporary(): void {
//	  $temporary = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->setTemporary($temporary)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setTemporary($temporary));
//	}
func FormStateDecoratorBaseTest_testSetTemporary(t *testing.T) {
	temporary := phparray.Of(
		"FOO", "BAR",
	)

	decoratedFormState.shouldBeCalled(t, "SetTemporary", temporary)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetTemporary(temporary))
}

// FormStateDecoratorBaseTest_testGetTemporary ports:
//
//	public function testGetTemporary(): void {
//	  $temporary = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->getTemporary()
//	    ->willReturn($temporary)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($temporary, $this->formStateDecoratorBase->getTemporary());
//	}
func FormStateDecoratorBaseTest_testGetTemporary(t *testing.T) {
	temporary := phparray.Of(
		"FOO", "BAR",
	)

	decoratedFormState.willReturn("Temporary", temporary)
	decoratedFormState.shouldBeCalled(t, "Temporary")

	assert.Same(t, temporary, formStateDecoratorBase.Temporary())
}

// FormStateDecoratorBaseTest_testSetTemporaryValue ports:
//
//	#[DataProvider('providerSetTemporaryValue')]
//	public function testSetTemporaryValue($key, $value): void {
//	  $this->decoratedFormState->setTemporaryValue($key, $value)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setTemporaryValue($key, $value));
//	}
func FormStateDecoratorBaseTest_testSetTemporaryValue(t *testing.T, a testkit.Args) {
	key := testkit.Array(a.Get(0, nil))
	value := a.Get(1, nil)

	decoratedFormState.shouldBeCalled(t, "SetTemporaryValue", key, value)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetTemporaryValue(key, value))
}

// FormStateDecoratorBaseTest_testGetTemporaryValue ports:
//
//	#[DataProvider('providerGetTemporaryValue')]
//	public function testGetTemporaryValue(string|array $key, mixed $value = NULL): void {
//	  // Use PHPUnit for mocking, because Prophecy cannot mock methods that return
//	  // by reference. See \Prophecy\Doubler\Generator\Node::getCode().
//	  $decorated_form_state = $this->createMock(FormStateInterface::class);
//	  $decorated_form_state->expects($this->once())
//	    ->method('getTemporaryValue')
//	    ->with($key)
//	    ->willReturn($value);
//
//	  $this->formStateDecoratorBase = new NonAbstractFormStateDecoratorBase($decorated_form_state);
//
//	  $this->assertSame($value, $this->formStateDecoratorBase->getTemporaryValue($key));
//	}
func FormStateDecoratorBaseTest_testGetTemporaryValue(t *testing.T, a testkit.Args) {
	key := testkit.Array(a.Get(0, nil))
	value := a.Get(1, nil)

	// Use PHPUnit for mocking, because Prophecy cannot mock methods that return by
	// reference. See \Prophecy\Doubler\Generator\Node::getCode().
	decorated := setUpCreateMock()
	decorated.expectsOnce(t, "TemporaryValue", key)
	decorated.willReturn("TemporaryValue", value)

	assert.Same(t, value, formStateDecoratorBase.TemporaryValue(key))
}

// FormStateDecoratorBaseTest_testHasTemporaryValue ports:
//
//	#[DataProvider('providerHasTemporaryValue')]
//	public function testHasTemporaryValue($exists, $key): void {
//	  $this->decoratedFormState->hasTemporaryValue($key)
//	    ->willReturn($exists)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($exists, $this->formStateDecoratorBase->hasTemporaryValue($key));
//	}
func FormStateDecoratorBaseTest_testHasTemporaryValue(t *testing.T, a testkit.Args) {
	exists := a.Bool(0)
	key := a.Get(1, nil)

	decoratedFormState.willReturn("HasTemporaryValue", exists)
	decoratedFormState.shouldBeCalled(t, "HasTemporaryValue", key)

	assert.Same(t, exists, formStateDecoratorBase.HasTemporaryValue(key))
}

// FormStateDecoratorBaseTest_testSetTriggeringElement ports:
//
//	public function testSetTriggeringElement(): void {
//	  $triggering_element = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->setTriggeringElement($triggering_element)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setTriggeringElement($triggering_element));
//	}
func FormStateDecoratorBaseTest_testSetTriggeringElement(t *testing.T) {
	triggeringElement := phparray.Of(
		"FOO", "BAR",
	)

	decoratedFormState.shouldBeCalled(t, "SetTriggeringElement", triggeringElement)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetTriggeringElement(triggeringElement))
}

// FormStateDecoratorBaseTest_testGetTriggeringElement ports:
//
//	public function testGetTriggeringElement(): void {
//	  $triggering_element = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  // Use PHPUnit for mocking, because Prophecy cannot mock methods that return
//	  // by reference. See \Prophecy\Doubler\Generator\Node::getCode().
//	  $decorated_form_state = $this->createMock(FormStateInterface::class);
//	  $decorated_form_state->expects($this->once())
//	    ->method('getTriggeringElement')
//	    ->willReturn($triggering_element);
//
//	  $this->formStateDecoratorBase = new NonAbstractFormStateDecoratorBase($decorated_form_state);
//
//	  $this->assertSame($triggering_element, $this->formStateDecoratorBase->getTriggeringElement());
//	}
func FormStateDecoratorBaseTest_testGetTriggeringElement(t *testing.T) {
	triggeringElement := phparray.Of(
		"FOO", "BAR",
	)

	// Use PHPUnit for mocking, because Prophecy cannot mock methods that return by
	// reference. See \Prophecy\Doubler\Generator\Node::getCode().
	decorated := setUpCreateMock()
	decorated.expectsOnce(t, "TriggeringElement")
	decorated.willReturn("TriggeringElement", triggeringElement)

	assert.Same(t, triggeringElement, formStateDecoratorBase.TriggeringElement())
}

// FormStateDecoratorBaseTest_testSetValidateHandlers ports:
//
//	public function testSetValidateHandlers(): void {
//	  $validate_handlers = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->setValidateHandlers($validate_handlers)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setValidateHandlers($validate_handlers));
//	}
func FormStateDecoratorBaseTest_testSetValidateHandlers(t *testing.T) {
	// adapt: handlers are a list in Go ([]any), so ['FOO' => 'BAR'] keeps its value only.
	validateHandlers := []any{
		"BAR",
	}

	decoratedFormState.shouldBeCalled(t, "SetValidateHandlers", validateHandlers)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetValidateHandlers(validateHandlers))
}

// FormStateDecoratorBaseTest_testGetValidateHandlers ports:
//
//	public function testGetValidateHandlers(): void {
//	  $validate_handlers = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->getValidateHandlers()
//	    ->willReturn($validate_handlers)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($validate_handlers, $this->formStateDecoratorBase->getValidateHandlers());
//	}
func FormStateDecoratorBaseTest_testGetValidateHandlers(t *testing.T) {
	// adapt: handlers are a list in Go ([]any), so ['FOO' => 'BAR'] keeps its value only.
	validateHandlers := []any{
		"BAR",
	}

	decoratedFormState.willReturn("ValidateHandlers", validateHandlers)
	decoratedFormState.shouldBeCalled(t, "ValidateHandlers")

	assert.Same(t, validateHandlers, formStateDecoratorBase.ValidateHandlers())
}

// FormStateDecoratorBaseTest_testSetValidationComplete ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testSetValidationComplete($complete): void {
//	  $this->decoratedFormState->setValidationComplete($complete)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setValidationComplete($complete));
//	}
func FormStateDecoratorBaseTest_testSetValidationComplete(t *testing.T, a testkit.Args) {
	complete := a.Bool(0)

	decoratedFormState.shouldBeCalled(t, "SetValidationComplete", complete)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetValidationComplete(complete))
}

// FormStateDecoratorBaseTest_testIsValidationComplete ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testIsValidationComplete($complete): void {
//	  $this->decoratedFormState->isValidationComplete()
//	    ->willReturn($complete)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($complete, $this->formStateDecoratorBase->isValidationComplete());
//	}
func FormStateDecoratorBaseTest_testIsValidationComplete(t *testing.T, a testkit.Args) {
	complete := a.Bool(0)

	decoratedFormState.willReturn("IsValidationComplete", complete)
	decoratedFormState.shouldBeCalled(t, "IsValidationComplete")

	assert.Same(t, complete, formStateDecoratorBase.IsValidationComplete())
}

// FormStateDecoratorBaseTest_testLoadInclude ports:
//
//	#[DataProvider('providerLoadInclude')]
//	public function testLoadInclude($expected, $module, $type, $name): void {
//	  $this->decoratedFormState->loadInclude($module, $type, $name)
//	    ->willReturn($expected)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($expected, $this->formStateDecoratorBase->loadInclude($module, $type, $name));
//	}
func FormStateDecoratorBaseTest_testLoadInclude(t *testing.T, a testkit.Args) {
	expected := formStateDecoratorBaseTestValue(t, a.Get(0, nil), nil)
	module, typ, name := a.Str(1), a.Str(2), a.Str(3)

	decoratedFormState.willReturn("LoadInclude", expected)
	decoratedFormState.shouldBeCalled(t, "LoadInclude", module, typ, name)

	assert.Same(t, expected, formStateDecoratorBase.LoadInclude(module, typ, name))
}

// FormStateDecoratorBaseTest_testGetCacheableArray ports:
//
//	public function testGetCacheableArray(): void {
//	  $cacheable_array = [
//	    'foo' => 'bar',
//	  ];
//
//	  $this->decoratedFormState->getCacheableArray()
//	    ->willReturn($cacheable_array)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($cacheable_array, $this->formStateDecoratorBase->getCacheableArray());
//	}
func FormStateDecoratorBaseTest_testGetCacheableArray(t *testing.T) {
	cacheableArray := phparray.Of(
		"foo", "bar",
	)

	decoratedFormState.willReturn("CacheableArray", cacheableArray)
	decoratedFormState.shouldBeCalled(t, "CacheableArray")

	assert.Same(t, cacheableArray, formStateDecoratorBase.CacheableArray())
}

// FormStateDecoratorBaseTest_testSetCompleteForm ports:
//
//	public function testSetCompleteForm(): void {
//	  $complete_form = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->setCompleteForm($complete_form)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setCompleteForm($complete_form));
//	}
func FormStateDecoratorBaseTest_testSetCompleteForm(t *testing.T) {
	completeForm := phparray.Of(
		"FOO", "BAR",
	)

	decoratedFormState.shouldBeCalled(t, "SetCompleteForm", completeForm)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetCompleteForm(completeForm))
}

// FormStateDecoratorBaseTest_testGetCompleteForm ports:
//
//	public function testGetCompleteForm(): void {
//	  $complete_form = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  // Use PHPUnit for mocking, because Prophecy cannot mock methods that return
//	  // by reference. See \Prophecy\Doubler\Generator\Node::getCode().
//	  $decorated_form_state = $this->createMock(FormStateInterface::class);
//	  $decorated_form_state->expects($this->once())
//	    ->method('getCompleteForm')
//	    ->willReturn($complete_form);
//
//	  $this->formStateDecoratorBase = new NonAbstractFormStateDecoratorBase($decorated_form_state);
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setCompleteForm($complete_form));
//	  $this->assertSame($complete_form, $this->formStateDecoratorBase->getCompleteForm());
//	}
func FormStateDecoratorBaseTest_testGetCompleteForm(t *testing.T) {
	completeForm := phparray.Of(
		"FOO", "BAR",
	)

	// Use PHPUnit for mocking, because Prophecy cannot mock methods that return by
	// reference. See \Prophecy\Doubler\Generator\Node::getCode().
	decorated := setUpCreateMock()
	decorated.expectsOnce(t, "CompleteForm")
	decorated.willReturn("CompleteForm", completeForm)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetCompleteForm(completeForm))
	assert.Same(t, completeForm, formStateDecoratorBase.CompleteForm())
}

// FormStateDecoratorBaseTest_testSet ports:
//
//	#[DataProvider('providerSet')]
//	public function testSet($key, $value): void {
//	  $this->decoratedFormState->set($key, $value)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->set($key, $value));
//	}
func FormStateDecoratorBaseTest_testSet(t *testing.T, a testkit.Args) {
	key := a.Get(0, nil)
	value := a.Get(1, nil)

	decoratedFormState.shouldBeCalled(t, "Set", key, value)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.Set(key, value))
}

// FormStateDecoratorBaseTest_testGet ports:
//
//	#[DataProvider('providerGet')]
//	public function testGet($key, $value = NULL): void {
//
//	  // Use PHPUnit for mocking, because Prophecy cannot mock methods that return
//	  // by reference. See \Prophecy\Doubler\Generator\Node::getCode().
//	  $decorated_form_state = $this->createMock(FormStateInterface::class);
//	  $decorated_form_state->expects($this->once())
//	    ->method('get')
//	    ->with($key)
//	    ->willReturn($value);
//
//	  $this->formStateDecoratorBase = new NonAbstractFormStateDecoratorBase($decorated_form_state);
//
//	  $this->assertSame($value, $this->formStateDecoratorBase->get($key));
//	}
func FormStateDecoratorBaseTest_testGet(t *testing.T, a testkit.Args) {
	key := a.Get(0, nil)
	value := a.Get(1, nil)

	// Use PHPUnit for mocking, because Prophecy cannot mock methods that return by
	// reference. See \Prophecy\Doubler\Generator\Node::getCode().
	decorated := setUpCreateMock()
	decorated.expectsOnce(t, "Get", key)
	decorated.willReturn("Get", value)

	assert.Same(t, value, formStateDecoratorBase.Get(key))
}

// FormStateDecoratorBaseTest_testHas ports:
//
//	#[DataProvider('providerHas')]
//	public function testHas($exists, $key): void {
//	  $this->decoratedFormState->has($key)
//	    ->willReturn($exists)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($exists, $this->formStateDecoratorBase->has($key));
//	}
func FormStateDecoratorBaseTest_testHas(t *testing.T, a testkit.Args) {
	exists := a.Bool(0)
	key := a.Get(1, nil)

	decoratedFormState.willReturn("Has", exists)
	decoratedFormState.shouldBeCalled(t, "Has", key)

	assert.Same(t, exists, formStateDecoratorBase.Has(key))
}

// FormStateDecoratorBaseTest_testSetBuildInfo ports:
//
//	public function testSetBuildInfo(): void {
//	  $build_info = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->setBuildInfo($build_info)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setBuildInfo($build_info));
//	}
func FormStateDecoratorBaseTest_testSetBuildInfo(t *testing.T) {
	buildInfo := phparray.Of(
		"FOO", "BAR",
	)

	decoratedFormState.shouldBeCalled(t, "SetBuildInfo", buildInfo)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetBuildInfo(buildInfo))
}

// FormStateDecoratorBaseTest_testGetBuildInfo ports:
//
//	public function testGetBuildInfo(): void {
//	  $build_info = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->getBuildInfo()
//	    ->willReturn($build_info)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($build_info, $this->formStateDecoratorBase->getBuildInfo());
//	}
func FormStateDecoratorBaseTest_testGetBuildInfo(t *testing.T) {
	buildInfo := phparray.Of(
		"FOO", "BAR",
	)

	decoratedFormState.willReturn("BuildInfo", buildInfo)
	decoratedFormState.shouldBeCalled(t, "BuildInfo")

	assert.Same(t, buildInfo, formStateDecoratorBase.BuildInfo())
}

// FormStateDecoratorBaseTest_testAddBuildInfo ports:
//
//	public function testAddBuildInfo(): void {
//	  $property = 'FOO';
//	  $value = 'BAR';
//
//	  $this->decoratedFormState->addBuildInfo($property, $value)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->addBuildInfo($property, $value));
//	}
func FormStateDecoratorBaseTest_testAddBuildInfo(t *testing.T) {
	property := "FOO"
	value := "BAR"

	decoratedFormState.shouldBeCalled(t, "AddBuildInfo", property, value)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.AddBuildInfo(property, value))
}

// FormStateDecoratorBaseTest_testSetUserInput ports:
//
//	public function testSetUserInput(): void {
//	  $user_input = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  $this->decoratedFormState->setUserInput($user_input)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setUserInput($user_input));
//	}
func FormStateDecoratorBaseTest_testSetUserInput(t *testing.T) {
	userInput := phparray.Of(
		"FOO", "BAR",
	)

	decoratedFormState.shouldBeCalled(t, "SetUserInput", userInput)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetUserInput(userInput))
}

// FormStateDecoratorBaseTest_testGetUserInput ports:
//
//	public function testGetUserInput(): void {
//	  $user_input = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  // Use PHPUnit for mocking, because Prophecy cannot mock methods that return
//	  // by reference. See \Prophecy\Doubler\Generator\Node::getCode().
//	  $decorated_form_state = $this->createMock(FormStateInterface::class);
//	  $decorated_form_state->expects($this->once())
//	    ->method('getUserInput')
//	    ->willReturn($user_input);
//
//	  $this->formStateDecoratorBase = new NonAbstractFormStateDecoratorBase($decorated_form_state);
//
//	  $this->assertSame($user_input, $this->formStateDecoratorBase->getUserInput());
//	}
func FormStateDecoratorBaseTest_testGetUserInput(t *testing.T) {
	userInput := phparray.Of(
		"FOO", "BAR",
	)

	// Use PHPUnit for mocking, because Prophecy cannot mock methods that return by
	// reference. See \Prophecy\Doubler\Generator\Node::getCode().
	decorated := setUpCreateMock()
	decorated.expectsOnce(t, "UserInput")
	decorated.willReturn("UserInput", userInput)

	assert.Same(t, userInput, formStateDecoratorBase.UserInput())
}

// FormStateDecoratorBaseTest_testGetValues ports:
//
//	public function testGetValues(): void {
//	  $values = [
//	    'FOO' => 'BAR',
//	  ];
//
//	  // Use PHPUnit for mocking, because Prophecy cannot mock methods that return
//	  // by reference. See \Prophecy\Doubler\Generator\Node::getCode().
//	  $decorated_form_state = $this->createMock(FormStateInterface::class);
//	  $decorated_form_state->expects($this->once())
//	    ->method('getValues')
//	    ->willReturn($values);
//
//	  $this->formStateDecoratorBase = new NonAbstractFormStateDecoratorBase($decorated_form_state);
//
//	  $this->assertSame($values, $this->formStateDecoratorBase->getValues());
//	}
func FormStateDecoratorBaseTest_testGetValues(t *testing.T) {
	values := phparray.Of(
		"FOO", "BAR",
	)

	// Use PHPUnit for mocking, because Prophecy cannot mock methods that return by
	// reference. See \Prophecy\Doubler\Generator\Node::getCode().
	decorated := setUpCreateMock()
	decorated.expectsOnce(t, "Values")
	decorated.willReturn("Values", values)

	assert.Same(t, values, formStateDecoratorBase.Values())
}

// FormStateDecoratorBaseTest_testGetValue ports:
//
//	public function testGetValue(): void {
//	  $key = 'FOO';
//	  $value = 'BAR';
//
//	  // Use PHPUnit for mocking, because Prophecy cannot mock methods that return
//	  // by reference. See \Prophecy\Doubler\Generator\Node::getCode().
//	  $decorated_form_state = $this->createMock(FormStateInterface::class);
//	  $decorated_form_state->expects($this->once())
//	    ->method('getValue')
//	    ->with($key, $value)
//	    ->willReturn($value);
//
//	  $this->formStateDecoratorBase = new NonAbstractFormStateDecoratorBase($decorated_form_state);
//
//	  $this->assertSame($value, $this->formStateDecoratorBase->getValue($key, $value));
//	}
func FormStateDecoratorBaseTest_testGetValue(t *testing.T) {
	key := "FOO"
	value := "BAR"

	// Use PHPUnit for mocking, because Prophecy cannot mock methods that return by
	// reference. See \Prophecy\Doubler\Generator\Node::getCode().
	decorated := setUpCreateMock()
	decorated.expectsOnce(t, "Value", key, value)
	decorated.willReturn("Value", value)

	assert.Same(t, value, formStateDecoratorBase.Value(key, value))
}

// FormStateDecoratorBaseTest_testSetValues ports:
//
//	public function testSetValues(): void {
//	  $values = [
//	    'foo' => 'Foo',
//	    'bar' => ['Bar'],
//	  ];
//
//	  $this->decoratedFormState->setValues($values)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setValues($values));
//	}
func FormStateDecoratorBaseTest_testSetValues(t *testing.T) {
	values := phparray.Of(
		"foo", "Foo",
		"bar", phparray.List("Bar"),
	)

	decoratedFormState.shouldBeCalled(t, "SetValues", values)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetValues(values))
}

// FormStateDecoratorBaseTest_testSetValue ports:
//
//	public function testSetValue(): void {
//	  $key = 'FOO';
//	  $value = 'BAR';
//
//	  $this->decoratedFormState->setValue($key, $value)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setValue($key, $value));
//	}
func FormStateDecoratorBaseTest_testSetValue(t *testing.T) {
	key := "FOO"
	value := "BAR"

	decoratedFormState.shouldBeCalled(t, "SetValue", key, value)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetValue(key, value))
}

// FormStateDecoratorBaseTest_testUnsetValue ports:
//
//	public function testUnsetValue(): void {
//	  $key = 'FOO';
//
//	  $this->decoratedFormState->unsetValue($key)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->unsetValue($key));
//	}
func FormStateDecoratorBaseTest_testUnsetValue(t *testing.T) {
	key := "FOO"

	decoratedFormState.shouldBeCalled(t, "UnsetValue", key)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.UnsetValue(key))
}

// FormStateDecoratorBaseTest_testHasValue ports:
//
//	public function testHasValue(): void {
//	  $key = ['foo', 'bar'];
//	  $has = TRUE;
//
//	  $this->decoratedFormState->hasValue($key)
//	    ->willReturn($has)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($has, $this->formStateDecoratorBase->hasValue($key));
//	}
func FormStateDecoratorBaseTest_testHasValue(t *testing.T) {
	key := phparray.List("foo", "bar")
	has := true

	decoratedFormState.willReturn("HasValue", has)
	decoratedFormState.shouldBeCalled(t, "HasValue", key)

	assert.Same(t, has, formStateDecoratorBase.HasValue(key))
}

// FormStateDecoratorBaseTest_testIsValueEmpty ports:
//
//	public function testIsValueEmpty(): void {
//	  $key = ['foo', 'bar'];
//	  $is_empty = TRUE;
//
//	  $this->decoratedFormState->isValueEmpty($key)
//	    ->willReturn($is_empty)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($is_empty, $this->formStateDecoratorBase->isValueEmpty($key));
//	}
func FormStateDecoratorBaseTest_testIsValueEmpty(t *testing.T) {
	key := phparray.List("foo", "bar")
	isEmpty := true

	decoratedFormState.willReturn("IsValueEmpty", isEmpty)
	decoratedFormState.shouldBeCalled(t, "IsValueEmpty", key)

	assert.Same(t, isEmpty, formStateDecoratorBase.IsValueEmpty(key))
}

// FormStateDecoratorBaseTest_testSetValueForElement ports:
//
//	public function testSetValueForElement(): void {
//	  $element = [
//	    '#type' => 'foo',
//	  ];
//	  $value = 'BAR';
//
//	  $this->decoratedFormState->setValueForElement($element, $value)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setValueForElement($element, $value));
//	}
func FormStateDecoratorBaseTest_testSetValueForElement(t *testing.T) {
	element := phparray.Of(
		"#type", "foo",
	)
	value := "BAR"

	decoratedFormState.shouldBeCalled(t, "SetValueForElement", element, value)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetValueForElement(element, value))
}

// FormStateDecoratorBaseTest_testSetResponse ports:
//
//	public function testSetResponse(): void {
//	  $response = $this->createMock(Response::class);
//
//	  $this->decoratedFormState->setResponse($response)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setResponse($response));
//	}
func FormStateDecoratorBaseTest_testSetResponse(t *testing.T) {
	response := &testResponse{statusCode: 200}

	decoratedFormState.shouldBeCalled(t, "SetResponse", response)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetResponse(response))
}

// FormStateDecoratorBaseTest_testGetResponse ports:
//
//	public function testGetResponse(): void {
//	  $response = $this->createMock(Response::class);
//
//	  $this->decoratedFormState->getResponse()
//	    ->willReturn($response)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($response, $this->formStateDecoratorBase->getResponse());
//	}
func FormStateDecoratorBaseTest_testGetResponse(t *testing.T) {
	response := &testResponse{statusCode: 200}
	decoratedFormState.willReturn("Response", response)
	decoratedFormState.shouldBeCalled(t, "Response")

	assertSameObject(t, response, formStateDecoratorBase.Response())
}

// FormStateDecoratorBaseTest_testSetRedirect ports:
//
//	public function testSetRedirect(): void {
//	  $route_name = 'foo';
//	  $route_parameters = [
//	    'bar' => 'baz',
//	  ];
//	  $options = [
//	    'qux' => 'foo',
//	  ];
//
//	  $this->decoratedFormState->setRedirect($route_name, $route_parameters, $options)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setRedirect($route_name, $route_parameters, $options));
//	}
func FormStateDecoratorBaseTest_testSetRedirect(t *testing.T) {
	routeName := "foo"
	routeParameters := phparray.Of(
		"bar", "baz",
	)
	options := phparray.Of(
		"qux", "foo",
	)

	decoratedFormState.shouldBeCalled(t, "SetRedirect", routeName, routeParameters, options)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetRedirect(routeName, routeParameters, options))
}

// FormStateDecoratorBaseTest_testSetRedirectUrl ports:
//
//	public function testSetRedirectUrl(): void {
//	  $url = new Url('foo');
//
//	  $this->decoratedFormState->setRedirectUrl($url)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setRedirectUrl($url));
//	}
func FormStateDecoratorBaseTest_testSetRedirectUrl(t *testing.T) {
	url := routing.FromRoute("foo", nil, nil)

	decoratedFormState.shouldBeCalled(t, "SetRedirectURL", url)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetRedirectURL(url))
}

// FormStateDecoratorBaseTest_testGetRedirect ports:
//
//	#[DataProvider('providerGetRedirect')]
//	public function testGetRedirect($expected): void {
//	  $this->decoratedFormState->getRedirect()
//	    ->willReturn($expected)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($expected, $this->formStateDecoratorBase->getRedirect());
//	}
func FormStateDecoratorBaseTest_testGetRedirect(t *testing.T, a testkit.Args) {
	expected := formTestValue(a.Get(0, nil))

	decoratedFormState.willReturn("Redirect", expected)
	decoratedFormState.shouldBeCalled(t, "Redirect")

	assert.Same(t, expected, formStateDecoratorBase.Redirect())
}

// FormStateDecoratorBaseTest_testSetErrorByName ports:
//
//	public function testSetErrorByName(): void {
//	  $name = 'foo';
//	  $message = 'bar';
//
//	  $this->decoratedFormState->setErrorByName($name, $message)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setErrorByName($name, $message));
//	}
func FormStateDecoratorBaseTest_testSetErrorByName(t *testing.T) {
	name := "foo"
	message := "bar"

	decoratedFormState.shouldBeCalled(t, "SetErrorByName", name, message)

	got, err := formStateDecoratorBase.SetErrorByName(name, message)
	assert.NoError(t, err)
	assertSameObject(t, formStateDecoratorBase, got)
}

// FormStateDecoratorBaseTest_testSetError ports:
//
//	public function testSetError(): void {
//	  $element = [
//	    '#foo' => 'bar',
//	  ];
//	  $message = 'bar';
//
//	  $this->decoratedFormState->setError($element, $message)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setError($element, $message));
//	}
func FormStateDecoratorBaseTest_testSetError(t *testing.T) {
	element := phparray.Of(
		"#foo", "bar",
	)
	message := "bar"

	decoratedFormState.shouldBeCalled(t, "SetError", element, message)

	got, err := formStateDecoratorBase.SetError(element, message)
	assert.NoError(t, err)
	assertSameObject(t, formStateDecoratorBase, got)
}

// FormStateDecoratorBaseTest_testClearErrors ports:
//
//	public function testClearErrors(): void {
//	  $this->decoratedFormState->clearErrors()
//	    ->shouldBeCalled();
//
//	  $this->formStateDecoratorBase->clearErrors();
//	}
func FormStateDecoratorBaseTest_testClearErrors(t *testing.T) {
	decoratedFormState.shouldBeCalled(t, "ClearErrors")

	formStateDecoratorBase.ClearErrors()
}

// FormStateDecoratorBaseTest_testGetError ports:
//
//	public function testGetError(): void {
//	  $element = [
//	    '#foo' => 'bar',
//	  ];
//	  $message = 'bar';
//
//	  $this->decoratedFormState->getError($element)
//	    ->willReturn($message)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($message, $this->formStateDecoratorBase->getError($element));
//	}
func FormStateDecoratorBaseTest_testGetError(t *testing.T) {
	element := phparray.Of(
		"#foo", "bar",
	)
	message := "bar"

	decoratedFormState.willReturn("Error", message)
	decoratedFormState.shouldBeCalled(t, "Error", element)

	assert.Same(t, message, formStateDecoratorBase.Error(element))
}

// FormStateDecoratorBaseTest_testGetErrors ports:
//
//	public function testGetErrors(): void {
//	  $errors = [
//	    'foo' => 'bar',
//	  ];
//	  $this->decoratedFormState->getErrors()
//	    ->willReturn($errors)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($errors, $this->formStateDecoratorBase->getErrors());
//	}
func FormStateDecoratorBaseTest_testGetErrors(t *testing.T) {
	errors := phparray.Of(
		"foo", "bar",
	)

	decoratedFormState.willReturn("Errors", errors)
	decoratedFormState.shouldBeCalled(t, "Errors")

	assert.Same(t, errors, formStateDecoratorBase.Errors())
}

// FormStateDecoratorBaseTest_testSetRebuild ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testSetRebuild($rebuild): void {
//	  $this->decoratedFormState->setRebuild($rebuild)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setRebuild($rebuild));
//	}
func FormStateDecoratorBaseTest_testSetRebuild(t *testing.T, a testkit.Args) {
	rebuild := a.Bool(0)

	decoratedFormState.shouldBeCalled(t, "SetRebuild", rebuild)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetRebuild(rebuild))
}

// FormStateDecoratorBaseTest_testIsRebuilding ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testIsRebuilding($rebuild): void {
//	  $this->decoratedFormState->isRebuilding()
//	    ->willReturn($rebuild)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($rebuild, $this->formStateDecoratorBase->isRebuilding());
//	}
func FormStateDecoratorBaseTest_testIsRebuilding(t *testing.T, a testkit.Args) {
	rebuild := a.Bool(0)

	decoratedFormState.willReturn("IsRebuilding", rebuild)
	decoratedFormState.shouldBeCalled(t, "IsRebuilding")

	assert.Same(t, rebuild, formStateDecoratorBase.IsRebuilding())
}

// FormStateDecoratorBaseTest_testSetInvalidToken ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testSetInvalidToken($expected): void {
//	  $this->decoratedFormState->setInvalidToken($expected)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setInvalidToken($expected));
//	}
func FormStateDecoratorBaseTest_testSetInvalidToken(t *testing.T, a testkit.Args) {
	expected := a.Bool(0)

	decoratedFormState.shouldBeCalled(t, "SetInvalidToken", expected)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetInvalidToken(expected))
}

// FormStateDecoratorBaseTest_testHasInvalidToken ports:
//
//	#[DataProvider('providerSingleBooleanArgument')]
//	public function testHasInvalidToken($expected): void {
//	  $this->decoratedFormState->hasInvalidToken()
//	    ->willReturn($expected)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($expected, $this->formStateDecoratorBase->hasInvalidToken());
//	}
func FormStateDecoratorBaseTest_testHasInvalidToken(t *testing.T, a testkit.Args) {
	expected := a.Bool(0)

	decoratedFormState.willReturn("HasInvalidToken", expected)
	decoratedFormState.shouldBeCalled(t, "HasInvalidToken")

	assert.Same(t, expected, formStateDecoratorBase.HasInvalidToken())
}

// FormStateDecoratorBaseTest_testPrepareCallback ports:
//
//	#[DataProvider('providerPrepareCallback')]
//	public function testPrepareCallback($unprepared_callback, callable $prepared_callback): void {
//	  $this->decoratedFormState->prepareCallback(Argument::is($unprepared_callback))
//	    ->willReturn($prepared_callback)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($prepared_callback, $this->formStateDecoratorBase->prepareCallback($unprepared_callback));
//	}
func FormStateDecoratorBaseTest_testPrepareCallback(t *testing.T, a testkit.Args) {
	// providerPrepareCallback()'s $closure: the same closure is both arguments.
	closure := func() {}
	unpreparedCallback := formStateDecoratorBaseTestValue(t, a.Get(0, nil), closure)
	preparedCallback := formStateDecoratorBaseTestValue(t, a.Get(1, nil), closure)

	decoratedFormState.willReturn("PrepareCallback", preparedCallback)
	decoratedFormState.shouldBeCalled(t, "PrepareCallback", unpreparedCallback)

	assertSameObject(t, preparedCallback, formStateDecoratorBase.PrepareCallback(unpreparedCallback))
}

// FormStateDecoratorBaseTest_testSetFormObject ports:
//
//	public function testSetFormObject(): void {
//	  $form = $this->createMock(FormInterface::class);
//
//	  $this->decoratedFormState->setFormObject($form)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setFormObject($form));
//	}
func FormStateDecoratorBaseTest_testSetFormObject(t *testing.T) {
	form := &prepareCallbackTestForm{}

	decoratedFormState.shouldBeCalled(t, "SetFormObject", form)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetFormObject(form))
}

// FormStateDecoratorBaseTest_testGetFormObject ports:
//
//	public function testGetFormObject(): void {
//	  $form = $this->createMock(FormInterface::class);
//
//	  $this->decoratedFormState->getFormObject()
//	    ->willReturn($form)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($form, $this->formStateDecoratorBase->getFormObject());
//	}
func FormStateDecoratorBaseTest_testGetFormObject(t *testing.T) {
	form := &prepareCallbackTestForm{}

	decoratedFormState.willReturn("FormObject", form)
	decoratedFormState.shouldBeCalled(t, "FormObject")

	assertSameObject(t, form, formStateDecoratorBase.FormObject())
}

// FormStateDecoratorBaseTest_testSetCleanValueKeys ports:
//
//	public function testSetCleanValueKeys(): void {
//	  $keys = ['BAR'];
//
//	  $this->decoratedFormState->setCleanValueKeys($keys)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->setCleanValueKeys($keys));
//	}
func FormStateDecoratorBaseTest_testSetCleanValueKeys(t *testing.T) {
	keys := phparray.List("BAR")

	decoratedFormState.shouldBeCalled(t, "SetCleanValueKeys", keys)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.SetCleanValueKeys(keys))
}

// FormStateDecoratorBaseTest_testGetCleanValueKeys ports:
//
//	public function testGetCleanValueKeys(): void {
//	  $keys = ['BAR'];
//
//	  $this->decoratedFormState->getCleanValueKeys()
//	    ->willReturn($keys)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($keys, $this->formStateDecoratorBase->getCleanValueKeys());
//	}
func FormStateDecoratorBaseTest_testGetCleanValueKeys(t *testing.T) {
	keys := phparray.List("BAR")

	decoratedFormState.willReturn("CleanValueKeys", keys)
	decoratedFormState.shouldBeCalled(t, "CleanValueKeys")

	assert.Same(t, keys, formStateDecoratorBase.CleanValueKeys())
}

// FormStateDecoratorBaseTest_testAddCleanValueKey ports:
//
//	public function testAddCleanValueKey(): void {
//	  $key = 'BAR';
//
//	  $this->decoratedFormState->addCleanValueKey($key)
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->addCleanValueKey($key));
//	}
func FormStateDecoratorBaseTest_testAddCleanValueKey(t *testing.T) {
	key := "BAR"

	decoratedFormState.shouldBeCalled(t, "AddCleanValueKey", key)

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.AddCleanValueKey(key))
}

// FormStateDecoratorBaseTest_testCleanValues ports:
//
//	public function testCleanValues(): void {
//	  $this->decoratedFormState->cleanValues()
//	    ->shouldBeCalled();
//
//	  $this->assertSame($this->formStateDecoratorBase, $this->formStateDecoratorBase->cleanValues());
//	}
func FormStateDecoratorBaseTest_testCleanValues(t *testing.T) {
	decoratedFormState.shouldBeCalled(t, "CleanValues")

	assertSameObject(t, formStateDecoratorBase, formStateDecoratorBase.CleanValues())
}

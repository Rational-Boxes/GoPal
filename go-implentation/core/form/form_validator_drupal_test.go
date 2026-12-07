// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// The setUp() mocks: the logger, the CSRF token generator, the form error handler and the
// callable resolver.
var (
	fvLogger       *fvLogHandler
	fvCSRF         *fvCSRFToken
	fvErrorHandler *fvFormErrorHandler
	fvResolver     *fvCallableResolver
)

// fvNewValidator is new FormValidator(new RequestStack(), $this->getStringTranslationStub(),
// $this->csrfToken, $this->logger, $this->formErrorHandler, $this->callableResolver).
// adapt: the request stack and string translation have no Go counterpart in the validator
// (the request is in the context; messages are not translated yet).
func fvNewValidator() *form.FormValidator {
	return &form.FormValidator{
		CSRF:         fvCSRF,
		Logger:       slog.New(fvLogger),
		ErrorHandler: fvErrorHandler,
		Resolver:     fvResolver,
	}
}

// fvLogHandler is the LoggerInterface mock: it counts error() calls.
type fvLogHandler struct{ errors int }

func (h *fvLogHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h *fvLogHandler) Handle(_ context.Context, r slog.Record) error {
	if r.Level == slog.LevelError {
		h.errors++
	}
	return nil
}
func (h *fvLogHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *fvLogHandler) WithGroup(string) slog.Handler      { return h }

// fvCSRFToken is the CsrfTokenGenerator mock: validate() returns result.
type fvCSRFToken struct {
	result bool
	calls  int
}

func (c *fvCSRFToken) Get(context.Context, string) string { return "" }
func (c *fvCSRFToken) Validate(context.Context, string, string) bool {
	c.calls++
	return c.result
}

// fvFormErrorHandler is the FormErrorHandlerInterface mock: it counts handleFormErrors().
type fvFormErrorHandler struct{ calls int }

func (h *fvFormErrorHandler) HandleFormErrors(context.Context, *phparray.Array, form.StateInterface) {
	h.calls++
}

// fvCallableResolver is the CallableResolver stub: getCallableFromDefinition() returns the
// configured values one after the other (willReturn() with several values).
type fvCallableResolver struct{ returns []any }

func (r *fvCallableResolver) CallableFromDefinition(any) (any, error) {
	if len(r.returns) == 0 {
		return nil, nil
	}
	c := r.returns[0]
	r.returns = r.returns[1:]
	return c, nil
}

// fvMock is the FormValidatorTestMockInterface mock: it counts calls of its methods.
type fvMock struct {
	calls              map[string]int
	completeFormIsNull bool
}

func (m *fvMock) count(name string) {
	if m.calls == nil {
		m.calls = map[string]int{}
	}
	m.calls[name]++
}

func (m *fvMock) validateHandler(context.Context, *phparray.Array, form.StateInterface) error {
	m.count("validate_handler")
	return nil
}

func (m *fvMock) hashValidate(context.Context, *phparray.Array, form.StateInterface) error {
	m.count("hash_validate")
	return nil
}

func (m *fvMock) elementValidate(_ context.Context, _ *phparray.Array, _ form.StateInterface, completeForm *phparray.Array) error {
	m.count("element_validate")
	m.completeFormIsNull = completeForm == nil
	return nil
}

// fvErrorRecordingState is a FormState whose setErrorByName() and setError() are mocked
// (getMockBuilder('FormState')->onlyMethods([...])): they record their arguments and do
// nothing else.
type fvErrorRecordingState struct {
	*form.State
	byName        []fvError
	elementErrors []fvError
}

type fvError struct {
	name    string
	element *phparray.Array
	message any
}

func (s *fvErrorRecordingState) SetErrorByName(name string, message any) (form.StateInterface, error) {
	s.byName = append(s.byName, fvError{name: name, message: message})
	return s, nil
}

func (s *fvErrorRecordingState) SetError(element *phparray.Array, message any) (form.StateInterface, error) {
	s.elementErrors = append(s.elementErrors, fvError{element: element, message: message})
	return s, nil
}

// fvString is a message as a string: PHPUnit's equality compares a TranslatableMarkup with a
// string through __toString().
func fvString(v any) string {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	return phparray.ScalarString(v)
}

// fvAddDefaults is $element + $defaults.
func fvAddDefaults(element, defaults *phparray.Array) {
	for k, v := range defaults.All() {
		if !element.Has(k) {
			element.Set(k, v)
		}
	}
}

// ensureList is $array[$key] as an array, created when missing.
func ensureList(a *phparray.Array, key any) *phparray.Array {
	if v, ok := a.Value(key).(*phparray.Array); ok {
		return v
	}
	v := phparray.New()
	a.Set(key, v)
	return v
}

// FormValidatorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->logger = $this->createMock('Psr\Log\LoggerInterface');
//	  $this->csrfToken = $this->getMockBuilder('Drupal\Core\Access\CsrfTokenGenerator')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $this->formErrorHandler = $this->createMock('Drupal\Core\Form\FormErrorHandlerInterface');
//	  $this->callableResolver = $this->createStub(CallableResolver::class);
//	}
func FormValidatorTest_setUp(t *testing.T) {
	fvLogger = &fvLogHandler{}
	fvCSRF = &fvCSRFToken{}
	fvErrorHandler = &fvFormErrorHandler{}
	fvResolver = &fvCallableResolver{}
}

// FormValidatorTest_testValidationComplete ports:
//
//	public function testValidationComplete(): void {
//	  $form_validator = new FormValidator(
//	    new RequestStack(),
//	    $this->getStringTranslationStub(),
//	    $this->csrfToken,
//	    $this->logger,
//	    $this->formErrorHandler,
//	    $this->callableResolver,
//	  );
//
//	  $form = [];
//	  $form_state = new FormState();
//	  $this->assertFalse($form_state->isValidationComplete());
//	  $form_validator->validateForm('test_form_id', $form, $form_state);
//	  $this->assertTrue($form_state->isValidationComplete());
//	}
func FormValidatorTest_testValidationComplete(t *testing.T) {
	formValidator := fvNewValidator()

	f := phparray.New()
	formState := form.NewState()
	assert.False(t, formState.IsValidationComplete())
	assert.NoError(t, formValidator.ValidateForm(context.Background(), "test_form_id", f, formState))
	assert.True(t, formState.IsValidationComplete())
}

// FormValidatorTest_testPreventDuplicateValidation ports:
//
//	public function testPreventDuplicateValidation(): void {
//	  $form_validator = $this->getMockBuilder('Drupal\Core\Form\FormValidator')
//	    ->setConstructorArgs([
//	      new RequestStack(),
//	      $this->getStringTranslationStub(),
//	      $this->csrfToken,
//	      $this->logger,
//	      $this->formErrorHandler,
//	      $this->callableResolver,
//	    ])
//	    ->onlyMethods(['doValidateForm'])
//	    ->getMock();
//	  $form_validator->expects($this->never())
//	    ->method('doValidateForm');
//
//	  $form = [];
//	  $form_state = (new FormState())
//	    ->setValidationComplete();
//	  $form_validator->validateForm('test_form_id', $form, $form_state);
//	  $this->assertArrayNotHasKey('#errors', $form);
//	}
func FormValidatorTest_testPreventDuplicateValidation(t *testing.T) {
	formValidator := fvNewValidator()
	doValidateForm := 0
	form.SetDoValidateFormHook(formValidator, func(context.Context, *phparray.Array, form.StateInterface, string) error {
		doValidateForm++
		return nil
	})

	f := phparray.New()
	formState := form.NewState()
	formState.SetValidationComplete(true)
	assert.NoError(t, formValidator.ValidateForm(context.Background(), "test_form_id", f, formState))
	assert.False(t, f.Has("#errors"))
	assert.Same(t, 0, doValidateForm, "doValidateForm() is never called")
}

// FormValidatorTest_testMustValidate ports:
//
//	public function testMustValidate(): void {
//	  $form_validator = $this->getMockBuilder('Drupal\Core\Form\FormValidator')
//	    ->setConstructorArgs([
//	      new RequestStack(),
//	      $this->getStringTranslationStub(),
//	      $this->csrfToken,
//	      $this->logger,
//	      $this->formErrorHandler,
//	      $this->callableResolver,
//	    ])
//	    ->onlyMethods(['doValidateForm'])
//	    ->getMock();
//	  $form_validator->expects($this->once())
//	    ->method('doValidateForm');
//	  $this->formErrorHandler->expects($this->once())
//	    ->method('handleFormErrors');
//
//	  $form = [];
//	  $form_state = (new FormState())
//	    ->setValidationComplete()
//	    ->setValidationEnforced();
//	  $form_validator->validateForm('test_form_id', $form, $form_state);
//	}
func FormValidatorTest_testMustValidate(t *testing.T) {
	formValidator := fvNewValidator()
	doValidateForm := 0
	form.SetDoValidateFormHook(formValidator, func(context.Context, *phparray.Array, form.StateInterface, string) error {
		doValidateForm++
		return nil
	})

	f := phparray.New()
	formState := form.NewState()
	formState.SetValidationComplete(true)
	formState.SetValidationEnforced(true)
	assert.NoError(t, formValidator.ValidateForm(context.Background(), "test_form_id", f, formState))
	assert.Same(t, 1, doValidateForm, "doValidateForm() is called once")
	assert.Same(t, 1, fvErrorHandler.calls, "handleFormErrors() is called once")
}

// FormValidatorTest_testValidateInvalidFormToken ports:
//
//	public function testValidateInvalidFormToken(): void {
//	  $request_stack = new RequestStack();
//	  $request = new Request([], [], [], [], [], ['REQUEST_URI' => '/test/example?foo=bar']);
//	  $request_stack->push($request);
//	  $this->csrfToken->expects($this->once())
//	    ->method('validate')
//	    ->willReturn(FALSE);
//
//	  $form_validator = $this->getMockBuilder('Drupal\Core\Form\FormValidator')
//	    ->setConstructorArgs([
//	      $request_stack,
//	      $this->getStringTranslationStub(),
//	      $this->csrfToken,
//	      $this->logger,
//	      $this->formErrorHandler,
//	      $this->callableResolver,
//	    ])
//	    ->onlyMethods(['doValidateForm'])
//	    ->getMock();
//	  $form_validator->expects($this->never())
//	    ->method('doValidateForm');
//
//	  $form['#token'] = 'test_form_id';
//	  $form_state = $this->getMockBuilder('Drupal\Core\Form\FormState')
//	    ->onlyMethods(['setErrorByName'])
//	    ->getMock();
//	  $form_state->expects($this->once())
//	    ->method('setErrorByName')
//	    ->with('form_token', 'The form has become outdated. Press the back button, copy any unsaved work in the form, and then reload the page.');
//	  $form_state->setValue('form_token', 'some_random_token');
//	  $form_validator->validateForm('test_form_id', $form, $form_state);
//	  $this->assertTrue($form_state->isValidationComplete());
//	}
func FormValidatorTest_testValidateInvalidFormToken(t *testing.T) {
	// adapt: the request stack is the request in the context; validateForm() does not read it.
	r := httptest.NewRequest("GET", "/test/example?foo=bar", nil)
	ctx := sdk.NewContext(context.Background(), &sdk.Request{HTTP: r})
	fvCSRF.result = false

	formValidator := fvNewValidator()
	doValidateForm := 0
	form.SetDoValidateFormHook(formValidator, func(context.Context, *phparray.Array, form.StateInterface, string) error {
		doValidateForm++
		return nil
	})

	f := phparray.Of("#token", "test_form_id")
	formState := &fvErrorRecordingState{State: form.NewState()}
	formState.SetValue("form_token", "some_random_token")
	assert.NoError(t, formValidator.ValidateForm(ctx, "test_form_id", f, formState))
	assert.True(t, formState.IsValidationComplete())

	assert.Same(t, 1, fvCSRF.calls, "validate() is called once")
	assert.Same(t, 0, doValidateForm, "doValidateForm() is never called")
	assert.Len(t, 1, formState.byName, "setErrorByName() is called once")
	if len(formState.byName) == 1 {
		assert.Same(t, "form_token", formState.byName[0].name)
		assert.Same(t, "The form has become outdated. Press the back button, copy any unsaved work in the form, and then reload the page.", fvString(formState.byName[0].message))
	}
}

// FormValidatorTest_testValidateValidFormToken ports:
//
//	public function testValidateValidFormToken(): void {
//	  $request_stack = new RequestStack();
//	  $this->csrfToken->expects($this->once())
//	    ->method('validate')
//	    ->willReturn(TRUE);
//
//	  $form_validator = $this->getMockBuilder('Drupal\Core\Form\FormValidator')
//	    ->setConstructorArgs([
//	      $request_stack,
//	      $this->getStringTranslationStub(),
//	      $this->csrfToken,
//	      $this->logger,
//	      $this->formErrorHandler,
//	      $this->callableResolver,
//	    ])
//	    ->onlyMethods(['doValidateForm'])
//	    ->getMock();
//	  $form_validator->expects($this->once())
//	    ->method('doValidateForm');
//
//	  $form['#token'] = 'test_form_id';
//	  $form_state = $this->getMockBuilder('Drupal\Core\Form\FormState')
//	    ->onlyMethods(['setErrorByName'])
//	    ->getMock();
//	  $form_state->expects($this->never())
//	    ->method('setErrorByName');
//	  $form_state->setValue('form_token', 'some_random_token');
//	  $form_validator->validateForm('test_form_id', $form, $form_state);
//	  $this->assertTrue($form_state->isValidationComplete());
//	}
func FormValidatorTest_testValidateValidFormToken(t *testing.T) {
	fvCSRF.result = true

	formValidator := fvNewValidator()
	doValidateForm := 0
	form.SetDoValidateFormHook(formValidator, func(context.Context, *phparray.Array, form.StateInterface, string) error {
		doValidateForm++
		return nil
	})

	f := phparray.Of("#token", "test_form_id")
	formState := &fvErrorRecordingState{State: form.NewState()}
	formState.SetValue("form_token", "some_random_token")
	assert.NoError(t, formValidator.ValidateForm(context.Background(), "test_form_id", f, formState))
	assert.True(t, formState.IsValidationComplete())

	assert.Same(t, 1, fvCSRF.calls, "validate() is called once")
	assert.Same(t, 1, doValidateForm, "doValidateForm() is called once")
	assert.Len(t, 0, formState.byName, "setErrorByName() is never called")
}

// FormValidatorTest_testHandleErrorsWithLimitedValidation ports:
//
//	#[DataProvider('providerTestHandleErrorsWithLimitedValidation')]
//	public function testHandleErrorsWithLimitedValidation($sections, $triggering_element, $values, $expected): void {
//	  $form_validator = new FormValidator(new RequestStack(), $this->getStringTranslationStub(), $this->csrfToken, $this->logger, $this->formErrorHandler, $this->callableResolver);
//
//	  $triggering_element['#limit_validation_errors'] = $sections;
//	  $form = [];
//	  $form_state = (new FormState())
//	    ->setValues($values)
//	    ->setTriggeringElement($triggering_element);
//
//	  $form_validator->validateForm('test_form_id', $form, $form_state);
//	  $this->assertSame($expected, $form_state->getValues());
//	}
func FormValidatorTest_testHandleErrorsWithLimitedValidation(t *testing.T, a testkit.Args) {
	sections, triggeringElement := testkit.ToArray(a.Get(0, nil)), testkit.ToArray(a.Get(1, nil))
	values, expected := testkit.ToArray(a.Get(2, nil)), testkit.ToArray(a.Get(3, nil))
	formValidator := fvNewValidator()

	triggeringElement.Set("#limit_validation_errors", sections)
	f := phparray.New()
	formState := form.NewState()
	formState.SetValues(values)
	formState.SetTriggeringElement(triggeringElement)

	assert.NoError(t, formValidator.ValidateForm(context.Background(), "test_form_id", f, formState))
	assert.Same(t, expected, formState.Values())
}

// FormValidatorTest_testExecuteValidateHandlers ports:
//
//	public function testExecuteValidateHandlers(): void {
//	  $form_validator = new FormValidator(new RequestStack(), $this->getStringTranslationStub(), $this->csrfToken, $this->logger, $this->formErrorHandler, $this->callableResolver);
//
//	  $mock = $this->getMockBuilder(FormValidatorTestMockInterface::class)
//	    ->onlyMethods(['validate_handler', 'hash_validate', 'element_validate'])
//	    ->getMock();
//	  $mock->expects($this->once())
//	    ->method('validate_handler')
//	    ->with($this->isArray(), $this->isInstanceOf('Drupal\Core\Form\FormStateInterface'));
//	  $mock->expects($this->once())
//	    ->method('hash_validate')
//	    ->with($this->isArray(), $this->isInstanceOf('Drupal\Core\Form\FormStateInterface'));
//
//	  $this->callableResolver->method('getCallableFromDefinition')
//	    ->willReturn(
//	      [$mock, 'validate_handler'],
//	      [$mock, 'hash_validate'],
//	      [$mock, 'element_validate'],
//	    );
//
//	  $form = [];
//	  $form_state = new FormState();
//	  $form_validator->executeValidateHandlers($form, $form_state);
//
//	  $form['#validate'][] = [$mock, 'hash_validate'];
//	  $form_validator->executeValidateHandlers($form, $form_state);
//
//	  // $form_state validate handlers will supersede $form handlers.
//	  $validate_handlers[] = [$mock, 'validate_handler'];
//	  $form_state->setValidateHandlers($validate_handlers);
//	  $form_validator->executeValidateHandlers($form, $form_state);
//	}
func FormValidatorTest_testExecuteValidateHandlers(t *testing.T) {
	formValidator := fvNewValidator()

	mock := &fvMock{}
	fvResolver.returns = []any{mock.validateHandler, mock.hashValidate, mock.elementValidate}

	ctx := context.Background()
	f := phparray.New()
	formState := form.NewState()
	assert.NoError(t, formValidator.ExecuteValidateHandlers(ctx, f, formState))

	ensureList(f, "#validate").Append(phparray.List(mock, "hash_validate"))
	assert.NoError(t, formValidator.ExecuteValidateHandlers(ctx, f, formState))

	// $form_state validate handlers will supersede $form handlers.
	validateHandlers := []any{phparray.List(mock, "validate_handler")}
	formState.SetValidateHandlers(validateHandlers)
	assert.NoError(t, formValidator.ExecuteValidateHandlers(ctx, f, formState))

	assert.Same(t, 1, mock.calls["validate_handler"], "validate_handler() is called once")
	assert.Same(t, 1, mock.calls["hash_validate"], "hash_validate() is called once")
}

// FormValidatorTest_testRequiredErrorMessage ports:
//
//	#[DataProvider('providerTestRequiredErrorMessage')]
//	public function testRequiredErrorMessage($element, $expected_message): void {
//	  $form_validator = $this->getMockBuilder('Drupal\Core\Form\FormValidator')
//	    ->setConstructorArgs([
//	      new RequestStack(),
//	      $this->getStringTranslationStub(),
//	      $this->csrfToken,
//	      $this->logger,
//	      $this->formErrorHandler,
//	      $this->callableResolver,
//	    ])
//	    ->onlyMethods(['executeValidateHandlers'])
//	    ->getMock();
//	  $form_validator->expects($this->once())
//	    ->method('executeValidateHandlers');
//
//	  $form = [];
//	  $form['test'] = $element + [
//	    '#type' => 'textfield',
//	    '#value' => '',
//	    '#needs_validation' => TRUE,
//	    '#required' => TRUE,
//	    '#parents' => ['test'],
//	  ];
//	  $form_state = $this->getMockBuilder('Drupal\Core\Form\FormState')
//	    ->onlyMethods(['setError'])
//	    ->getMock();
//	  $form_state->expects($this->once())
//	    ->method('setError')
//	    ->with($this->isArray(), $expected_message);
//	  $form_validator->validateForm('test_form_id', $form, $form_state);
//	}
func FormValidatorTest_testRequiredErrorMessage(t *testing.T, a testkit.Args) {
	element, expectedMessage := testkit.ToArray(a.Get(0, nil)), a.Get(1, nil)
	formValidator := fvNewValidator()
	executeValidateHandlers := 0
	form.SetExecuteValidateHandlersHook(formValidator, func(context.Context, *phparray.Array, form.StateInterface) error {
		executeValidateHandlers++
		return nil
	})

	f := phparray.New()
	test := element.Copy()
	fvAddDefaults(test, phparray.Of(
		"#type", "textfield",
		"#value", "",
		"#needs_validation", true,
		"#required", true,
		"#parents", phparray.List("test"),
	))
	f.Set("test", test)
	formState := &fvErrorRecordingState{State: form.NewState()}
	assert.NoError(t, formValidator.ValidateForm(context.Background(), "test_form_id", f, formState))

	assert.Same(t, 1, executeValidateHandlers, "executeValidateHandlers() is called once")
	assert.Len(t, 1, formState.elementErrors, "setError() is called once")
	if len(formState.elementErrors) == 1 {
		assert.Same(t, fvString(expectedMessage), fvString(formState.elementErrors[0].message))
	}
}

// FormValidatorTest_testElementValidate ports:
//
//	public function testElementValidate(): void {
//	  $form_validator = $this->getMockBuilder('Drupal\Core\Form\FormValidator')
//	    ->setConstructorArgs([
//	      new RequestStack(),
//	      $this->getStringTranslationStub(),
//	      $this->csrfToken,
//	      $this->logger,
//	      $this->formErrorHandler,
//	      $this->callableResolver,
//	    ])
//	    ->onlyMethods(['executeValidateHandlers'])
//	    ->getMock();
//	  $form_validator->expects($this->once())
//	    ->method('executeValidateHandlers');
//	  $mock = $this->getMockBuilder(FormValidatorTestMockInterface::class)
//	    ->onlyMethods(['validate_handler', 'hash_validate', 'element_validate'])
//	    ->getMock();
//	  $mock->expects($this->once())
//	    ->method('element_validate')
//	    ->with($this->isArray(), $this->isInstanceOf('Drupal\Core\Form\FormStateInterface'), NULL);
//
//	  $this->callableResolver->method('getCallableFromDefinition')
//	    ->willReturn([$mock, 'element_validate']);
//
//	  $form = [];
//	  $form['test'] = [
//	    '#type' => 'textfield',
//	    '#title' => 'Test',
//	    '#parents' => ['test'],
//	    '#element_validate' => [[$mock, 'element_validate']],
//	  ];
//	  $form_state = new FormState();
//	  $form_validator->validateForm('test_form_id', $form, $form_state);
//	}
func FormValidatorTest_testElementValidate(t *testing.T) {
	formValidator := fvNewValidator()
	executeValidateHandlers := 0
	form.SetExecuteValidateHandlersHook(formValidator, func(context.Context, *phparray.Array, form.StateInterface) error {
		executeValidateHandlers++
		return nil
	})
	mock := &fvMock{}
	fvResolver.returns = []any{mock.elementValidate}

	f := phparray.New()
	f.Set("test", phparray.Of(
		"#type", "textfield",
		"#title", "Test",
		"#parents", phparray.List("test"),
		"#element_validate", phparray.List(phparray.List(mock, "element_validate")),
	))
	formState := form.NewState()
	assert.NoError(t, formValidator.ValidateForm(context.Background(), "test_form_id", f, formState))

	assert.Same(t, 1, executeValidateHandlers, "executeValidateHandlers() is called once")
	assert.Same(t, 1, mock.calls["element_validate"], "element_validate() is called once")
	assert.True(t, mock.completeFormIsNull, "element_validate() gets a NULL complete form")
}

// FormValidatorTest_testPerformRequiredValidation ports:
//
//	#[DataProvider('providerTestPerformRequiredValidation')]
//	public function testPerformRequiredValidation($element, $expected_message, $call_watchdog): void {
//	  $form_validator = new FormValidator(new RequestStack(), $this->getStringTranslationStub(), $this->csrfToken, $this->logger, $this->formErrorHandler, $this->callableResolver);
//
//	  if ($call_watchdog) {
//	    $this->logger->expects($this->once())
//	      ->method('error')
//	      ->with($this->isString(), $this->isArray());
//	  }
//
//	  $form = [];
//	  $form['test'] = $element + [
//	    '#title' => 'Test',
//	    '#needs_validation' => TRUE,
//	    '#required' => FALSE,
//	    '#parents' => ['test'],
//	  ];
//	  $form_state = $this->getMockBuilder('Drupal\Core\Form\FormState')
//	    ->onlyMethods(['setError'])
//	    ->getMock();
//	  $form_state->expects($this->once())
//	    ->method('setError')
//	    ->with($this->isArray(), $expected_message);
//	  $form_validator->validateForm('test_form_id', $form, $form_state);
//	}
func FormValidatorTest_testPerformRequiredValidation(t *testing.T, a testkit.Args) {
	element, expectedMessage, callWatchdog := testkit.ToArray(a.Get(0, nil)), a.Str(1), a.Bool(2)
	formValidator := fvNewValidator()

	f := phparray.New()
	test := element.Copy()
	// The provider's Random::machineName(8).
	if p, ok := test.Value("#value").(testkit.PHP); ok && p.Source == "Random::machineName(8)" {
		test.Set("#value", testkit.RandomMachineName(t, 8))
	}
	fvAddDefaults(test, phparray.Of(
		"#title", "Test",
		"#needs_validation", true,
		"#required", false,
		"#parents", phparray.List("test"),
	))
	f.Set("test", test)
	formState := &fvErrorRecordingState{State: form.NewState()}
	assert.NoError(t, formValidator.ValidateForm(context.Background(), "test_form_id", f, formState))

	if callWatchdog {
		assert.Same(t, 1, fvLogger.errors, "the logger's error() is called once")
	}
	assert.Len(t, 1, formState.elementErrors, "setError() is called once")
	if len(formState.elementErrors) == 1 {
		assert.Same(t, expectedMessage, fvString(formState.elementErrors[0].message))
	}
}

// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormValidatorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

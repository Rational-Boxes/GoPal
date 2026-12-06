// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormStateDecoratorBaseTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

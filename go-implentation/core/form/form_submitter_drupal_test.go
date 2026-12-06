// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormSubmitterTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// FormSubmitterTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->urlGenerator = $this->createMock(UrlGeneratorInterface::class);
//	  $this->unroutedUrlAssembler = $this->createMock(UnroutedUrlAssemblerInterface::class);
//	  $this->redirectResponseSubscriber = $this->createMock(RedirectResponseSubscriber::class);
//	  $this->callableResolver = $this->createStub(CallableResolver::class);
//	}
func FormSubmitterTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// FormSubmitterTest_testHandleFormSubmissionNotSubmitted ports:
//
//	public function testHandleFormSubmissionNotSubmitted(): void {
//	  $form_submitter = $this->getFormSubmitter();
//	  $form = [];
//	  $form_state = new FormState();
//
//	  $return = $form_submitter->doSubmitForm($form, $form_state);
//	  $this->assertFalse($form_state->isExecuted());
//	  $this->assertNull($return);
//	}
func FormSubmitterTest_testHandleFormSubmissionNotSubmitted(t *testing.T) {
	testkit.TODO(t)
}

// FormSubmitterTest_testHandleFormSubmissionNoRedirect ports:
//
//	public function testHandleFormSubmissionNoRedirect(): void {
//	  $form_submitter = $this->getFormSubmitter();
//	  $form = [];
//	  $form_state = (new FormState())
//	    ->setSubmitted()
//	    ->disableRedirect();
//
//	  $return = $form_submitter->doSubmitForm($form, $form_state);
//	  $this->assertTrue($form_state->isExecuted());
//	  $this->assertNull($return);
//	}
func FormSubmitterTest_testHandleFormSubmissionNoRedirect(t *testing.T) {
	testkit.TODO(t)
}

// FormSubmitterTest_testHandleFormSubmissionWithResponses ports:
//
//	#[DataProvider('providerTestHandleFormSubmissionWithResponses')]
//	public function testHandleFormSubmissionWithResponses($class, $form_state_key): void {
//	  $response = $this->getMockBuilder($class)
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $response->expects($this->any())
//	    ->method('prepare')
//	    ->willReturn($response);
//
//	  $form_state = (new FormState())
//	    ->setSubmitted()
//	    ->setFormState([$form_state_key => $response]);
//
//	  $form_submitter = $this->getFormSubmitter();
//	  $form = [];
//	  $return = $form_submitter->doSubmitForm($form, $form_state);
//
//	  $this->assertInstanceOf('Symfony\Component\HttpFoundation\Response', $return);
//	}
func FormSubmitterTest_testHandleFormSubmissionWithResponses(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// FormSubmitterTest_testRedirectWithNull ports:
//
//	public function testRedirectWithNull(): void {
//	  $form_submitter = $this->getFormSubmitter();
//
//	  $form_state = $this->createMock('Drupal\Core\Form\FormStateInterface');
//	  $form_state->expects($this->once())
//	    ->method('getRedirect')
//	    ->willReturn(NULL);
//
//	  $this->urlGenerator->expects($this->once())
//	    ->method('generateFromRoute')
//	    ->with('<current>', [], ['query' => [], 'absolute' => TRUE])
//	    ->willReturn('http://localhost/test-path');
//
//	  $redirect = $form_submitter->redirectForm($form_state);
//	  // If we have no redirect, we redirect to the current URL.
//	  $this->assertSame('http://localhost/test-path', $redirect->getTargetUrl());
//	  $this->assertSame(303, $redirect->getStatusCode());
//	}
func FormSubmitterTest_testRedirectWithNull(t *testing.T) {
	testkit.TODO(t)
}

// FormSubmitterTest_testRedirectWithUrl ports:
//
//	#[DataProvider('providerTestRedirectWithUrl')]
//	public function testRedirectWithUrl(Url $redirect_value, $result, $status = 303): void {
//	  $container = new ContainerBuilder();
//	  $container->set('url_generator', $this->urlGenerator);
//	  \Drupal::setContainer($container);
//	  $form_submitter = $this->getFormSubmitter();
//	  $this->urlGenerator->expects($this->once())
//	    ->method('generateFromRoute')
//	    ->willReturnMap(
//	      [
//	        ['test_route_a', [], ['absolute' => TRUE], FALSE, 'test-route'],
//	        [
//	          'test_route_b',
//	          ['key' => 'value'],
//	          ['absolute' => TRUE],
//	          FALSE,
//	          'test-route/value',
//	        ],
//	      ]
//	    );
//
//	  $form_state = $this->createMock('Drupal\Core\Form\FormStateInterface');
//	  $form_state->expects($this->once())
//	    ->method('getRedirect')
//	    ->willReturn($redirect_value);
//	  $redirect = $form_submitter->redirectForm($form_state);
//	  $this->assertSame($result, $redirect->getTargetUrl());
//	  $this->assertSame($status, $redirect->getStatusCode());
//	}
func FormSubmitterTest_testRedirectWithUrl(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
}

// FormSubmitterTest_testRedirectWithResponseObject ports:
//
//	public function testRedirectWithResponseObject(): void {
//	  $form_submitter = $this->getFormSubmitter();
//	  $redirect = new RedirectResponse('/example');
//	  $form_state = $this->createMock('Drupal\Core\Form\FormStateInterface');
//	  $form_state->expects($this->once())
//	    ->method('getRedirect')
//	    ->willReturn($redirect);
//
//	  $result_redirect = $form_submitter->redirectForm($form_state);
//
//	  $this->assertSame($redirect, $result_redirect);
//	}
func FormSubmitterTest_testRedirectWithResponseObject(t *testing.T) {
	testkit.TODO(t)
}

// FormSubmitterTest_testRedirectWithoutResult ports:
//
//	public function testRedirectWithoutResult(): void {
//	  $form_submitter = $this->getFormSubmitter();
//	  $this->urlGenerator->expects($this->never())
//	    ->method('generateFromRoute');
//	  $this->unroutedUrlAssembler->expects($this->never())
//	    ->method('assemble');
//	  $container = new ContainerBuilder();
//	  $container->set('url_generator', $this->urlGenerator);
//	  $container->set('unrouted_url_assembler', $this->unroutedUrlAssembler);
//	  \Drupal::setContainer($container);
//	  $form_state = $this->createMock('Drupal\Core\Form\FormStateInterface');
//	  $form_state->expects($this->once())
//	    ->method('getRedirect')
//	    ->willReturn(FALSE);
//	  $redirect = $form_submitter->redirectForm($form_state);
//	  $this->assertNull($redirect);
//	}
func FormSubmitterTest_testRedirectWithoutResult(t *testing.T) {
	testkit.TODO(t)
}

// FormSubmitterTest_testExecuteSubmitHandlers ports:
//
//	public function testExecuteSubmitHandlers(): void {
//	  $form_submitter = $this->getFormSubmitter();
//	  $mock = $this->prophesize(MockFormBase::class);
//	  $mock
//	    ->hash_submit(Argument::type('array'), Argument::type(FormStateInterface::class))
//	    ->shouldBeCalledOnce();
//	  $mock
//	    ->submit_handler(Argument::type('array'), Argument::type(FormStateInterface::class))
//	    ->shouldBeCalledOnce();
//	  $mock
//	    ->simple_string_submit(Argument::type('array'), Argument::type(FormStateInterface::class))
//	    ->shouldBeCalledOnce();
//
//	  $form = [];
//	  $form_state = new FormState();
//	  $form_submitter->executeSubmitHandlers($form, $form_state);
//
//	  $this->callableResolver->method('getCallableFromDefinition')
//	    ->willReturn(
//	      [$mock->reveal(), 'hash_submit'],
//	      [$mock->reveal(), 'submit_handler'],
//	      [$mock->reveal(), 'simple_string_submit'],
//	    );
//
//	  $form['#submit'][] = [$mock->reveal(), 'hash_submit'];
//	  $form_submitter->executeSubmitHandlers($form, $form_state);
//
//	  // $form_state submit handlers will supersede $form handlers.
//	  $form_state->setSubmitHandlers([[$mock->reveal(), 'submit_handler']]);
//	  $form_submitter->executeSubmitHandlers($form, $form_state);
//
//	  // Methods directly on the form object can be specified as a string.
//	  $form_state = (new FormState())
//	    ->setFormObject($mock->reveal())
//	    ->setSubmitHandlers(['::simple_string_submit']);
//	  $form_submitter->executeSubmitHandlers($form, $form_state);
//	}
func FormSubmitterTest_testExecuteSubmitHandlers(t *testing.T) {
	testkit.TODO(t)
}

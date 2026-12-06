// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/EventSubscriber/FormAjaxSubscriberTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package eventsubscriber_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// FormAjaxSubscriberTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->httpKernel = $this->createMock('Symfony\Component\HttpKernel\HttpKernelInterface');
//	  $this->formAjaxResponseBuilder = $this->createMock('Drupal\Core\Form\FormAjaxResponseBuilderInterface');
//	  $this->stringTranslation = $this->getStringTranslationStub();
//	  $this->messenger = $this->createMock(MessengerInterface::class);
//	  $this->subscriber = new FormAjaxSubscriber($this->formAjaxResponseBuilder, $this->stringTranslation, $this->messenger);
//	}
func FormAjaxSubscriberTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxSubscriberTest_testOnException ports:
//
//	public function testOnException(): void {
//	  $form = ['#type' => 'form', '#build_id' => 'the_build_id'];
//	  $expected_form = $form + [
//	    '#build_id_old' => 'the_build_id',
//	  ];
//	  $form_state = new FormState();
//	  $exception = new FormAjaxException($form, $form_state);
//
//	  $request = new Request([], ['form_build_id' => 'the_build_id']);
//	  $commands = [];
//	  $response = new Response('');
//
//	  $this->formAjaxResponseBuilder->expects($this->once())
//	    ->method('buildResponse')
//	    ->with($request, $expected_form, $form_state, $commands)
//	    ->willReturn($response);
//
//	  $this->assertResponseFromException($request, $exception, $response);
//	  $this->assertTrue($this->event->isAllowingCustomResponseCode());
//	  $this->assertSame(200, $this->event->getResponse()->getStatusCode());
//	}
func FormAjaxSubscriberTest_testOnException(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxSubscriberTest_testOnExceptionNewBuildId ports:
//
//	public function testOnExceptionNewBuildId(): void {
//	  $form = ['#type' => 'form', '#build_id' => 'the_build_id'];
//	  $expected_form = $form + [
//	    '#build_id_old' => 'a_new_build_id',
//	  ];
//	  $form_state = new FormState();
//	  $exception = new FormAjaxException($form, $form_state);
//
//	  $request = new Request([], ['form_build_id' => 'a_new_build_id']);
//	  $commands = [];
//	  $response = new Response('');
//
//	  $this->formAjaxResponseBuilder->expects($this->once())
//	    ->method('buildResponse')
//	    ->with($request, $expected_form, $form_state, $commands)
//	    ->willReturn($response);
//
//	  $this->assertResponseFromException($request, $exception, $response);
//	  $this->assertTrue($this->event->isAllowingCustomResponseCode());
//	  $this->assertSame(200, $this->event->getResponse()->getStatusCode());
//	}
func FormAjaxSubscriberTest_testOnExceptionNewBuildId(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxSubscriberTest_testOnExceptionOtherClass ports:
//
//	public function testOnExceptionOtherClass(): void {
//	  $request = new Request();
//	  $exception = new \Exception();
//
//	  $this->formAjaxResponseBuilder->expects($this->never())
//	    ->method('buildResponse');
//
//	  $this->assertResponseFromException($request, $exception, NULL);
//	}
func FormAjaxSubscriberTest_testOnExceptionOtherClass(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxSubscriberTest_testOnExceptionResponseBuilderException ports:
//
//	public function testOnExceptionResponseBuilderException(): void {
//	  $form = ['#type' => 'form', '#build_id' => 'the_build_id'];
//	  $expected_form = $form + [
//	    '#build_id_old' => 'the_build_id',
//	  ];
//	  $form_state = new FormState();
//	  $exception = new FormAjaxException($form, $form_state);
//	  $request = new Request([], ['form_build_id' => 'the_build_id']);
//	  $commands = [];
//
//	  $expected_exception = new HttpException(500, 'The specified #ajax callback is empty or not callable.');
//	  $this->formAjaxResponseBuilder->expects($this->once())
//	    ->method('buildResponse')
//	    ->with($request, $expected_form, $form_state, $commands)
//	    ->willThrowException($expected_exception);
//
//	  $this->assertResponseFromException($request, $exception, NULL);
//	  $this->assertSame($expected_exception, $this->event->getThrowable());
//	}
func FormAjaxSubscriberTest_testOnExceptionResponseBuilderException(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxSubscriberTest_testOnExceptionBrokenPostRequest ports:
//
//	public function testOnExceptionBrokenPostRequest(): void {
//	  $this->formAjaxResponseBuilder->expects($this->never())
//	    ->method('buildResponse');
//
//	  $this->messenger->expects($this->once())
//	    ->method('addError');
//
//	  $this->subscriber = new FormAjaxSubscriber($this->formAjaxResponseBuilder, $this->getStringTranslationStub(), $this->messenger);
//
//	  $rendered_output = 'the rendered output';
//	  // CommandWithAttachedAssetsTrait::getRenderedContent() will call the
//	  // renderer service via the container.
//	  $renderer = $this->createMock('Drupal\Core\Render\RendererInterface');
//	  $renderer->expects($this->once())
//	    ->method('renderRoot')
//	    ->with()
//	    ->willReturnCallback(function (&$elements) use ($rendered_output) {
//	      $elements['#attached'] = [];
//	      return $rendered_output;
//	    });
//	  $container = new ContainerBuilder();
//	  $container->set('renderer', $renderer);
//	  \Drupal::setContainer($container);
//
//	  $exception = new BrokenPostRequestException((int) (32 * 1e6));
//	  $request = new Request([FormBuilderInterface::AJAX_FORM_REQUEST => TRUE]);
//
//	  $event = new ExceptionEvent($this->httpKernel, $request, HttpKernelInterface::MAIN_REQUEST, $exception);
//	  $this->subscriber->onException($event);
//	  $this->assertTrue($event->isAllowingCustomResponseCode());
//	  $actual_response = $event->getResponse();
//	  $this->assertInstanceOf('\Drupal\Core\Ajax\AjaxResponse', $actual_response);
//	  $this->assertSame(200, $actual_response->getStatusCode());
//	  $expected_commands[] = [
//	    'command' => 'insert',
//	    'method' => 'prepend',
//	    'selector' => NULL,
//	    'data' => $rendered_output,
//	    'settings' => NULL,
//	  ];
//	  $this->assertSame($expected_commands, $actual_response->getCommands());
//	}
func FormAjaxSubscriberTest_testOnExceptionBrokenPostRequest(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxSubscriberTest_testOnExceptionNestedException ports:
//
//	public function testOnExceptionNestedException(): void {
//	  $form = ['#type' => 'form', '#build_id' => 'the_build_id'];
//	  $expected_form = $form + [
//	    '#build_id_old' => 'the_build_id',
//	  ];
//	  $form_state = new FormState();
//	  $form_exception = new FormAjaxException($form, $form_state);
//	  $exception = new \Exception('', 0, $form_exception);
//
//	  $request = new Request([], ['form_build_id' => 'the_build_id']);
//	  $commands = [];
//	  $response = new Response('');
//
//	  $this->formAjaxResponseBuilder->expects($this->once())
//	    ->method('buildResponse')
//	    ->with($request, $expected_form, $form_state, $commands)
//	    ->willReturn($response);
//
//	  $this->assertResponseFromException($request, $exception, $response);
//	}
func FormAjaxSubscriberTest_testOnExceptionNestedException(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxSubscriberTest_testOnExceptionNestedWrongException ports:
//
//	public function testOnExceptionNestedWrongException(): void {
//	  $nested_exception = new \Exception();
//	  $exception = new \Exception('', 0, $nested_exception);
//	  $request = new Request();
//
//	  $this->formAjaxResponseBuilder->expects($this->never())
//	    ->method('buildResponse');
//
//	  $this->assertResponseFromException($request, $exception, NULL);
//	}
func FormAjaxSubscriberTest_testOnExceptionNestedWrongException(t *testing.T) {
	testkit.TODO(t)
}

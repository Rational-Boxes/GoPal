// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormAjaxResponseBuilderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// FormAjaxResponseBuilderTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->renderer = $this->createMock('Drupal\Core\Render\MainContent\MainContentRendererInterface');
//	  $this->routeMatch = $this->createMock('Drupal\Core\Routing\RouteMatchInterface');
//	  $this->callableResolver = $this->createStub(CallableResolver::class);
//	  $this->formAjaxResponseBuilder = new FormAjaxResponseBuilder($this->renderer, $this->routeMatch, $this->callableResolver);
//	}
func FormAjaxResponseBuilderTest_setUp(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxResponseBuilderTest_testBuildResponseNoTriggeringElement ports:
//
//	public function testBuildResponseNoTriggeringElement(): void {
//	  $this->renderer->expects($this->never())
//	    ->method('renderResponse');
//
//	  $request = new Request();
//	  $form = [];
//	  $form_state = new FormState();
//	  $commands = [];
//
//	  $this->expectException(HttpException::class);
//	  $this->formAjaxResponseBuilder->buildResponse($request, $form, $form_state, $commands);
//	}
func FormAjaxResponseBuilderTest_testBuildResponseNoTriggeringElement(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxResponseBuilderTest_testBuildResponseNoCallable ports:
//
//	public function testBuildResponseNoCallable(): void {
//	  $this->renderer->expects($this->never())
//	    ->method('renderResponse');
//
//	  $request = new Request();
//	  $form = [];
//	  $form_state = new FormState();
//	  $triggering_element = [];
//	  $form_state->setTriggeringElement($triggering_element);
//	  $commands = [];
//
//	  $this->callableResolver->method('getCallableFromDefinition')->willThrowException(new \InvalidArgumentException());
//
//	  $this->expectException(HttpException::class);
//	  $this->formAjaxResponseBuilder->buildResponse($request, $form, $form_state, $commands);
//	}
func FormAjaxResponseBuilderTest_testBuildResponseNoCallable(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxResponseBuilderTest_testBuildResponseRenderArray ports:
//
//	public function testBuildResponseRenderArray(): void {
//	  $triggering_element = [
//	    '#ajax' => [
//	      'callback' => function (array $form, FormStateInterface $form_state) {
//	        return $form['test'];
//	      },
//	    ],
//	  ];
//	  $request = new Request();
//	  $form = [
//	    'test' => [
//	      '#type' => 'textfield',
//	    ],
//	  ];
//	  $form_state = new FormState();
//	  $form_state->setTriggeringElement($triggering_element);
//	  $commands = [];
//
//	  $this->callableResolver->method('getCallableFromDefinition')
//	    ->willReturn($triggering_element['#ajax']['callback']);
//
//	  $this->renderer->expects($this->once())
//	    ->method('renderResponse')
//	    ->with($form['test'], $request, $this->routeMatch)
//	    ->willReturn(new AjaxResponse([]));
//
//	  $result = $this->formAjaxResponseBuilder->buildResponse($request, $form, $form_state, $commands);
//	  $this->assertInstanceOf('\Drupal\Core\Ajax\AjaxResponse', $result);
//	  $this->assertSame($commands, $result->getCommands());
//	}
func FormAjaxResponseBuilderTest_testBuildResponseRenderArray(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxResponseBuilderTest_testBuildResponseResponse ports:
//
//	public function testBuildResponseResponse(): void {
//	  $triggering_element = [
//	    '#ajax' => [
//	      'callback' => function (array $form, FormStateInterface $form_state) {
//	        return new AjaxResponse([]);
//	      },
//	    ],
//	  ];
//	  $request = new Request();
//	  $form = [];
//	  $form_state = new FormState();
//	  $form_state->setTriggeringElement($triggering_element);
//	  $commands = [];
//
//	  $this->renderer->expects($this->never())
//	    ->method('renderResponse');
//
//	  $this->callableResolver->method('getCallableFromDefinition')
//	    ->willReturn($triggering_element['#ajax']['callback']);
//
//	  $result = $this->formAjaxResponseBuilder->buildResponse($request, $form, $form_state, $commands);
//	  $this->assertInstanceOf('\Drupal\Core\Ajax\AjaxResponse', $result);
//	  $this->assertSame($commands, $result->getCommands());
//	}
func FormAjaxResponseBuilderTest_testBuildResponseResponse(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxResponseBuilderTest_testBuildResponseWithCommands ports:
//
//	public function testBuildResponseWithCommands(): void {
//	  $triggering_element = [
//	    '#ajax' => [
//	      'callback' => function (array $form, FormStateInterface $form_state) {
//	        return new AjaxResponse([]);
//	      },
//	    ],
//	  ];
//	  $request = new Request();
//	  $form = [
//	    'test' => [
//	      '#type' => 'textfield',
//	    ],
//	  ];
//	  $form_state = new FormState();
//	  $form_state->setTriggeringElement($triggering_element);
//	  $commands = [
//	    new AlertCommand('alert!'),
//	  ];
//	  $commands_expected = [];
//	  $commands_expected[] = ['command' => 'alert', 'text' => 'alert!'];
//
//	  $this->renderer->expects($this->never())
//	    ->method('renderResponse');
//
//	  $this->callableResolver->method('getCallableFromDefinition')
//	    ->willReturn($triggering_element['#ajax']['callback']);
//
//	  $result = $this->formAjaxResponseBuilder->buildResponse($request, $form, $form_state, $commands);
//	  $this->assertInstanceOf('\Drupal\Core\Ajax\AjaxResponse', $result);
//	  $this->assertSame($commands_expected, $result->getCommands());
//	}
func FormAjaxResponseBuilderTest_testBuildResponseWithCommands(t *testing.T) {
	testkit.TODO(t)
}

// FormAjaxResponseBuilderTest_testBuildResponseWithUpdateCommand ports:
//
//	public function testBuildResponseWithUpdateCommand(): void {
//	  $triggering_element = [
//	    '#ajax' => [
//	      'callback' => function (array $form, FormStateInterface $form_state) {
//	        return new AjaxResponse([]);
//	      },
//	    ],
//	  ];
//	  $request = new Request();
//	  $form = [
//	    '#build_id' => 'the_build_id',
//	    '#build_id_old' => 'a_new_build_id',
//	    'test' => [
//	      '#type' => 'textfield',
//	    ],
//	  ];
//	  $form_state = new FormState();
//	  $form_state->setTriggeringElement($triggering_element);
//	  $commands = [
//	    new AlertCommand('alert!'),
//	  ];
//	  $commands_expected = [];
//	  $commands_expected[] = ['command' => 'update_build_id', 'old' => 'a_new_build_id', 'new' => 'the_build_id'];
//	  $commands_expected[] = ['command' => 'alert', 'text' => 'alert!'];
//
//	  $this->renderer->expects($this->never())
//	    ->method('renderResponse');
//
//	  $this->callableResolver->method('getCallableFromDefinition')
//	    ->willReturn($triggering_element['#ajax']['callback']);
//
//	  $result = $this->formAjaxResponseBuilder->buildResponse($request, $form, $form_state, $commands);
//	  $this->assertInstanceOf('\Drupal\Core\Ajax\AjaxResponse', $result);
//	  $this->assertSame($commands_expected, $result->getCommands());
//	}
func FormAjaxResponseBuilderTest_testBuildResponseWithUpdateCommand(t *testing.T) {
	testkit.TODO(t)
}

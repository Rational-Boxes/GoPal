// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormAjaxResponseBuilderTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/ajax"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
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
	t.Helper()
	testkit.UnitTestCaseSetUp(t)
	farb = &farbFixture{
		ctx:        context.Background(),
		renderer:   &farbRenderer{},
		routeMatch: &farbRouteMatch{},
	}
	// adapt: the callable resolver stub is not taken; AjaxResponseBuilder resolves Go
	// functions in #ajax['callback'] itself, and names through its Callbacks map.
	farb.builder = &form.AjaxResponseBuilder{Renderer: farb.renderer, RouteMatch: farb.routeMatch}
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
	farb.renderer.expectRenderResponse(t, 0, nil, nil)

	request := httptest.NewRequest("GET", "/", nil)
	f := phparray.New()
	formState := form.NewState()
	commands := []ajax.Command{}

	_, err := farb.builder.BuildResponse(farb.ctx, request, f, formState, commands)
	var httpException *form.HTTPException
	assert.True(t, errors.As(err, &httpException), "HttpException expected, got", err)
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
	farb.renderer.expectRenderResponse(t, 0, nil, nil)

	request := httptest.NewRequest("GET", "/", nil)
	f := phparray.New()
	formState := form.NewState()
	triggeringElement := phparray.New()
	formState.SetTriggeringElement(triggeringElement)
	commands := []ajax.Command{}

	// adapt: getCallableFromDefinition() throwing InvalidArgumentException is an unresolvable
	// callback; there is none here, so the resolver is not reached.

	_, err := farb.builder.BuildResponse(farb.ctx, request, f, formState, commands)
	var httpException *form.HTTPException
	assert.True(t, errors.As(err, &httpException), "HttpException expected, got", err)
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
	triggeringElement := phparray.Of(
		"#ajax", phparray.Of(
			"callback", form.AjaxCallback(func(ctx context.Context, f *phparray.Array, formState *form.State, request *http.Request) (any, error) {
				return f.Value("test"), nil
			}),
		),
	)
	request := httptest.NewRequest("GET", "/", nil)
	f := phparray.Of(
		"test", phparray.Of(
			"#type", "textfield",
		),
	)
	formState := form.NewState()
	formState.SetTriggeringElement(triggeringElement)
	commands := []ajax.Command{}

	farb.renderer.response = ajax.NewResponse(0)
	farb.renderer.expectRenderResponse(t, 1, f.Value("test"), request)

	result, err := farb.builder.BuildResponse(farb.ctx, request, f, formState, commands)
	assert.NoError(t, err)
	response, ok := result.(*ajax.Response)
	assert.True(t, ok, `assertInstanceOf('\Drupal\Core\Ajax\AjaxResponse')`)
	if ok {
		// adapt: $commands is the list of command objects; the response holds their
		// rendered arrays, both empty here.
		assert.Same(t, phparray.New(), response.Commands())
	}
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
	triggeringElement := phparray.Of(
		"#ajax", phparray.Of(
			"callback", form.AjaxCallback(func(ctx context.Context, f *phparray.Array, formState *form.State, request *http.Request) (any, error) {
				return ajax.NewResponse(0), nil
			}),
		),
	)
	request := httptest.NewRequest("GET", "/", nil)
	f := phparray.New()
	formState := form.NewState()
	formState.SetTriggeringElement(triggeringElement)
	commands := []ajax.Command{}

	farb.renderer.expectRenderResponse(t, 0, nil, nil)

	result, err := farb.builder.BuildResponse(farb.ctx, request, f, formState, commands)
	assert.NoError(t, err)
	response, ok := result.(*ajax.Response)
	assert.True(t, ok, `assertInstanceOf('\Drupal\Core\Ajax\AjaxResponse')`)
	if ok {
		// adapt: see testBuildResponseRenderArray.
		assert.Same(t, phparray.New(), response.Commands())
	}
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
	triggeringElement := phparray.Of(
		"#ajax", phparray.Of(
			"callback", form.AjaxCallback(func(ctx context.Context, f *phparray.Array, formState *form.State, request *http.Request) (any, error) {
				return ajax.NewResponse(0), nil
			}),
		),
	)
	request := httptest.NewRequest("GET", "/", nil)
	f := phparray.Of(
		"test", phparray.Of(
			"#type", "textfield",
		),
	)
	formState := form.NewState()
	formState.SetTriggeringElement(triggeringElement)
	commands := []ajax.Command{
		ajax.NewAlertCommand("alert!"),
	}
	commandsExpected := phparray.New()
	commandsExpected.Append(phparray.Of("command", "alert", "text", "alert!"))

	farb.renderer.expectRenderResponse(t, 0, nil, nil)

	result, err := farb.builder.BuildResponse(farb.ctx, request, f, formState, commands)
	assert.NoError(t, err)
	response, ok := result.(*ajax.Response)
	assert.True(t, ok, `assertInstanceOf('\Drupal\Core\Ajax\AjaxResponse')`)
	if ok {
		assert.Same(t, commandsExpected, response.Commands())
	}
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
	triggeringElement := phparray.Of(
		"#ajax", phparray.Of(
			"callback", form.AjaxCallback(func(ctx context.Context, f *phparray.Array, formState *form.State, request *http.Request) (any, error) {
				return ajax.NewResponse(0), nil
			}),
		),
	)
	request := httptest.NewRequest("GET", "/", nil)
	f := phparray.Of(
		"#build_id", "the_build_id",
		"#build_id_old", "a_new_build_id",
		"test", phparray.Of(
			"#type", "textfield",
		),
	)
	formState := form.NewState()
	formState.SetTriggeringElement(triggeringElement)
	commands := []ajax.Command{
		ajax.NewAlertCommand("alert!"),
	}
	commandsExpected := phparray.New()
	commandsExpected.Append(phparray.Of("command", "update_build_id", "old", "a_new_build_id", "new", "the_build_id"))
	commandsExpected.Append(phparray.Of("command", "alert", "text", "alert!"))

	farb.renderer.expectRenderResponse(t, 0, nil, nil)

	result, err := farb.builder.BuildResponse(farb.ctx, request, f, formState, commands)
	assert.NoError(t, err)
	response, ok := result.(*ajax.Response)
	assert.True(t, ok, `assertInstanceOf('\Drupal\Core\Ajax\AjaxResponse')`)
	if ok {
		assert.Same(t, commandsExpected, response.Commands())
	}
}

// farbFixture holds FormAjaxResponseBuilderTest's builder and its mocks.
type farbFixture struct {
	ctx        context.Context
	builder    *form.AjaxResponseBuilder
	renderer   *farbRenderer
	routeMatch *farbRouteMatch
}

// farb is the fixture FormAjaxResponseBuilderTest_setUp builds for each test.
var farb *farbFixture

// farbRouteMatch is the RouteMatchInterface mock, only compared by identity.
type farbRouteMatch struct{ _ int }

// farbRenderer is the MainContentRendererInterface mock: renderResponse() records its
// arguments and returns response.
type farbRenderer struct {
	response *ajax.Response
	calls    []farbRenderCall
}

type farbRenderCall struct {
	mainContent *phparray.Array
	request     *http.Request
	routeMatch  any
}

func (r *farbRenderer) RenderResponse(ctx context.Context, mainContent *phparray.Array, request *http.Request, routeMatch any) (*ajax.Response, error) {
	r.calls = append(r.calls, farbRenderCall{mainContent, request, routeMatch})
	return r.response, nil
}

// expectRenderResponse is expects($this->exactly(n))->method('renderResponse')
// ->with(mainContent, request, $this->routeMatch).
func (r *farbRenderer) expectRenderResponse(t *testing.T, n int, mainContent any, request *http.Request) {
	t.Cleanup(func() {
		assert.Same(t, n, len(r.calls), "renderResponse() calls")
		for _, c := range r.calls {
			assert.Same(t, mainContent, any(c.mainContent), "renderResponse() main content")
			assert.True(t, c.request == request, "renderResponse() request")
			assert.True(t, c.routeMatch == any(farb.routeMatch), "renderResponse() route match")
		}
	})
}

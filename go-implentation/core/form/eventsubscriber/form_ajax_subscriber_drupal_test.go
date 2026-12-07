// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/EventSubscriber/FormAjaxSubscriberTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package eventsubscriber_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/ajax"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/translationstub"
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
	t.Helper()
	testkit.UnitTestCaseSetUp(t)
	// adapt: the HTTP kernel mock is dropped; Go's ExceptionEvent does not take one.
	fas = &fasFixture{
		ctx:                     context.Background(),
		formAjaxResponseBuilder: &fasResponseBuilder{},
		stringTranslation:       translationstub.New(),
		messenger:               &fasMessenger{},
	}
	fas.subscriber = eventsubscriber.NewFormAjaxSubscriber(fas.formAjaxResponseBuilder, fas.stringTranslation, fas.messenger)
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
	f := phparray.Of("#type", "form", "#build_id", "the_build_id")
	expectedForm := fasUnion(f, phparray.Of(
		"#build_id_old", "the_build_id",
	))
	formState := form.NewState()
	exception := &form.AjaxException{Form: f, State: formState}

	request := fasRequest(nil, url.Values{"form_build_id": {"the_build_id"}})
	commands := []ajax.Command{}
	response := &fasResponse{status: 200}

	fas.formAjaxResponseBuilder.response = response
	fas.formAjaxResponseBuilder.expectBuildResponse(t, 1, request, expectedForm, formState, commands)

	fasAssertResponseFromException(t, request, exception, response)
	assert.True(t, fas.event.IsAllowingCustomResponseCode())
	if r := fas.event.Response(); assert.True(t, r != nil, "response") {
		assert.Same(t, 200, r.StatusCode())
	}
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
	f := phparray.Of("#type", "form", "#build_id", "the_build_id")
	expectedForm := fasUnion(f, phparray.Of(
		"#build_id_old", "a_new_build_id",
	))
	formState := form.NewState()
	exception := &form.AjaxException{Form: f, State: formState}

	request := fasRequest(nil, url.Values{"form_build_id": {"a_new_build_id"}})
	commands := []ajax.Command{}
	response := &fasResponse{status: 200}

	fas.formAjaxResponseBuilder.response = response
	fas.formAjaxResponseBuilder.expectBuildResponse(t, 1, request, expectedForm, formState, commands)

	fasAssertResponseFromException(t, request, exception, response)
	assert.True(t, fas.event.IsAllowingCustomResponseCode())
	if r := fas.event.Response(); assert.True(t, r != nil, "response") {
		assert.Same(t, 200, r.StatusCode())
	}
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
	request := fasRequest(nil, nil)
	exception := errors.New("")

	fas.formAjaxResponseBuilder.expectBuildResponse(t, 0, nil, nil, nil, nil)

	fasAssertResponseFromException(t, request, exception, nil)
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
	f := phparray.Of("#type", "form", "#build_id", "the_build_id")
	expectedForm := fasUnion(f, phparray.Of(
		"#build_id_old", "the_build_id",
	))
	formState := form.NewState()
	exception := &form.AjaxException{Form: f, State: formState}
	request := fasRequest(nil, url.Values{"form_build_id": {"the_build_id"}})
	commands := []ajax.Command{}

	expectedException := &form.HTTPException{Status: 500, Message: "The specified #ajax callback is empty or not callable."}
	fas.formAjaxResponseBuilder.err = expectedException
	fas.formAjaxResponseBuilder.expectBuildResponse(t, 1, request, expectedForm, formState, commands)

	fasAssertResponseFromException(t, request, exception, nil)
	assert.True(t, fas.event.Throwable() == error(expectedException), "the builder's exception replaces the event's")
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
	fas.formAjaxResponseBuilder.expectBuildResponse(t, 0, nil, nil, nil, nil)

	fas.messenger.expectAddError(t, 1)

	fas.subscriber = eventsubscriber.NewFormAjaxSubscriber(fas.formAjaxResponseBuilder, translationstub.New(), fas.messenger)

	renderedOutput := "the rendered output"
	// CommandWithAttachedAssetsTrait::getRenderedContent() will call the
	// renderer service via the container.
	// adapt: Gopal has no container; the subscriber takes the renderer.
	renderer := &fasRenderer{fn: func(elements *phparray.Array) string {
		elements.Set("#attached", phparray.New())
		return renderedOutput
	}}
	renderer.expectRenderRoot(t, 1)
	fas.subscriber.Renderer = renderer

	exception := &form.BrokenPostRequestException{Size: int64(32 * 1e6)}
	request := fasRequest(url.Values{form.AjaxFormRequest: {"1"}}, nil)

	event := eventsubscriber.NewExceptionEvent(request, exception)
	assert.NoError(t, fas.subscriber.OnException(fas.ctx, event))
	assert.True(t, event.IsAllowingCustomResponseCode())
	actualResponse, ok := event.Response().(*ajax.Response)
	assert.True(t, ok, `assertInstanceOf('\Drupal\Core\Ajax\AjaxResponse')`)
	if !ok {
		return
	}
	assert.Same(t, 200, actualResponse.StatusCode())
	expectedCommands := phparray.New()
	expectedCommands.Append(phparray.Of(
		"command", "insert",
		"method", "prepend",
		"selector", nil,
		"data", renderedOutput,
		"settings", nil,
	))
	assert.Same(t, expectedCommands, actualResponse.Commands())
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
	f := phparray.Of("#type", "form", "#build_id", "the_build_id")
	expectedForm := fasUnion(f, phparray.Of(
		"#build_id_old", "the_build_id",
	))
	formState := form.NewState()
	formException := &form.AjaxException{Form: f, State: formState}
	// adapt: new \Exception('', 0, $previous) is an error wrapping $previous.
	exception := fmt.Errorf("%w", formException)

	request := fasRequest(nil, url.Values{"form_build_id": {"the_build_id"}})
	commands := []ajax.Command{}
	response := &fasResponse{status: 200}

	fas.formAjaxResponseBuilder.response = response
	fas.formAjaxResponseBuilder.expectBuildResponse(t, 1, request, expectedForm, formState, commands)

	fasAssertResponseFromException(t, request, exception, response)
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
	nestedException := errors.New("")
	exception := fmt.Errorf("%w", nestedException)
	request := fasRequest(nil, nil)

	fas.formAjaxResponseBuilder.expectBuildResponse(t, 0, nil, nil, nil, nil)

	fasAssertResponseFromException(t, request, exception, nil)
}

// fasFixture holds FormAjaxSubscriberTest's subscriber, its mocks and $this->event.
type fasFixture struct {
	ctx                     context.Context
	subscriber              *eventsubscriber.FormAjaxSubscriber
	formAjaxResponseBuilder *fasResponseBuilder
	stringTranslation       stringtranslation.Translation
	messenger               *fasMessenger
	event                   *eventsubscriber.ExceptionEvent
}

// fas is the fixture FormAjaxSubscriberTest_setUp builds for each test.
var fas *fasFixture

// fasAssertResponseFromException ports:
//
//	protected function assertResponseFromException(Request $request, \Exception $exception, ?Response $expected_response): void {
//	  $this->event = new ExceptionEvent($this->httpKernel, $request, HttpKernelInterface::MAIN_REQUEST, $exception);
//	  $this->subscriber->onException($this->event);
//
//	  $this->assertSame($expected_response, $this->event->getResponse());
//	}
func fasAssertResponseFromException(t *testing.T, request *http.Request, exception error, expectedResponse form.Response) {
	t.Helper()
	fas.event = eventsubscriber.NewExceptionEvent(request, exception)
	assert.NoError(t, fas.subscriber.OnException(fas.ctx, fas.event))
	assert.True(t, fas.event.Response() == expectedResponse, "assertSame($expected_response, $this->event->getResponse())", fas.event.Response())
}

// fasRequest is new Request($query, $request): a request with the given query and POST
// parameters.
func fasRequest(query, post url.Values) *http.Request {
	target := "/"
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	r := httptest.NewRequest("GET", target, nil)
	if post == nil {
		post = url.Values{}
	}
	r.PostForm = post
	return r
}

// fasResponse is a Symfony Response: only its status code is used.
type fasResponse struct{ status int }

func (r *fasResponse) StatusCode() int          { return r.status }
func (r *fasResponse) SetStatusCode(status int) { r.status = status }

// fasResponseBuilder is the FormAjaxResponseBuilderInterface mock: buildResponse() records
// its arguments and returns response or err.
type fasResponseBuilder struct {
	response form.Response
	err      error
	calls    []fasBuildCall
}

type fasBuildCall struct {
	request  *http.Request
	form     *phparray.Array
	state    *form.State
	commands []ajax.Command
}

func (b *fasResponseBuilder) BuildResponse(ctx context.Context, request *http.Request, f *phparray.Array, state *form.State, commands []ajax.Command) (form.Response, error) {
	b.calls = append(b.calls, fasBuildCall{request, f.Copy(), state, commands})
	if b.err != nil {
		return nil, b.err
	}
	return b.response, nil
}

// expectBuildResponse is expects($this->exactly(n))->method('buildResponse')
// ->with($request, $expected_form, $form_state, $commands).
func (b *fasResponseBuilder) expectBuildResponse(t *testing.T, n int, request *http.Request, expectedForm *phparray.Array, state *form.State, commands []ajax.Command) {
	t.Cleanup(func() {
		assert.Same(t, n, len(b.calls), "buildResponse() calls")
		for _, c := range b.calls {
			assert.True(t, c.request == request, "buildResponse() request")
			assert.Same(t, expectedForm, c.form, "buildResponse() form")
			assert.True(t, c.state == state, "buildResponse() form state")
			assert.Same(t, len(commands), len(c.commands), "buildResponse() commands")
		}
	})
}

// fasMessenger is the MessengerInterface mock: it counts addError() calls.
type fasMessenger struct{ errors int }

func (m *fasMessenger) AddMessage(ctx context.Context, message any, typ string) {
	if typ == "error" {
		m.errors++
	}
}

// expectAddError is expects($this->exactly(n))->method('addError').
func (m *fasMessenger) expectAddError(t *testing.T, n int) {
	t.Cleanup(func() { assert.Same(t, n, m.errors, "addError() calls") })
}

// fasRenderer is the RendererInterface mock: renderRoot() calls fn.
type fasRenderer struct {
	fn    func(elements *phparray.Array) string
	calls int
}

func (r *fasRenderer) RenderRoot(ctx context.Context, elements *phparray.Array) (crender.Markup, error) {
	r.calls++
	return render.CreateMarkup(r.fn(elements)), nil
}

// expectRenderRoot is expects($this->exactly(n))->method('renderRoot').
func (r *fasRenderer) expectRenderRoot(t *testing.T, n int) {
	t.Cleanup(func() { assert.Same(t, n, r.calls, "renderRoot() calls") })
}

// fasUnion is PHP's $a + $b.
func fasUnion(a, b *phparray.Array) *phparray.Array {
	out := a.Copy()
	for k, v := range b.All() {
		if !out.Has(k) {
			out.Set(k, v)
		}
	}
	return out
}

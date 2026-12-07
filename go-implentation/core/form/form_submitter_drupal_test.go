// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Form/FormSubmitterTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package form_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// The setUp() mocks: the URL generator and the callable resolver.
var (
	fsURLGenerator *fsURLGeneratorMock
	fsResolver     *fvCallableResolver
)

// fsGetFormSubmitter is getFormSubmitter().
// adapt: batchGet() is not mocked: batches are not ported.
func fsGetFormSubmitter() *form.FormSubmitter {
	return &form.FormSubmitter{URLs: fsURLGenerator, Resolver: fsResolver}
}

// fsContext is the request stack with Request::create('/test-path').
func fsContext() context.Context {
	return sdk.NewContext(context.Background(), &sdk.Request{HTTP: httptest.NewRequest("GET", "/test-path", nil)})
}

// fsGenerate is one entry of the URL generator's willReturnMap().
type fsGenerate struct {
	name            string
	params, options *phparray.Array
	url             string
}

// fsURLGeneratorMock is the UrlGeneratorInterface mock: generateFromRoute() returns the URL
// of the matching entry (compared with PHPUnit's equality) and counts its calls.
type fsURLGeneratorMock struct {
	expect []fsGenerate
	calls  int
}

func (g *fsURLGeneratorMock) GenerateFromRoute(_ context.Context, name string, params, options *phparray.Array) (string, error) {
	g.calls++
	for _, e := range g.expect {
		if e.name == name && e.params.Equal(params) && e.options.Equal(options) {
			return e.url, nil
		}
	}
	return "", nil
}

// fsResponse is a Response mock.
type fsResponse struct{ status int }

func (r *fsResponse) StatusCode() int     { return r.status }
func (r *fsResponse) SetStatusCode(s int) { r.status = s }

// fsRedirectResponse is a RedirectResponse.
type fsRedirectResponse struct {
	url    string
	status int
}

func (r *fsRedirectResponse) TargetURL() string   { return r.url }
func (r *fsRedirectResponse) StatusCode() int     { return r.status }
func (r *fsRedirectResponse) SetStatusCode(s int) { r.status = s }

// fsRedirectState is the FormStateInterface mock of the redirect tests: getRedirect()
// returns redirect and counts its calls.
type fsRedirectState struct {
	*form.State
	redirect any
	calls    int
}

func (s *fsRedirectState) Redirect() any {
	s.calls++
	return s.redirect
}

// fsURL is a provider's new Url(...).
func fsURL(v any) *routing.URL {
	n, _ := v.(testkit.New)
	return routing.FromRoute(testkit.ToStr(n.Args.Get(0, nil)), testkit.ToArray(n.Args.Get(1, nil)), testkit.ToArray(n.Args.Get(2, nil)))
}

// fsMockForm is the MockFormBase prophecy: it counts calls of its submit handlers.
type fsMockForm struct{ calls map[string]int }

func (m *fsMockForm) count(name string) {
	if m.calls == nil {
		m.calls = map[string]int{}
	}
	m.calls[name]++
}

func (m *fsMockForm) FormID() string { return "mock_form" }
func (m *fsMockForm) BuildForm(_ context.Context, f *phparray.Array, _ *form.State) (*phparray.Array, error) {
	return f, nil
}
func (m *fsMockForm) ValidateForm(context.Context, *phparray.Array, *form.State) error { return nil }
func (m *fsMockForm) SubmitForm(context.Context, *phparray.Array, *form.State) error   { return nil }

func (m *fsMockForm) hashSubmit(context.Context, *phparray.Array, form.StateInterface) error {
	m.count("hash_submit")
	return nil
}

func (m *fsMockForm) submitHandler(context.Context, *phparray.Array, form.StateInterface) error {
	m.count("submit_handler")
	return nil
}

func (m *fsMockForm) simpleStringSubmit(context.Context, *phparray.Array, form.StateInterface) error {
	m.count("simple_string_submit")
	return nil
}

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
	fsURLGenerator = &fsURLGeneratorMock{}
	fsResolver = &fvCallableResolver{}
	// adapt: the unrouted URL assembler and the RedirectResponseSubscriber mocks are dropped:
	// redirectForm() never reaches the assembler for routed URLs, and setIgnoreDestination()
	// is not ported.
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
	formSubmitter := fsGetFormSubmitter()
	f := phparray.New()
	formState := form.NewState()

	ret, err := formSubmitter.DoSubmitForm(fsContext(), f, formState)
	assert.NoError(t, err)
	assert.False(t, formState.IsExecuted())
	assert.Nil(t, ret)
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
	formSubmitter := fsGetFormSubmitter()
	f := phparray.New()
	formState := form.NewState()
	formState.SetSubmitted().DisableRedirect(true)

	ret, err := formSubmitter.DoSubmitForm(fsContext(), f, formState)
	assert.NoError(t, err)
	assert.True(t, formState.IsExecuted())
	assert.Nil(t, ret)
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
	class, formStateKey := a.Str(0), a.Str(1)
	var response any = &fsResponse{status: 200}
	if class == `Symfony\Component\HttpFoundation\RedirectResponse` {
		response = &fsRedirectResponse{url: "", status: 302}
	}

	formState := form.NewState()
	formState.SetSubmitted()
	formState.SetFormState(phparray.Of(formStateKey, response))

	formSubmitter := fsGetFormSubmitter()
	f := phparray.New()
	ret, err := formSubmitter.DoSubmitForm(fsContext(), f, formState)
	assert.NoError(t, err)

	// assertInstanceOf(Response::class): both fakes are Symfony Responses.
	_, isResponse := ret.(form.Response)
	_, isRedirect := ret.(form.RedirectResponse)
	assert.True(t, isResponse || isRedirect, "the return value is a Response")
	assert.Same(t, response, ret)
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
	formSubmitter := fsGetFormSubmitter()

	formState := &fsRedirectState{State: form.NewState(), redirect: nil}

	fsURLGenerator.expect = []fsGenerate{{
		name: "<current>", params: phparray.New(),
		options: phparray.Of("query", phparray.New(), "absolute", true),
		url:     "http://localhost/test-path",
	}}

	redirect, err := formSubmitter.RedirectForm(fsContext(), formState)
	assert.NoError(t, err)
	assert.Same(t, 1, formState.calls, "getRedirect() is called once")
	assert.Same(t, 1, fsURLGenerator.calls, "generateFromRoute() is called once")
	// If we have no redirect, we redirect to the current URL.
	if assert.True(t, redirect != nil) {
		assert.Same(t, "http://localhost/test-path", redirect.TargetURL())
		assert.Same(t, 303, redirect.StatusCode())
	}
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
	redirectValue, result := fsURL(a.Get(0, nil)), a.Str(1)
	status := 303
	if a.Has(2) {
		status = int(a.Int(2))
	}
	// adapt: the container's url_generator is the submitter's URL generator.
	formSubmitter := fsGetFormSubmitter()
	fsURLGenerator.expect = []fsGenerate{
		{name: "test_route_a", params: phparray.New(), options: phparray.Of("absolute", true), url: "test-route"},
		{name: "test_route_b", params: phparray.Of("key", "value"), options: phparray.Of("absolute", true), url: "test-route/value"},
	}

	formState := &fsRedirectState{State: form.NewState(), redirect: redirectValue}
	redirect, err := formSubmitter.RedirectForm(fsContext(), formState)
	assert.NoError(t, err)
	assert.Same(t, 1, formState.calls, "getRedirect() is called once")
	assert.Same(t, 1, fsURLGenerator.calls, "generateFromRoute() is called once")
	if assert.True(t, redirect != nil) {
		assert.Same(t, result, redirect.TargetURL())
		assert.Same(t, status, redirect.StatusCode())
	}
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
	formSubmitter := fsGetFormSubmitter()
	redirect := &fsRedirectResponse{url: "/example", status: 302}
	formState := &fsRedirectState{State: form.NewState(), redirect: redirect}

	resultRedirect, err := formSubmitter.RedirectForm(fsContext(), formState)
	assert.NoError(t, err)
	assert.Same(t, 1, formState.calls, "getRedirect() is called once")

	assert.Same(t, form.RedirectResponse(redirect), resultRedirect)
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
	formSubmitter := fsGetFormSubmitter()
	formState := &fsRedirectState{State: form.NewState(), redirect: false}
	redirect, err := formSubmitter.RedirectForm(fsContext(), formState)
	assert.NoError(t, err)
	assert.Same(t, 1, formState.calls, "getRedirect() is called once")
	assert.Same(t, 0, fsURLGenerator.calls, "generateFromRoute() is never called")
	assert.Nil(t, redirect)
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
	formSubmitter := fsGetFormSubmitter()
	mock := &fsMockForm{}

	ctx := fsContext()
	f := phparray.New()
	formState := form.NewState()
	assert.NoError(t, formSubmitter.ExecuteSubmitHandlers(ctx, f, formState))

	fsResolver.returns = []any{mock.hashSubmit, mock.submitHandler, mock.simpleStringSubmit}

	ensureList(f, "#submit").Append(phparray.List(mock, "hash_submit"))
	assert.NoError(t, formSubmitter.ExecuteSubmitHandlers(ctx, f, formState))

	// $form_state submit handlers will supersede $form handlers.
	formState.SetSubmitHandlers([]any{phparray.List(mock, "submit_handler")})
	assert.NoError(t, formSubmitter.ExecuteSubmitHandlers(ctx, f, formState))

	// Methods directly on the form object can be specified as a string.
	formState = form.NewState()
	formState.SetFormObject(mock)
	formState.SetSubmitHandlers([]any{"::simple_string_submit"})
	assert.NoError(t, formSubmitter.ExecuteSubmitHandlers(ctx, f, formState))

	assert.Same(t, 1, mock.calls["hash_submit"], "hash_submit() is called once")
	assert.Same(t, 1, mock.calls["submit_handler"], "submit_handler() is called once")
	assert.Same(t, 1, mock.calls["simple_string_submit"], "simple_string_submit() is called once")
}

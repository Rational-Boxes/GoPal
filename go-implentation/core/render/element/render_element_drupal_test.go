// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Render/Element/RenderElementTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package element_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render/element"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// requestStackCtx is RenderElementTest's request stack: the context carrying the current
// request, which setUp() leaves empty.
var requestStackCtx context.Context

// pushRequest is $this->requestStack->push($request).
func pushRequest(uri string) {
	r := httptest.NewRequest("GET", uri, nil)
	requestStackCtx = sdk.NewContext(context.Background(), &sdk.Request{HTTP: r, CurrentPath: r.URL.Path})
}

// urlGeneratorProphecy is the prophesized UrlGeneratorInterface: generateFromRoute() with the
// promised arguments ($collect_bubbleable_metadata TRUE) returns the promised GeneratedUrl.
// Any other call is Prophecy's UnexpectedCallException.
type urlGeneratorProphecy struct {
	t       *testing.T
	route   string
	params  *phparray.Array
	options *phparray.Array
	result  *render.GeneratedURL
}

func (p *urlGeneratorProphecy) unexpected(method string, args ...any) error {
	p.t.Errorf("unexpected call %s%v", method, args)
	return errUnexpectedCall
}

type unexpectedCall struct{}

func (unexpectedCall) Error() string { return "UnexpectedCallException" }

var errUnexpectedCall = unexpectedCall{}

func (p *urlGeneratorProphecy) PathFromRoute(ctx context.Context, name string, parameters *phparray.Array) (string, error) {
	return "", p.unexpected("getPathFromRoute", name, parameters)
}

func (p *urlGeneratorProphecy) Generate(ctx context.Context, name string, parameters *phparray.Array, absolute bool) (string, error) {
	return "", p.unexpected("generate", name, parameters, absolute)
}

func (p *urlGeneratorProphecy) GenerateFromRoute(ctx context.Context, name string, parameters, options *phparray.Array) (string, error) {
	return "", p.unexpected("generateFromRoute", name, parameters, options, false)
}

func (p *urlGeneratorProphecy) GenerateFromRouteCollect(ctx context.Context, name string, parameters, options *phparray.Array) (*render.GeneratedURL, error) {
	// Prophecy's exact value tokens compare arrays with ==.
	if name != p.route || !p.params.Equal(parameters) || !p.options.Equal(options) {
		return nil, p.unexpected("generateFromRoute", name, parameters, options, true)
	}
	return p.result, nil
}

// drupalSettingsAjaxURL is $element['#attached']['drupalSettings']['ajax'][$id]['url'].
func drupalSettingsAjaxURL(el *phparray.Array, id string) any {
	attached, _ := el.Value("#attached").(*phparray.Array)
	settings, _ := attached.Value("drupalSettings").(*phparray.Array)
	ajax, _ := settings.Value("ajax").(*phparray.Array)
	byID, _ := ajax.Value(id).(*phparray.Array)
	return byID.Value("url")
}

// RenderElementTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->requestStack = new RequestStack();
//	  $this->container = new ContainerBuilder();
//	  $this->container->set('request_stack', $this->requestStack);
//	  \Drupal::setContainer($this->container);
//	}
func RenderElementTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: Gopal has no global container; the request stack is the context the test passes,
	// and the url_generator service is PreRenderAjaxForm's argument.
	requestStackCtx = context.Background()
}

// RenderElementTest_testPreRenderAjaxForm ports:
//
//	public function testPreRenderAjaxForm(): void {
//	  $request = Request::create('/test');
//	  $request->query->set('foo', 'bar');
//	  $this->requestStack->push($request);
//
//	  $prophecy = $this->prophesize('Drupal\Core\Routing\UrlGeneratorInterface');
//	  $url = '/test?foo=bar&ajax_form=1';
//	  $prophecy->generateFromRoute('<current>', [], [
//	    'query' => [
//	      'foo' => 'bar',
//	      FormBuilderInterface::AJAX_FORM_REQUEST => TRUE,
//	    ],
//	  ], TRUE)
//	    ->willReturn((new GeneratedUrl())->setCacheContexts(['route'])
//	      ->setGeneratedUrl($url));
//
//	  $url_generator = $prophecy->reveal();
//	  $this->container->set('url_generator', $url_generator);
//
//	  $element = [
//	    '#type' => 'select',
//	    '#id' => 'test',
//	    '#ajax' => [
//	      'wrapper' => 'foo',
//	      'callback' => 'test-callback',
//	    ],
//	  ];
//
//	  $element = RenderElementBase::preRenderAjaxForm($element);
//
//	  $this->assertTrue($element['#ajax_processed']);
//	  $this->assertEquals($url, $element['#attached']['drupalSettings']['ajax']['test']['url']);
//	}
func RenderElementTest_testPreRenderAjaxForm(t *testing.T) {
	// Request::create('/test') with $request->query->set('foo', 'bar').
	pushRequest("/test?foo=bar")

	url := "/test?foo=bar&ajax_form=1"
	generated := render.NewGeneratedURL().SetGeneratedURL(url)
	generated.SetCacheContexts([]string{"route"})
	urlGenerator := &urlGeneratorProphecy{
		t:      t,
		route:  "<current>",
		params: phparray.New(),
		options: phparray.Of("query", phparray.Of(
			"foo", "bar",
			"ajax_form", true,
		)),
		result: generated,
	}

	el := phparray.Of(
		"#type", "select",
		"#id", "test",
		"#ajax", phparray.Of(
			"wrapper", "foo",
			"callback", "test-callback",
		),
	)

	el, err := element.PreRenderAjaxForm(requestStackCtx, urlGenerator, el)
	if !assert.NoError(t, err) {
		return
	}

	assert.Same(t, true, el.Value("#ajax_processed"))
	assert.Equal[any](t, url, drupalSettingsAjaxURL(el, "test"))
}

// RenderElementTest_testPreRenderAjaxFormWithQueryOptions ports:
//
//	public function testPreRenderAjaxFormWithQueryOptions(): void {
//	  $request = Request::create('/test');
//	  $request->query->set('foo', 'bar');
//	  $this->requestStack->push($request);
//
//	  $prophecy = $this->prophesize('Drupal\Core\Routing\UrlGeneratorInterface');
//	  $url = '/test?foo=bar&other=query&ajax_form=1';
//	  $prophecy->generateFromRoute('<current>', [], [
//	    'query' => [
//	      'foo' => 'bar',
//	      'other' => 'query',
//	      FormBuilderInterface::AJAX_FORM_REQUEST => TRUE,
//	    ],
//	  ], TRUE)
//	    ->willReturn(
//	      (new GeneratedUrl())->setCacheContexts(['route'])->setGeneratedUrl($url)
//	     );
//
//	  $url_generator = $prophecy->reveal();
//	  $this->container->set('url_generator', $url_generator);
//
//	  $element = [
//	    '#type' => 'select',
//	    '#id' => 'test',
//	    '#ajax' => [
//	      'wrapper' => 'foo',
//	      'callback' => 'test-callback',
//	      'options' => [
//	        'query' => [
//	          'other' => 'query',
//	        ],
//	      ],
//	    ],
//	  ];
//
//	  $element = RenderElementBase::preRenderAjaxForm($element);
//
//	  $this->assertTrue($element['#ajax_processed']);
//	  $this->assertEquals($url, $element['#attached']['drupalSettings']['ajax']['test']['url']);
//	}
func RenderElementTest_testPreRenderAjaxFormWithQueryOptions(t *testing.T) {
	pushRequest("/test?foo=bar")

	url := "/test?foo=bar&other=query&ajax_form=1"
	generated := render.NewGeneratedURL().SetGeneratedURL(url)
	generated.SetCacheContexts([]string{"route"})
	urlGenerator := &urlGeneratorProphecy{
		t:      t,
		route:  "<current>",
		params: phparray.New(),
		options: phparray.Of("query", phparray.Of(
			"foo", "bar",
			"other", "query",
			"ajax_form", true,
		)),
		result: generated,
	}

	el := phparray.Of(
		"#type", "select",
		"#id", "test",
		"#ajax", phparray.Of(
			"wrapper", "foo",
			"callback", "test-callback",
			"options", phparray.Of(
				"query", phparray.Of(
					"other", "query",
				),
			),
		),
	)

	el, err := element.PreRenderAjaxForm(requestStackCtx, urlGenerator, el)
	if !assert.NoError(t, err) {
		return
	}

	assert.Same(t, true, el.Value("#ajax_processed"))
	assert.Equal[any](t, url, drupalSettingsAjaxURL(el, "test"))
}

// RenderElementTest_testSetAttributes ports:
//
//	#[DataProvider('providerTestSetAttributes')]
//	public function testSetAttributes(array $element, array $class, array $expected): void {
//	  RenderElementBase::setAttributes($element, $class);
//	  $this->assertSame($expected, $element);
//	}
func RenderElementTest_testSetAttributes(t *testing.T, a testkit.Args) {
	el := testkit.ToArray(a.Get(0, nil))
	element.SetAttributes(el, testkit.ToArray(a.Get(1, nil)))
	assert.Same(t, testkit.ToArray(a.Get(2, nil)), el)
}

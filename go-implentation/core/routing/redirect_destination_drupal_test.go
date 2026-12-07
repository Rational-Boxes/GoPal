// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/RedirectDestinationTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RedirectDestinationTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->requestStack = new RequestStack();
//	  $this->urlGenerator = $this->createMock('Drupal\Core\Routing\UrlGeneratorInterface');
//	  $this->redirectDestination = new RedirectDestination($this->requestStack, $this->urlGenerator);
//	}
func RedirectDestinationTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	rdRequestStack = routing.NewRequestStack()
	rdURLGenerator = &rdGenerator{}
	rdRedirectDestination = routing.NewRedirectDestination(rdRequestStack, rdURLGenerator)
}

// RedirectDestinationTest_testGet ports:
//
//	#[DataProvider('providerGet')]
//	public function testGet(Request $request, $expected_destination): void {
//	  $this->requestStack->push($request);
//	  $this->setupUrlGenerator();
//
//	  // Call in twice in order to ensure it returns the same the next time.
//	  $this->assertEquals($expected_destination, $this->redirectDestination->get());
//	  $this->assertEquals($expected_destination, $this->redirectDestination->get());
//	}
func RedirectDestinationTest_testGet(t *testing.T, a testkit.Args) {
	rdRequestStack.Push(a.Get(0, nil).(*routing.Request))
	rdSetupURLGenerator()

	// Call in twice in order to ensure it returns the same the next time.
	ctx := context.Background()
	for range 2 {
		got, err := rdRedirectDestination.Get(ctx)
		assert.NoError(t, err)
		assert.Equal(t, a.Str(1), got)
	}
}

// RedirectDestinationTest_testGetAsArray ports:
//
//	#[DataProvider('providerGet')]
//	public function testGetAsArray(Request $request, $expected_destination): void {
//	  $this->requestStack->push($request);
//	  $this->setupUrlGenerator();
//
//	  // Call in twice in order to ensure it returns the same the next time.
//	  $this->assertEquals(['destination' => $expected_destination], $this->redirectDestination->getAsArray());
//	  $this->assertEquals(['destination' => $expected_destination], $this->redirectDestination->getAsArray());
//	}
func RedirectDestinationTest_testGetAsArray(t *testing.T, a testkit.Args) {
	rdRequestStack.Push(a.Get(0, nil).(*routing.Request))
	rdSetupURLGenerator()

	// Call in twice in order to ensure it returns the same the next time.
	ctx := context.Background()
	for range 2 {
		got, err := rdRedirectDestination.GetAsArray(ctx)
		assert.NoError(t, err)
		assert.Equal(t, phparray.Of("destination", a.Str(1)).String(), got.String())
	}
}

// RedirectDestinationTest_testSetBeforeGetCall ports:
//
//	public function testSetBeforeGetCall(): void {
//	  $this->redirectDestination->set('/example');
//	  $this->assertEquals('/example', $this->redirectDestination->get());
//	}
func RedirectDestinationTest_testSetBeforeGetCall(t *testing.T) {
	rdRedirectDestination.Set("/example")
	got, err := rdRedirectDestination.Get(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, "/example", got)
}

// RedirectDestinationTest_testSetAfterGetCall ports:
//
//	public function testSetAfterGetCall(): void {
//	  $request = Request::create('/');
//	  $request->query->set('destination', '/other-example');
//	  $this->requestStack->push($request);
//	  $this->setupUrlGenerator();
//
//	  $this->redirectDestination->set('/example');
//	  $this->assertEquals('/example', $this->redirectDestination->get());
//	}
func RedirectDestinationTest_testSetAfterGetCall(t *testing.T) {
	request := mustCreateRequest(t, "/", "GET", nil)
	request.Query.Set("destination", "/other-example")
	rdRequestStack.Push(request)
	rdSetupURLGenerator()

	rdRedirectDestination.Set("/example")
	got, err := rdRedirectDestination.Get(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, "/example", got)
}

// RedirectDestinationTest_providerGet_manual ports the data provider:
//
//	public static function providerGet(): array {
//	  $data = [];
//
//	  $request = Request::create('/');
//	  $request->query->set('destination', '/example');
//	  // A request with a destination query.
//	  $data[] = [$request, '/example'];
//
//	  // A request without a destination query.
//	  $request = Request::create('/');
//	  $data[] = [$request, '/current-path'];
//
//	  // A request without destination query, but other query attributes.
//	  $request = Request::create('/');
//	  $request->query->set('other', 'value');
//	  $data[] = [$request, '/current-path?other=value'];
//
//	  // A request with a dedicated specified external destination.
//	  $request = Request::create('/');
//	  $request->query->set('destination', 'https://www.drupal.org');
//	  $data[] = [$request, '/'];
//
//	  return $data;
//	}
func RedirectDestinationTest_providerGet_manual() []testkit.Case {
	var data []testkit.Case
	create := func() *routing.Request {
		r, _ := routing.CreateRequest("/", "GET", nil)
		return r
	}

	request := create()
	request.Query.Set("destination", "/example")
	// A request with a destination query.
	data = append(data, testkit.Case{Name: "#0", Args: testkit.Args{request, "/example"}})

	// A request without a destination query.
	request = create()
	data = append(data, testkit.Case{Name: "#1", Args: testkit.Args{request, "/current-path"}})

	// A request without destination query, but other query attributes.
	request = create()
	request.Query.Set("other", "value")
	data = append(data, testkit.Case{Name: "#2", Args: testkit.Args{request, "/current-path?other=value"}})

	// A request with a dedicated specified external destination.
	request = create()
	request.Query.Set("destination", "https://www.drupal.org")
	data = append(data, testkit.Case{Name: "#3", Args: testkit.Args{request, "/"}})

	return data
}

// RedirectDestinationTest's $this->requestStack, $this->urlGenerator and
// $this->redirectDestination.
var (
	rdRequestStack        *routing.RequestStack
	rdURLGenerator        *rdGenerator
	rdRedirectDestination *routing.RedirectDestination
)

// rdGenerator is the mocked UrlGeneratorInterface; generateFromRoute() calls callback.
type rdGenerator struct {
	callback func(route string, parameters, options *phparray.Array) string
}

func (g *rdGenerator) GenerateFromRoute(_ context.Context, name string, parameters, options *phparray.Array) (string, error) {
	if g.callback == nil {
		return "", nil
	}
	return g.callback(name, parameters, options), nil
}

// rdSetupURLGenerator ports:
//
//	protected function setupUrlGenerator(): void {
//	  $this->urlGenerator->expects($this->any())
//	    ->method('generateFromRoute')
//	    ->willReturnCallback(function ($route, $parameters, $options) {
//	      $query_string = '';
//	      if (!empty($options['query'])) {
//	        $query_string = '?' . UrlHelper::buildQuery($options['query']);
//	      }
//
//	      return '/current-path' . $query_string;
//	    });
//	}
func rdSetupURLGenerator() {
	rdURLGenerator.callback = func(route string, parameters, options *phparray.Array) string {
		queryString := ""
		if q, ok := options.Value("query").(*phparray.Array); ok && q.Len() > 0 {
			queryString = "?" + utility.BuildQuery(q, "")
		}
		return "/current-path" + queryString
	}
}

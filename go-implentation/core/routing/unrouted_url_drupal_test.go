// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/UnroutedUrlTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UnroutedUrlTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->urlAssembler = $this->createMock('Drupal\Core\Utility\UnroutedUrlAssemblerInterface');
//	  $this->urlAssembler->expects($this->any())
//	    ->method('assemble')
//	    ->willReturnArgument(0);
//
//	  $this->router = $this->createMock('Drupal\Tests\Core\Routing\TestRouterInterface');
//	  $container = new ContainerBuilder();
//	  $container->set('router.no_access_checks', $this->router);
//	  $container->set('unrouted_url_assembler', $this->urlAssembler);
//	  \Drupal::setContainer($container);
//	}
func UnroutedUrlTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	uu = &unroutedURLFixture{router: &utRouter{}}
	// assemble() returns its first argument.
	uu.urlAssembler = uuAssembler{}
	// adapt: the container becomes the Services in the context.
	uu.ctx = routing.WithServices(context.Background(), &routing.Services{
		Router:               uu.router,
		UnroutedURLAssembler: uu.urlAssembler,
	})
}

// UnroutedUrlTest_testFromUri ports:
//
//	#[DataProvider('providerFromUri')]
//	public function testFromUri(string $uri, bool $is_external): void {
//	  $url = Url::fromUri($uri);
//
//	  $this->assertInstanceOf('Drupal\Core\Url', $url);
//	}
func UnroutedUrlTest_testFromUri(t *testing.T, a testkit.Args) any {
	url, err := routing.FromURI(uu.ctx, a.Str(0), nil)
	assert.NoError(t, err)
	assert.True(t, url != nil, "a Url")
	return nil
}

// UnroutedUrlTest_testFromInvalidUri ports:
//
//	#[DataProvider('providerFromInvalidUri')]
//	public function testFromInvalidUri(string $uri): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  Url::fromUri($uri);
//	}
func UnroutedUrlTest_testFromInvalidUri(t *testing.T, a testkit.Args) {
	_, err := routing.FromURI(uu.ctx, a.Str(0), nil)
	assert.ErrorIs(t, err, routing.ErrInvalidArgument)
}

// UnroutedUrlTest_testCreateFromRequest ports:
//
//	public function testCreateFromRequest(): void {
//	  $request = Request::create('/test-path');
//
//	  $this->router->expects($this->once())
//	    ->method('matchRequest')
//	    ->with($request)
//	    ->will($this->throwException(new ResourceNotFoundException()));
//
//	  $this->expectException(ResourceNotFoundException::class);
//	  Url::createFromRequest($request);
//	}
func UnroutedUrlTest_testCreateFromRequest(t *testing.T) {
	request := mustCreateRequest(t, "/test-path", "GET", nil)

	uu.router.match = func(r *routing.Request) (*phparray.Array, error) {
		if r != request {
			t.Error("matchRequest() is called with another request")
		}
		return nil, routing.ErrNotFound
	}
	uu.router.expect(t, 1)

	_, err := routing.CreateFromRequest(uu.ctx, request)
	assert.ErrorIs(t, err, routing.ErrNotFound)
}

// UnroutedUrlTest_testIsExternal ports:
//
//	#[DataProvider('providerFromUri')]
//	#[Depends('testFromUri')]
//	public function testIsExternal(string $uri, bool $is_external): void {
//	  $url = Url::fromUri($uri);
//	  $this->assertSame($url->isExternal(), $is_external);
//	}
func UnroutedUrlTest_testIsExternal(t *testing.T, a testkit.Args, testFromUri any) {
	url, err := routing.FromURI(uu.ctx, a.Str(0), nil)
	if assert.NoError(t, err) {
		assert.Same(t, url.IsExternal(), a.Bool(1))
	}
}

// UnroutedUrlTest_testToString ports:
//
//	#[DataProvider('providerFromUri')]
//	#[Depends('testFromUri')]
//	public function testToString(string $uri, bool $is_external): void {
//	  $url = Url::fromUri($uri);
//	  $this->assertSame($uri, $url->toString());
//	}
func UnroutedUrlTest_testToString(t *testing.T, a testkit.Args, testFromUri any) {
	url, err := routing.FromURI(uu.ctx, a.Str(0), nil)
	if !assert.NoError(t, err) {
		return
	}
	got, err := url.ToString(uu.ctx)
	assert.NoError(t, err)
	assert.Same(t, a.Str(0), got)
}

// UnroutedUrlTest_testGetRouteName ports:
//
//	#[DataProvider('providerFromUri')]
//	#[Depends('testFromUri')]
//	public function testGetRouteName(string $uri, bool $is_external): void {
//	  $url = Url::fromUri($uri);
//	  $this->expectException(\UnexpectedValueException::class);
//	  $url->getRouteName();
//	}
func UnroutedUrlTest_testGetRouteName(t *testing.T, a testkit.Args, testFromUri any) {
	url, err := routing.FromURI(uu.ctx, a.Str(0), nil)
	if !assert.NoError(t, err) {
		return
	}
	_, err = url.GetRouteName()
	assert.ErrorIs(t, err, routing.ErrUnexpectedValue)
}

// UnroutedUrlTest_testGetRouteParameters ports:
//
//	#[DataProvider('providerFromUri')]
//	#[Depends('testFromUri')]
//	public function testGetRouteParameters(string $uri, bool $is_external): void {
//	  $url = Url::fromUri($uri);
//	  $this->expectException(\UnexpectedValueException::class);
//	  $url->getRouteParameters();
//	}
func UnroutedUrlTest_testGetRouteParameters(t *testing.T, a testkit.Args, testFromUri any) {
	url, err := routing.FromURI(uu.ctx, a.Str(0), nil)
	if !assert.NoError(t, err) {
		return
	}
	_, err = url.GetRouteParameters()
	assert.ErrorIs(t, err, routing.ErrUnexpectedValue)
}

// UnroutedUrlTest_testGetInternalPath ports:
//
//	#[DataProvider('providerFromUri')]
//	#[Depends('testFromUri')]
//	public function testGetInternalPath(string $uri, bool $is_external): void {
//	  $url = Url::fromUri($uri);
//	  $this->expectException(\Exception::class);
//	  $url->getInternalPath();
//	}
func UnroutedUrlTest_testGetInternalPath(t *testing.T, a testkit.Args, testFromUri any) {
	url, err := routing.FromURI(uu.ctx, a.Str(0), nil)
	if !assert.NoError(t, err) {
		return
	}
	_, err = url.InternalPath(uu.ctx)
	assert.Error(t, err)
}

// UnroutedUrlTest_testGetUri ports:
//
//	#[DataProvider('providerFromUri')]
//	#[Depends('testFromUri')]
//	public function testGetUri(string $uri, bool $is_external): void {
//	  $url = Url::fromUri($uri);
//	  $this->assertNotNull($url->getUri());
//	}
func UnroutedUrlTest_testGetUri(t *testing.T, a testkit.Args, testFromUri any) {
	url, err := routing.FromURI(uu.ctx, a.Str(0), nil)
	if !assert.NoError(t, err) {
		return
	}
	uri, err := url.GetURI()
	assert.NoError(t, err)
	assert.True(t, uri != "", "getUri() is not NULL")
}

// UnroutedUrlTest_testGetOptions ports:
//
//	#[DataProvider('providerFromUri')]
//	#[Depends('testFromUri')]
//	public function testGetOptions(string $uri, bool $is_external): void {
//	  $url = Url::fromUri($uri);
//	  $this->assertIsArray($url->getOptions());
//	}
func UnroutedUrlTest_testGetOptions(t *testing.T, a testkit.Args, testFromUri any) {
	url, err := routing.FromURI(uu.ctx, a.Str(0), nil)
	if !assert.NoError(t, err) {
		return
	}
	// assertIsArray(): Options() is a PHP array.
	assert.True(t, url.Options() != nil, "getOptions() is an array")
}

// unroutedURLFixture is UnroutedUrlTest's state.
type unroutedURLFixture struct {
	ctx          context.Context
	urlAssembler uuAssembler
	router       *utRouter
}

var uu *unroutedURLFixture

// uuAssembler is the mocked UnroutedUrlAssemblerInterface: ->willReturnArgument(0).
type uuAssembler struct{}

func (uuAssembler) Assemble(_ context.Context, uri string, _ *phparray.Array) (string, error) {
	return uri, nil
}

func (uuAssembler) AssembleCollect(_ context.Context, uri string, _ *phparray.Array) (*render.GeneratedURL, error) {
	return render.NewGeneratedURL().SetGeneratedURL(uri), nil
}

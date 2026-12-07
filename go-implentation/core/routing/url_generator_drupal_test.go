// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/UrlGeneratorTest.php.
// The bodies are shared with core/render (MetadataBubblingUrlGeneratorTest extends it).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	pathalias "github.com/Rational-Boxes/GoPal/go-implentation/modules/path_alias"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// urlGeneratorFixture is UrlGeneratorTest's (and MetadataBubblingUrlGeneratorTest's) state.
// The generated runner calls setUp and the test without passing state, so setUp stores it in
// ugt.
type urlGeneratorFixture struct {
	t                     *testing.T
	ctx                   context.Context
	provider              *routing.Router
	aliasManager          *ugAliasManager
	requestContext        *routing.RequestContext
	processorManager      routing.OutboundPathProcessor
	routeProcessorManager *ugRouteProcessorManager
	generator             render.URLGenerator
}

var ugt *urlGeneratorFixture

// ugAliasManager is the alias manager stub: getAliasByPath() is aliasManagerCallback().
type ugAliasManager struct{}

// AliasByPath is UrlGeneratorTest::aliasManagerCallback().
func (ugAliasManager) AliasByPath(ctx context.Context, path, langcode string) string {
	switch path {
	case "/test/one":
		return "/hello/world"
	case "/test/two/5":
		return "/goodbye/cruel/world"
	case "/<front>":
		return "/"
	default:
		return path
	}
}

// ugRouteProcessorManager is the RouteProcessorManager mock: it counts processOutbound()
// calls.
type ugRouteProcessorManager struct{ calls int }

func (m *ugRouteProcessorManager) ProcessOutbound(ctx context.Context, routeName string, route *routing.Route, parameters *phparray.Array, bubbleableMetadata *render.BubbleableMetadata) {
	m.calls++
}

// expects is ->expects($this->exactly(n))->method('processOutbound'): PHPUnit counts the calls
// made after the expectation is set.
func (m *ugRouteProcessorManager) expects(t *testing.T, n int) {
	m.calls = 0
	t.Cleanup(func() { assert.Equal(t, n, m.calls, "RouteProcessorManager::processOutbound() calls") })
}

// ugPathProcessor is an OutboundPathProcessorInterface mock.
type ugPathProcessor func(ctx context.Context, path string, options *phparray.Array, request *http.Request, bubbleableMetadata *render.BubbleableMetadata) string

func (f ugPathProcessor) ProcessOutbound(ctx context.Context, path string, options *phparray.Array, request *http.Request, bubbleableMetadata *render.BubbleableMetadata) string {
	return f(ctx, path, options, request, bubbleableMetadata)
}

// ugPathProcessorNeverCalled is a path processor that ->shouldNotBeCalled().
func ugPathProcessorNeverCalled(t *testing.T) routing.OutboundPathProcessor {
	return ugPathProcessor(func(ctx context.Context, path string, options *phparray.Array, request *http.Request, bubbleableMetadata *render.BubbleableMetadata) string {
		t.Errorf("processOutbound(%q) should not be called", path)
		return path
	})
}

// permanentMetadata is (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT), with
// setCacheContexts(contexts) when contexts are given.
func permanentMetadata(contexts ...string) *render.BubbleableMetadata {
	m := render.NewBubbleableMetadata()
	m.SetCacheMaxAge(cache.Permanent)
	if contexts != nil {
		m.SetCacheContexts(contexts)
	}
	return m
}

// UrlGeneratorTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $cache_contexts_manager = $this->getMockBuilder('Drupal\Core\Cache\Context\CacheContextsManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  $cache_contexts_manager->method('assertValidTokens')->willReturn(TRUE);
//	  $container = new ContainerBuilder();
//	  $container->set('cache_contexts_manager', $cache_contexts_manager);
//	  \Drupal::setContainer($container);
//
//	  $routes = new RouteCollection();
//	  $first_route = new Route('/test/one');
//	  $second_route = new Route('/test/two/{Lassie}');
//	  $third_route = new Route('/test/two/');
//	  $fourth_route = new Route('/test/four', [], [], [], '', ['https']);
//	  $none_route = new Route('', [], [], ['_no_path' => TRUE]);
//	  $path_route = new Route('/test-path/{path}/bar', [], ['path' => '.+']);
//	  $tail_route = new Route('/test-tail/{path}', [], ['path' => '.+']);
//
//	  $routes->add('test_1', $first_route);
//	  $routes->add('test_2', $second_route);
//	  $routes->add('test_3', $third_route);
//	  $routes->add('test_4', $fourth_route);
//	  $routes->add('<none>', $none_route);
//	  $routes->add('test_path', $path_route);
//	  $routes->add('test_tail', $tail_route);
//
//	  // Create a route provider stub.
//	  $provider = $this->getMockBuilder('Drupal\Core\Routing\RouteProvider')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//	  // We need to set up return value maps for both the getRouteByName() and the
//	  // getRoutesByNames() method calls on the route provider. The parameters
//	  // are not passed in and default to an empty array.
//	  $route_name_return_map = $routes_names_return_map = [];
//	  $return_map_values = [
//	    [
//	      'route_name' => 'test_1',
//	      'return' => $first_route,
//	    ],
//	    [
//	      'route_name' => 'test_2',
//	      'return' => $second_route,
//	    ],
//	    [
//	      'route_name' => 'test_3',
//	      'return' => $third_route,
//	    ],
//	    [
//	      'route_name' => 'test_4',
//	      'return' => $fourth_route,
//	    ],
//	    [
//	      'route_name' => '<none>',
//	      'return' => $none_route,
//	    ],
//	    [
//	      'route_name' => 'test_path',
//	      'return' => $path_route,
//	    ],
//	    [
//	      'route_name' => 'test_tail',
//	      'return' => $tail_route,
//	    ],
//	  ];
//	  foreach ($return_map_values as $values) {
//	    $route_name_return_map[] = [$values['route_name'], $values['return']];
//	    $routes_names_return_map[] = [[$values['route_name']], $values['return']];
//	  }
//	  $this->provider = $provider;
//	  $this->provider->expects($this->any())
//	    ->method('getRouteByName')
//	    ->willReturnMap($route_name_return_map);
//	  $provider->expects($this->any())
//	    ->method('getRoutesByNames')
//	    ->willReturnMap($routes_names_return_map);
//
//	  // Create an alias manager stub.
//	  $alias_manager = $this->getMockBuilder('Drupal\path_alias\AliasManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $alias_manager->expects($this->any())
//	    ->method('getAliasByPath')
//	    ->willReturnCallback([$this, 'aliasManagerCallback']);
//
//	  $this->aliasManager = $alias_manager;
//
//	  $this->requestStack = new RequestStack();
//	  $request = Request::create('/some/path');
//	  $this->requestStack->push($request);
//
//	  $this->context = new RequestContext();
//	  $this->context->fromRequestStack($this->requestStack);
//
//	  $processor = new AliasPathProcessor($this->aliasManager);
//	  $processor_manager = new PathProcessorManager([], [$processor]);
//	  $this->processorManager = $processor_manager;
//
//	  $this->routeProcessorManager = $this->getMockBuilder('Drupal\Core\RouteProcessor\RouteProcessorManager')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $generator = new UrlGenerator($this->provider, $processor_manager, $this->routeProcessorManager, $this->requestStack, [
//	    'http',
//	    'https',
//	  ]);
//	  $generator->setContext($this->context);
//	  $this->generator = $generator;
//	}
func UrlGeneratorTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: the mocked cache_contexts_manager in the container is dropped: Go's cacheability
	// does not validate contexts. The mocked route provider is a Router holding the routes.
	f := &urlGeneratorFixture{t: t}
	f.provider = routing.NewRouter()
	f.provider.Add(&routing.Route{Name: "test_1", Path: "/test/one"})
	f.provider.Add(&routing.Route{Name: "test_2", Path: "/test/two/{Lassie}"})
	f.provider.Add(&routing.Route{Name: "test_3", Path: "/test/two/"})
	f.provider.Add(&routing.Route{Name: "test_4", Path: "/test/four", Schemes: []string{"https"}})
	f.provider.Add(&routing.Route{Name: "<none>", Path: "", Options: phparray.Of("_no_path", true)})
	f.provider.Add(&routing.Route{Name: "test_path", Path: "/test-path/{path}/bar", Requirements: phparray.Of("path", ".+")})
	f.provider.Add(&routing.Route{Name: "test_tail", Path: "/test-tail/{path}", Requirements: phparray.Of("path", ".+")})

	f.aliasManager = &ugAliasManager{}

	// adapt: the request stack is the request in ctx.
	request := httptest.NewRequest(http.MethodGet, "http://localhost/some/path", nil)
	f.ctx = sdk.NewContext(context.Background(), &sdk.Request{HTTP: request})
	f.requestContext = routing.RequestContextFromRequest(request)

	f.processorManager = &routing.PathProcessorManager{Outbound: []routing.OutboundPathProcessor{pathalias.NewAliasPathProcessor(f.aliasManager)}}
	f.routeProcessorManager = &ugRouteProcessorManager{}

	generator := routing.NewURLGenerator(f.provider, f.processorManager, f.routeProcessorManager)
	generator.SetContext(f.requestContext)
	f.generator = generator
	ugt = f
}

// assertGenerateFromRoute is UrlGeneratorTest::assertGenerateFromRoute().
//
//	protected function assertGenerateFromRoute(string $route_name, array $route_parameters, array $options, string $expected_url, BubbleableMetadata $expected_bubbleable_metadata): void {
//	  // First, test with $collect_cacheability_metadata set to the default value.
//	  $url = $this->generator->generateFromRoute($route_name, $route_parameters, $options);
//	  $this->assertSame($expected_url, $url);
//
//	  // Second, test with it set to TRUE.
//	  $generated_url = $this->generator->generateFromRoute($route_name, $route_parameters, $options, TRUE);
//	  $this->assertSame($expected_url, $generated_url->getGeneratedUrl());
//	  $this->assertEquals($expected_bubbleable_metadata, BubbleableMetadata::createFromObject($generated_url));
//	}
func assertGenerateFromRoute(t *testing.T, routeName string, routeParameters, options *phparray.Array, expectedURL string, expectedBubbleableMetadata *render.BubbleableMetadata) {
	t.Helper()
	url, err := ugt.generator.GenerateFromRoute(ugt.ctx, routeName, routeParameters, options)
	assert.NoError(t, err)
	assert.Same(t, expectedURL, url)

	generatedURL, err := ugt.generator.GenerateFromRouteCollect(ugt.ctx, routeName, routeParameters, options)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, expectedURL, generatedURL.GeneratedURL())
	assertBubbleableMetadata(t, expectedBubbleableMetadata, render.BubbleableMetadataFromObject(generatedURL))
}

// UrlGeneratorTest_testAliasGeneration ports:
//
//	public function testAliasGeneration(): void {
//	  $url = $this->generator->generate('test_1');
//	  $this->assertEquals('/hello/world', $url);
//	  // No cacheability to test; UrlGenerator::generate() doesn't support
//	  // collecting cacheability metadata.
//
//	  $this->routeProcessorManager->expects($this->exactly(3))
//	    ->method('processOutbound')
//	    ->with($this->anything());
//
//	  // Check that the two generate methods return the same result.
//	  $this->assertGenerateFromRoute('test_1', [], [], $url, (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//
//	  $path = $this->generator->getPathFromRoute('test_1');
//	  $this->assertEquals('test/one', $path);
//	}
func UrlGeneratorTest_testAliasGeneration(t *testing.T) {
	url, err := ugt.generator.Generate(ugt.ctx, "test_1", nil, false)
	assert.NoError(t, err)
	assert.Equal(t, "/hello/world", url)
	// No cacheability to test; UrlGenerator::generate() doesn't support
	// collecting cacheability metadata.

	ugt.routeProcessorManager.expects(t, 3)

	// Check that the two generate methods return the same result.
	assertGenerateFromRoute(t, "test_1", phparray.New(), phparray.New(), url, permanentMetadata())

	path, err := ugt.generator.PathFromRoute(ugt.ctx, "test_1", nil)
	assert.NoError(t, err)
	assert.Equal(t, "test/one", path)
}

// UrlGeneratorTest_testAliasGenerationUsingInterfaceConstants ports:
//
//	public function testAliasGenerationUsingInterfaceConstants(): void {
//	  $url = $this->generator->generate('test_1', [], UrlGenerator::ABSOLUTE_PATH);
//	  $this->assertEquals('/hello/world', $url);
//	  // No cacheability to test; UrlGenerator::generate() doesn't support
//	  // collecting cacheability metadata.
//
//	  $this->routeProcessorManager->expects($this->exactly(3))
//	    ->method('processOutbound')
//	    ->with($this->anything());
//
//	  // Check that the two generate methods return the same result.
//	  $this->assertGenerateFromRoute('test_1', [], [], $url, (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//
//	  $path = $this->generator->getPathFromRoute('test_1');
//	  $this->assertEquals('test/one', $path);
//	}
func UrlGeneratorTest_testAliasGenerationUsingInterfaceConstants(t *testing.T) {
	// adapt: UrlGenerator::ABSOLUTE_PATH is absolute = false.
	url, err := ugt.generator.Generate(ugt.ctx, "test_1", nil, false)
	assert.NoError(t, err)
	assert.Equal(t, "/hello/world", url)
	// No cacheability to test; UrlGenerator::generate() doesn't support
	// collecting cacheability metadata.

	ugt.routeProcessorManager.expects(t, 3)

	// Check that the two generate methods return the same result.
	assertGenerateFromRoute(t, "test_1", phparray.New(), phparray.New(), url, permanentMetadata())

	path, err := ugt.generator.PathFromRoute(ugt.ctx, "test_1", nil)
	assert.NoError(t, err)
	assert.Equal(t, "test/one", path)
}

// UrlGeneratorTest_testUrlGenerationWithDisabledPathProcessing ports:
//
//	public function testUrlGenerationWithDisabledPathProcessing(): void {
//	  $path_processor = $this->prophesize(OutboundPathProcessorInterface::class);
//	  $path_processor->processOutbound(Argument::cetera())->shouldNotBeCalled();
//
//	  $generator = new UrlGenerator($this->provider, $path_processor->reveal(), $this->routeProcessorManager, $this->requestStack, [
//	    'http',
//	    'https',
//	  ]);
//	  $generator->setContext($this->context);
//
//	  $url = $this->generator->generateFromRoute('test_1', [], ['path_processing' => FALSE]);
//	  $this->assertEquals('/test/one', $url);
//	}
func UrlGeneratorTest_testUrlGenerationWithDisabledPathProcessing(t *testing.T) {
	pathProcessor := ugPathProcessorNeverCalled(t)

	generator := routing.NewURLGenerator(ugt.provider, pathProcessor, ugt.routeProcessorManager)
	generator.SetContext(ugt.requestContext)
	// The PHP test builds $generator but generates with $this->generator.
	_ = generator

	url, err := ugt.generator.GenerateFromRoute(ugt.ctx, "test_1", phparray.New(), phparray.Of("path_processing", false))
	assert.NoError(t, err)
	assert.Equal(t, "/test/one", url)
}

// UrlGeneratorTest_testUrlGenerationWithDisabledPathProcessingByRoute ports:
//
//	public function testUrlGenerationWithDisabledPathProcessingByRoute(): void {
//	  $path_processor = $this->prophesize(OutboundPathProcessorInterface::class);
//	  $path_processor->processOutbound(Argument::cetera())->shouldNotBeCalled();
//
//	  $provider = $this->prophesize(RouteProviderInterface::class);
//	  $provider->getRouteByName('test_1')->willReturn(new Route('/test/one', [], [], ['default_url_options' => ['path_processing' => FALSE]]));
//
//	  $generator = new UrlGenerator($provider->reveal(), $path_processor->reveal(), $this->routeProcessorManager, $this->requestStack, [
//	    'http',
//	    'https',
//	  ]);
//	  $generator->setContext($this->context);
//
//	  $url = $generator->generateFromRoute('test_1', []);
//	  $this->assertEquals('/test/one', $url);
//	}
func UrlGeneratorTest_testUrlGenerationWithDisabledPathProcessingByRoute(t *testing.T) {
	pathProcessor := ugPathProcessorNeverCalled(t)

	// adapt: the prophesized route provider is a Router holding the route.
	provider := routing.NewRouter()
	provider.Add(&routing.Route{Name: "test_1", Path: "/test/one", Options: phparray.Of("default_url_options", phparray.Of("path_processing", false))})

	generator := routing.NewURLGenerator(provider, pathProcessor, ugt.routeProcessorManager)
	generator.SetContext(ugt.requestContext)

	url, err := generator.GenerateFromRoute(ugt.ctx, "test_1", phparray.New(), nil)
	assert.NoError(t, err)
	assert.Equal(t, "/test/one", url)
}

// UrlGeneratorTest_testUrlGenerationWithDisabledPathProcessingByRouteAndOptedInPathProcessing ports:
//
//	public function testUrlGenerationWithDisabledPathProcessingByRouteAndOptedInPathProcessing(): void {
//	  $path_processor = $this->prophesize(OutboundPathProcessorInterface::class);
//	  $path_processor->processOutbound('/test/one', Argument::cetera())->willReturn('/hello/world')->shouldBeCalled();
//
//	  $provider = $this->prophesize(RouteProviderInterface::class);
//	  $provider->getRouteByName('test_1')->willReturn(new Route('/test/one', [], [], ['default_url_options' => ['path_processing' => FALSE]]));
//
//	  $generator = new UrlGenerator($provider->reveal(), $path_processor->reveal(), $this->routeProcessorManager, $this->requestStack, [
//	    'http',
//	    'https',
//	  ]);
//	  $generator->setContext($this->context);
//
//	  $url = $generator->generateFromRoute('test_1', [], ['path_processing' => TRUE]);
//	  $this->assertEquals('/hello/world', $url);
//	}
func UrlGeneratorTest_testUrlGenerationWithDisabledPathProcessingByRouteAndOptedInPathProcessing(t *testing.T) {
	called := false
	pathProcessor := ugPathProcessor(func(ctx context.Context, path string, options *phparray.Array, request *http.Request, bubbleableMetadata *render.BubbleableMetadata) string {
		if path != "/test/one" {
			t.Errorf("processOutbound(%q): unexpected path", path)
			return path
		}
		called = true
		return "/hello/world"
	})
	t.Cleanup(func() { assert.True(t, called, "processOutbound('/test/one') should be called") })

	// adapt: the prophesized route provider is a Router holding the route.
	provider := routing.NewRouter()
	provider.Add(&routing.Route{Name: "test_1", Path: "/test/one", Options: phparray.Of("default_url_options", phparray.Of("path_processing", false))})

	generator := routing.NewURLGenerator(provider, pathProcessor, ugt.routeProcessorManager)
	generator.SetContext(ugt.requestContext)

	url, err := generator.GenerateFromRoute(ugt.ctx, "test_1", phparray.New(), phparray.Of("path_processing", true))
	assert.NoError(t, err)
	assert.Equal(t, "/hello/world", url)
}

// UrlGeneratorTest_testGetPathFromRouteWithSubdirectory ports:
//
//	public function testGetPathFromRouteWithSubdirectory(): void {
//	  $this->routeProcessorManager->expects($this->once())
//	    ->method('processOutbound');
//
//	  $path = $this->generator->getPathFromRoute('test_1');
//	  $this->assertEquals('test/one', $path);
//	}
func UrlGeneratorTest_testGetPathFromRouteWithSubdirectory(t *testing.T) {
	ugt.routeProcessorManager.expects(t, 1)

	path, err := ugt.generator.PathFromRoute(ugt.ctx, "test_1", nil)
	assert.NoError(t, err)
	assert.Equal(t, "test/one", path)
}

// UrlGeneratorTest_testAliasGenerationWithParameters ports:
//
//	public function testAliasGenerationWithParameters(): void {
//	  $url = $this->generator->generate('test_2', ['Lassie' => '5']);
//	  $this->assertEquals('/goodbye/cruel/world', $url);
//	  // No cacheability to test; UrlGenerator::generate() doesn't support
//	  // collecting cacheability metadata.
//
//	  $this->routeProcessorManager->expects($this->any())
//	    ->method('processOutbound')
//	    ->with($this->anything());
//
//	  $options = ['fragment' => 'top'];
//	  // Extra parameters should appear in the query string.
//	  $this->assertGenerateFromRoute('test_1', ['zoo' => 5], $options, '/hello/world?zoo=5#top', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//
//	  $options = ['query' => ['page' => '1'], 'fragment' => 'bottom'];
//	  $this->assertGenerateFromRoute('test_2', ['Lassie' => 5], $options, '/goodbye/cruel/world?page=1#bottom', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//
//	  // Changing the parameters, the route still matches but there is no alias.
//	  $this->assertGenerateFromRoute('test_2', ['Lassie' => 7], $options, '/test/two/7?page=1#bottom', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//
//	  $path = $this->generator->getPathFromRoute('test_2', ['Lassie' => '5']);
//	  $this->assertEquals('test/two/5', $path);
//
//	  // Specify a query parameter with NULL.
//	  $options = ['query' => ['page' => NULL], 'fragment' => 'bottom'];
//	  $this->assertGenerateFromRoute('test_2', ['Lassie' => 5], $options, '/goodbye/cruel/world?page#bottom', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//	}
func UrlGeneratorTest_testAliasGenerationWithParameters(t *testing.T) {
	url, err := ugt.generator.Generate(ugt.ctx, "test_2", phparray.Of("Lassie", "5"), false)
	assert.NoError(t, err)
	assert.Equal(t, "/goodbye/cruel/world", url)
	// No cacheability to test; UrlGenerator::generate() doesn't support
	// collecting cacheability metadata.

	// expects($this->any()): no count to check.

	options := phparray.Of("fragment", "top")
	// Extra parameters should appear in the query string.
	assertGenerateFromRoute(t, "test_1", phparray.Of("zoo", int64(5)), options, "/hello/world?zoo=5#top", permanentMetadata())

	options = phparray.Of("query", phparray.Of("page", "1"), "fragment", "bottom")
	assertGenerateFromRoute(t, "test_2", phparray.Of("Lassie", int64(5)), options, "/goodbye/cruel/world?page=1#bottom", permanentMetadata())

	// Changing the parameters, the route still matches but there is no alias.
	assertGenerateFromRoute(t, "test_2", phparray.Of("Lassie", int64(7)), options, "/test/two/7?page=1#bottom", permanentMetadata())

	path, err := ugt.generator.PathFromRoute(ugt.ctx, "test_2", phparray.Of("Lassie", "5"))
	assert.NoError(t, err)
	assert.Equal(t, "test/two/5", path)

	// Specify a query parameter with NULL.
	options = phparray.Of("query", phparray.Of("page", nil), "fragment", "bottom")
	assertGenerateFromRoute(t, "test_2", phparray.Of("Lassie", int64(5)), options, "/goodbye/cruel/world?page#bottom", permanentMetadata())
}

// UrlGeneratorTest_testAliasGenerationWithOptions ports:
//
//	#[DataProvider('providerTestAliasGenerationWithOptions')]
//	public function testAliasGenerationWithOptions($route_name, $route_parameters, $options, $expected): void {
//	  $this->assertGenerateFromRoute($route_name, $route_parameters, $options, $expected, (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//	}
func UrlGeneratorTest_testAliasGenerationWithOptions(t *testing.T, a testkit.Args) {
	assertGenerateFromRoute(t, a.Str(0), testkit.ToArray(a.Get(1, nil)), testkit.ToArray(a.Get(2, nil)), a.Str(3), permanentMetadata())
}

// UrlGeneratorTest_testGetPathFromRouteTrailing ports:
//
//	public function testGetPathFromRouteTrailing(): void {
//	  $this->routeProcessorManager->expects($this->once())
//	    ->method('processOutbound');
//
//	  $path = $this->generator->getPathFromRoute('test_3');
//	  $this->assertEquals('test/two', $path);
//	}
func UrlGeneratorTest_testGetPathFromRouteTrailing(t *testing.T) {
	ugt.routeProcessorManager.expects(t, 1)

	path, err := ugt.generator.PathFromRoute(ugt.ctx, "test_3", nil)
	assert.NoError(t, err)
	assert.Equal(t, "test/two", path)
}

// UrlGeneratorTest_testAbsoluteURLGeneration ports:
//
//	public function testAbsoluteURLGeneration(): void {
//	  $url = $this->generator->generate('test_1', [], TRUE);
//	  $this->assertEquals('http://localhost/hello/world', $url);
//	  // No cacheability to test; UrlGenerator::generate() doesn't support
//	  // collecting cacheability metadata.
//
//	  $this->routeProcessorManager->expects($this->exactly(2))
//	    ->method('processOutbound')
//	    ->with($this->anything());
//
//	  $options = ['absolute' => TRUE, 'fragment' => 'top'];
//	  // Extra parameters should appear in the query string.
//	  $this->assertGenerateFromRoute('test_1', ['zoo' => 5], $options, 'http://localhost/hello/world?zoo=5#top', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT)->setCacheContexts(['url.site']));
//	}
func UrlGeneratorTest_testAbsoluteURLGeneration(t *testing.T) {
	url, err := ugt.generator.Generate(ugt.ctx, "test_1", nil, true)
	assert.NoError(t, err)
	assert.Equal(t, "http://localhost/hello/world", url)
	// No cacheability to test; UrlGenerator::generate() doesn't support
	// collecting cacheability metadata.

	ugt.routeProcessorManager.expects(t, 2)

	options := phparray.Of("absolute", true, "fragment", "top")
	// Extra parameters should appear in the query string.
	assertGenerateFromRoute(t, "test_1", phparray.Of("zoo", int64(5)), options, "http://localhost/hello/world?zoo=5#top", permanentMetadata("url.site"))
}

// UrlGeneratorTest_testAbsoluteURLGenerationUsingInterfaceConstants ports:
//
//	public function testAbsoluteURLGenerationUsingInterfaceConstants(): void {
//	  $url = $this->generator->generate('test_1', [], UrlGenerator::ABSOLUTE_URL);
//	  $this->assertEquals('http://localhost/hello/world', $url);
//	  // No cacheability to test; UrlGenerator::generate() doesn't support
//	  // collecting cacheability metadata.
//
//	  $this->routeProcessorManager->expects($this->exactly(2))
//	    ->method('processOutbound')
//	    ->with($this->anything());
//
//	  $options = ['absolute' => TRUE, 'fragment' => 'top'];
//	  // Extra parameters should appear in the query string.
//	  $this->assertGenerateFromRoute('test_1', ['zoo' => 5], $options, 'http://localhost/hello/world?zoo=5#top', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT)->setCacheContexts(['url.site']));
//	}
func UrlGeneratorTest_testAbsoluteURLGenerationUsingInterfaceConstants(t *testing.T) {
	// adapt: UrlGenerator::ABSOLUTE_URL is absolute = true.
	url, err := ugt.generator.Generate(ugt.ctx, "test_1", nil, true)
	assert.NoError(t, err)
	assert.Equal(t, "http://localhost/hello/world", url)
	// No cacheability to test; UrlGenerator::generate() doesn't support
	// collecting cacheability metadata.

	ugt.routeProcessorManager.expects(t, 2)

	options := phparray.Of("absolute", true, "fragment", "top")
	// Extra parameters should appear in the query string.
	assertGenerateFromRoute(t, "test_1", phparray.Of("zoo", int64(5)), options, "http://localhost/hello/world?zoo=5#top", permanentMetadata("url.site"))
}

// UrlGeneratorTest_testBaseURLGeneration ports:
//
//	public function testBaseURLGeneration(): void {
//	  $options = ['base_url' => 'http://www.example.com:8888'];
//	  $this->assertGenerateFromRoute('test_1', [], $options, 'http://www.example.com:8888/hello/world', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//
//	  $options = ['base_url' => 'http://www.example.com:8888', 'https' => TRUE];
//	  $this->assertGenerateFromRoute('test_1', [], $options, 'https://www.example.com:8888/hello/world', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//
//	  $options = ['base_url' => 'https://www.example.com:8888', 'https' => FALSE];
//	  $this->assertGenerateFromRoute('test_1', [], $options, 'http://www.example.com:8888/hello/world', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//
//	  $this->routeProcessorManager->expects($this->exactly(2))
//	    ->method('processOutbound')
//	    ->with($this->anything());
//
//	  $options = ['base_url' => 'http://www.example.com:8888', 'fragment' => 'top'];
//	  // Extra parameters should appear in the query string.
//	  $this->assertGenerateFromRoute('test_1', ['zoo' => 5], $options, 'http://www.example.com:8888/hello/world?zoo=5#top', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//	}
func UrlGeneratorTest_testBaseURLGeneration(t *testing.T) {
	options := phparray.Of("base_url", "http://www.example.com:8888")
	assertGenerateFromRoute(t, "test_1", phparray.New(), options, "http://www.example.com:8888/hello/world", permanentMetadata())

	options = phparray.Of("base_url", "http://www.example.com:8888", "https", true)
	assertGenerateFromRoute(t, "test_1", phparray.New(), options, "https://www.example.com:8888/hello/world", permanentMetadata())

	options = phparray.Of("base_url", "https://www.example.com:8888", "https", false)
	assertGenerateFromRoute(t, "test_1", phparray.New(), options, "http://www.example.com:8888/hello/world", permanentMetadata())

	ugt.routeProcessorManager.expects(t, 2)

	options = phparray.Of("base_url", "http://www.example.com:8888", "fragment", "top")
	// Extra parameters should appear in the query string.
	assertGenerateFromRoute(t, "test_1", phparray.Of("zoo", int64(5)), options, "http://www.example.com:8888/hello/world?zoo=5#top", permanentMetadata())
}

// UrlGeneratorTest_testUrlGenerationWithHttpsRequirement ports:
//
//	public function testUrlGenerationWithHttpsRequirement(): void {
//	  $url = $this->generator->generate('test_4', [], TRUE);
//	  $this->assertEquals('https://localhost/test/four', $url);
//	  // No cacheability to test; UrlGenerator::generate() doesn't support
//	  // collecting cacheability metadata.
//
//	  $this->routeProcessorManager->expects($this->exactly(2))
//	    ->method('processOutbound')
//	    ->with($this->anything());
//
//	  $options = ['absolute' => TRUE, 'https' => TRUE];
//	  $this->assertGenerateFromRoute('test_1', [], $options, 'https://localhost/hello/world', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT)->setCacheContexts(['url.site']));
//	}
func UrlGeneratorTest_testUrlGenerationWithHttpsRequirement(t *testing.T) {
	url, err := ugt.generator.Generate(ugt.ctx, "test_4", nil, true)
	assert.NoError(t, err)
	assert.Equal(t, "https://localhost/test/four", url)
	// No cacheability to test; UrlGenerator::generate() doesn't support
	// collecting cacheability metadata.

	ugt.routeProcessorManager.expects(t, 2)

	options := phparray.Of("absolute", true, "https", true)
	assertGenerateFromRoute(t, "test_1", phparray.New(), options, "https://localhost/hello/world", permanentMetadata("url.site"))
}

// UrlGeneratorTest_testNoPath ports:
//
//	#[DataProvider('providerTestNoPath')]
//	public function testNoPath($options, $expected_url): void {
//	  $url = $this->generator->generateFromRoute('<none>', [], $options);
//	  $this->assertEquals($expected_url, $url);
//	}
func UrlGeneratorTest_testNoPath(t *testing.T, a testkit.Args) {
	url, err := ugt.generator.GenerateFromRoute(ugt.ctx, "<none>", phparray.New(), testkit.ToArray(a.Get(0, nil)))
	assert.NoError(t, err)
	assert.Equal(t, a.Str(1), url)
}

// UrlGeneratorTest_testGenerateWithPathProcessorChangingOptions ports:
//
//	public function testGenerateWithPathProcessorChangingOptions(): void {
//	  $path_processor = $this->createMock(OutboundPathProcessorInterface::CLASS);
//	  $path_processor->expects($this->atLeastOnce())
//	    ->method('processOutbound')
//	    ->willReturnCallback(function ($path, &$options = [], ?Request $request = NULL, ?BubbleableMetadata $bubbleable_metadata = NULL) {
//	      $options['query'] = ['zoo' => 5];
//	      $options['fragment'] = 'foo';
//	      return $path;
//	    });
//
//	  $alias_processor = new AliasPathProcessor($this->aliasManager);
//	  $processor_manager = new PathProcessorManager([], [$alias_processor, $path_processor]);
//
//	  $this->generator = new UrlGenerator($this->provider, $processor_manager, $this->routeProcessorManager, $this->requestStack, [
//	    'http',
//	    'https',
//	  ]);
//	  $this->generator->setContext($this->context);
//
//	  $options = [];
//	  $this->assertGenerateFromRoute('test_2', ['Lassie' => 5], $options, '/goodbye/cruel/world?zoo=5#foo', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//	}
func UrlGeneratorTest_testGenerateWithPathProcessorChangingOptions(t *testing.T) {
	called := false
	pathProcessor := ugPathProcessor(func(ctx context.Context, path string, options *phparray.Array, request *http.Request, bubbleableMetadata *render.BubbleableMetadata) string {
		called = true
		options.Set("query", phparray.Of("zoo", int64(5)))
		options.Set("fragment", "foo")
		return path
	})
	t.Cleanup(func() { assert.True(t, called, "processOutbound() should be called at least once") })

	aliasProcessor := pathalias.NewAliasPathProcessor(ugt.aliasManager)
	processorManager := &routing.PathProcessorManager{Outbound: []routing.OutboundPathProcessor{aliasProcessor, pathProcessor}}

	generator := routing.NewURLGenerator(ugt.provider, processorManager, ugt.routeProcessorManager)
	generator.SetContext(ugt.requestContext)
	ugt.generator = generator

	options := phparray.New()
	assertGenerateFromRoute(t, "test_2", phparray.Of("Lassie", int64(5)), options, "/goodbye/cruel/world?zoo=5#foo", permanentMetadata())
}

// UrlGeneratorTest_testEncodingOfChainedRelativePathSegments ports:
//
//	public function testEncodingOfChainedRelativePathSegments(): void {
//	  $this->assertGenerateFromRoute('test_path', ['path' => '../../..'], [], '/test-path/%2E%2E/%2E%2E/%2E%2E/bar', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//	  $this->assertGenerateFromRoute('test_path', ['path' => '././.'], [], '/test-path/%2E/%2E/%2E/bar', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//	  $this->assertGenerateFromRoute('test_path', ['path' => '../././..'], [], '/test-path/%2E%2E/%2E/%2E/%2E%2E/bar', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//
//	  $this->assertGenerateFromRoute('test_tail', ['path' => '../../..'], [], '/test-tail/%2E%2E/%2E%2E/%2E%2E', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//	  $this->assertGenerateFromRoute('test_tail', ['path' => '././.'], [], '/test-tail/%2E/%2E/%2E', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//	}
func UrlGeneratorTest_testEncodingOfChainedRelativePathSegments(t *testing.T) {
	assertGenerateFromRoute(t, "test_path", phparray.Of("path", "../../.."), phparray.New(), "/test-path/%2E%2E/%2E%2E/%2E%2E/bar", permanentMetadata())
	assertGenerateFromRoute(t, "test_path", phparray.Of("path", "././."), phparray.New(), "/test-path/%2E/%2E/%2E/bar", permanentMetadata())
	assertGenerateFromRoute(t, "test_path", phparray.Of("path", "../././.."), phparray.New(), "/test-path/%2E%2E/%2E/%2E/%2E%2E/bar", permanentMetadata())

	assertGenerateFromRoute(t, "test_tail", phparray.Of("path", "../../.."), phparray.New(), "/test-tail/%2E%2E/%2E%2E/%2E%2E", permanentMetadata())
	assertGenerateFromRoute(t, "test_tail", phparray.Of("path", "././."), phparray.New(), "/test-tail/%2E/%2E/%2E", permanentMetadata())
}

// UrlGeneratorTest_testGenerateWithRouteNameInOptions ports:
//
//	public function testGenerateWithRouteNameInOptions(): void {
//	  $path_processor = $this->createMock(OutboundPathProcessorInterface::class);
//
//	  $path_processor->expects($this->atLeastOnce())
//	    ->method('processOutbound')
//	    ->willReturnCallback(function ($path, &$options = []) {
//	      // Assert that 'route_name' exists in options and is the expected value.
//	      $this->assertArrayHasKey('route_name', $options);
//	      $this->assertEquals('test_1', $options['route_name']);
//
//	      // Assert that 'route_parameters' exists in options and
//	      // is the expected value.
//	      $this->assertArrayHasKey('route_parameters', $options);
//	      $this->assertEquals(['node' => 1], $options['route_parameters']);
//	      return $path;
//	    });
//
//	  $this->processorManager = new PathProcessorManager([], [
//	    $this->processorManager,
//	    $path_processor,
//	  ]);
//
//	  $this->generator = new UrlGenerator($this->provider, $this->processorManager, $this->routeProcessorManager, $this->requestStack);
//	  $this->generator->setContext($this->context);
//
//	  $options = [];
//	  $this->assertGenerateFromRoute('test_1', ['node' => 1], $options, '/hello/world?node=1', (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//	}
func UrlGeneratorTest_testGenerateWithRouteNameInOptions(t *testing.T) {
	called := false
	pathProcessor := ugPathProcessor(func(ctx context.Context, path string, options *phparray.Array, request *http.Request, bubbleableMetadata *render.BubbleableMetadata) string {
		called = true
		// Assert that 'route_name' exists in options and is the expected value.
		assert.True(t, options.Has("route_name"), "options has route_name")
		assert.Equal[any](t, "test_1", options.Value("route_name"))

		// Assert that 'route_parameters' exists in options and
		// is the expected value.
		assert.True(t, options.Has("route_parameters"), "options has route_parameters")
		assert.Equal[any](t, phparray.Of("node", int64(1)), options.Value("route_parameters"))
		return path
	})
	t.Cleanup(func() { assert.True(t, called, "processOutbound() should be called at least once") })

	ugt.processorManager = &routing.PathProcessorManager{Outbound: []routing.OutboundPathProcessor{ugt.processorManager, pathProcessor}}

	generator := routing.NewURLGenerator(ugt.provider, ugt.processorManager, ugt.routeProcessorManager)
	generator.SetContext(ugt.requestContext)
	ugt.generator = generator

	options := phparray.New()
	assertGenerateFromRoute(t, "test_1", phparray.Of("node", int64(1)), options, "/hello/world?node=1", permanentMetadata())
}

// assertBubbleableMetadata is assertEquals() for two BubbleableMetadata objects.
func assertBubbleableMetadata(t *testing.T, want, got *render.BubbleableMetadata) {
	t.Helper()
	assert.Equal(t, want.CacheContexts(), got.CacheContexts(), "cache contexts")
	assert.Equal(t, want.CacheTags(), got.CacheTags(), "cache tags")
	assert.Equal(t, want.CacheMaxAge(), got.CacheMaxAge(), "max-age")
	assert.Equal(t, want.Attachments(), got.Attachments(), "attachments")
}

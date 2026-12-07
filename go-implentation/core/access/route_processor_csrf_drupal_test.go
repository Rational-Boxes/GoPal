// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Access/RouteProcessorCsrfTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// RouteProcessorCsrfTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->csrfToken = $this->getMockBuilder('Drupal\Core\Access\CsrfTokenGenerator')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $this->requestStack = $this->getMockBuilder('Symfony\Component\HttpFoundation\RequestStack')
//	    ->disableOriginalConstructor()
//	    ->getMock();
//
//	  $request = $this->createMock('Symfony\Component\HttpFoundation\Request');
//	  $request->expects($this->any())
//	    ->method('getRequestFormat')
//	    ->willReturn('html');
//
//	  $this->requestStack->expects($this->any())
//	    ->method('getCurrentRequest')
//	    ->willReturn($request);
//
//	  $this->processor = new RouteProcessorCsrf($this->csrfToken, $this->requestStack);
//
//	  // Add a cache_contexts_manager so BubbleableMetadata::addCacheContexts()
//	  // can validate the bubbled 'session' context.
//	  $cache_contexts_manager = $this->createStub(CacheContextsManager::class);
//	  $cache_contexts_manager->method('assertValidTokens')->willReturn(TRUE);
//	  $container = new ContainerBuilder();
//	  $container->set('cache_contexts_manager', $cache_contexts_manager);
//	  \Drupal::setContainer($container);
//	}
func RouteProcessorCsrfTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	rpcCsrfToken = &fakeCSRFTokens{}
	rpcFormats = 0
	// adapt: the request stack and request mocks become RouteProcessorCsrf.RequestFormat.
	rpcProcessor = &access.RouteProcessorCsrf{CsrfToken: rpcCsrfToken, RequestFormat: requestFormat("html")}
	// adapt: no container; BubbleableMetadata::addCacheContexts() does not validate tokens
	// in Gopal.
}

// RouteProcessorCsrfTest_testProcessOutboundNoRequirement ports:
//
//	public function testProcessOutboundNoRequirement(): void {
//	  $this->csrfToken->expects($this->never())
//	    ->method('get');
//
//	  $route = new Route('/test-path');
//	  $parameters = [];
//
//	  $bubbleable_metadata = new BubbleableMetadata();
//	  $this->processor->processOutbound('test', $route, $parameters, $bubbleable_metadata);
//	  // No parameters should be added to the parameters array.
//	  $this->assertEmpty($parameters);
//	  // Cacheability of routes without a _csrf_token route requirement is
//	  // unaffected.
//	  $this->assertEquals((new BubbleableMetadata()), $bubbleable_metadata);
//	}
func RouteProcessorCsrfTest_testProcessOutboundNoRequirement(t *testing.T) {
	route := newRoute("/test-path", nil, nil, nil)
	parameters := phparray.New()

	bubbleableMetadata := render.NewBubbleableMetadata()
	rpcProcessor.ProcessOutbound(context.Background(), "test", route, parameters, bubbleableMetadata)
	// expects($this->never())->method('get').
	assert.Equal(t, 0, len(rpcCsrfToken.gets), "get() calls")
	// No parameters should be added to the parameters array.
	assert.Equal(t, 0, parameters.Len())
	// Cacheability of routes without a _csrf_token route requirement is unaffected.
	assertBubbleableEquals(t, render.NewBubbleableMetadata(), bubbleableMetadata)
}

// RouteProcessorCsrfTest_testProcessOutbound ports:
//
//	public function testProcessOutbound(): void {
//	  $route = new Route('/test-path', [], ['_csrf_token' => 'TRUE']);
//	  $parameters = [];
//
//	  $bubbleable_metadata = new BubbleableMetadata();
//	  $this->processor->processOutbound('test', $route, $parameters, $bubbleable_metadata);
//	  // 'token' should be added to the parameters array.
//	  $this->assertArrayHasKey('token', $parameters);
//	  // Bubbleable metadata of routes with a _csrf_token route requirement is a
//	  // placeholder.
//	  $path = 'test-path';
//	  $placeholder = Crypt::hashBase64($path);
//	  $placeholder_render_array = [
//	    '#lazy_builder' => ['route_processor_csrf:renderPlaceholderCsrfToken', [$path]],
//	  ];
//	  $this->assertSame($parameters['token'], $placeholder);
//	  $this->assertEquals((new BubbleableMetadata())->setAttachments(['placeholders' => [$placeholder => $placeholder_render_array]]), $bubbleable_metadata);
//	}
func RouteProcessorCsrfTest_testProcessOutbound(t *testing.T) {
	route := newRoute("/test-path", nil, phparray.Of("_csrf_token", "TRUE"), nil)
	parameters := phparray.New()

	bubbleableMetadata := render.NewBubbleableMetadata()
	rpcProcessor.ProcessOutbound(context.Background(), "test", route, parameters, bubbleableMetadata)
	// 'token' should be added to the parameters array.
	assert.True(t, parameters.Has("token"))
	// Bubbleable metadata of routes with a _csrf_token route requirement is a placeholder.
	path := "test-path"
	placeholder := utility.HashBase64(path)
	assert.Same(t, placeholder, parameters.Value("token"))
	assertBubbleableEquals(t, placeholderMetadata(path), bubbleableMetadata)
}

// RouteProcessorCsrfTest_testProcessOutboundDynamicOne ports:
//
//	public function testProcessOutboundDynamicOne(): void {
//	  $route = new Route('/test-path/{slug}', [], ['_csrf_token' => 'TRUE']);
//	  $parameters = ['slug' => 100];
//
//	  $bubbleable_metadata = new BubbleableMetadata();
//	  $this->processor->processOutbound('test', $route, $parameters, $bubbleable_metadata);
//	  // Bubbleable metadata of routes with a _csrf_token route requirement is a
//	  // placeholder.
//	  $path = 'test-path/100';
//	  $placeholder = Crypt::hashBase64($path);
//	  $placeholder_render_array = [
//	    '#lazy_builder' => ['route_processor_csrf:renderPlaceholderCsrfToken', [$path]],
//	  ];
//	  $this->assertEquals((new BubbleableMetadata())->setAttachments(['placeholders' => [$placeholder => $placeholder_render_array]]), $bubbleable_metadata);
//	}
func RouteProcessorCsrfTest_testProcessOutboundDynamicOne(t *testing.T) {
	route := newRoute("/test-path/{slug}", nil, phparray.Of("_csrf_token", "TRUE"), nil)
	parameters := phparray.Of("slug", int64(100))

	bubbleableMetadata := render.NewBubbleableMetadata()
	rpcProcessor.ProcessOutbound(context.Background(), "test", route, parameters, bubbleableMetadata)
	// Bubbleable metadata of routes with a _csrf_token route requirement is a placeholder.
	assertBubbleableEquals(t, placeholderMetadata("test-path/100"), bubbleableMetadata)
}

// RouteProcessorCsrfTest_testProcessOutboundDynamicTwo ports:
//
//	public function testProcessOutboundDynamicTwo(): void {
//	  $route = new Route('{slug_1}/test-path/{slug_2}', [], ['_csrf_token' => 'TRUE']);
//	  $parameters = ['slug_1' => 100, 'slug_2' => 'test'];
//
//	  $bubbleable_metadata = new BubbleableMetadata();
//	  $this->processor->processOutbound('test', $route, $parameters, $bubbleable_metadata);
//	  // Bubbleable metadata of routes with a _csrf_token route requirement is a
//	  // placeholder.
//	  $path = '100/test-path/test';
//	  $placeholder = Crypt::hashBase64($path);
//	  $placeholder_render_array = [
//	    '#lazy_builder' => ['route_processor_csrf:renderPlaceholderCsrfToken', [$path]],
//	  ];
//	  $this->assertEquals((new BubbleableMetadata())->setAttachments(['placeholders' => [$placeholder => $placeholder_render_array]]), $bubbleable_metadata);
//	}
func RouteProcessorCsrfTest_testProcessOutboundDynamicTwo(t *testing.T) {
	route := newRoute("{slug_1}/test-path/{slug_2}", nil, phparray.Of("_csrf_token", "TRUE"), nil)
	parameters := phparray.Of("slug_1", int64(100), "slug_2", "test")

	bubbleableMetadata := render.NewBubbleableMetadata()
	rpcProcessor.ProcessOutbound(context.Background(), "test", route, parameters, bubbleableMetadata)
	// Bubbleable metadata of routes with a _csrf_token route requirement is a placeholder.
	assertBubbleableEquals(t, placeholderMetadata("100/test-path/test"), bubbleableMetadata)
}

// RouteProcessorCsrfTest_testProcessOutboundJsonFormat ports:
//
//	public function testProcessOutboundJsonFormat(): void {
//	  // Create a new request mock that returns 'json' format.
//	  $request = $this->createMock('Symfony\Component\HttpFoundation\Request');
//	  $request->expects($this->once())
//	    ->method('getRequestFormat')
//	    ->willReturn('json');
//	  $this->requestStack = $this->createMock('Symfony\Component\HttpFoundation\RequestStack');
//	  $this->requestStack->expects($this->once())
//	    ->method('getCurrentRequest')
//	    ->willReturn($request);
//
//	  // Mock that the CSRF token service should be called once with 'test-path'
//	  // and return a test token.
//	  $this->csrfToken->expects($this->any())
//	    ->method('get')
//	    ->with('test-path')
//	    ->willReturn('real_token_value');
//
//	  $this->processor = new RouteProcessorCsrf($this->csrfToken, $this->requestStack);
//
//	  $route = new Route('/test-path', [], ['_csrf_token' => 'TRUE']);
//	  $parameters = [];
//	  // For JSON requests, the actual CSRF token should be in parameters,
//	  // regardless of whether cache metadata is present.
//	  $this->processor->processOutbound('test', $route, $parameters);
//	  $this->assertEquals('real_token_value', $parameters['token']);
//	  $bubbleable_metadata = new BubbleableMetadata();
//	  $this->processor->processOutbound('test', $route, $parameters, $bubbleable_metadata);
//	  $this->assertEquals('real_token_value', $parameters['token']);
//	  // The session cache context must be bubbled so responses carrying the
//	  // URL aren't cached across users sharing other contexts (e.g. role).
//	  $this->assertEquals(['session'], $bubbleable_metadata->getCacheContexts());
//	}
func RouteProcessorCsrfTest_testProcessOutboundJsonFormat(t *testing.T) {
	// Create a new request mock that returns 'json' format, asked once.
	rpcFormats = 0
	t.Cleanup(func() { assert.Equal(t, 1, rpcFormats, "getRequestFormat() calls") })
	// Mock that the CSRF token service should be called once with 'test-path' and return a
	// test token.
	rpcCsrfToken.get = func(value string) string {
		assert.Equal(t, "test-path", value, "get() argument")
		return "real_token_value"
	}
	rpcProcessor = &access.RouteProcessorCsrf{CsrfToken: rpcCsrfToken, RequestFormat: requestFormat("json")}

	route := newRoute("/test-path", nil, phparray.Of("_csrf_token", "TRUE"), nil)
	parameters := phparray.New()
	// For JSON requests, the actual CSRF token should be in parameters, regardless of whether
	// cache metadata is present.
	rpcProcessor.ProcessOutbound(context.Background(), "test", route, parameters, nil)
	assert.Equal(t, "real_token_value", parameters.Value("token"))

	bubbleableMetadata := render.NewBubbleableMetadata()
	rpcProcessor.ProcessOutbound(context.Background(), "test", route, parameters, bubbleableMetadata)
	assert.Equal(t, "real_token_value", parameters.Value("token"))
	// The session cache context must be bubbled so responses carrying the URL aren't cached
	// across users sharing other contexts (e.g. role).
	assert.Equal(t, []string{"session"}, bubbleableMetadata.CacheContexts())
}

// RouteProcessorCsrfTest's fixtures, set by setUp().
var (
	rpcCsrfToken *fakeCSRFTokens
	rpcFormats   int
	rpcProcessor *access.RouteProcessorCsrf
)

// requestFormat is the request stack mock: getCurrentRequest()->getRequestFormat() returns
// format, counting the calls.

// assertBubbleableEquals is assertEquals() on two BubbleableMetadata objects.

// placeholderMetadata is (new BubbleableMetadata())->setAttachments(['placeholders' =>
// [$placeholder => $placeholder_render_array]]) for path.

func requestFormat(format string) func(context.Context) string {
	return func(context.Context) string {
		rpcFormats++
		return format
	}
}

func assertBubbleableEquals(t *testing.T, want, got *render.BubbleableMetadata) {
	t.Helper()
	assert.Equal(t, want.CacheContexts(), got.CacheContexts(), "cache contexts")
	assert.Equal(t, want.CacheTags(), got.CacheTags(), "cache tags")
	assert.Equal(t, want.CacheMaxAge(), got.CacheMaxAge(), "max-age")
	assert.Equal(t, want.Attachments(), got.Attachments(), "attachments")
}

func placeholderMetadata(path string) *render.BubbleableMetadata {
	placeholder := utility.HashBase64(path)
	placeholderRenderArray := phparray.Of(
		"#lazy_builder", phparray.List("route_processor_csrf:renderPlaceholderCsrfToken", phparray.List(path)),
	)
	return render.NewBubbleableMetadata().SetAttachments(phparray.Of("placeholders", phparray.Of(placeholder, placeholderRenderArray)))
}

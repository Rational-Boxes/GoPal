// Ported from Drupal 11.4.14 the base class UrlGeneratorTest (inherited by core/tests/Drupal/Tests/Core/Render/MetadataBubblingUrlGeneratorTest.php).
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package render_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// UrlGeneratorTest_testAliasGenerationWithOptions ports:
//
//	#[DataProvider('providerTestAliasGenerationWithOptions')]
//	public function testAliasGenerationWithOptions($route_name, $route_parameters, $options, $expected): void {
//	  $this->assertGenerateFromRoute($route_name, $route_parameters, $options, $expected, (new BubbleableMetadata())->setCacheMaxAge(Cache::PERMANENT));
//	}
func UrlGeneratorTest_testAliasGenerationWithOptions(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

// UrlGeneratorTest_testNoPath ports:
//
//	#[DataProvider('providerTestNoPath')]
//	public function testNoPath($options, $expected_url): void {
//	  $url = $this->generator->generateFromRoute('<none>', [], $options);
//	  $this->assertEquals($expected_url, $url);
//	}
func UrlGeneratorTest_testNoPath(t *testing.T, a testkit.Args) {
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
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
	testkit.TODO(t)
}

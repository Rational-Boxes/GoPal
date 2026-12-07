// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/UrlTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UrlTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $map = [];
//	  $map[] = ['view.frontpage.page_1', [], ['query' => []], FALSE, '/node'];
//	  $map[] = ['node_view', ['node' => '1'], ['query' => []], FALSE, '/node/1'];
//	  $map[] = ['node_edit', ['node' => '2'], ['query' => []], FALSE, '/node/2/edit'];
//	  $this->map = $map;
//
//	  $alias_map = [
//	    // Set up one proper alias that can be resolved to a system path.
//	    ['node-alias-test', NULL, FALSE, 'node'],
//	    // Passing in anything else should return the same string.
//	    ['node', NULL, FALSE, 'node'],
//	    ['node/1', NULL, FALSE, 'node/1'],
//	    ['node/2/edit', NULL, FALSE, 'node/2/edit'],
//	    ['non-existent', NULL, FALSE, 'non-existent'],
//	  ];
//
//	  // $this->map has $collect_bubbleable_metadata = FALSE; also generate the
//	  // $collect_bubbleable_metadata = TRUE case for ::generateFromRoute().
//	  $generate_from_route_map = [];
//	  foreach ($this->map as $values) {
//	    $generate_from_route_map[] = $values;
//	    $generate_from_route_map[] = [
//	      $values[0],
//	      $values[1],
//	      $values[2],
//	      TRUE,
//	      (new GeneratedUrl())->setGeneratedUrl($values[4]),
//	    ];
//	  }
//	  $this->urlGenerator = $this->createMock('Drupal\Core\Routing\UrlGeneratorInterface');
//	  $this->urlGenerator->expects($this->any())
//	    ->method('generateFromRoute')
//	    ->willReturnMap($generate_from_route_map);
//
//	  $this->pathAliasManager = $this->createMock('Drupal\path_alias\AliasManagerInterface');
//	  $this->pathAliasManager->expects($this->any())
//	    ->method('getPathByAlias')
//	    ->willReturnMap($alias_map);
//
//	  $this->router = $this->createMock('Drupal\Tests\Core\Routing\TestRouterInterface');
//	  $this->pathValidator = $this->createMock('Drupal\Core\Path\PathValidatorInterface');
//
//	  $this->container = new ContainerBuilder();
//	  $this->container->set('router.no_access_checks', $this->router);
//	  $this->container->set('url_generator', $this->urlGenerator);
//	  $this->container->set('path_alias.manager', $this->pathAliasManager);
//	  $this->container->set('path.validator', $this->pathValidator);
//	  \Drupal::setContainer($this->container);
//	}
func UrlTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	f := &urlTestFixture{t: t}
	f.m = []utMapEntry{
		{"view.frontpage.page_1", phparray.New(), phparray.Of("query", phparray.New()), "/node"},
		{"node_view", phparray.Of("node", "1"), phparray.Of("query", phparray.New()), "/node/1"},
		{"node_edit", phparray.Of("node", "2"), phparray.Of("query", phparray.New()), "/node/2/edit"},
	}

	// adapt: the mocked path_alias.manager is dropped: Url does not use it.

	// $this->map has $collect_bubbleable_metadata = FALSE; the fake answers the TRUE case of
	// ::generateFromRoute() from the same map.
	f.urlGenerator = &utGenerator{t: t, m: f.m}
	f.router = &utRouter{}
	f.pathValidator = &utPathValidator{}

	// adapt: the container becomes the Services in the context.
	f.ctx = routing.WithServices(context.Background(), &routing.Services{
		Router:        f.router,
		URLGenerator:  f.urlGenerator,
		PathValidator: f.pathValidator,
	})
	ut = f
}

// UrlTest_testUrlFromRequest ports:
//
//	public function testUrlFromRequest() {
//	  $this->router->expects($this->exactly(3))
//	    ->method('matchRequest')
//	    ->willReturnCallback(function (Request $request) {
//	      [$route_name, $vars] = match($request->getPathInfo()) {
//	        '/node' => ['view.frontpage.page_1', []],
//	        '/node/1' => ['node_view', ['node' => '1']],
//	        '/node/2/edit' => ['node_edit', ['node' => '2']],
//	      };
//	      return [
//	        RouteObjectInterface::ROUTE_NAME => $route_name,
//	        '_raw_variables' => new InputBag($vars),
//	      ];
//	    });
//
//	  $urls = [];
//	  foreach ($this->map as $index => $values) {
//	    $path = array_pop($values);
//	    $url = Url::createFromRequest(Request::create("$path"));
//	    $expected = Url::fromRoute($values[0], $values[1], $values[2]);
//	    $this->assertEquals($expected, $url);
//	    $urls[$index] = $url;
//	  }
//	  return $urls;
//	}
func UrlTest_testUrlFromRequest(t *testing.T) any {
	ut.router.match = func(request *routing.Request) (*phparray.Array, error) {
		var routeName string
		var vars *phparray.Array
		switch request.GetPathInfo() {
		case "/node":
			routeName, vars = "view.frontpage.page_1", phparray.New()
		case "/node/1":
			routeName, vars = "node_view", phparray.Of("node", "1")
		case "/node/2/edit":
			routeName, vars = "node_edit", phparray.Of("node", "2")
		}
		return phparray.Of(routing.RouteNameAttribute, routeName, "_raw_variables", vars), nil
	}
	ut.router.expect(t, 3)

	var urls []*routing.URL
	for _, values := range ut.m {
		url, err := routing.CreateFromRequest(ut.ctx, mustCreateRequest(t, values.path, "GET", nil))
		if !assert.NoError(t, err) {
			return nil
		}
		expected := routing.FromRoute(values.route, values.params.Copy(), values.options.Copy())
		assertURLEquals(t, expected, url)
		urls = append(urls, url)
	}
	return urls
}

// UrlTest_testUrlFromRequestWithQueryParameters ports:
//
//	#[DataProvider('providerUrlFromRequestWithQueryParameters')]
//	public function testUrlFromRequestWithQueryParameters(array $queryParameters): void {
//	  $this->router->expects($this->once())
//	    ->method('matchRequest')
//	    ->willReturn([
//	      RouteObjectInterface::ROUTE_NAME => 'view.frontpage.page_1',
//	      '_raw_variables' => new InputBag([]),
//	    ]);
//	  $request = Request::create('/node', 'GET', $queryParameters);
//	  $url = Url::createFromRequest($request);
//	  $this->assertSame($queryParameters, $url->getOption('query'));
//	}
func UrlTest_testUrlFromRequestWithQueryParameters(t *testing.T, a testkit.Args) {
	queryParameters := testkit.ToArray(a.Get(0, nil))
	ut.router.match = func(*routing.Request) (*phparray.Array, error) {
		return phparray.Of(routing.RouteNameAttribute, "view.frontpage.page_1", "_raw_variables", phparray.New()), nil
	}
	ut.router.expect(t, 1)
	request := mustCreateRequest(t, "/node", "GET", queryParameters)
	url, err := routing.CreateFromRequest(ut.ctx, request)
	if assert.NoError(t, err) {
		assert.Same(t, queryParameters, url.Option("query"))
	}
}

// UrlTest_testFromRouteFront ports:
//
//	public function testFromRouteFront(): void {
//	  $url = Url::fromRoute('<front>');
//	  $this->assertSame('<front>', $url->getRouteName());
//	}
func UrlTest_testFromRouteFront(t *testing.T) {
	url := routing.FromRoute("<front>", nil, nil)
	assert.Same(t, "<front>", url.RouteName())
}

// UrlTest_testFromUserInput ports:
//
//	#[DataProvider('providerFromValidInternalUri')]
//	public function testFromUserInput($path): void {
//	  $url = Url::fromUserInput($path);
//	  $uri = $url->getUri();
//
//	  $this->assertInstanceOf('Drupal\Core\Url', $url);
//	  $this->assertFalse($url->isRouted());
//	  $this->assertStringStartsWith('base:', $uri);
//
//	  $parts = UrlHelper::parse($path);
//	  $options = $url->getOptions();
//
//	  if (!empty($parts['fragment'])) {
//	    $this->assertSame($parts['fragment'], $options['fragment']);
//	  }
//	  else {
//	    $this->assertArrayNotHasKey('fragment', $options);
//	  }
//
//	  if (!empty($parts['query'])) {
//	    $this->assertEquals($parts['query'], $options['query']);
//	  }
//	  else {
//	    $this->assertArrayNotHasKey('query', $options);
//	  }
//	}
func UrlTest_testFromUserInput(t *testing.T, a testkit.Args) {
	path := a.Str(0)
	url, err := routing.FromUserInput(ut.ctx, path, nil)
	if !assert.NoError(t, err) {
		return
	}
	uri, err := url.GetURI()
	assert.NoError(t, err)

	assert.False(t, url.IsRouted())
	assert.True(t, strings.HasPrefix(uri, "base:"), uri)

	parts := utility.ParseURL(path)
	options := url.Options()

	if parts.Fragment != "" && parts.Fragment != "0" {
		assert.Same(t, parts.Fragment, options.Value("fragment"))
	} else {
		assert.False(t, options.Has("fragment"))
	}

	if parts.Query.Len() > 0 {
		assert.Equal(t, parts.Query.String(), testkit.ToArray(options.Value("query")).String())
	} else {
		assert.False(t, options.Has("query"))
	}
}

// UrlTest_testFromInvalidUserInput ports:
//
//	#[DataProvider('providerFromInvalidInternalUri')]
//	public function testFromInvalidUserInput($path): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  Url::fromUserInput($path);
//	}
func UrlTest_testFromInvalidUserInput(t *testing.T, a testkit.Args) {
	_, err := routing.FromUserInput(ut.ctx, a.Str(0), nil)
	assert.ErrorIs(t, err, routing.ErrInvalidArgument)
}

// UrlTest_testFromRoutedPathWithInvalidRoute ports:
//
//	public function testFromRoutedPathWithInvalidRoute(): void {
//	  $this->pathValidator->expects($this->once())
//	    ->method('getUrlIfValidWithoutAccessCheck')
//	    ->with('invalid-path')
//	    ->willReturn(FALSE);
//	  $url = Url::fromUri('internal:/invalid-path');
//	  $this->assertFalse($url->isRouted());
//	  $this->assertSame('base:invalid-path', $url->getUri());
//	}
func UrlTest_testFromRoutedPathWithInvalidRoute(t *testing.T) {
	ut.pathValidator.expect(t, "invalid-path", nil)
	url, err := routing.FromURI(ut.ctx, "internal:/invalid-path", nil)
	if !assert.NoError(t, err) {
		return
	}
	assert.False(t, url.IsRouted())
	uri, _ := url.GetURI()
	assert.Same(t, "base:invalid-path", uri)
}

// UrlTest_testFromRoutedPathWithValidRoute ports:
//
//	public function testFromRoutedPathWithValidRoute(): void {
//	  $url = Url::fromRoute('test_route');
//	  $this->pathValidator->expects($this->once())
//	    ->method('getUrlIfValidWithoutAccessCheck')
//	    ->with('valid-path')
//	    ->willReturn($url);
//	  $result_url = Url::fromUri('internal:/valid-path');
//	  $this->assertSame($url, $result_url);
//	}
func UrlTest_testFromRoutedPathWithValidRoute(t *testing.T) {
	url := routing.FromRoute("test_route", nil, nil)
	ut.pathValidator.expect(t, "valid-path", url)
	resultURL, err := routing.FromURI(ut.ctx, "internal:/valid-path", nil)
	assert.NoError(t, err)
	assert.True(t, url == resultURL, "the path validator's Url is returned")
}

// UrlTest_testCreateFromRequest ports:
//
//	public function testCreateFromRequest(): void {
//	  $attributes = [
//	    '_raw_variables' => new InputBag([
//	      'color' => 'chartreuse',
//	    ]),
//	    RouteObjectInterface::ROUTE_NAME => 'the_route_name',
//	  ];
//	  $request = new Request([], [], $attributes);
//
//	  $this->router->expects($this->once())
//	    ->method('matchRequest')
//	    ->with($request)
//	    ->willReturn($attributes);
//
//	  $url = Url::createFromRequest($request);
//	  $expected = new Url('the_route_name', ['color' => 'chartreuse'], ['query' => []]);
//	  $this->assertEquals($expected, $url);
//	}
func UrlTest_testCreateFromRequest(t *testing.T) {
	attributes := phparray.Of(
		"_raw_variables", phparray.Of("color", "chartreuse"),
		routing.RouteNameAttribute, "the_route_name",
	)
	request := routing.NewRequest()
	request.Attributes = attributes.Copy()

	ut.router.match = func(r *routing.Request) (*phparray.Array, error) {
		if r != request {
			t.Error("matchRequest() is called with another request")
		}
		return attributes, nil
	}
	ut.router.expect(t, 1)

	url, err := routing.CreateFromRequest(ut.ctx, request)
	if assert.NoError(t, err) {
		expected := routing.NewURL("the_route_name", phparray.Of("color", "chartreuse"), phparray.Of("query", phparray.New()))
		assertURLEquals(t, expected, url)
	}
}

// UrlTest_testUrlFromRequestInvalid ports:
//
//	public function testUrlFromRequestInvalid(): void {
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
func UrlTest_testUrlFromRequestInvalid(t *testing.T) {
	request := mustCreateRequest(t, "/test-path", "GET", nil)

	ut.router.match = func(r *routing.Request) (*phparray.Array, error) {
		if r != request {
			t.Error("matchRequest() is called with another request")
		}
		return nil, routing.ErrNotFound
	}
	ut.router.expect(t, 1)

	_, err := routing.CreateFromRequest(ut.ctx, request)
	assert.ErrorIs(t, err, routing.ErrNotFound)
}

// UrlTest_testIsExternal ports:
//
//	#[Depends('testUrlFromRequest')]
//	public function testIsExternal($urls): void {
//	  foreach ($urls as $url) {
//	    $this->assertFalse($url->isExternal());
//	  }
//	}
func UrlTest_testIsExternal(t *testing.T, testUrlFromRequest any) {
	for _, url := range testUrlFromRequest.([]*routing.URL) {
		assert.False(t, url.IsExternal())
	}
}

// UrlTest_testGetUriForInternalUrl ports:
//
//	#[Depends('testUrlFromRequest')]
//	public function testGetUriForInternalUrl($urls): void {
//	  $this->expectException(\UnexpectedValueException::class);
//	  foreach ($urls as $url) {
//	    $url->getUri();
//	  }
//	}
func UrlTest_testGetUriForInternalUrl(t *testing.T, testUrlFromRequest any) {
	// PHP's expectException() ends the test at the first exception.
	for _, url := range testUrlFromRequest.([]*routing.URL) {
		_, err := url.GetURI()
		assert.ErrorIs(t, err, routing.ErrUnexpectedValue)
		break
	}
}

// UrlTest_testGetUriForExternalUrl ports:
//
//	public function testGetUriForExternalUrl(): void {
//	  $url = Url::fromUri('http://example.com/test');
//	  $this->assertEquals('http://example.com/test', $url->getUri());
//	}
func UrlTest_testGetUriForExternalUrl(t *testing.T) {
	url, err := routing.FromURI(ut.ctx, "http://example.com/test", nil)
	if assert.NoError(t, err) {
		uri, _ := url.GetURI()
		assert.Equal(t, "http://example.com/test", uri)
	}
}

// UrlTest_testGetUriForProtocolRelativeUrl ports:
//
//	public function testGetUriForProtocolRelativeUrl(): void {
//	  $url = Url::fromUri('//example.com/test');
//	  $this->assertEquals('//example.com/test', $url->getUri());
//	  $this->assertTrue($url->isExternal());
//	}
func UrlTest_testGetUriForProtocolRelativeUrl(t *testing.T) {
	url, err := routing.FromURI(ut.ctx, "//example.com/test", nil)
	if assert.NoError(t, err) {
		uri, _ := url.GetURI()
		assert.Equal(t, "//example.com/test", uri)
		assert.True(t, url.IsExternal())
	}
}

// UrlTest_testGetInternalPath ports:
//
//	#[Depends('testUrlFromRequest')]
//	public function testGetInternalPath($urls): void {
//	  $map = [];
//	  $map[] = ['view.frontpage.page_1', [], '/node'];
//	  $map[] = ['node_view', ['node' => '1'], '/node/1'];
//	  $map[] = ['node_edit', ['node' => '2'], '/node/2/edit'];
//
//	  foreach ($urls as $url) {
//	    // Clone the URL so that there is no leak of internal state into the
//	    // other ones.
//	    $url = clone $url;
//	    $url_generator = $this->createMock('Drupal\Core\Routing\UrlGeneratorInterface');
//	    $url_generator->expects($this->once())
//	      ->method('getPathFromRoute')
//	      ->willReturnMap($map);
//	    $url->setUrlGenerator($url_generator);
//
//	    $url->getInternalPath();
//	    $url->getInternalPath();
//	  }
//	}
func UrlTest_testGetInternalPath(t *testing.T, testUrlFromRequest any) {
	m := []utMapEntry{
		{route: "view.frontpage.page_1", params: phparray.New(), path: "/node"},
		{route: "node_view", params: phparray.Of("node", "1"), path: "/node/1"},
		{route: "node_edit", params: phparray.Of("node", "2"), path: "/node/2/edit"},
	}

	for _, url := range testUrlFromRequest.([]*routing.URL) {
		// Clone the URL so that there is no leak of internal state into the other ones.
		url = url.Clone()
		urlGenerator := &utGenerator{t: t, m: m}
		url.SetURLGenerator(urlGenerator)

		_, err := url.InternalPath(ut.ctx)
		assert.NoError(t, err)
		_, err = url.InternalPath(ut.ctx)
		assert.NoError(t, err)
		// expects($this->once())->method('getPathFromRoute').
		assert.Equal(t, 1, urlGenerator.pathCalls)
	}
}

// UrlTest_testToString ports:
//
//	#[Depends('testUrlFromRequest')]
//	public function testToString($urls): void {
//	  foreach ($urls as $index => $url) {
//	    $path = array_pop($this->map[$index]);
//	    $this->assertSame($path, $url->toString());
//	    $generated_url = $url->toString(TRUE);
//	    $this->assertSame($path, $generated_url->getGeneratedUrl());
//	    $this->assertInstanceOf('\Drupal\Core\Render\BubbleableMetadata', $generated_url);
//	  }
//	}
func UrlTest_testToString(t *testing.T, testUrlFromRequest any) {
	for index, url := range testUrlFromRequest.([]*routing.URL) {
		path := ut.m[index].path
		got, err := url.ToString(ut.ctx)
		assert.NoError(t, err)
		assert.Same(t, path, got)
		generatedURL, err := url.ToGeneratedURL(ut.ctx)
		if assert.NoError(t, err) {
			assert.Same(t, path, generatedURL.GeneratedURL())
			assert.True(t, generatedURL.BubbleableMetadata != nil, "the generated URL is a BubbleableMetadata")
		}
	}
}

// UrlTest_testGetRouteName ports:
//
//	#[Depends('testUrlFromRequest')]
//	public function testGetRouteName($urls): void {
//	  foreach ($urls as $index => $url) {
//	    $this->assertSame($this->map[$index][0], $url->getRouteName());
//	  }
//	}
func UrlTest_testGetRouteName(t *testing.T, testUrlFromRequest any) {
	for index, url := range testUrlFromRequest.([]*routing.URL) {
		name, err := url.GetRouteName()
		assert.NoError(t, err)
		assert.Same(t, ut.m[index].route, name)
	}
}

// UrlTest_testGetRouteNameWithExternalUrl ports:
//
//	public function testGetRouteNameWithExternalUrl(): void {
//	  $url = Url::fromUri('http://example.com');
//	  $this->expectException(\UnexpectedValueException::class);
//	  $url->getRouteName();
//	}
func UrlTest_testGetRouteNameWithExternalUrl(t *testing.T) {
	url, _ := routing.FromURI(ut.ctx, "http://example.com", nil)
	_, err := url.GetRouteName()
	assert.ErrorIs(t, err, routing.ErrUnexpectedValue)
}

// UrlTest_testGetRouteParameters ports:
//
//	#[Depends('testUrlFromRequest')]
//	public function testGetRouteParameters($urls): void {
//	  foreach ($urls as $index => $url) {
//	    $this->assertSame($this->map[$index][1], $url->getRouteParameters());
//	  }
//	}
func UrlTest_testGetRouteParameters(t *testing.T, testUrlFromRequest any) {
	for index, url := range testUrlFromRequest.([]*routing.URL) {
		params, err := url.GetRouteParameters()
		assert.NoError(t, err)
		assert.Same(t, ut.m[index].params, params)
	}
}

// UrlTest_testGetRouteParametersWithExternalUrl ports:
//
//	public function testGetRouteParametersWithExternalUrl(): void {
//	  $url = Url::fromUri('http://example.com');
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->expectExceptionMessage('http://example.com has no corresponding route.');
//	  $url->getRouteParameters();
//	}
func UrlTest_testGetRouteParametersWithExternalUrl(t *testing.T) {
	url, _ := routing.FromURI(ut.ctx, "http://example.com", nil)
	_, err := url.GetRouteParameters()
	assert.ErrorIs(t, err, routing.ErrUnexpectedValue)
	assert.ErrorContains(t, err, "http://example.com has no corresponding route.")
}

// UrlTest_testSetRouteParametersWithUnroutedUrl ports:
//
//	public function testSetRouteParametersWithUnroutedUrl(): void {
//	  $url = Url::fromUri('https://example.com');
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->expectExceptionMessage('https://example.com has no corresponding route.');
//	  $url->setRouteParameters(['foo' => 'bar']);
//	}
func UrlTest_testSetRouteParametersWithUnroutedUrl(t *testing.T) {
	url, _ := routing.FromURI(ut.ctx, "https://example.com", nil)
	err := url.SetRouteParameters(phparray.Of("foo", "bar"))
	assert.ErrorIs(t, err, routing.ErrUnexpectedValue)
	assert.ErrorContains(t, err, "https://example.com has no corresponding route.")
}

// UrlTest_testSetRouteParameterWithUnroutedUrl ports:
//
//	public function testSetRouteParameterWithUnroutedUrl(): void {
//	  $url = Url::fromUri('https://example.com');
//	  $this->expectException(\UnexpectedValueException::class);
//	  $this->expectExceptionMessage('https://example.com has no corresponding route.');
//	  $url->setRouteParameter('foo', 'bar');
//	}
func UrlTest_testSetRouteParameterWithUnroutedUrl(t *testing.T) {
	url, _ := routing.FromURI(ut.ctx, "https://example.com", nil)
	err := url.SetRouteParameter("foo", "bar")
	assert.ErrorIs(t, err, routing.ErrUnexpectedValue)
	assert.ErrorContains(t, err, "https://example.com has no corresponding route.")
}

// UrlTest_testGetOptions ports:
//
//	#[Depends('testUrlFromRequest')]
//	public function testGetOptions($urls): void {
//	  foreach ($urls as $index => $url) {
//	    $this->assertSame($this->map[$index][2], $url->getOptions());
//	  }
//	}
func UrlTest_testGetOptions(t *testing.T, testUrlFromRequest any) {
	for index, url := range testUrlFromRequest.([]*routing.URL) {
		assert.Same(t, ut.m[index].options, url.Options())
	}
}

// UrlTest_testSetOptions ports:
//
//	public function testSetOptions(): void {
//	  $url = Url::fromRoute('test_route', []);
//	  $this->assertEquals([], $url->getOptions());
//	  $url->setOptions(['foo' => 'bar']);
//	  $this->assertEquals(['foo' => 'bar'], $url->getOptions());
//	  $url->setOptions([]);
//	  $this->assertEquals([], $url->getOptions());
//	}
func UrlTest_testSetOptions(t *testing.T) {
	url := routing.FromRoute("test_route", phparray.New(), nil)
	assert.True(t, phparray.New().Equal(url.Options()))
	url.SetOptions(phparray.Of("foo", "bar"))
	assert.True(t, phparray.Of("foo", "bar").Equal(url.Options()))
	url.SetOptions(phparray.New())
	assert.True(t, phparray.New().Equal(url.Options()))
}

// UrlTest_testMergeOptions ports:
//
//	public function testMergeOptions(): void {
//	  $url = Url::fromRoute('test_route', [], ['foo' => 'bar', 'bar' => ['key' => 'value']]);
//	  $url->mergeOptions(['bar' => ['key' => 'value1', 'key2' => 'value2']]);
//	  $this->assertEquals(['foo' => 'bar', 'bar' => ['key' => 'value1', 'key2' => 'value2']], $url->getOptions());
//	}
func UrlTest_testMergeOptions(t *testing.T) {
	url := routing.FromRoute("test_route", phparray.New(), phparray.Of("foo", "bar", "bar", phparray.Of("key", "value")))
	url.MergeOptions(phparray.Of("bar", phparray.Of("key", "value1", "key2", "value2")))
	assert.True(t, phparray.Of("foo", "bar", "bar", phparray.Of("key", "value1", "key2", "value2")).Equal(url.Options()))
}

// UrlTest_testAccessRouted ports:
//
//	#[DataProvider('accessProvider')]
//	public function testAccessRouted($access): void {
//	  $account = $this->createMock('Drupal\Core\Session\AccountInterface');
//	  $url = new TestUrl('entity.node.canonical', ['node' => 3]);
//	  $url->setAccessManager($this->getMockAccessManager($access, $account));
//	  $this->assertEquals($access, $url->access($account));
//	}
func UrlTest_testAccessRouted(t *testing.T, a testkit.Args) {
	access := a.Bool(0)
	// adapt: the mocked AccountInterface is nil; the access manager only passes it on.
	var account sdk.Account
	url := routing.NewURL("entity.node.canonical", phparray.Of("node", int64(3)), nil)
	url.SetAccessManager(utMockAccessManager(t, access, account))
	got, err := url.Access(ut.ctx, account)
	assert.NoError(t, err)
	assert.Equal(t, access, got)
}

// UrlTest_testAccessUnrouted ports:
//
//	public function testAccessUnrouted(): void {
//	  $account = $this->createMock('Drupal\Core\Session\AccountInterface');
//	  $url = TestUrl::fromUri('base:kittens');
//	  $access_manager = $this->createMock('Drupal\Core\Access\AccessManagerInterface');
//	  $access_manager->expects($this->never())
//	    ->method('checkNamedRoute');
//	  $url->setAccessManager($access_manager);
//	  $this->assertTrue($url->access($account));
//	}
func UrlTest_testAccessUnrouted(t *testing.T) {
	var account sdk.Account
	url, _ := routing.FromURI(ut.ctx, "base:kittens", nil)
	accessManager := &utAccessManager{}
	t.Cleanup(func() { assert.Equal(t, 0, accessManager.calls, "checkNamedRoute() is never called") })
	url.SetAccessManager(accessManager)
	got, err := url.Access(ut.ctx, account)
	assert.NoError(t, err)
	assert.True(t, got)
}

// UrlTest_testFromRouteMatch ports:
//
//	public function testFromRouteMatch(): void {
//	  $route = new Route('/test-route/{foo}');
//	  $route_match = new RouteMatch('test_route', $route, ['foo' => (object) [1]], ['foo' => 1]);
//	  $url = Url::fromRouteMatch($route_match);
//	  $this->assertSame('test_route', $url->getRouteName());
//	  $this->assertEquals(['foo' => '1'], $url->getRouteParameters());
//	}
func UrlTest_testFromRouteMatch(t *testing.T) {
	route := routing.NewRoute("/test-route/{foo}")
	routeMatch := routing.NewRouteMatch("test_route", route, phparray.Of("foo", &struct{ v int }{1}), phparray.Of("foo", int64(1)))
	url, err := routing.FromRouteMatch(routeMatch)
	if assert.NoError(t, err) {
		assert.Same(t, "test_route", url.RouteName())
		assert.True(t, phparray.Of("foo", "1").Equal(url.RouteParameters()))
	}
}

// UrlTest_testEntityUris ports:
//
//	#[DataProvider('providerTestEntityUris')]
//	public function testEntityUris($uri, $options, $route_name, $route_parameters, $query, $fragment): void {
//	  $url = Url::fromUri($uri, $options);
//	  $this->assertSame($route_name, $url->getRouteName());
//	  $this->assertEquals($route_parameters, $url->getRouteParameters());
//	  $this->assertEquals($url->getOption('query'), $query);
//	  $this->assertSame($url->getOption('fragment'), $fragment);
//	}
func UrlTest_testEntityUris(t *testing.T, a testkit.Args) {
	uri, options, routeName := a.Str(0), testkit.ToArray(a.Get(1, nil)), a.Str(2)
	url, err := routing.FromURI(ut.ctx, uri, options)
	if !assert.NoError(t, err) {
		return
	}
	assert.Same(t, routeName, url.RouteName())
	assert.True(t, testkit.ToArray(a.Get(3, nil)).Equal(url.RouteParameters()))
	if a.IsNull(4) {
		assert.Nil(t, url.Option("query"))
	} else {
		assert.True(t, testkit.ToArray(a.Get(4, nil)).Equal(url.Option("query")))
	}
	assert.Same(t, url.Option("fragment"), a.Get(5, nil))
}

// UrlTest_testInvalidEntityUriParameter ports:
//
//	public function testInvalidEntityUriParameter(): void {
//	  // Make the mocked URL generator behave like the actual one.
//	  $this->urlGenerator->expects($this->once())
//	    ->method('generateFromRoute')
//	    ->with('entity.test_entity.canonical', ['test_entity' => '1/blah'])
//	    ->willThrowException(new InvalidParameterException('Parameter "test_entity" for route "/test_entity/{test_entity}" must match "[^/]++" ("1/blah" given) to generate a corresponding URL..'));
//
//	  $this->expectException(InvalidParameterException::class);
//	  Url::fromUri('entity:test_entity/1/blah')->toString();
//	}
func UrlTest_testInvalidEntityUriParameter(t *testing.T) {
	// Make the mocked URL generator behave like the actual one.
	ut.urlGenerator.throw = func(name string, parameters *phparray.Array) error {
		if name == "entity.test_entity.canonical" && phparray.Of("test_entity", "1/blah").Equal(parameters) {
			return fmt.Errorf(`%w: Parameter "test_entity" for route "/test_entity/{test_entity}" must match "[^/]++" ("1/blah" given) to generate a corresponding URL..`, routing.ErrInvalidParameter)
		}
		return nil
	}

	url, err := routing.FromURI(ut.ctx, "entity:test_entity/1/blah", nil)
	if assert.NoError(t, err) {
		_, err = url.ToString(ut.ctx)
		assert.ErrorIs(t, err, routing.ErrInvalidParameter)
	}
}

// UrlTest_testToUriStringForEntity ports:
//
//	#[DataProvider('providerTestToUriStringForEntity')]
//	public function testToUriStringForEntity($uri, $options, $uri_string): void {
//	  $url = Url::fromUri($uri, $options);
//	  $this->assertSame($url->toUriString(), $uri_string);
//	}
func UrlTest_testToUriStringForEntity(t *testing.T, a testkit.Args) {
	url, err := routing.FromURI(ut.ctx, a.Str(0), testkit.ToArray(a.Get(1, nil)))
	if assert.NoError(t, err) {
		assert.Same(t, url.ToURIString(), a.Str(2))
	}
}

// UrlTest_testToUriStringForInternal ports:
//
//	#[DataProvider('providerTestToUriStringForInternal')]
//	public function testToUriStringForInternal($uri, $options, $uri_string): void {
//	  $url = Url::fromRoute('entity.test_entity.canonical', ['test_entity' => '1']);
//	  $this->pathValidator->expects($this->any())
//	    ->method('getUrlIfValidWithoutAccessCheck')
//	    ->willReturnMap([
//	      ['test-entity/1', $url],
//	      ['<front>', Url::fromRoute('<front>')],
//	      ['<none>', Url::fromRoute('<none>')],
//	    ]);
//	  $url = Url::fromUri($uri, $options);
//	  $this->assertSame($url->toUriString(), $uri_string);
//	}
func UrlTest_testToUriStringForInternal(t *testing.T, a testkit.Args) {
	url := routing.FromRoute("entity.test_entity.canonical", phparray.Of("test_entity", "1"), nil)
	ut.pathValidator.returnMap = map[string]*routing.URL{
		"test-entity/1": url,
		"<front>":       routing.FromRoute("<front>", nil, nil),
		"<none>":        routing.FromRoute("<none>", nil, nil),
	}
	url, err := routing.FromURI(ut.ctx, a.Str(0), testkit.ToArray(a.Get(1, nil)))
	if assert.NoError(t, err) {
		assert.Same(t, url.ToURIString(), a.Str(2))
	}
}

// UrlTest_testFromValidInternalUri ports:
//
//	#[DataProvider('providerFromValidInternalUri')]
//	public function testFromValidInternalUri($path): void {
//	  $url = Url::fromUri('internal:' . $path);
//	  $this->assertInstanceOf('Drupal\Core\Url', $url);
//	}
func UrlTest_testFromValidInternalUri(t *testing.T, a testkit.Args) {
	_, err := routing.FromURI(ut.ctx, "internal:"+a.Str(0), nil)
	assert.NoError(t, err)
}

// UrlTest_testFromInvalidInternalUri ports:
//
//	#[DataProvider('providerFromInvalidInternalUri')]
//	public function testFromInvalidInternalUri($path): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  Url::fromUri('internal:' . $path);
//	}
func UrlTest_testFromInvalidInternalUri(t *testing.T, a testkit.Args) {
	_, err := routing.FromURI(ut.ctx, "internal:"+a.Str(0), nil)
	assert.ErrorIs(t, err, routing.ErrInvalidArgument)
}

// UrlTest_testFromUriNumber ports:
//
//	public function testFromUriNumber(): void {
//	  $url = Url::fromUri('base:2015/10/06');
//	  $this->assertSame($url->toUriString(), 'base:/2015/10/06');
//	}
func UrlTest_testFromUriNumber(t *testing.T) {
	url, err := routing.FromURI(ut.ctx, "base:2015/10/06", nil)
	if assert.NoError(t, err) {
		assert.Same(t, url.ToURIString(), "base:/2015/10/06")
	}
}

// UrlTest_testToUriStringForRoute ports:
//
//	#[DataProvider('providerTestToUriStringForRoute')]
//	public function testToUriStringForRoute($uri, $options, $uri_string): void {
//	  $url = Url::fromUri($uri, $options);
//	  $this->assertSame($url->toUriString(), $uri_string);
//	}
func UrlTest_testToUriStringForRoute(t *testing.T, a testkit.Args) {
	url, err := routing.FromURI(ut.ctx, a.Str(0), testkit.ToArray(a.Get(1, nil)))
	if assert.NoError(t, err) {
		assert.Same(t, url.ToURIString(), a.Str(2))
	}
}

// UrlTest_testFromRouteUriWithMissingRouteName ports:
//
//	public function testFromRouteUriWithMissingRouteName(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  $this->expectExceptionMessage("The route URI 'route:' is invalid.");
//	  Url::fromUri('route:');
//	}
func UrlTest_testFromRouteUriWithMissingRouteName(t *testing.T) {
	_, err := routing.FromURI(ut.ctx, "route:", nil)
	assert.ErrorIs(t, err, routing.ErrInvalidArgument)
	assert.ErrorContains(t, err, "The route URI 'route:' is invalid.")
}

// utMapEntry is one row of UrlTest's $this->map: a route, its parameters and options, and its
// path.
type utMapEntry struct {
	route           string
	params, options *phparray.Array
	path            string
}

// urlTestFixture is UrlTest's state.
type urlTestFixture struct {
	t             *testing.T
	ctx           context.Context
	m             []utMapEntry
	urlGenerator  *utGenerator
	router        *utRouter
	pathValidator *utPathValidator
}

var ut *urlTestFixture

// utGenerator is the mocked UrlGeneratorInterface: generateFromRoute() and
// getPathFromRoute() answer from a return map whose arguments must be identical, as
// PHPUnit's willReturnMap() requires.
type utGenerator struct {
	t         *testing.T
	m         []utMapEntry
	pathCalls int
	// throw, when set, may fail generateFromRoute() (an expectation with willThrowException()).
	throw func(name string, parameters *phparray.Array) error
}

func (g *utGenerator) lookup(name string, parameters, options *phparray.Array) string {
	for _, e := range g.m {
		if e.route == name && e.params.Identical(parameters) && (options == nil || e.options.Identical(options)) {
			return e.path
		}
	}
	return ""
}

func (g *utGenerator) PathFromRoute(_ context.Context, name string, parameters *phparray.Array) (string, error) {
	g.pathCalls++
	return g.lookup(name, parameters, nil), nil
}

func (g *utGenerator) Generate(_ context.Context, name string, parameters *phparray.Array, _ bool) (string, error) {
	return g.lookup(name, parameters, phparray.New()), nil
}

func (g *utGenerator) GenerateFromRoute(_ context.Context, name string, parameters, options *phparray.Array) (string, error) {
	if g.throw != nil {
		if err := g.throw(name, parameters); err != nil {
			return "", err
		}
	}
	return g.lookup(name, parameters, options), nil
}

func (g *utGenerator) GenerateFromRouteCollect(ctx context.Context, name string, parameters, options *phparray.Array) (*render.GeneratedURL, error) {
	url, err := g.GenerateFromRoute(ctx, name, parameters, options)
	if err != nil {
		return nil, err
	}
	return render.NewGeneratedURL().SetGeneratedURL(url), nil
}

// utRouter is the mocked TestRouterInterface (router.no_access_checks).
type utRouter struct {
	match func(*routing.Request) (*phparray.Array, error)
	calls int
}

func (r *utRouter) MatchRequest(_ context.Context, request *routing.Request) (*phparray.Array, error) {
	r.calls++
	if r.match == nil {
		return phparray.New(), nil
	}
	return r.match(request)
}

// expect is expects($this->exactly(n))->method('matchRequest').
func (r *utRouter) expect(t *testing.T, n int) {
	t.Cleanup(func() { assert.Equal(t, n, r.calls, "matchRequest() calls") })
}

// utPathValidator is the mocked PathValidatorInterface: getUrlIfValidWithoutAccessCheck()
// answers from returnMap, or NULL.
type utPathValidator struct {
	returnMap map[string]*routing.URL
	calls     []string
}

func (v *utPathValidator) URLIfValidWithoutAccessCheck(_ context.Context, path string) *routing.URL {
	v.calls = append(v.calls, path)
	return v.returnMap[path]
}

// expect is expects($this->once())->method('getUrlIfValidWithoutAccessCheck')->with($path)
// ->willReturn($url).
func (v *utPathValidator) expect(t *testing.T, path string, url *routing.URL) {
	v.returnMap = map[string]*routing.URL{path: url}
	t.Cleanup(func() { assert.Equal(t, []string{path}, v.calls, "getUrlIfValidWithoutAccessCheck() calls") })
}

// utAccessManager is the mocked AccessManagerInterface.
type utAccessManager struct {
	check func(routeName string, parameters *phparray.Array, account sdk.Account) bool
	calls int
}

func (m *utAccessManager) CheckNamedRoute(_ context.Context, routeName string, parameters *phparray.Array, account sdk.Account) (bool, error) {
	m.calls++
	if m.check == nil {
		return false, nil
	}
	return m.check(routeName, parameters, account), nil
}

// utMockAccessManager ports:
//
//	protected function getMockAccessManager($access, $account = NULL) {
//	  $access_manager = $this->createMock('Drupal\Core\Access\AccessManagerInterface');
//	  $access_manager->expects($this->once())
//	    ->method('checkNamedRoute')
//	    ->with('entity.node.canonical', ['node' => 3], $account)
//	    ->willReturn($access);
//	  return $access_manager;
//	}
func utMockAccessManager(t *testing.T, access bool, account sdk.Account) *utAccessManager {
	m := &utAccessManager{check: func(routeName string, parameters *phparray.Array, acc sdk.Account) bool {
		assert.Equal(t, "entity.node.canonical", routeName)
		assert.True(t, phparray.Of("node", int64(3)).Equal(parameters), "checkNamedRoute() parameters")
		assert.True(t, acc == account, "checkNamedRoute() account")
		return access
	}}
	t.Cleanup(func() { assert.Equal(t, 1, m.calls, "checkNamedRoute() is called once") })
	return m
}

// assertURLEquals is assertEquals() for two Url objects: their route or URI, parameters and
// options.
func assertURLEquals(t *testing.T, want, got *routing.URL) {
	t.Helper()
	assert.Equal(t, want.IsRouted(), got.IsRouted(), "routed")
	assert.Equal(t, want.IsExternal(), got.IsExternal(), "external")
	assert.Equal(t, want.RouteName(), got.RouteName(), "route name")
	assert.True(t, want.RouteParameters().Equal(got.RouteParameters()), "route parameters", want.RouteParameters(), got.RouteParameters())
	assert.True(t, want.Options().Equal(got.Options()), "options", want.Options(), got.Options())
	wantURI, _ := want.GetURI()
	gotURI, _ := got.GetURI()
	assert.Equal(t, wantURI, gotURI, "uri")
}

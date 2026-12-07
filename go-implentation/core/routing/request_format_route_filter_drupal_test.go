// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/RequestFormatRouteFilterTest.php.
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

// RequestFormatRouteFilterTest_testFilter ports:
//
//	#[DataProvider('filterProvider')]
//	public function testFilter(RouteCollection $collection, $request_format, array $expected_filtered_collection): void {
//	  $route_filter = new RequestFormatRouteFilter();
//
//	  $request = new Request();
//	  $request->setRequestFormat($request_format);
//	  $collection = $route_filter->filter($collection, $request);
//
//	  $this->assertSameSize($expected_filtered_collection, $collection);
//	  $this->assertSame($expected_filtered_collection, array_keys($collection->all()));
//	}
func RequestFormatRouteFilterTest_testFilter(t *testing.T, a testkit.Args) {
	collection := requestFormatCollection(a.Get(0, nil).(testkit.PHP).Source)
	expected := testkit.ToStrings(a.Get(2, nil))
	routeFilter := routing.RequestFormatRouteFilter{}

	request := routing.NewRequest()
	if a.IsNull(1) {
		request.UnsetRequestFormat()
	} else {
		request.SetRequestFormat(a.Str(1))
	}
	collection, err := routeFilter.Filter(context.Background(), collection, request)

	if assert.NoError(t, err) {
		assert.Equal(t, len(expected), collection.Count())
		assert.Equal(t, expected, collection.Names())
	}
}

// RequestFormatRouteFilterTest_testNoRouteFound ports:
//
//	public function testNoRouteFound(): void {
//	  $url = $this->prophesize(GeneratedUrl::class);
//	  $url_assembler = $this->prophesize(UnroutedUrlAssemblerInterface::class);
//	  $url_assembler->assemble('http://localhost/test?_format=xml', ['query' => ['_format' => 'json'], 'external' => TRUE], TRUE)
//	    ->willReturn($url);
//	  $container = new ContainerBuilder();
//	  $container->set('unrouted_url_assembler', $url_assembler->reveal());
//	  \Drupal::setContainer($container);
//
//	  $collection = new RouteCollection();
//	  $route_with_format = new Route('/test');
//	  $route_with_format->setRequirement('_format', 'json');
//	  $collection->add('test_0', $route_with_format);
//	  $collection->add('test_1', clone $route_with_format);
//
//	  $request = Request::create('test?_format=xml', 'GET');
//	  $request->setRequestFormat('xml');
//	  $route_filter = new RequestFormatRouteFilter();
//	  $this->expectException(NotAcceptableHttpException::class);
//	  $this->expectExceptionMessage('No route found for the specified format.');
//	  $route_filter->filter($collection, $request);
//	}
func RequestFormatRouteFilterTest_testNoRouteFound(t *testing.T) {
	urlAssembler := &rfAssembler{t: t, expect: []rfAssembly{
		{"http://localhost/test?_format=xml", testkit.Parse("query", testkit.Map{{Key: "_format", Value: "json"}}, "external", true)},
	}}
	// adapt: the container becomes the Services in the context.
	ctx := routing.WithServices(context.Background(), &routing.Services{UnroutedURLAssembler: urlAssembler})

	collection := routing.NewRouteCollection()
	routeWithFormat := routing.NewRoute("/test")
	routeWithFormat.SetRequirement("_format", "json")
	collection.Add("test_0", routeWithFormat)
	collection.Add("test_1", routeWithFormat.Clone())

	request := mustCreateRequest(t, "test?_format=xml", "GET", nil)
	request.SetRequestFormat("xml")
	routeFilter := routing.RequestFormatRouteFilter{}
	_, err := routeFilter.Filter(ctx, collection, request)
	assert.ErrorIs(t, err, routing.ErrNotAcceptable)
	assert.ErrorContains(t, err, "No route found for the specified format.")
}

// RequestFormatRouteFilterTest_testNoRouteFoundWhenNoRequestFormatAndSingleRouteWithMultipleFormats ports:
//
//	public function testNoRouteFoundWhenNoRequestFormatAndSingleRouteWithMultipleFormats(): void {
//	  $this->expectException(NotAcceptableHttpException::class);
//	  $this->expectExceptionMessage('No route found for the specified format.');
//
//	  $url = $this->prophesize(GeneratedUrl::class);
//	  $url_assembler = $this->prophesize(UnroutedUrlAssemblerInterface::class);
//	  $url_assembler->assemble('http://localhost/test', ['query' => ['_format' => 'json'], 'external' => TRUE], TRUE)
//	    ->willReturn($url);
//	  $url_assembler->assemble('http://localhost/test', ['query' => ['_format' => 'xml'], 'external' => TRUE], TRUE)
//	    ->willReturn($url);
//	  $container = new ContainerBuilder();
//	  $container->set('unrouted_url_assembler', $url_assembler->reveal());
//	  \Drupal::setContainer($container);
//
//	  $collection = new RouteCollection();
//	  $route_with_format = new Route('/test');
//	  $route_with_format->setRequirement('_format', 'json|xml');
//	  $collection->add('sole_route_multiple_formats', $route_with_format);
//
//	  $request = Request::create('test', 'GET');
//	  $route_filter = new RequestFormatRouteFilter();
//	  $route_filter->filter($collection, $request);
//	}
func RequestFormatRouteFilterTest_testNoRouteFoundWhenNoRequestFormatAndSingleRouteWithMultipleFormats(t *testing.T) {
	urlAssembler := &rfAssembler{t: t, expect: []rfAssembly{
		{"http://localhost/test", testkit.Parse("query", testkit.Map{{Key: "_format", Value: "json"}}, "external", true)},
		{"http://localhost/test", testkit.Parse("query", testkit.Map{{Key: "_format", Value: "xml"}}, "external", true)},
	}}
	ctx := routing.WithServices(context.Background(), &routing.Services{UnroutedURLAssembler: urlAssembler})

	collection := routing.NewRouteCollection()
	routeWithFormat := routing.NewRoute("/test")
	routeWithFormat.SetRequirement("_format", "json|xml")
	collection.Add("sole_route_multiple_formats", routeWithFormat)

	request := mustCreateRequest(t, "test", "GET", nil)
	routeFilter := routing.RequestFormatRouteFilter{}
	_, err := routeFilter.Filter(ctx, collection, request)
	assert.ErrorIs(t, err, routing.ErrNotAcceptable)
	assert.ErrorContains(t, err, "No route found for the specified format.")
}

// requestFormatCollection is the collections of filterProvider(), built per test: the PHP
// provider shares them between data sets through clone.
func requestFormatCollection(source string) *routing.RouteCollection {
	routeWithoutFormat := routing.NewRoute("/test")
	routeWithFormat := routing.NewRoute("/test")
	routeWithFormat.SetRequirement("_format", "json")
	routeWithMultipleFormats := routing.NewRoute("/test")
	routeWithMultipleFormats.SetRequirement("_format", "json|xml")

	collection := routing.NewRouteCollection()
	collection.Add("test_0", routeWithoutFormat)
	collection.Add("test_1", routeWithFormat)
	collection.Add("test_2", routeWithMultipleFormats)

	soleRouteMatchSingleFormat := routing.NewRouteCollection()
	soleRouteMatchSingleFormat.Add("sole_route_single_format", routeWithFormat)

	if source == "clone $sole_route_match_single_format" {
		return soleRouteMatchSingleFormat.Clone()
	}
	return collection.Clone()
}

// rfAssembly is one expected assemble($uri, $options, TRUE) call.
type rfAssembly struct {
	uri     string
	options *phparray.Array
}

// rfAssembler is the prophesized UnroutedUrlAssemblerInterface: an unexpected call fails, as
// Prophecy's UnexpectedCallException does.
type rfAssembler struct {
	t      *testing.T
	expect []rfAssembly
}

func (a *rfAssembler) Assemble(ctx context.Context, uri string, options *phparray.Array) (string, error) {
	a.t.Errorf("unexpected assemble(%q, %s, FALSE)", uri, options)
	return "", nil
}

func (a *rfAssembler) AssembleCollect(ctx context.Context, uri string, options *phparray.Array) (*render.GeneratedURL, error) {
	for _, e := range a.expect {
		if e.uri == uri && e.options.Equal(options) {
			return render.NewGeneratedURL(), nil
		}
	}
	a.t.Errorf("unexpected assemble(%q, %s, TRUE)", uri, options)
	return render.NewGeneratedURL(), nil
}

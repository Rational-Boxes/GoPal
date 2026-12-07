// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/ParamConverter/ParamConverterManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package paramconverter_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/paramconverter"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ParamConverterManagerTest_testGetConverter ports:
//
//	#[DataProvider('providerTestGetConverter')]
//	public function testGetConverter($name, $class): void {
//	  $converter = $this->getMockBuilder('Drupal\Core\ParamConverter\ParamConverterInterface')
//	    ->setMockClassName($class)
//	    ->getMock();
//
//	  $manager = new ParamConverterManager(new ServiceLocator([$name => fn() => $converter]));
//	  $this->assertInstanceOf($class, $manager->getConverter($name));
//	}
func ParamConverterManagerTest_testGetConverter(t *testing.T, a testkit.Args) {
	name, class := a.Str(0), a.Str(1)
	// adapt: PHPUnit names the mock's class; the fake carries the class name instead, and
	// assertInstanceOf() checks it.
	converter := &pcmConverter{t: t, class: class}
	manager := paramconverter.NewParamConverterManager(paramconverter.NewServiceLocator(
		paramconverter.Factory{ID: name, New: func() paramconverter.ParamConverter { return converter }}))
	got, err := manager.Converter(name)
	assert.NoError(t, err)
	c, ok := got.(*pcmConverter)
	assert.True(t, ok && c.class == class, "the converter is an instance of "+class)
}

// ParamConverterManagerTest_testGetConverterException ports:
//
//	public function testGetConverterException(): void {
//	  $this->expectException(\InvalidArgumentException::class);
//	  $manager = new ParamConverterManager(new ServiceLocator([]));
//	  $manager->getConverter('undefined.converter');
//	}
func ParamConverterManagerTest_testGetConverterException(t *testing.T) {
	manager := paramconverter.NewParamConverterManager(paramconverter.NewServiceLocator())
	_, err := manager.Converter("undefined.converter")
	assert.ErrorIs(t, err, paramconverter.ErrInvalidArgument)
}

// ParamConverterManagerTest_testSetRouteParameterConverters ports:
//
//	#[DataProvider('providerTestSetRouteParameterConverters')]
//	public function testSetRouteParameterConverters($path, $parameters = NULL, $expected = NULL): void {
//	  $converter = $this->createMock('Drupal\Core\ParamConverter\ParamConverterInterface');
//	  $converter->expects($this->any())
//	    ->method('applies')
//	    ->with($this->anything(), 'id', $this->anything())
//	    ->willReturn(TRUE);
//	  $manager = new ParamConverterManager(new ServiceLocator(['applied' => fn() => $converter]));
//
//	  $route = new Route($path);
//	  if ($parameters) {
//	    $route->setOption('parameters', $parameters);
//	  }
//	  $collection = new RouteCollection();
//	  $collection->add('test_route', $route);
//
//	  $manager->setRouteParameterConverters($collection);
//	  foreach ($collection as $route) {
//	    $result = $route->getOption('parameters');
//	    if ($expected) {
//	      $this->assertSame($expected, $result['id']['converter']);
//	    }
//	    else {
//	      $this->assertNull($result);
//	    }
//	  }
//	}
func ParamConverterManagerTest_testSetRouteParameterConverters(t *testing.T, a testkit.Args) {
	path := a.Str(0)
	converter := &pcmConverter{t: t, applies: true, appliesName: "id"}
	manager := paramconverter.NewParamConverterManager(paramconverter.NewServiceLocator(
		paramconverter.Factory{ID: "applied", New: func() paramconverter.ParamConverter { return converter }}))

	route := routing.NewRoute(path)
	if parameters := testkit.ToArray(a.Get(1, nil)); parameters.Len() > 0 {
		route.SetOption("parameters", parameters)
	}
	collection := routing.NewRouteCollection()
	collection.Add("test_route", route)

	manager.SetRouteParameterConverters(collection)
	for _, route := range collection.All() {
		result, _ := route.Option("parameters").(*phparray.Array)
		if expected := a.Get(2, nil); expected != nil {
			id, _ := result.Value("id").(*phparray.Array)
			assert.Same(t, expected, id.Value("converter"))
		} else {
			assert.Nil(t, route.Option("parameters"))
		}
	}
}

// ParamConverterManagerTest_testConvert ports:
//
//	public function testConvert(): void {
//	  $route = new Route('/test/{id}/{literal}/{null}');
//	  $parameters = [
//	    'id' => [
//	      'converter' => 'test_convert',
//	    ],
//	    'literal' => [],
//	    'null' => [],
//	  ];
//	  $route->setOption('parameters', $parameters);
//
//	  $defaults = [
//	    RouteObjectInterface::ROUTE_OBJECT => $route,
//	    RouteObjectInterface::ROUTE_NAME => 'test_route',
//	    'id' => 1,
//	    'literal' => 'this is a literal',
//	    'null' => NULL,
//	  ];
//
//	  $expected = $defaults;
//	  $expected['id'] = 'something_better!';
//
//	  $converter = $this->createMock('Drupal\Core\ParamConverter\ParamConverterInterface');
//	  $converter->expects($this->any())
//	    ->method('convert')
//	    ->with(1, $this->isArray(), 'id', $this->isArray())
//	    ->willReturn('something_better!');
//
//	  $manager = new ParamConverterManager(new ServiceLocator(['test_convert' => fn() => $converter]));
//	  $result = $manager->convert($defaults);
//
//	  $this->assertEquals($expected, $result);
//	}
func ParamConverterManagerTest_testConvert(t *testing.T) {
	route := routing.NewRoute("/test/{id}/{literal}/{null}")
	parameters := phparray.Of(
		"id", phparray.Of("converter", "test_convert"),
		"literal", phparray.New(),
		"null", phparray.New(),
	)
	route.SetOption("parameters", parameters)

	defaults := phparray.Of(
		routing.RouteObjectAttribute, route,
		routing.RouteNameAttribute, "test_route",
		"id", int64(1),
		"literal", "this is a literal",
		"null", nil,
	)

	expected := defaults.Copy()
	expected.Set("id", "something_better!")

	converter := &pcmConverter{t: t, convertName: "id", convertValue: int64(1), result: "something_better!"}
	manager := paramconverter.NewParamConverterManager(paramconverter.NewServiceLocator(
		paramconverter.Factory{ID: "test_convert", New: func() paramconverter.ParamConverter { return converter }}))
	result, err := manager.Convert(context.Background(), defaults)
	assert.NoError(t, err)

	assert.Equal(t, expected, result)
}

// ParamConverterManagerTest_testLazyInstantiation ports:
//
//	public function testLazyInstantiation(): void {
//	  $route = new Route('/test/{id}');
//
//	  $converter = $this->createMock('Drupal\Core\ParamConverter\ParamConverterInterface');
//	  $converter->expects($this->exactly(2))
//	    ->method('convert')
//	    ->with(1, $this->isArray(), 'id', $this->isArray())
//	    ->willReturn('converted_value');
//
//	  $instantiated = FALSE;
//	  $manager = new ParamConverterManager(new ServiceLocator([
//	    'converter1' => fn() => $converter,
//	    'converter2' => function () use (&$instantiated, $converter) {
//	      $instantiated = TRUE;
//	      return $converter;
//	    },
//	  ]));
//
//	  $defaults = [
//	    RouteObjectInterface::ROUTE_OBJECT => $route,
//	    'id' => 1,
//	  ];
//
//	  $route->setOption('parameters', [
//	    'id' => [
//	      'converter' => 'converter1',
//	    ],
//	  ]);
//	  $result = $manager->convert($defaults);
//	  $this->assertEquals('converted_value', $result['id']);
//	  $this->assertFalse($instantiated);
//
//	  $route->setOption('parameters', [
//	    'id' => [
//	      'converter' => 'converter2',
//	    ],
//	  ]);
//	  $manager->convert($defaults);
//	  $this->assertTrue($instantiated);
//	}
func ParamConverterManagerTest_testLazyInstantiation(t *testing.T) {
	route := routing.NewRoute("/test/{id}")

	converter := &pcmConverter{t: t, convertName: "id", convertValue: int64(1), result: "converted_value"}
	t.Cleanup(func() {
		if converter.converts != 2 {
			t.Errorf("convert() was called %d times, expected exactly 2", converter.converts)
		}
	})

	instantiated := false
	manager := paramconverter.NewParamConverterManager(paramconverter.NewServiceLocator(
		paramconverter.Factory{ID: "converter1", New: func() paramconverter.ParamConverter { return converter }},
		paramconverter.Factory{ID: "converter2", New: func() paramconverter.ParamConverter {
			instantiated = true
			return converter
		}},
	))

	defaults := phparray.Of(
		routing.RouteObjectAttribute, route,
		"id", int64(1),
	)

	route.SetOption("parameters", phparray.Of("id", phparray.Of("converter", "converter1")))
	result, err := manager.Convert(context.Background(), defaults)
	assert.NoError(t, err)
	assert.Equal(t, any("converted_value"), result.Value("id"))
	assert.False(t, instantiated)

	route.SetOption("parameters", phparray.Of("id", phparray.Of("converter", "converter2")))
	_, err = manager.Convert(context.Background(), defaults)
	assert.NoError(t, err)
	assert.True(t, instantiated)
}

// ParamConverterManagerTest_testConvertNoConverting ports:
//
//	public function testConvertNoConverting(): void {
//	  $route = new Route('/test');
//	  $defaults = [
//	    RouteObjectInterface::ROUTE_OBJECT => $route,
//	    RouteObjectInterface::ROUTE_NAME => 'test_route',
//	  ];
//
//	  $expected = $defaults;
//
//	  $manager = new ParamConverterManager(new ServiceLocator([]));
//	  $result = $manager->convert($defaults);
//	  $this->assertEquals($expected, $result);
//	}
func ParamConverterManagerTest_testConvertNoConverting(t *testing.T) {
	route := routing.NewRoute("/test")
	defaults := phparray.Of(
		routing.RouteObjectAttribute, route,
		routing.RouteNameAttribute, "test_route",
	)

	expected := defaults.Copy()

	manager := paramconverter.NewParamConverterManager(paramconverter.NewServiceLocator())
	result, err := manager.Convert(context.Background(), defaults)
	assert.NoError(t, err)
	assert.Equal(t, expected, result)
}

// ParamConverterManagerTest_testConvertMissingParam ports:
//
//	public function testConvertMissingParam(): void {
//	  $route = new Route('/test/{id}');
//	  $parameters = [
//	    'id' => [
//	      'converter' => 'test_convert',
//	    ],
//	  ];
//	  $route->setOption('parameters', $parameters);
//
//	  $defaults = [
//	    RouteObjectInterface::ROUTE_OBJECT => $route,
//	    RouteObjectInterface::ROUTE_NAME => 'test_route',
//	    'id' => 1,
//	  ];
//
//	  $converter = $this->createMock('Drupal\Core\ParamConverter\ParamConverterInterface');
//	  $converter->expects($this->any())
//	    ->method('convert')
//	    ->with(1, $this->isArray(), 'id', $this->isArray())
//	    ->willReturn(NULL);
//
//	  $manager = new ParamConverterManager(new ServiceLocator(['test_convert' => fn() => $converter]));
//
//	  $this->expectException(ParamNotConvertedException::class);
//	  $this->expectExceptionMessage('The "id" parameter was not converted for the path "/test/{id}" (route name: "test_route")');
//	  $manager->convert($defaults);
//	}
func ParamConverterManagerTest_testConvertMissingParam(t *testing.T) {
	route := routing.NewRoute("/test/{id}")
	route.SetOption("parameters", phparray.Of("id", phparray.Of("converter", "test_convert")))

	defaults := phparray.Of(
		routing.RouteObjectAttribute, route,
		routing.RouteNameAttribute, "test_route",
		"id", int64(1),
	)

	converter := &pcmConverter{t: t, convertName: "id", convertValue: int64(1), result: nil}
	manager := paramconverter.NewParamConverterManager(paramconverter.NewServiceLocator(
		paramconverter.Factory{ID: "test_convert", New: func() paramconverter.ParamConverter { return converter }}))

	_, err := manager.Convert(context.Background(), defaults)
	assert.ErrorIs(t, err, paramconverter.ErrParamNotConverted)
	assert.ErrorContains(t, err, `The "id" parameter was not converted for the path "/test/{id}" (route name: "test_route")`)
}

// pcmConverter is the mocked ParamConverterInterface: applies() returns applies (checked to be
// called with appliesName), convert() returns result (checked to be called with
// convertValue and convertName, and counted).
type pcmConverter struct {
	t            *testing.T
	class        string
	applies      bool
	appliesName  string
	convertName  string
	convertValue any
	result       any
	converts     int
}

func (c *pcmConverter) Applies(definition *phparray.Array, name string, route *routing.Route) bool {
	if c.appliesName != "" && name != c.appliesName {
		c.t.Errorf("applies() called with name %q, expected %q", name, c.appliesName)
	}
	return c.applies
}

func (c *pcmConverter) Convert(_ context.Context, value any, definition *phparray.Array, name string, defaults *phparray.Array) (any, error) {
	c.converts++
	if value != c.convertValue || name != c.convertName || definition == nil || defaults == nil {
		c.t.Errorf("convert(%v, %v, %q, %v) was not called with the expected arguments", value, definition, name, defaults)
	}
	return c.result, nil
}

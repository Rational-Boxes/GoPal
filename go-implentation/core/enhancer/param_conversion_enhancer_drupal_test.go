// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Enhancer/ParamConversionEnhancerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package enhancer_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/enhancer"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/paramconverter"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// ParamConversionEnhancerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->paramConverterManager = $this->createMock('Drupal\Core\ParamConverter\ParamConverterManagerInterface');
//	  $this->paramConversionEnhancer = new ParamConversionEnhancer($this->paramConverterManager);
//	}
func ParamConversionEnhancerTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	pcet = &pceFixture{paramConverterManager: &pceManager{t: t}}
	pcet.paramConversionEnhancer = enhancer.NewParamConversionEnhancer(pcet.paramConverterManager)
}

// ParamConversionEnhancerTest_testEnhance ports:
//
//	public function testEnhance(): void {
//	  $route = new Route('/test/{id}/{literal}/{null}');
//
//	  $raw_variables = [
//	    'id' => 1,
//	    'literal' => 'this is a literal',
//	    'null' => NULL,
//	  ];
//	  $defaults = [
//	    RouteObjectInterface::ROUTE_OBJECT => $route,
//	  ] + $raw_variables;
//
//	  $expected = $defaults;
//	  $expected['id'] = 'something_better!';
//	  $expected['_raw_variables'] = new InputBag($raw_variables);
//
//	  $this->paramConverterManager->expects($this->once())
//	    ->method('convert')
//	    ->with($this->isArray())
//	    ->willReturn($expected);
//
//	  $result = $this->paramConversionEnhancer->enhance($defaults, new Request());
//
//	  $this->assertEquals($expected, $result);
//
//	  // Now run with the results as the new defaults to ensure that the
//	  // conversion is just run once.
//	  $result = $this->paramConversionEnhancer->enhance($result, new Request());
//
//	  $this->assertEquals($expected, $result);
//	}
func ParamConversionEnhancerTest_testEnhance(t *testing.T) {
	route := routing.NewRoute("/test/{id}/{literal}/{null}")

	rawVariables := phparray.Of(
		"id", int64(1),
		"literal", "this is a literal",
		"null", nil,
	)
	defaults := phparray.Of(routing.RouteObjectAttribute, route)
	for k, v := range rawVariables.All() {
		if !defaults.Has(k) {
			defaults.Set(k, v)
		}
	}

	expected := defaults.Copy()
	expected.Set("id", "something_better!")
	expected.Set(routing.RawVariablesAttribute, rawVariables.Copy())

	calls := 0
	pcet.paramConverterManager.convert = func(d *phparray.Array) (*phparray.Array, error) {
		calls++
		return expected, nil
	}
	t.Cleanup(func() {
		if calls != 1 {
			t.Errorf("convert() was called %d times, expected once", calls)
		}
	})

	result, err := pcet.paramConversionEnhancer.Enhance(context.Background(), defaults, routing.NewRequest())
	assert.NoError(t, err)

	assert.Equal(t, expected, result)

	// Now run with the results as the new defaults to ensure that the conversion is just run
	// once.
	result, err = pcet.paramConversionEnhancer.Enhance(context.Background(), result, routing.NewRequest())
	assert.NoError(t, err)

	assert.Equal(t, expected, result)
}

// ParamConversionEnhancerTest_testCopyRawVariables ports:
//
//	public function testCopyRawVariables(): void {
//	  $route = new Route('/test/{id}');
//	  $route->setDefault('node_type', 'page');
//	  $defaults = [
//	    RouteObjectInterface::ROUTE_OBJECT => $route,
//	    'id' => '1',
//	  ];
//	  // Set one default to mirror another by reference.
//	  $defaults['bar'] = &$defaults['id'];
//	  $this->paramConverterManager->expects($this->any())
//	    ->method('convert')
//	    ->with($this->isArray())
//	    ->willReturnCallback(function ($defaults) {
//	      // Convert the mirrored default to another value.
//	      $defaults['bar'] = '2';
//
//	      return $defaults;
//	    });
//	  $expected = new InputBag([
//	    'id' => '1',
//	    'node_type' => 'page',
//	  ]);
//	  $result = $this->paramConversionEnhancer->enhance($defaults, new Request());
//	  $this->assertEquals($result['_raw_variables'], $expected);
//	}
func ParamConversionEnhancerTest_testCopyRawVariables(t *testing.T) {
	route := routing.NewRoute("/test/{id}")
	route.SetDefault("node_type", "page")
	defaults := phparray.Of(
		routing.RouteObjectAttribute, route,
		"id", "1",
	)
	// Set one default to mirror another by reference.
	// adapt: Go arrays hold no references; "bar" is a copy of "id". The test checks that the
	// raw variables do not follow a conversion of the mirrored value, which holds either way.
	defaults.Set("bar", defaults.Value("id"))
	pcet.paramConverterManager.convert = func(defaults *phparray.Array) (*phparray.Array, error) {
		// Convert the mirrored default to another value.
		defaults = defaults.Copy()
		defaults.Set("bar", "2")
		return defaults, nil
	}
	expected := phparray.Of(
		"id", "1",
		"node_type", "page",
	)
	result, err := pcet.paramConversionEnhancer.Enhance(context.Background(), defaults, routing.NewRequest())
	assert.NoError(t, err)
	raw, _ := result.Value(routing.RawVariablesAttribute).(*phparray.Array)
	assert.Equal(t, expected, raw)
}

// pceFixture is ParamConversionEnhancerTest's state, set by setUp.
type pceFixture struct {
	paramConversionEnhancer *enhancer.ParamConversionEnhancer
	paramConverterManager   *pceManager
}

var pcet *pceFixture

// pceManager is the mocked ParamConverterManagerInterface: convert() calls convert.
type pceManager struct {
	t       *testing.T
	convert func(defaults *phparray.Array) (*phparray.Array, error)
}

func (m *pceManager) SetRouteParameterConverters(*routing.RouteCollection) {}

func (m *pceManager) Converter(string) (paramconverter.ParamConverter, error) { return nil, nil }

func (m *pceManager) Convert(_ context.Context, defaults *phparray.Array) (*phparray.Array, error) {
	if m.convert == nil {
		// A mock method without a configured return value returns an empty array.
		return phparray.New(), nil
	}
	return m.convert(defaults)
}

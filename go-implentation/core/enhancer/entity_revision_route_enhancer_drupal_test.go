// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Enhancer/EntityRevisionRouteEnhancerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package enhancer_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/enhancer"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// EntityRevisionRouteEnhancerTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->routeEnhancer = new EntityRevisionRouteEnhancer();
//	}
func EntityRevisionRouteEnhancerTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	ereRouteEnhancer = enhancer.EntityRevisionRouteEnhancer{}
}

// EntityRevisionRouteEnhancerTest_testEnhanceWithoutParameter ports:
//
//	public function testEnhanceWithoutParameter(): void {
//	  $route = new Route('/test-path/{entity_test}');
//
//	  $request = Request::create('/test-path');
//
//	  $defaults = [];
//	  $defaults[RouteObjectInterface::ROUTE_OBJECT] = $route;
//	  $this->assertEquals($defaults, $this->routeEnhancer->enhance($defaults, $request));
//	}
func EntityRevisionRouteEnhancerTest_testEnhanceWithoutParameter(t *testing.T) {
	route := routing.NewRoute("/test-path/{entity_test}")

	request := ereRequest(t, "/test-path")

	defaults := phparray.New()
	defaults.Set(routing.RouteObjectAttribute, route)
	result, err := ereRouteEnhancer.Enhance(context.Background(), defaults, request)
	assert.NoError(t, err)
	assert.Equal(t, defaults, result)
}

// EntityRevisionRouteEnhancerTest_testEnhanceWithoutEntityRevision ports:
//
//	public function testEnhanceWithoutEntityRevision(): void {
//	  $route = new Route('/test-path/{entity_test}', [], [], ['parameters' => ['entity_test' => ['type' => 'entity:entity_test']]]);
//	  $request = Request::create('/test-path/123');
//	  $entity = $this->prophesize(EntityInterface::class);
//
//	  $defaults = [];
//	  $defaults['entity_test'] = $entity->reveal();
//	  $defaults[RouteObjectInterface::ROUTE_OBJECT] = $route;
//	  $this->assertEquals($defaults, $this->routeEnhancer->enhance($defaults, $request));
//	}
func EntityRevisionRouteEnhancerTest_testEnhanceWithoutEntityRevision(t *testing.T) {
	route := routing.NewRoute("/test-path/{entity_test}").AddOptions(phparray.Of(
		"parameters", phparray.Of("entity_test", phparray.Of("type", "entity:entity_test"))))
	request := ereRequest(t, "/test-path/123")
	entity := &ereEntity{}

	defaults := phparray.New()
	defaults.Set("entity_test", entity)
	defaults.Set(routing.RouteObjectAttribute, route)
	result, err := ereRouteEnhancer.Enhance(context.Background(), defaults, request)
	assert.NoError(t, err)
	assert.Equal(t, defaults, result)
}

// EntityRevisionRouteEnhancerTest_testEnhanceWithEntityRevision ports:
//
//	public function testEnhanceWithEntityRevision(): void {
//	  $route = new Route('/test-path/{entity_test_revision}', [], [], ['parameters' => ['entity_test_revision' => ['type' => 'entity_revision:entity_test']]]);
//	  $request = Request::create('/test-path/123');
//	  $entity = $this->prophesize(EntityInterface::class);
//
//	  $defaults = [];
//	  $defaults['entity_test_revision'] = $entity->reveal();
//	  $defaults[RouteObjectInterface::ROUTE_OBJECT] = $route;
//
//	  $expected = $defaults;
//	  $expected['_entity_revision'] = $defaults['entity_test_revision'];
//	  $this->assertEquals($expected, $this->routeEnhancer->enhance($defaults, $request));
//	}
func EntityRevisionRouteEnhancerTest_testEnhanceWithEntityRevision(t *testing.T) {
	route := routing.NewRoute("/test-path/{entity_test_revision}").AddOptions(phparray.Of(
		"parameters", phparray.Of("entity_test_revision", phparray.Of("type", "entity_revision:entity_test"))))
	request := ereRequest(t, "/test-path/123")
	entity := &ereEntity{}

	defaults := phparray.New()
	defaults.Set("entity_test_revision", entity)
	defaults.Set(routing.RouteObjectAttribute, route)

	expected := defaults.Copy()
	expected.Set("_entity_revision", defaults.Value("entity_test_revision"))
	result, err := ereRouteEnhancer.Enhance(context.Background(), defaults, request)
	assert.NoError(t, err)
	assert.Equal(t, expected, result)
}

// ereRouteEnhancer is EntityRevisionRouteEnhancerTest's $this->routeEnhancer, set by setUp.
var ereRouteEnhancer enhancer.EntityRevisionRouteEnhancer

// ereEntity is the prophesized EntityInterface.
type ereEntity struct{}

// ereRequest is Request::create($uri).
func ereRequest(t *testing.T, uri string) *routing.Request {
	request, err := routing.CreateRequest(uri, "GET", nil)
	if err != nil {
		t.Fatal(err)
	}
	return request
}

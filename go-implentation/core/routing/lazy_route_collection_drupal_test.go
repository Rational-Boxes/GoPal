// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Routing/LazyRouteCollectionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package routing_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// LazyRouteCollectionTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->routeProvider = $this->createMock(RouteProviderInterface::class);
//	  $this->testRoutes = [
//	    'route_1' => new Route('/route-1'),
//	    'route_2' => new Route('/route-2'),
//	  ];
//	}
func LazyRouteCollectionTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	testRoutes := routing.NewRouteCollection()
	testRoutes.Add("route_1", routing.NewRoute("/route-1"))
	testRoutes.Add("route_2", routing.NewRoute("/route-2"))
	lrcRouteProvider = &fakeRouteProvider{collection: testRoutes, routes: map[string]*routing.Route{}}
	lrcTestRoutes = testRoutes
}

// LazyRouteCollectionTest_testGetIterator ports:
//
//	public function testGetIterator(): void {
//	  $this->routeProvider->expects($this->exactly(2))
//	    ->method('getRoutesByNames')
//	    ->with(NULL)
//	    ->willReturn($this->testRoutes);
//	  $lazyRouteCollection = new LazyRouteCollection($this->routeProvider);
//	  $this->assertEquals($this->testRoutes, (array) $lazyRouteCollection->getIterator());
//	  $this->assertEquals($this->testRoutes, $lazyRouteCollection->all());
//	}
func LazyRouteCollectionTest_testGetIterator(t *testing.T) {
	lazyRouteCollection := routing.NewLazyRouteCollection(lrcRouteProvider)
	assert.True(t, lrcTestRoutes.Equal(lazyRouteCollection.Iterator()))
	assert.True(t, lrcTestRoutes.Equal(lazyRouteCollection.All()))
	// expects($this->exactly(2))->method('getRoutesByNames')->with(NULL).
	assert.Equal(t, 2, lrcRouteProvider.byNamesCalls)
}

// LazyRouteCollectionTest_testCount ports:
//
//	public function testCount(): void {
//	  $this->routeProvider
//	    ->method('getRoutesByNames')
//	    ->with(NULL)
//	    ->willReturn($this->testRoutes);
//	  $lazyRouteCollection = new LazyRouteCollection($this->routeProvider);
//	  $this->assertEquals(2, $lazyRouteCollection->count());
//	}
func LazyRouteCollectionTest_testCount(t *testing.T) {
	lazyRouteCollection := routing.NewLazyRouteCollection(lrcRouteProvider)
	assert.Equal(t, 2, lazyRouteCollection.Count())
}

// LazyRouteCollectionTest_testGetName ports:
//
//	public function testGetName(): void {
//	  // Hit.
//	  $this->routeProvider
//	    ->method('getRouteByName')
//	    ->with('route_1')
//	    ->willReturn($this->testRoutes['route_1']);
//	  $lazyRouteCollection = new LazyRouteCollection($this->routeProvider);
//	  $this->assertEquals($lazyRouteCollection->get('route_1'), $this->testRoutes['route_1']);
//
//	  // Miss.
//	  $this->routeProvider
//	    ->method('getRouteByName')
//	    ->with('does_not_exist')
//	    ->will($this->throwException(new RouteNotFoundException()));
//
//	  $lazyRouteCollectionFail = new LazyRouteCollection($this->routeProvider);
//	  $this->assertNull($lazyRouteCollectionFail->get('does_not_exist'));
//	}
func LazyRouteCollectionTest_testGetName(t *testing.T) {
	// Hit.
	lrcRouteProvider.routes["route_1"] = lrcTestRoutes.Get("route_1")
	lazyRouteCollection := routing.NewLazyRouteCollection(lrcRouteProvider)
	assert.True(t, lazyRouteCollection.Get("route_1").Equal(lrcTestRoutes.Get("route_1")))

	// Miss: getRouteByName() throws a RouteNotFoundException.
	lazyRouteCollectionFail := routing.NewLazyRouteCollection(lrcRouteProvider)
	assert.True(t, lazyRouteCollectionFail.Get("does_not_exist") == nil)
}

// LazyRouteCollectionTest's $this->routeProvider and $this->testRoutes.
var (
	lrcRouteProvider *fakeRouteProvider
	lrcTestRoutes    *routing.RouteCollection
)

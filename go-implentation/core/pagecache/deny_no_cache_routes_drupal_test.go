// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/PageCache/DenyNoCacheRoutesTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package pagecache_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/httpfoundation"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/pagecache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

var (
	denyNoCachePolicy   *pagecache.DenyNoCacheRoutes
	denyNoCacheRequest  *routing.Request
	denyNoCacheResponse *httpfoundation.Response
	denyNoCacheMatch    *routeMatchStub
)

// routeMatchStub is a mocked RouteMatchInterface whose getRouteObject() returns route.
type routeMatchStub struct {
	routing.NullRouteMatch
	route *routing.Route
	calls int
}

func (m *routeMatchStub) RouteObject() *routing.Route {
	m.calls++
	return m.route
}

// newRoute is new Route($path, [], [], $options) of a provider's testkit.New.
func newRoute(v any) *routing.Route {
	n, ok := v.(testkit.New)
	if !ok {
		return nil
	}
	route := &routing.Route{Path: n.Args[0].(string), Defaults: phparray.New(), Requirements: phparray.New(), Options: phparray.New()}
	if len(n.Args) > 3 {
		for _, kv := range n.Args[3].(testkit.Map) {
			route.Options.Set(kv.Key, kv.Value)
		}
	}
	return route
}

// DenyNoCacheRoutesTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->routeMatch = $this->createMock(RouteMatchInterface::class);
//	  $this->policy = new DenyNoCacheRoutes($this->routeMatch);
//	  $this->response = new Response();
//	  $this->request = new Request();
//	}
func DenyNoCacheRoutesTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	denyNoCacheMatch = &routeMatchStub{}
	denyNoCachePolicy = &pagecache.DenyNoCacheRoutes{RouteMatch: denyNoCacheMatch}
	denyNoCacheResponse = httpfoundation.NewResponse("", 200)
	denyNoCacheRequest = routing.NewRequest()
}

// DenyNoCacheRoutesTest_testDenyNoCacheRoutesPolicy ports:
//
//	#[DataProvider('providerDenyNoCacheRoutesPolicy')]
//	public function testDenyNoCacheRoutesPolicy($expected_result, ?Route $route): void {
//	  $this->routeMatch->expects($this->once())
//	    ->method('getRouteObject')
//	    ->willReturn($route);
//
//	  $actual_result = $this->policy->check($this->response, $this->request);
//	  $this->assertSame($expected_result, $actual_result);
//	}
func DenyNoCacheRoutesTest_testDenyNoCacheRoutesPolicy(t *testing.T, a testkit.Args) {
	denyNoCacheMatch.route = newRoute(a[1])

	actualResult, err := denyNoCachePolicy.Check(denyNoCacheResponse, denyNoCacheRequest)
	assert.NoError(t, err)
	assert.Same(t, phpResult(a[0]), actualResult)
	assert.Same(t, 1, denyNoCacheMatch.calls)
}

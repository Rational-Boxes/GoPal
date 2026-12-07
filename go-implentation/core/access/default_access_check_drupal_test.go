// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Access/DefaultAccessCheckTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// DefaultAccessCheckTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->account = $this->createMock('Drupal\Core\Session\AccountInterface');
//	  $this->accessChecker = new DefaultAccessCheck();
//	}
func DefaultAccessCheckTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	defaultAccessChecker = access.DefaultAccessCheck{}
}

// DefaultAccessCheckTest_testAccess ports:
//
//	public function testAccess(): void {
//	  $request = new Request([]);
//
//	  $route = new Route('/test-route', [], ['_access' => 'NULL']);
//	  $this->assertEquals(AccessResult::neutral(), $this->accessChecker->access($route, $request, $this->account));
//
//	  $route = new Route('/test-route', [], ['_access' => 'FALSE']);
//	  $this->assertEquals(AccessResult::forbidden(), $this->accessChecker->access($route, $request, $this->account));
//
//	  $route = new Route('/test-route', [], ['_access' => 'TRUE']);
//	  $this->assertEquals(AccessResult::allowed(), $this->accessChecker->access($route, $request, $this->account));
//	}
func DefaultAccessCheckTest_testAccess(t *testing.T) {
	// adapt: the route, request and account reach the check through access.Arguments
	// (PHP's ArgumentsResolver).
	check := func(route access.Route) access.Result {
		t.Helper()
		r, err := defaultAccessChecker.Access(context.Background(), &access.Arguments{Route: route, Request: httptest.NewRequest("GET", "/", nil), Account: &testAccount{}})
		assert.NoError(t, err)
		return r
	}
	route := newRoute("/test-route", nil, phparray.Of("_access", "NULL"), nil)
	assertResultEquals(t, access.Neutral(), check(route))

	route = newRoute("/test-route", nil, phparray.Of("_access", "FALSE"), nil)
	assertResultEquals(t, access.Forbidden(), check(route))

	route = newRoute("/test-route", nil, phparray.Of("_access", "TRUE"), nil)
	assertResultEquals(t, access.Allowed(), check(route))
}

var defaultAccessChecker access.DefaultAccessCheck

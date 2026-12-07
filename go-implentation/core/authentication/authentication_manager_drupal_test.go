// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Authentication/AuthenticationManagerTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package authentication_test

import (
	"net/http"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/authentication"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AuthenticationManagerTest_testDefaultFilter ports:
//
//	#[DataProvider('providerTestDefaultFilter')]
//	public function testDefaultFilter($applies, $has_route, $auth_option, $provider_id, $global): void {
//	  $auth_provider = $this->createMock('Drupal\Core\Authentication\AuthenticationProviderInterface');
//	  $auth_collector = new AuthenticationCollector();
//	  $auth_collector->addProvider($auth_provider, $provider_id, 0, $global);
//	  $authentication_manager = new AuthenticationManager($auth_collector);
//
//	  $request = new Request();
//	  if ($has_route) {
//	    $route = new Route('/example');
//	    if ($auth_option) {
//	      $route->setOption('_auth', $auth_option);
//	    }
//	    $request->attributes->set(RouteObjectInterface::ROUTE_OBJECT, $route);
//	  }
//
//	  $this->assertSame($applies, $authentication_manager->appliesToRoutedRequest($request, FALSE));
//	}
func AuthenticationManagerTest_testDefaultFilter(t *testing.T, a testkit.Args) {
	applies, hasRoute := a.Bool(0), a.Bool(1)
	authOption := testkit.ToArray(a[2])
	providerID, global := a.Str(3), a.Bool(4)
	authProvider := &mockProvider{}
	authCollector := authentication.NewCollector()
	authCollector.AddProvider(authProvider, providerID, 0, global)
	authenticationManager := authentication.NewManager(authCollector)
	request, _ := http.NewRequest("GET", "/", nil)
	if hasRoute {
		// adapt: the request's _route_object attribute is the manager's RouteOptions hook,
		// which gives the route's options.
		options := phparray.New()
		if authOption.Len() > 0 {
			options.Set("_auth", authOption)
		}
		authenticationManager.RouteOptions = func(*http.Request) (*phparray.Array, bool) { return options, true }
	}
	assert.Same(t, applies, authenticationManager.AppliesToRoutedRequest(request, false))
}

// AuthenticationManagerTest_testApplyFilterWithFilterProvider ports:
//
//	public function testApplyFilterWithFilterProvider(): void {
//	  $auth_provider = $this->createMock('Drupal\Tests\Core\Authentication\TestAuthenticationProviderInterface');
//	  $auth_provider->expects($this->once())
//	    ->method('appliesToRoutedRequest')
//	    ->willReturn(TRUE);
//
//	  $authentication_collector = new AuthenticationCollector();
//	  $authentication_collector->addProvider($auth_provider, 'filtered', 0);
//
//	  $authentication_manager = new AuthenticationManager($authentication_collector);
//
//	  $request = new Request();
//	  $this->assertTrue($authentication_manager->appliesToRoutedRequest($request, FALSE));
//	}
func AuthenticationManagerTest_testApplyFilterWithFilterProvider(t *testing.T) {
	authProvider := &mockFilterProvider{}
	t.Cleanup(func() {
		if authProvider.calls != 1 {
			t.Errorf("appliesToRoutedRequest() called %d times, want 1", authProvider.calls)
		}
	})
	authenticationCollector := authentication.NewCollector()
	authenticationCollector.AddProvider(authProvider, "filtered", 0, false)
	authenticationManager := authentication.NewManager(authenticationCollector)
	request, _ := http.NewRequest("GET", "/", nil)
	assert.True(t, authenticationManager.AppliesToRoutedRequest(request, false))
}

// mockProvider is a mocked AuthenticationProviderInterface: its methods return zero values.
type mockProvider struct{}

func (*mockProvider) Applies(*http.Request) bool                      { return false }
func (*mockProvider) Authenticate(*http.Request) (sdk.Account, error) { return nil, nil }

// mockFilterProvider is a mocked TestAuthenticationProviderInterface whose
// appliesToRoutedRequest() returns TRUE.
type mockFilterProvider struct {
	mockProvider
	calls int
}

func (p *mockFilterProvider) AppliesToRoutedRequest(*http.Request, bool) bool {
	p.calls++
	return true
}

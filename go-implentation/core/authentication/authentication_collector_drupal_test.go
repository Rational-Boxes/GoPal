// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Authentication/AuthenticationCollectorTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package authentication_test

import (
	"math/rand"
	"net/http"
	"sort"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/authentication"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AuthenticationCollectorTest_testAuthenticationCollector ports:
//
//	public function testAuthenticationCollector(): void {
//	  $providers = [];
//	  $global = [];
//	  $authentication_collector = new AuthenticationCollector();
//	  $priorities = [2, 0, -8, 10, 1, 3, -5, 0, 6, -10, -4];
//	  foreach ($priorities as $priority) {
//	    $provider_id = $this->randomMachineName();
//	    $provider = new TestAuthenticationProvider($provider_id);
//	    $providers[$priority][$provider_id] = $provider;
//	    $global[$provider_id] = rand(0, 1) > 0.5;
//	    $authentication_collector->addProvider($provider, $provider_id, $priority, $global[$provider_id]);
//	  }
//	  // Sort the $providers array by priority (highest number is lowest priority)
//	  // and compare with AuthenticationCollector::getSortedProviders().
//	  krsort($providers);
//
//	  // Merge nested providers from $providers into $sorted_providers.
//	  $sorted_providers = array_merge(...$providers);
//	  $this->assertEquals($sorted_providers, $authentication_collector->getSortedProviders());
//
//	  // Test AuthenticationCollector::getProvider() and
//	  // AuthenticationCollector::isGlobal().
//	  foreach ($sorted_providers as $provider) {
//	    $this->assertEquals($provider, $authentication_collector->getProvider($provider->providerId));
//	    $this->assertEquals($global[$provider->providerId], $authentication_collector->isGlobal($provider->providerId));
//	  }
//	}
func AuthenticationCollectorTest_testAuthenticationCollector(t *testing.T) {
	providers := map[int][]authentication.Entry{}
	global := map[string]bool{}
	authenticationCollector := authentication.NewCollector()
	priorities := []int{2, 0, -8, 10, 1, 3, -5, 0, 6, -10, -4}
	for _, priority := range priorities {
		providerID := testkit.RandomMachineName(t, 8)
		provider := &testAuthenticationProvider{providerID: providerID}
		providers[priority] = append(providers[priority], authentication.Entry{ID: providerID, Provider: provider})
		global[providerID] = rand.Intn(2) > 0
		authenticationCollector.AddProvider(provider, providerID, priority, global[providerID])
	}
	// Sort the $providers array by priority (highest number is lowest priority)
	// and compare with AuthenticationCollector::getSortedProviders().
	keys := make([]int, 0, len(providers))
	for k := range providers {
		keys = append(keys, k)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(keys)))
	// Merge nested providers from $providers into $sorted_providers.
	var sortedProviders []authentication.Entry
	for _, k := range keys {
		sortedProviders = append(sortedProviders, providers[k]...)
	}
	assert.Equal(t, sortedProviders, authenticationCollector.SortedProviders())
	// Test AuthenticationCollector::getProvider() and
	// AuthenticationCollector::isGlobal().
	for _, e := range sortedProviders {
		provider := e.Provider.(*testAuthenticationProvider)
		assert.True(t, authentication.Provider(provider) == authenticationCollector.Provider(provider.providerID))
		assert.Equal(t, global[provider.providerID], authenticationCollector.IsGlobal(provider.providerID))
	}
}

// testAuthenticationProvider is TestAuthenticationProvider.
type testAuthenticationProvider struct{ providerID string }

func (p *testAuthenticationProvider) Applies(*http.Request) bool { return true }

func (p *testAuthenticationProvider) Authenticate(*http.Request) (sdk.Account, error) {
	return nil, nil
}

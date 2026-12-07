package authentication

import (
	"net/http"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Provider is AuthenticationProviderInterface.
type Provider interface {
	// Applies is applies(): whether the provider has credentials to check in r.
	Applies(r *http.Request) bool
	// Authenticate is authenticate(): the account, or nil when authentication failed.
	Authenticate(r *http.Request) (sdk.Account, error)
}

// FilterProvider is AuthenticationProviderFilterInterface.
type FilterProvider interface {
	// AppliesToRoutedRequest is appliesToRoutedRequest().
	AppliesToRoutedRequest(r *http.Request, authenticated bool) bool
}

// ChallengeProvider is AuthenticationProviderChallengeInterface.
type ChallengeProvider interface {
	// ChallengeException is challengeException(): an error that asks the client for
	// credentials, or nil.
	ChallengeException(r *http.Request, previous error) error
}

// Entry is one provider with its ID, in priority order.
type Entry struct {
	ID       string
	Provider Provider
}

// Collector is AuthenticationCollector: the authentication_provider services by ID, with
// their priorities and whether they apply globally.
type Collector struct {
	providers      map[string]Provider
	providerOrders map[int][]Entry
	sorted         []Entry
	global         map[string]bool
}

// NewCollector is new AuthenticationCollector().
func NewCollector() *Collector {
	return &Collector{providers: map[string]Provider{}, providerOrders: map[int][]Entry{}, global: map[string]bool{}}
}

// AddProvider is addProvider().
func (c *Collector) AddProvider(provider Provider, providerID string, priority int, global bool) {
	c.providers[providerID] = provider
	// $this->providerOrders[$priority][$provider_id] = $provider: a repeated ID keeps its
	// position and takes the new provider.
	order := c.providerOrders[priority]
	replaced := false
	for i := range order {
		if order[i].ID == providerID {
			order[i].Provider = provider
			replaced = true
		}
	}
	if !replaced {
		order = append(order, Entry{providerID, provider})
	}
	c.providerOrders[priority] = order
	// Force the providers to be re-sorted.
	c.sorted = nil
	if global {
		c.global[providerID] = true
	}
}

// IsGlobal is isGlobal().
func (c *Collector) IsGlobal(providerID string) bool { return c.global[providerID] }

// Provider is getProvider(): nil when there is none.
func (c *Collector) Provider(providerID string) Provider { return c.providers[providerID] }

// SortedProviders is getSortedProviders(): highest priority first (krsort, then
// array_merge, so an ID listed under two priorities keeps its first position and its last
// provider).
func (c *Collector) SortedProviders() []Entry {
	if c.sorted == nil {
		keys := make([]int, 0, len(c.providerOrders))
		for k := range c.providerOrders {
			keys = append(keys, k)
		}
		sort.Sort(sort.Reverse(sort.IntSlice(keys)))
		index := map[string]int{}
		sorted := []Entry{}
		for _, k := range keys {
			for _, e := range c.providerOrders[k] {
				if i, ok := index[e.ID]; ok {
					sorted[i].Provider = e.Provider
					continue
				}
				index[e.ID] = len(sorted)
				sorted = append(sorted, e)
			}
		}
		c.sorted = sorted
	}
	return c.sorted
}

// Manager is AuthenticationManager: it authenticates a request with the first provider
// that applies, and decides whether a provider may be used on the matched route.
type Manager struct {
	Collector *Collector
	// RouteOptions returns the options of the route r was matched to (the request's
	// _route_object attribute); ok is false for a request without a route. Nil: never routed.
	RouteOptions func(r *http.Request) (options *phparray.Array, ok bool)
}

// NewManager is new AuthenticationManager($auth_collector).
func NewManager(collector *Collector) *Manager { return &Manager{Collector: collector} }

// Applies is applies().
func (m *Manager) Applies(r *http.Request) bool {
	_, ok := m.provider(r)
	return ok
}

// Authenticate is authenticate(): nil when no provider applies.
func (m *Manager) Authenticate(r *http.Request) (sdk.Account, error) {
	id, ok := m.provider(r)
	if !ok {
		return nil, nil
	}
	p := m.Collector.Provider(id)
	if p == nil {
		return nil, nil
	}
	return p.Authenticate(r)
}

// AppliesToRoutedRequest is appliesToRoutedRequest().
func (m *Manager) AppliesToRoutedRequest(r *http.Request, authenticated bool) bool {
	if authenticated {
		id, _ := m.provider(r)
		return m.applyFilter(r, authenticated, id)
	}
	for _, e := range m.Collector.SortedProviders() {
		if m.applyFilter(r, authenticated, e.ID) {
			return true
		}
	}
	return false
}

// ChallengeException is challengeException(): nil when no provider challenges.
func (m *Manager) ChallengeException(r *http.Request, previous error) error {
	if id := m.challenger(r); id != "" {
		if c, ok := m.Collector.Provider(id).(ChallengeProvider); ok {
			return c.ChallengeException(r, previous)
		}
	}
	return nil
}

// provider is getProvider(): the ID of the first provider that applies.
func (m *Manager) provider(r *http.Request) (string, bool) {
	for _, e := range m.Collector.SortedProviders() {
		if e.Provider.Applies(r) {
			return e.ID, true
		}
	}
	return "", false
}

// challenger is getChallenger().
func (m *Manager) challenger(r *http.Request) string {
	for _, e := range m.Collector.SortedProviders() {
		if _, ok := e.Provider.(ChallengeProvider); ok && !e.Provider.Applies(r) && m.applyFilter(r, false, e.ID) {
			return e.ID
		}
	}
	return ""
}

// applyFilter is applyFilter().
func (m *Manager) applyFilter(r *http.Request, authenticated bool, providerID string) bool {
	if f, ok := m.Collector.Provider(providerID).(FilterProvider); ok {
		return f.AppliesToRoutedRequest(r, authenticated)
	}
	return m.defaultFilter(r, providerID)
}

// defaultFilter is defaultFilter(): the route's _auth option lists the providers allowed
// on it; without one, only global providers apply.
func (m *Manager) defaultFilter(r *http.Request, providerID string) bool {
	if m.RouteOptions != nil {
		if options, ok := m.RouteOptions(r); ok && options != nil && options.Has("_auth") {
			// in_array($provider_id, $route->getOption('_auth')).
			if auth, ok := options.Value("_auth").(*phparray.Array); ok {
				for _, v := range auth.Values() {
					if phparray.LooseEqual(v, providerID) {
						return true
					}
				}
			}
			return false
		}
	}
	return m.Collector.IsGlobal(providerID)
}

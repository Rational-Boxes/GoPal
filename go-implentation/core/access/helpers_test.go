package access_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// testRoute is Symfony's Route as these tests build it: `new Route($path, $defaults,
// $requirements, $options)`.
//
// adapt: core/access reads routes through the access.Route interface (so it does not depend
// on core/routing, which is changing); the tests use this plain implementation of it.
type testRoute struct {
	path                            string
	defaults, requirements, options *phparray.Array
}

func newRoute(path string, defaults, requirements, options *phparray.Array) *testRoute {
	orNew := func(a *phparray.Array) *phparray.Array {
		if a == nil {
			return phparray.New()
		}
		return a
	}
	return &testRoute{path: path, defaults: orNew(defaults), requirements: orNew(requirements), options: orNew(options)}
}

func (r *testRoute) GetPath() string                  { return r.path }
func (r *testRoute) GetDefaults() *phparray.Array     { return r.defaults }
func (r *testRoute) GetRequirements() *phparray.Array { return r.requirements }
func (r *testRoute) GetOptions() *phparray.Array      { return r.options }

// option is $route->getOption($name).
func (r *testRoute) option(name string) any { return r.options.Value(name) }

// testAccount is a mock of AccountInterface: hasPermission() answers from a map (PHPUnit's
// willReturnMap; an unknown permission is NULL, which is falsy).
type testAccount struct {
	id          int64
	permissions map[string]bool
	asked       []string
}

var _ sdk.Account = (*testAccount)(nil)

func (a *testAccount) ID() int64             { return a.id }
func (a *testAccount) Roles() []string       { return nil }
func (a *testAccount) IsAuthenticated() bool { return a.id > 0 }
func (a *testAccount) HasPermission(p string) bool {
	a.asked = append(a.asked, p)
	return a.permissions[p]
}
func (a *testAccount) DisplayName() string { return "" }

// accessibleDouble is AccessibleTestingTrait::createAccessibleDouble(): an Accessible whose
// access('view', $this->account, TRUE) returns result.
type accessibleDouble struct {
	t       *testing.T
	account sdk.Account
	result  access.Result
}

func (d *accessibleDouble) Access(_ context.Context, operation string, account sdk.Account) access.Result {
	// Prophecy only answers the call it was told about.
	if operation != "view" || account != d.account {
		d.t.Errorf("unexpected access(%q, %v) on the accessible double", operation, account)
		return nil
	}
	return d.result
}

func createAccessibleDouble(t *testing.T, account sdk.Account, result access.Result) access.Accessible {
	return &accessibleDouble{t: t, account: account, result: result}
}

// assertResultEquals is assertEquals() on two access results: the same class, reason and
// cacheability.
func assertResultEquals(t *testing.T, want *access.AccessResult, got access.Result, extra ...any) {
	t.Helper()
	g, ok := got.(*access.AccessResult)
	if !ok {
		t.Errorf("result is %T, not an AccessResult %v", got, extra)
		return
	}
	assert.Equal(t, want.Kind(), g.Kind(), append([]any{"class"}, extra...)...)
	assert.Equal(t, want.Reason(), g.Reason(), append([]any{"reason"}, extra...)...)
	assert.Equal(t, want.CacheContexts(), g.CacheContexts(), append([]any{"cache contexts"}, extra...)...)
	assert.Equal(t, want.CacheTags(), g.CacheTags(), append([]any{"cache tags"}, extra...)...)
	assert.Equal(t, want.CacheMaxAge(), g.CacheMaxAge(), append([]any{"max-age"}, extra...)...)
}

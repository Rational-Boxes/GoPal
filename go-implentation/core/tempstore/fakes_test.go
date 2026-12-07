package tempstore_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/kv"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/tempstore"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// requestTime is the REQUEST_TIME of Request::createFromGlobals() in the PHP tests.
const requestTime int64 = 1700000000

// fakeAccount is the mocked AccountProxyInterface: isAnonymous() returns FALSE (a mock's
// default) and id() returns id.
type fakeAccount struct{ id int64 }

func (a fakeAccount) ID() int64                 { return a.id }
func (a fakeAccount) Roles() []string           { return nil }
func (a fakeAccount) IsAuthenticated() bool     { return true }
func (a fakeAccount) HasPermission(string) bool { return false }
func (a fakeAccount) DisplayName() string       { return "" }

// fakeScope is the request stack with one request (and a mocked session) and the current
// user.
type fakeScope struct{ user sdk.Account }

func (s fakeScope) CurrentUser(context.Context) sdk.Account   { return s.user }
func (s fakeScope) Session(context.Context) tempstore.Session { return nil }
func (s fakeScope) RequestTime(context.Context) int64         { return requestTime }

// setCall is one setWithExpire()/setWithExpireIfNotExists() call.
type setCall struct {
	key    string
	value  any
	expire int
}

// fakeKV is the mocked KeyValueStoreExpirableInterface. Unconfigured methods return zero
// values, as a PHPUnit mock does.
type fakeKV struct {
	kv.ExpirableStore
	t *testing.T

	// getKeys, when set, are the keys get() must be called with, in order.
	getKeys    []string
	getReturns []any
	getCalls   int

	setWithExpireCalls []setCall
	ifNotExistsReturns []bool
	ifNotExistsCalls   []setCall
	deleteCalls        []string
	collectionCalls    int
}

func (f *fakeKV) CollectionName() string { f.collectionCalls++; return "" }

func (f *fakeKV) Get(_ context.Context, key string) (any, error) {
	i := f.getCalls
	f.getCalls++
	if f.getKeys != nil {
		if i >= len(f.getKeys) || f.getKeys[i] != key {
			f.t.Errorf("get(%q): unexpected call %d", key, i)
		}
	}
	if i < len(f.getReturns) {
		return f.getReturns[i], nil
	}
	return nil, nil
}

func (f *fakeKV) SetWithExpire(_ context.Context, key string, value any, expire int) error {
	f.setWithExpireCalls = append(f.setWithExpireCalls, setCall{key, value, expire})
	return nil
}

func (f *fakeKV) SetWithExpireIfNotExists(_ context.Context, key string, value any, expire int) (bool, error) {
	i := len(f.ifNotExistsCalls)
	f.ifNotExistsCalls = append(f.ifNotExistsCalls, setCall{key, value, expire})
	if i < len(f.ifNotExistsReturns) {
		return f.ifNotExistsReturns[i], nil
	}
	if n := len(f.ifNotExistsReturns); n > 0 {
		return f.ifNotExistsReturns[n-1], nil
	}
	return false, nil
}

func (f *fakeKV) Delete(_ context.Context, key string) error {
	f.deleteCalls = append(f.deleteCalls, key)
	return nil
}

// fakeLock is the mocked LockBackendInterface: acquire() returns acquireReturn.
type fakeLock struct {
	acquireReturn bool
	acquired      []string
	waited        []string
	released      []string
}

func (l *fakeLock) Acquire(_ context.Context, name string, _ float64) (bool, error) {
	l.acquired = append(l.acquired, name)
	return l.acquireReturn, nil
}
func (l *fakeLock) LockMayBeAvailable(context.Context, string) (bool, error) { return false, nil }
func (l *fakeLock) Wait(_ context.Context, name string, _ int) (bool, error) {
	l.waited = append(l.waited, name)
	return false, nil
}
func (l *fakeLock) Release(_ context.Context, name string) error {
	l.released = append(l.released, name)
	return nil
}
func (l *fakeLock) ReleaseAll(context.Context, string) error { return nil }
func (l *fakeLock) LockID() string                           { return "" }

// expectStrings checks, when the test ends, that a mock method was called with exactly
// these arguments (PHPUnit's expects(exactly(n))->with()).
func expectStrings(t *testing.T, what string, got *[]string, want ...string) {
	t.Cleanup(func() {
		if want == nil {
			want = []string{}
		}
		g := *got
		if g == nil {
			g = []string{}
		}
		if !reflect.DeepEqual(g, want) {
			t.Errorf("%s calls: got %q, want %q", what, g, want)
		}
	})
}

// expectCount checks a call count when the test ends.
func expectCount(t *testing.T, what string, got *int, want int) {
	t.Cleanup(func() {
		if *got != want {
			t.Errorf("%s called %d times, want %d", what, *got, want)
		}
	})
}

package session_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// permAccount is a prophecy of AccountInterface for the permission tests: id() and
// getRoles() return what was set (a revealed prophecy's id() returns NULL, here 0).
type permAccount struct {
	id    int64
	roles []string
}

var _ sdk.Account = (*permAccount)(nil)

func (a *permAccount) ID() int64             { return a.id }
func (a *permAccount) Roles() []string       { return a.roles }
func (a *permAccount) IsAuthenticated() bool { return a.id > 0 }
func (a *permAccount) HasPermission(string) bool {
	return false
}
func (a *permAccount) DisplayName() string { return "" }

// assertPermissionsEqual is assertEquals() on two CalculatedPermissionsInterface objects:
// the same items (scope, identifier, permissions, admin flag) in the same order, and the
// same cacheability.
func assertPermissionsEqual(t *testing.T, want, got session.CalculatedPermissionsInterface, msg ...any) bool {
	t.Helper()
	if want == nil || got == nil {
		if want != got {
			t.Errorf("assertEquals failed %v: want %v, got %v", msg, want, got)
			return false
		}
		return true
	}
	ok := true
	wi, gi := want.Items(), got.Items()
	if len(wi) != len(gi) {
		ok = false
	} else {
		for i := range wi {
			if !itemsEqual(wi[i], gi[i]) {
				ok = false
			}
		}
	}
	if !slices.Equal(want.Scopes(), got.Scopes()) ||
		!slices.Equal(want.CacheContexts(), got.CacheContexts()) ||
		!slices.Equal(want.CacheTags(), got.CacheTags()) ||
		want.CacheMaxAge() != got.CacheMaxAge() {
		ok = false
	}
	if !ok {
		t.Errorf("assertEquals failed %v\n want: %s\n  got: %s", msg, describePermissions(want), describePermissions(got))
	}
	return ok
}

func itemsEqual(a, b *session.CalculatedPermissionsItem) bool {
	return a.Scope() == b.Scope() && a.Identifier() == b.Identifier() && a.IsAdmin() == b.IsAdmin() &&
		slices.Equal(a.Permissions(), b.Permissions())
}

func describePermissions(p session.CalculatedPermissionsInterface) string {
	s := "items["
	for _, it := range p.Items() {
		s += sprintItem(it)
	}
	return s + "] contexts" + sprint(p.CacheContexts()) + " tags" + sprint(p.CacheTags()) + " max-age " + sprint(p.CacheMaxAge())
}

func sprintItem(it *session.CalculatedPermissionsItem) string {
	return sprint(it.Scope()) + "/" + sprint(it.Identifier()) + sprint(it.Permissions()) + " admin=" + sprint(it.IsAdmin()) + "; "
}

func sprint(v any) string { return fmt.Sprintf("%v", v) }

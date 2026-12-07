package access_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

type fixedAccessible struct{ r access.Result }

func (f fixedAccessible) Access(context.Context, string, sdk.Account) access.Result { return f.r }

// TestAccessGroupAndMatchesPHP pins AccessGroupAnd::access() as Drupal 11.4.14 behaves (run on
// the reference site): it starts from neutral and skips the first dependency, so a group is
// never allowed and ignores a forbidden first member.
func TestAccessGroupAndMatchesPHP(t *testing.T) {
	cases := []struct {
		name string
		deps []access.Result
		want string
	}{
		{"[allowed]", []access.Result{access.Allowed()}, "neutral"},
		{"[allowed, allowed]", []access.Result{access.Allowed(), access.Allowed()}, "neutral"},
		{"[forbidden]", []access.Result{access.Forbidden()}, "neutral"},
		{"[forbidden, allowed]", []access.Result{access.Forbidden(), access.Allowed()}, "neutral"},
	}
	for _, c := range cases {
		g := &access.AccessGroupAnd{}
		for _, d := range c.deps {
			g.AddDependency(fixedAccessible{d})
		}
		r := g.Access(context.Background(), "view", nil)
		got := "neutral"
		if r.IsAllowed() {
			got = "allowed"
		} else if r.IsForbidden() {
			got = "forbidden"
		}
		assert.Equal(t, c.want, got, c.name)
	}
}

package user_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
)

// fakeAccount is an account with an ID; 0 is anonymous.
type fakeAccount struct{ uid int64 }

func (a fakeAccount) ID() int64                 { return a.uid }
func (a fakeAccount) Roles() []string           { return nil }
func (a fakeAccount) IsAuthenticated() bool     { return a.uid > 0 }
func (a fakeAccount) HasPermission(string) bool { return false }
func (a fakeAccount) DisplayName() string       { return "" }

// fakeURLs renders a route as "route?params&options".
type fakeURLs struct{}

func (fakeURLs) GenerateFromRoute(_ context.Context, name string, parameters, options *phparray.Array) (string, error) {
	u := "http://example.com/" + name
	if parameters.Len() > 0 {
		u += "/" + phparray.ScalarString(parameters.Value("user"))
	}
	if !phparray.ToBool(options.Value("absolute")) {
		u += "#relative"
	}
	return u, nil
}

// TestAccessDeniedSubscriber: the redirects of on403() for each route, anonymous and
// authenticated, and no response for other routes, other statuses or other formats.
func TestAccessDeniedSubscriber(t *testing.T) {
	cases := []struct {
		route    string
		uid      int64
		status   int
		format   string
		location string
	}{
		{"user.login", 3, 403, "", "http://example.com/entity.user.canonical/3"},
		{"user.register", 3, 403, "", "http://example.com/entity.user.edit_form/3"},
		{"user.page", 3, 403, "", ""},
		{"user.logout", 3, 403, "", ""},
		{"user.page", 0, 403, "", "http://example.com/user.login"},
		{"user.logout", 0, 403, "", "http://example.com/<front>"},
		{"user.logout.confirm", 0, 403, "", "http://example.com/<front>"},
		{"user.login", 0, 403, "", ""},
		{"system.admin", 0, 403, "", ""},
		{"user.login", 3, 404, "", ""},
		{"user.login", 3, 403, "json", ""},
	}
	for _, tc := range cases {
		request := routing.NewRequest()
		request.Attributes.Set(routing.RouteNameAttribute, tc.route)
		request.Attributes.Set(routing.RouteObjectAttribute, &routing.Route{Path: "/x"})
		if tc.format != "" {
			request.SetRequestFormat(tc.format)
		}
		event := eventsubscriber.NewExceptionEvent(request, &routing.HTTPException{Status: tc.status})
		sub := user.AccessDeniedSubscriber{Account: fakeAccount{tc.uid}, URLs: fakeURLs{}}.Subscriber()
		if sub.Priority != 75 {
			t.Fatalf("priority %d", sub.Priority)
		}
		if err := sub.OnException(context.Background(), event); err != nil {
			t.Fatal(err)
		}
		got := ""
		if r, ok := event.Response().(*eventsubscriber.RedirectResponse); ok {
			if r.Status != http.StatusFound {
				t.Errorf("%+v: status %d", tc, r.Status)
			}
			got = r.TargetURL
		}
		if got != tc.location {
			t.Errorf("%+v: redirect %q, want %q", tc, got, tc.location)
		}
	}
}

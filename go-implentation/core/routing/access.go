package routing

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// AccessCheck is an access checker for one route requirement (an access_check service with
// applies_to): whether account may use route with params. value is the requirement's value.
type AccessCheck func(ctx context.Context, route *Route, params *phparray.Array, account sdk.Account, value string) (bool, error)

// AccessManager is Drupal\Core\Access\AccessManager: a route is accessible when every
// access requirement allows it (the "ALL" conjunction). A requirement without a checker
// denies access, so routes whose checks are not ported stay closed.
//
// Requirements not starting with "_" are path placeholder patterns, and _format, _method,
// _module_dependencies and _csrf_token are not access checks here: _csrf_token is checked
// when a request is handled (CheckCSRF), since links to such routes carry the token.
type AccessManager struct {
	Checks map[string]AccessCheck
	// CSRF validates the token query argument of _csrf_token routes.
	CSRF interface {
		Validate(ctx context.Context, token, value string) bool
	}
}

var notAccessChecks = map[string]bool{"_format": true, "_method": true, "_module_dependencies": true, "_csrf_token": true, "_content_type_format": true}

// DefaultChecks are the access checks of core and the system and user modules that need no
// services: _access, _permission and _user_is_logged_in.
func DefaultChecks() map[string]AccessCheck {
	return map[string]AccessCheck{
		// DefaultAccessCheck.
		"_access": func(_ context.Context, _ *Route, _ *phparray.Array, _ sdk.Account, value string) (bool, error) {
			return value == "TRUE", nil
		},
		// PermissionAccessCheck: "a+b" is either, "a,b" both.
		"_permission": func(_ context.Context, _ *Route, _ *phparray.Array, account sdk.Account, value string) (bool, error) {
			if strings.Contains(value, "+") {
				for _, p := range strings.Split(value, "+") {
					if account.HasPermission(strings.TrimSpace(p)) {
						return true, nil
					}
				}
				return false, nil
			}
			for _, p := range strings.Split(value, ",") {
				if !account.HasPermission(strings.TrimSpace(p)) {
					return false, nil
				}
			}
			return true, nil
		},
		// LoginStatusCheck.
		"_user_is_logged_in": func(_ context.Context, _ *Route, _ *phparray.Array, account sdk.Account, value string) (bool, error) {
			return (value == "TRUE") == account.IsAuthenticated(), nil
		},
	}
}

// Check is check(): whether account may use the route with params.
func (m *AccessManager) Check(ctx context.Context, route *Route, params *phparray.Array, account sdk.Account) (bool, error) {
	if params == nil {
		params = phparray.New()
	}
	checked := false
	for k, v := range route.Requirements.All() {
		name := phparray.ScalarString(k)
		if !strings.HasPrefix(name, "_") || notAccessChecks[name] {
			continue
		}
		check, ok := m.Checks[name]
		if !ok {
			return false, nil
		}
		allowed, err := check(ctx, route, params, account, phparray.ScalarString(v))
		if err != nil || !allowed {
			return false, err
		}
		checked = true
	}
	// A route with no access requirement is denied (AccessResult::neutral()).
	return checked, nil
}

// CheckNamedRoute is checkNamedRoute().
func (m *AccessManager) CheckNamedRoute(ctx context.Context, router *Router, name string, params *phparray.Array, account sdk.Account) (bool, error) {
	if name == "<front>" || name == "<none>" || name == "<nolink>" || name == "<current>" {
		return true, nil
	}
	route := router.Route(name)
	if route == nil {
		return false, nil
	}
	return m.Check(ctx, route, params, account)
}

// CheckCSRF is CsrfAccessCheck: a _csrf_token route needs the token of its path in the
// token query argument.
func (m *AccessManager) CheckCSRF(ctx context.Context, route *Route, path, token string) bool {
	if _, ok := route.Requirement("_csrf_token"); !ok {
		return true
	}
	return m.CSRF != nil && token != "" && m.CSRF.Validate(ctx, token, strings.TrimPrefix(path, "/"))
}

// ParamsArray is a match's raw parameters as an array.
func (m *Match) ParamsArray() *phparray.Array {
	out := phparray.New()
	for _, v := range m.Route.variables {
		out.Set(v, m.Parameters[v])
	}
	return out
}

// TitleResolver is Drupal\Core\Controller\TitleResolver: a route's _title_callback, or its
// _title.
type TitleResolver struct {
	// Callbacks are the _title_callback implementations by their PHP names.
	Callbacks map[string]func(ctx context.Context, match *Match) (any, error)
}

// Title is getTitle(): nil when the route has none.
func (t *TitleResolver) Title(ctx context.Context, match *Match) (any, error) {
	if cb := match.Route.Default("_title_callback"); cb != "" {
		if fn, ok := t.Callbacks[cb]; ok {
			return fn(ctx, match)
		}
		return nil, nil
	}
	if title := match.Route.Default("_title"); title != "" {
		return crender.NewFormattableMarkup(title, nil), nil
	}
	return nil, nil
}

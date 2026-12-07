package user

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// PermissionAccessCheck is Drupal\user\Access\PermissionAccessCheck, the access check of the
// _permission requirement (access_check.permission).
type PermissionAccessCheck struct{}

var _ access.Check = PermissionAccessCheck{}

// Access is access() as an access.Check.
func (c PermissionAccessCheck) Access(_ context.Context, args *access.Arguments) (access.Result, error) {
	return c.AccessRoute(args.Route, args.Account), nil
}

// AccessRoute is access($route, $account).
func (PermissionAccessCheck) AccessRoute(route access.Route, account sdk.Account) *access.AccessResult {
	value, ok := route.GetRequirements().Get("_permission")
	if !ok || value == nil {
		return access.Neutral()
	}
	permission := phparray.ScalarString(value)
	// Allow to conjunct the permissions with OR ('+') or AND (',').
	if split := strings.Split(permission, ","); len(split) > 1 {
		return access.AllowedIfHasPermissions(account, split, "AND")
	}
	return access.AllowedIfHasPermissions(account, strings.Split(permission, "+"), "OR")
}

// LoginStatusCheck is Drupal\user\Access\LoginStatusCheck, the access check of the
// _user_is_logged_in requirement (access_check.user.login_status).
type LoginStatusCheck struct{}

var _ access.Check = LoginStatusCheck{}

// Access is access() as an access.Check.
func (c LoginStatusCheck) Access(_ context.Context, args *access.Arguments) (access.Result, error) {
	return c.AccessRoute(args.Account, args.Route), nil
}

// AccessRoute is access($account, $route).
func (LoginStatusCheck) AccessRoute(account sdk.Account, route access.Route) *access.AccessResult {
	requiredStatus := filterValidateBoolean(phparray.ScalarString(route.GetRequirements().Value("_user_is_logged_in")))
	actualStatus := account.IsAuthenticated()
	result := access.AllowedIf(requiredStatus == actualStatus).AddCacheContexts([]string{"user.roles:authenticated"})
	if !result.IsAllowed() {
		if requiredStatus {
			result.SetReason("This route can only be accessed by authenticated users.")
		} else {
			result.SetReason("This route can only be accessed by anonymous users.")
		}
	}
	return result
}

// filterValidateBoolean is filter_var($value, FILTER_VALIDATE_BOOLEAN): "1", "true", "on" and
// "yes" (any case, surrounding white space ignored) are true; anything else is false.
func filterValidateBoolean(value string) bool {
	switch strings.ToLower(strings.Trim(value, " \t\n\r\v\x00")) {
	case "1", "true", "on", "yes":
		return true
	}
	return false
}

package site

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// This file is the container wiring of Drupal's access services: csrf_token
// (CsrfTokenGenerator), the route processor that adds CSRF tokens to links
// (route_processor_csrf), the access_check.* services and access_manager.

// Service IDs of the access checks (the access_check tagged services).
const (
	accessCheckDefault  = "access_check.default"
	accessCheckCustom   = "access_check.custom"
	accessCheckCSRF     = "access_check.csrf"
	accessCheckEntity   = "access_check.entity"
	accessCheckPerm     = "access_check.permission"
	accessCheckLogin    = "access_check.user.login_status"
	accessCheckRegister = "access_check.user.register"
	accessCheckUnported = "gopal.access_check.unported"
	accessCheckCron     = "access_check.cron"
	// userRegisterSetting is user.settings register (the standard profile's value);
	// registerAdminsOnly is UserInterface::REGISTER_ADMINISTRATORS_ONLY.
	userRegisterSetting = "admin_only"
	registerAdminsOnly  = "admin_only"
)

// buildCSRF is the csrf_token service: tokens keyed by the seed in the request's session
// (session.SeedStore, so tokens of existing sessions stay valid), the private key and the
// hash salt.
func (s *Site) buildCSRF() {
	s.CSRF = &access.CsrfTokenGenerator{
		PrivateKey: access.PrivateKeyString(s.cfg.PrivateKey),
		SessionMetadata: func(ctx context.Context) access.MetadataBag {
			if sess := session.FromContext(ctx); sess != nil {
				return session.SeedStore{Session: sess}
			}
			return nil
		},
		Settings: hashSalt(s.cfg.HashSalt),
	}
	s.csrfTokens = csrfTokens{generator: s.CSRF, site: s}
}

// hashSalt is Settings::getHashSalt() of the site's configuration.
type hashSalt string

// HashSalt returns the salt; an empty one is site.ErrMissingHashSalt, as in Drupal.
func (h hashSalt) HashSalt() (string, error) {
	if h == "" {
		return "", site.ErrMissingHashSalt
	}
	return string(h), nil
}

// csrfTokens is the csrf_token service with the signatures of the Form API, the URL
// generator and the machine name element, which cannot fail: a token that cannot be made
// is "" (logged), which never validates, and a token that cannot be checked is invalid.
type csrfTokens struct {
	generator *access.CsrfTokenGenerator
	site      *Site
}

// Get is get().
func (c csrfTokens) Get(ctx context.Context, value string) string {
	token, err := c.generator.Get(ctx, value)
	if err != nil && !errors.Is(err, access.ErrNoSession) {
		c.site.logError(ctx, "CSRF token generation failed", err)
	}
	return token
}

// Validate is validate().
func (c csrfTokens) Validate(ctx context.Context, token, value string) bool {
	ok, err := c.generator.Validate(ctx, token, value)
	if err != nil {
		c.site.logError(ctx, "CSRF token validation failed", err)
		return false
	}
	return ok
}

// csrfRouteProcessor is route_processor_csrf (RouteProcessorCsrf) as a routing outbound
// route processor.
type csrfRouteProcessor struct{ *access.RouteProcessorCsrf }

// ProcessOutbound is processOutbound().
func (p csrfRouteProcessor) ProcessOutbound(ctx context.Context, routeName string, route *routing.Route, parameters *phparray.Array, bubbleableMetadata *render.BubbleableMetadata) {
	p.RouteProcessorCsrf.ProcessOutbound(ctx, routeName, route, parameters, bubbleableMetadata)
}

// buildAccess is the access_manager service with the access checks of core and the ported
// modules, and AccessManager::setChecks() over the routes (Drupal runs it when the router is
// rebuilt).
func (s *Site) buildAccess() error {
	// The static checks by the requirement they apply to; Gopal's own dynamic check closes
	// the routes whose access checks are not ported.
	static := []struct {
		id           string
		check        access.Check
		requirement  string
		needsRequest bool
	}{
		{accessCheckDefault, access.DefaultAccessCheck{}, "_access", false},
		{accessCheckCustom, &access.CustomAccessCheck{CallableResolver: customAccessCallbacks{}}, "_custom_access", false},
		{accessCheckCSRF, &access.CsrfAccessCheck{CsrfToken: s.CSRF}, "_csrf_token", true},
		{accessCheckEntity, access.CheckFunc(s.entityAccess), "_entity_access", false},
		{accessCheckPerm, user.PermissionAccessCheck{}, "_permission", false},
		{accessCheckLogin, user.LoginStatusCheck{}, "_user_is_logged_in", false},
		{accessCheckRegister, access.CheckFunc(registerAccess), "_access_user_register", false},
		{accessCheckCron, access.CheckFunc(s.cronAccess), "_access_system_cron", false},
	}
	provider := access.NewCheckProvider([]string{accessCheckUnported})
	ported := map[string]bool{}
	for _, c := range static {
		provider.AddCheckService(c.id, c.check, []string{c.requirement}, c.needsRequest)
		ported[c.requirement] = true
	}
	provider.AddCheckService(accessCheckUnported, unportedAccessCheck{ported: ported}, nil, false)
	var routes []access.Route
	for _, route := range s.Router.RoutesByNames(nil).All() {
		routes = append(routes, route)
	}
	if err := provider.SetChecks(routes); err != nil {
		return err
	}
	s.Access = access.NewManager(access.RouteProviderFunc(func(name string) (access.Route, error) {
		route, err := s.Router.RouteByName(name)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", access.ErrRouteNotFound, err)
		}
		return route, nil
	}), accessParamConverter{s.paramConverters}, nil, nil, provider)
	s.routeAccess = routeAccess{manager: s.Access}
	return nil
}

// routeAccess is the access manager's checkNamedRoute() as local tasks, breadcrumbs and Url
// ask for it: whether access is allowed.
type routeAccess struct{ manager *access.Manager }

// CheckNamedRoute is checkNamedRoute().
func (a routeAccess) CheckNamedRoute(ctx context.Context, routeName string, parameters *phparray.Array, account sdk.Account) (bool, error) {
	result, err := a.manager.CheckNamedRoute(ctx, routeName, parameters, account)
	if err != nil {
		return false, err
	}
	return result.IsAllowed(), nil
}

// notAccessRequirements are route requirements that no access check applies to: Symfony's
// and the routing system's own (format, method and module dependency filters).
var notAccessRequirements = map[string]bool{"_format": true, "_method": true, "_module_dependencies": true, "_content_type_format": true}

// unportedAccessCheck is Gopal's: it applies to routes with an access requirement whose
// check is not ported (such as _access_theme or _entity_create_access) and is neutral, so
// such routes stay closed. Drupal has every check, so it has no counterpart.
type unportedAccessCheck struct{ ported map[string]bool }

// Applies is applies(): whether the route has a requirement without a ported check.
func (c unportedAccessCheck) Applies(route access.Route) bool {
	return c.unported(route) != ""
}

func (c unportedAccessCheck) unported(route access.Route) string {
	if route.GetRequirements() == nil {
		return ""
	}
	for k := range route.GetRequirements().All() {
		name := phparray.ScalarString(k)
		if strings.HasPrefix(name, "_") && !notAccessRequirements[name] && !c.ported[name] {
			return name
		}
	}
	return ""
}

// Access is access(): neutral.
func (c unportedAccessCheck) Access(_ context.Context, args *access.Arguments) (access.Result, error) {
	return access.Neutral("Gopal has not ported the " + c.unported(args.Route) + " access check."), nil
}

// customAccessCallbacks is the callable resolver of _custom_access. No _custom_access
// callback of the ported modules is ported yet (PrepareModulesEntityUninstallForm::checkAccess
// and UserPermissionsModuleSpecificForm::access): they resolve to a neutral result, so their
// routes stay closed, where Drupal's resolver would throw for an unknown callable.
type customAccessCallbacks map[string]access.CheckFunc

// CallableFromDefinition is getCallableFromDefinition().
func (c customAccessCallbacks) CallableFromDefinition(definition string) (access.CheckFunc, error) {
	if f, ok := c[strings.TrimPrefix(definition, `\`)]; ok {
		return f, nil
	}
	return func(context.Context, *access.Arguments) (access.Result, error) {
		return access.Neutral("Gopal has not ported the _custom_access callback " + definition + "."), nil
	}, nil
}

// entityAccess is EntityAccessCheck (access_check.entity) for the user entity, the only
// entity type ported: _entity_access "user.<operation>" asks UserAccessControlHandler about
// the route's upcast user parameter. A parameter that is not a user entity (not upcast) is
// neutral.
func (s *Site) entityAccess(_ context.Context, args *access.Arguments) (access.Result, error) {
	requirement := phparray.ScalarString(args.Route.GetRequirements().Value("_entity_access"))
	entityType, operation, _ := strings.Cut(requirement, ".")
	if entityType != "user" || args.Parameters == nil {
		return access.Neutral(), nil
	}
	target, ok := args.Parameters.Value(entityType).(*user.Account)
	if !ok || target == nil {
		return access.Neutral(), nil
	}
	return userAccess(target, operation, args.Account), nil
}

// userAccess is UserAccessControlHandler::checkAccess() for view, update and delete.
func userAccess(entity *user.Account, operation string, account sdk.Account) *access.AccessResult {
	// The anonymous user's profile can neither be viewed, updated nor deleted.
	if entity.UID == 0 {
		return access.Forbidden()
	}
	// Administrators can view/update/delete all user profiles.
	if account.HasPermission("administer users") {
		return access.Allowed().CachePerPermissions()
	}
	switch operation {
	case "view":
		// Only allow view access if the account is active.
		result := access.AllowedIfHasPermission(account, "access user profiles")
		if result.IsAllowed() {
			// adapt: the entity's cacheable dependency (its user:<id> tag) is added as a tag.
			active := access.AllowedIf(entity.Status).AddCacheTags([]string{fmt.Sprintf("user:%d", entity.UID)})
			result = result.And(active)
			result.SetReason("The 'access user profiles' permission is required and the user must be active.")
			if result.IsAllowed() {
				return result
			}
		}
		// Users can view own profiles at all times.
		return result.Or(access.AllowedIf(account.ID() == entity.UID).AddCacheContexts([]string{"user"}))
	case "update":
		// Users can always edit their own account.
		result := access.AllowedIf(account.ID() == entity.UID).CachePerUser()
		if !result.IsAllowed() {
			result.SetReason("Users can only update their own account, unless they have the 'administer users' permission.")
		}
		return result
	case "delete":
		// Users with 'cancel account' permission can cancel their own account.
		return access.AllowedIfHasPermission(account, "cancel account").
			And(access.AllowedIf(account.ID() == entity.UID).CachePerUser())
	}
	// No opinion.
	return access.Neutral()
}

// registerAccess is RegisterAccessCheck (access_check.user.register): registration by
// visitors, which user.settings register forbids in the standard profile.
func registerAccess(_ context.Context, args *access.Arguments) (access.Result, error) {
	return access.AllowedIf(!args.Account.IsAuthenticated() && userRegisterSetting != registerAdminsOnly).
		AddCacheTags([]string{"config:user.settings"}), nil
}

// quietCSRF is the csrf_token service for RouteProcessorCsrf, which logs the errors of
// get(): outside a request (no session) a link to a _csrf_token route gets no token, as
// before, without an error.
type quietCSRF struct{ *access.CsrfTokenGenerator }

// Get is get().
func (q quietCSRF) Get(ctx context.Context, value string) (string, error) {
	token, err := q.CsrfTokenGenerator.Get(ctx, value)
	if errors.Is(err, access.ErrNoSession) {
		return "", nil
	}
	return token, err
}

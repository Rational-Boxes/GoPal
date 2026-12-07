package site

import (
	"context"
	"net/http"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/authentication"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// This file is the container wiring of the current user: authentication (the
// authentication manager with user.authentication.cookie), current_user (an AccountProxy
// per request) and permission_checker (UserRolesAccessPolicy and SuperUserAccessPolicy).

// buildAuthentication is the authentication service with the cookie provider.
func (s *Site) buildAuthentication() {
	collector := authentication.NewCollector()
	if s.Users != nil {
		s.cookieAuth = &user.Cookie{
			SessionConfiguration: session.NewSessionConfiguration(nil),
			Users:                s.Users,
			Messenger:            messenger.Messenger{},
		}
		collector.AddProvider(s.cookieAuth, user.CookieProviderID, 0, true)
	}
	s.Authentication = authentication.NewManager(collector)
}

// authenticate is AuthenticationSubscriber::onKernelRequestAuthenticate(): the current user
// is the account the first applicable provider authenticates, or stays anonymous. ctx is
// the request scope, with the session and the messenger.
func (s *Site) authenticate(ctx context.Context, r *http.Request, current *session.AccountProxy) error {
	r = r.WithContext(ctx)
	if s.Authentication.Applies(r) {
		account, err := s.Authentication.Authenticate(r)
		if err != nil {
			return err
		}
		if account != nil {
			current.SetAccount(s.accountWithPermissions(ctx, account))
		}
	}
	// adapt: a session whose user is gone or blocked is ended here. Drupal ends a user's
	// sessions when the account is blocked or cancelled (SessionManager::delete()), which
	// Gopal cannot do yet: it has no user administration.
	var uid int64
	if sess := session.FromContext(ctx); sess != nil && sess.Get("uid", &uid) && uid > 0 && !current.IsAuthenticated() {
		sess.Invalidate()
	}
	return nil
}

// newCurrentUser is the request's current_user service: an AccountProxy holding the
// anonymous user until authentication sets the account.
func (s *Site) newCurrentUser(ctx context.Context) *session.AccountProxy {
	proxy := session.NewAccountProxy(nil)
	proxy.SetAccount(s.anonymous(ctx))
	return proxy
}

// currentUser is the request's AccountProxy.
func currentUser(ctx context.Context) *session.AccountProxy {
	if req := sdk.FromContext(ctx); req != nil {
		if proxy, ok := req.User.(*session.AccountProxy); ok {
			return proxy
		}
	}
	return nil
}

// anonymous is new AnonymousUserSession(), named after user.settings anonymous.
func (s *Site) anonymous(ctx context.Context) session.AccountInterface {
	anon := session.NewAnonymousUserSession()
	anon.AnonymousName = "Anonymous"
	return s.accountWithPermissions(ctx, anon)
}

// accountWithPermissions gives a UserSession the permission_checker service (UserSession
// reaches it through \Drupal::service() in PHP). Other accounts are used as they are.
func (s *Site) accountWithPermissions(ctx context.Context, account sdk.Account) session.AccountInterface {
	us, ok := account.(*session.UserSession)
	if !ok {
		if ai, ok := account.(session.AccountInterface); ok {
			return ai
		}
		us = &session.UserSession{UID: account.ID(), RoleIDs: account.Roles()}
	}
	if us.AnonymousName == "" {
		us.AnonymousName = "Anonymous"
	}
	us.PermissionChecker = permissionChecker{ctx: ctx, checker: s.permissionChecker(), site: s}
	return us
}

// permissionChecker is the permission_checker service with UserSession's signature: the
// request's context is bound, and an error is logged and denies the permission.
type permissionChecker struct {
	ctx     context.Context
	checker *session.PermissionChecker
	site    *Site
}

// HasPermission is hasPermission().
func (p permissionChecker) HasPermission(permission string, account sdk.Account) bool {
	ok, err := p.checker.HasPermission(p.ctx, permission, account)
	if err != nil {
		p.site.logError(p.ctx, "permission check failed", err)
		return false
	}
	return ok
}

// permissionChecker is the permission_checker service: the access policy processor with
// user.super_user_policy and user_roles_access_policy.
//
// adapt: both policies are CacheOptionalInterface, so Drupal keeps the result in its static
// caches only (per request). Gopal's services outlive a request; the policies are cheap, so
// the static caches are null caches and the permissions are calculated for each check. With
// nothing cached, switching the account for cache lookups has no effect, so the account
// switcher does nothing.
func (s *Site) permissionChecker() *session.PermissionChecker {
	processor := session.NewAccessPolicyProcessor(nullVariationCache{}, nullVariationCache{}, cache.NullBackend{}, noCurrentUser{}, noAccountSwitcher{})
	processor.AddAccessPolicy(session.SuperUserAccessPolicy{})
	processor.AddAccessPolicy(session.NewUserRolesAccessPolicy(s.roleLoader()))
	return session.NewPermissionChecker(processor)
}

type nullVariationCache struct{}

func (nullVariationCache) Get(context.Context, []string, cache.Dependency) (*cache.Item, error) {
	return nil, nil
}

func (nullVariationCache) Set(context.Context, []string, any, cache.Dependency, cache.Dependency) error {
	return nil
}

// noCurrentUser stands for current_user in the processor, which reads it only to decide
// whether to switch accounts around cache lookups.
type noCurrentUser struct{}

func (noCurrentUser) ID() int64 { return 0 }

type noAccountSwitcher struct{}

func (noAccountSwitcher) SwitchTo(sdk.Account) {}
func (noAccountSwitcher) SwitchBack()          {}

// roleLoader is the user_role storage (RoleStorage, over the user.role.* configuration);
// a site without a database has the fixed roles of roleStorage.
func (s *Site) roleLoader() session.RoleLoader {
	if s.entities != nil {
		if roles, err := s.entities.roles(); err == nil {
			return roles
		}
	}
	return roleStorage{}
}

// roleStorage is the user_role storage of a site without a database: the anonymous and
// authenticated roles, which grant no permission, and the standard profile's
// administrator role (is_admin); unknown roles are skipped (loadMultiple()).
type roleStorage struct{}

// LoadRoles is loadMultiple().
func (roleStorage) LoadRoles(_ context.Context, ids []string) ([]session.Role, error) {
	var roles []session.Role
	for _, id := range ids {
		switch id {
		case session.AnonymousRole, session.AuthenticatedRole:
			roles = append(roles, role{id: id})
		case user.AdminRole:
			roles = append(roles, role{id: id, admin: true})
		}
	}
	return roles, nil
}

// role is a user_role config entity.
type role struct {
	id    string
	admin bool
}

func (r role) Permissions() []string { return []string{} }
func (r role) IsAdmin() bool         { return r.admin }

// CacheContexts, CacheTags and CacheMaxAge are its cacheability (config:user.role.<id>).
func (r role) CacheContexts() []string { return []string{} }
func (r role) CacheTags() []string     { return []string{"config:user.role." + r.id} }
func (r role) CacheMaxAge() int        { return cache.Permanent }

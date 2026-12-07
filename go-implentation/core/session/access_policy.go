package session

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// AccessPolicyInterface is Drupal\Core\Session\AccessPolicyInterface.
//
// adapt: PHP's AccessPolicyBase::calculatePermissions() reads $this->getPersistentCacheContexts(),
// a virtual call Go's embedding cannot make. A policy that embeds AccessPolicyBase and
// overrides PersistentCacheContexts starts its CalculatePermissions with
// BaseCalculatePermissions(policy), which is parent::calculatePermissions().
type AccessPolicyInterface interface {
	// Applies is applies().
	Applies(scope string) bool
	// CalculatePermissions is calculatePermissions().
	CalculatePermissions(ctx context.Context, account sdk.Account, scope string) (*RefinableCalculatedPermissions, error)
	// AlterPermissions is alterPermissions().
	AlterPermissions(ctx context.Context, account sdk.Account, scope string, calculated *RefinableCalculatedPermissions) error
	// PersistentCacheContexts is getPersistentCacheContexts().
	PersistentCacheContexts() []string
}

// AccessPolicyBase is Drupal\Core\Session\AccessPolicyBase, to embed: it applies to the
// drupal scope, adds nothing, alters nothing and has no persistent cache contexts.
type AccessPolicyBase struct{}

// Applies is applies().
func (AccessPolicyBase) Applies(scope string) bool { return scope == ScopeDrupal }

// CalculatePermissions is calculatePermissions() for a policy without persistent cache
// contexts; see BaseCalculatePermissions.
func (AccessPolicyBase) CalculatePermissions(context.Context, sdk.Account, string) (*RefinableCalculatedPermissions, error) {
	return NewRefinableCalculatedPermissions(), nil
}

// AlterPermissions is alterPermissions().
func (AccessPolicyBase) AlterPermissions(context.Context, sdk.Account, string, *RefinableCalculatedPermissions) error {
	return nil
}

// PersistentCacheContexts is getPersistentCacheContexts().
func (AccessPolicyBase) PersistentCacheContexts() []string { return []string{} }

// BaseCalculatePermissions is AccessPolicyBase::calculatePermissions() for policy: empty
// permissions carrying the policy's persistent cache contexts.
func BaseCalculatePermissions(policy AccessPolicyInterface) *RefinableCalculatedPermissions {
	r := NewRefinableCalculatedPermissions()
	r.AddCacheContexts(policy.PersistentCacheContexts())
	return r
}

// ErrAccessPolicyScope is AccessPolicyScopeException, matched with errors.Is.
var ErrAccessPolicyScope = errors.New("access policy scope exception")

// AccessPolicyScopeError is an AccessPolicyScopeException with its message.
type AccessPolicyScopeError struct{ Message string }

func (e *AccessPolicyScopeError) Error() string { return e.Message }

// Is makes errors.Is(err, ErrAccessPolicyScope) true.
func (e *AccessPolicyScopeError) Is(target error) bool { return target == ErrAccessPolicyScope }

// className is get_class(): a policy may name its PHP class with ClassName().
func className(v any) string {
	if c, ok := v.(interface{ ClassName() string }); ok {
		return c.ClassName()
	}
	return fmt.Sprintf("%T", v)
}

// VariationCacheInterface is the part of Drupal\Core\Cache\VariationCacheInterface the
// processor uses; *cache.VariationCache implements it.
type VariationCacheInterface interface {
	Get(ctx context.Context, keys []string, initial cache.Dependency) (*cache.Item, error)
	Set(ctx context.Context, keys []string, data any, cacheability, initial cache.Dependency) error
}

// StaticCache is the part of CacheBackendInterface the processor and the permissions hash
// generator use (cache.static); every cache.Backend implements it.
type StaticCache interface {
	Get(ctx context.Context, cid string, allowInvalid bool) (*cache.Item, error)
	Set(ctx context.Context, cid string, data any, expire int64, tags []string) error
}

// AccountSwitcherInterface is Drupal\Core\Session\AccountSwitcherInterface.
type AccountSwitcherInterface interface {
	SwitchTo(account sdk.Account)
	SwitchBack()
}

// AccessPolicyProcessorInterface is Drupal\Core\Session\AccessPolicyProcessorInterface.
type AccessPolicyProcessorInterface interface {
	// ProcessAccessPolicies is processAccessPolicies(); scope "" is ScopeDrupal.
	ProcessAccessPolicies(ctx context.Context, account sdk.Account, scope string) (CalculatedPermissionsInterface, error)
}

// AccessPolicyProcessor is Drupal\Core\Session\AccessPolicyProcessor: it runs the access
// policies for an account and scope, and caches the result in a persistent and a static
// variation cache.
//
// adapt: PHP isolates the account switch in a Fiber when called from inside one; Go has no
// fibers, and a switch made here is undone before returning.
type AccessPolicyProcessor struct {
	variationCache  VariationCacheInterface
	variationStatic VariationCacheInterface
	static          StaticCache
	currentUser     interface{ ID() int64 }
	accountSwitcher AccountSwitcherInterface

	accessPolicies []AccessPolicyInterface
}

var _ AccessPolicyProcessorInterface = (*AccessPolicyProcessor)(nil)

// NewAccessPolicyProcessor is `new AccessPolicyProcessor($variation_cache,
// $variation_static, $static, $current_user, $account_switcher)`.
func NewAccessPolicyProcessor(variationCache, variationStatic VariationCacheInterface, static StaticCache, currentUser interface{ ID() int64 }, accountSwitcher AccountSwitcherInterface) *AccessPolicyProcessor {
	return &AccessPolicyProcessor{variationCache: variationCache, variationStatic: variationStatic, static: static, currentUser: currentUser, accountSwitcher: accountSwitcher}
}

// AddAccessPolicy is addAccessPolicy().
func (p *AccessPolicyProcessor) AddAccessPolicy(policy AccessPolicyInterface) {
	p.accessPolicies = append(p.accessPolicies, policy)
}

// ProcessAccessPolicies is processAccessPolicies() (doProcessAccessPolicies()).
func (p *AccessPolicyProcessor) ProcessAccessPolicies(ctx context.Context, account sdk.Account, scope string) (result CalculatedPermissionsInterface, err error) {
	if scope == "" {
		scope = ScopeDrupal
	}
	persistentContexts, err := p.persistentCacheContexts(ctx, scope)
	if err != nil {
		return nil, err
	}
	initial := cache.NewCacheableMetadata().AddCacheContexts(persistentContexts)
	cacheKeys := []string{"access_policies", scope}

	// Whether to switch the user account during cache storage and retrieval: permissions
	// may vary by the user cache context or one of its children, which is read from the
	// current user.
	switchAccount := false
	if p.currentUser.ID() != account.ID() {
		for _, c := range persistentContexts {
			if root, _, _ := strings.Cut(c, "."); root == "user" {
				switchAccount = true
				p.accountSwitcher.SwitchTo(account)
				break
			}
		}
	}
	if switchAccount {
		defer p.accountSwitcher.SwitchBack()
	}

	// Retrieve the permissions from the static cache if available.
	if it, err := p.variationStatic.Get(ctx, cacheKeys, initial); err != nil {
		return nil, err
	} else if it != nil {
		if cp, ok := it.Data.(CalculatedPermissionsInterface); ok {
			return cp, nil
		}
	}
	needsPersistent := p.needsPersistentCache()
	// Retrieve the permissions from the persistent cache if available.
	if needsPersistent {
		it, err := p.variationCache.Get(ctx, cacheKeys, initial)
		if err != nil {
			return nil, err
		}
		if it != nil {
			if cp, ok := it.Data.(CalculatedPermissionsInterface); ok {
				cacheability := cache.CreateFromObject(cp)
				calculated := NewCalculatedPermissions(cp)
				if err := p.variationStatic.Set(ctx, cacheKeys, calculated, cacheability, initial); err != nil {
					return nil, err
				}
				return calculated, nil
			}
		}
	}

	// Build mode: every access policy adds its initial data.
	calculated := NewRefinableCalculatedPermissions()
	for _, policy := range p.accessPolicies {
		if !policy.Applies(scope) {
			continue
		}
		policyPermissions, err := policy.CalculatePermissions(ctx, account, scope)
		if err != nil {
			return nil, err
		}
		if !validateScope(scope, policyPermissions) {
			return nil, &AccessPolicyScopeError{Message: fmt.Sprintf(`The access policy "%s" returned permissions for scopes other than "%s".`, className(policy), scope)}
		}
		calculated = calculated.Merge(policyPermissions)
	}
	// Alter mode: every access policy may alter the complete build.
	for _, policy := range p.accessPolicies {
		if !policy.Applies(scope) {
			continue
		}
		if err := policy.AlterPermissions(ctx, account, scope, calculated); err != nil {
			return nil, err
		}
		if !validateScope(scope, calculated) {
			return nil, &AccessPolicyScopeError{Message: fmt.Sprintf(`The access policy "%s" altered permissions in a scope other than "%s".`, className(policy), scope)}
		}
	}
	// A cache tag to flush the calculated permissions easily.
	calculated.AddCacheTags([]string{"access_policies"})

	cacheability := cache.CreateFromObject(calculated)
	if needsPersistent {
		if err := p.variationCache.Set(ctx, cacheKeys, calculated, cacheability, initial); err != nil {
			return nil, err
		}
	}
	immutable := NewCalculatedPermissions(calculated)
	if err := p.variationStatic.Set(ctx, cacheKeys, immutable, cacheability, initial); err != nil {
		return nil, err
	}
	return immutable, nil
}

// persistentCacheContexts is getPersistentCacheContexts().
func (p *AccessPolicyProcessor) persistentCacheContexts(ctx context.Context, scope string) ([]string, error) {
	cid := "access_policies:access_policy_processor:contexts:" + scope
	// Retrieve the contexts from the regular static cache if available.
	it, err := p.static.Get(ctx, cid, false)
	if err != nil {
		return nil, err
	}
	if it != nil {
		if contexts, ok := it.Data.([]string); ok {
			return contexts, nil
		}
	}
	contexts := []string{}
	for _, policy := range p.accessPolicies {
		if policy.Applies(scope) {
			contexts = append(contexts, policy.PersistentCacheContexts()...)
		}
	}
	// Store the contexts in the regular static cache.
	if err := p.static.Set(ctx, cid, contexts, cache.Permanent, nil); err != nil {
		return nil, err
	}
	return contexts, nil
}

// validateScope is validateScope().
func validateScope(scope string, calculated CalculatedPermissionsInterface) bool {
	scopes := calculated.Scopes()
	return len(scopes) == 0 || (len(scopes) == 1 && scopes[0] == scope)
}

// needsPersistentCache is needsPersistentCache(): unless every policy is CacheOptional.
func (p *AccessPolicyProcessor) needsPersistentCache() bool {
	for _, policy := range p.accessPolicies {
		if _, ok := policy.(cache.CacheOptional); !ok {
			return true
		}
	}
	return false
}

// SuperUserAccessPolicy is Drupal\Core\Session\SuperUserAccessPolicy: user 1 is an admin.
type SuperUserAccessPolicy struct{ AccessPolicyBase }

var (
	_ AccessPolicyInterface = SuperUserAccessPolicy{}
	_ cache.CacheOptional   = SuperUserAccessPolicy{}
)

// CacheOptional marks the policy as CacheOptionalInterface.
func (SuperUserAccessPolicy) CacheOptional() {}

// ClassName is get_class().
func (SuperUserAccessPolicy) ClassName() string { return `Drupal\Core\Session\SuperUserAccessPolicy` }

// CalculatePermissions is calculatePermissions().
func (p SuperUserAccessPolicy) CalculatePermissions(_ context.Context, account sdk.Account, _ string) (*RefinableCalculatedPermissions, error) {
	calculated := BaseCalculatePermissions(p)
	if account.ID() != 1 {
		return calculated, nil
	}
	return calculated.AddItem(NewDrupalPermissionsItem([]string{}, true), false), nil
}

// PersistentCacheContexts is getPersistentCacheContexts().
func (SuperUserAccessPolicy) PersistentCacheContexts() []string {
	return []string{"user.is_super_user"}
}

// Role is the part of Drupal\user\RoleInterface the user roles policy reads.
type Role interface {
	cache.Dependency
	Permissions() []string
	IsAdmin() bool
}

// RoleLoader loads user roles: the user_role entity storage's loadMultiple(), with the
// roles in the order loaded.
type RoleLoader interface {
	LoadRoles(ctx context.Context, ids []string) ([]Role, error)
}

// UserRolesAccessPolicy is Drupal\Core\Session\UserRolesAccessPolicy: an account has its
// roles' permissions.
//
// adapt: PHP takes the entity type manager and asks it for the user_role storage; Go takes
// the role loader (core/entity does not exist yet).
type UserRolesAccessPolicy struct {
	AccessPolicyBase
	Roles RoleLoader
}

var (
	_ AccessPolicyInterface = (*UserRolesAccessPolicy)(nil)
	_ cache.CacheOptional   = (*UserRolesAccessPolicy)(nil)
)

// NewUserRolesAccessPolicy is `new UserRolesAccessPolicy($entity_type_manager)`.
func NewUserRolesAccessPolicy(roles RoleLoader) *UserRolesAccessPolicy {
	return &UserRolesAccessPolicy{Roles: roles}
}

// CacheOptional marks the policy as CacheOptionalInterface.
func (*UserRolesAccessPolicy) CacheOptional() {}

// ClassName is get_class().
func (*UserRolesAccessPolicy) ClassName() string { return `Drupal\Core\Session\UserRolesAccessPolicy` }

// CalculatePermissions is calculatePermissions().
func (p *UserRolesAccessPolicy) CalculatePermissions(ctx context.Context, account sdk.Account, _ string) (*RefinableCalculatedPermissions, error) {
	calculated := BaseCalculatePermissions(p)
	roles, err := p.Roles.LoadRoles(ctx, account.Roles())
	if err != nil {
		return nil, err
	}
	for _, role := range roles {
		calculated.AddItem(NewDrupalPermissionsItem(role.Permissions(), role.IsAdmin()), false).
			AddCacheableDependency(role)
	}
	return calculated, nil
}

// PersistentCacheContexts is getPersistentCacheContexts().
func (*UserRolesAccessPolicy) PersistentCacheContexts() []string { return []string{"user.roles"} }

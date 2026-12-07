package access

import (
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Result is AccessResultInterface: an access result that is allowed, forbidden or neutral,
// combinable with another one.
type Result interface {
	IsAllowed() bool
	IsForbidden() bool
	IsNeutral() bool
	// OrIf is orIf().
	OrIf(other Result) Result
	// AndIf is andIf().
	AndIf(other Result) Result
}

// ReasonResult is AccessResultReasonInterface: a result that may explain itself.
type ReasonResult interface {
	Result
	// Reason is getReason(); "" when there is none.
	Reason() string
}

// Kind tells the three AccessResult subclasses apart.
type Kind int

const (
	// KindNeutral is AccessResultNeutral (the zero value).
	KindNeutral Kind = iota
	// KindAllowed is AccessResultAllowed.
	KindAllowed
	// KindForbidden is AccessResultForbidden.
	KindForbidden
)

// AccessResult is Drupal\Core\Access\AccessResult and its three subclasses, told apart by
// Kind, with RefinableCacheableDependencyTrait's cacheability. Only the neutral and forbidden
// kinds are an AccessResultReasonInterface (HasReason).
//
// The zero value is `new AccessResultNeutral()`: no reason, no contexts or tags, permanent.
type AccessResult struct {
	kind     Kind
	reason   string
	contexts []string
	tags     []string
	// maxAge is stored as max-age+1, so the zero value means Permanent.
	maxAge int
}

var (
	_ Result           = (*AccessResult)(nil)
	_ cache.Dependency = (*AccessResult)(nil)
)

// NewNeutral is `new AccessResultNeutral($reason)`.
func NewNeutral(reason string) *AccessResult {
	return &AccessResult{kind: KindNeutral, reason: reason}
}

// NewForbidden is `new AccessResultForbidden($reason)`.
func NewForbidden(reason string) *AccessResult {
	return &AccessResult{kind: KindForbidden, reason: reason}
}

// Neutral is AccessResult::neutral($reason). PHP's optional reason is variadic here; only
// the first is used.
func Neutral(reason ...string) *AccessResult { return NewNeutral(first(reason)) }

// Allowed is AccessResult::allowed().
func Allowed() *AccessResult { return &AccessResult{kind: KindAllowed} }

// Forbidden is AccessResult::forbidden($reason).
func Forbidden(reason ...string) *AccessResult { return NewForbidden(first(reason)) }

func first(s []string) string {
	if len(s) > 0 {
		return s[0]
	}
	return ""
}

// AllowedIf is AccessResult::allowedIf(): allowed if condition holds, neutral with reason
// otherwise.
func AllowedIf(condition bool, reason ...string) *AccessResult {
	if condition {
		return Allowed()
	}
	return Neutral(reason...)
}

// ForbiddenIf is AccessResult::forbiddenIf($condition, $reason, $neutralReason).
func ForbiddenIf(condition bool, reasons ...string) *AccessResult {
	if condition {
		return Forbidden(first(reasons))
	}
	if len(reasons) > 1 {
		return Neutral(reasons[1])
	}
	return Neutral()
}

// AllowedIfHasPermission is AccessResult::allowedIfHasPermission().
func AllowedIfHasPermission(account sdk.Account, permission string) *AccessResult {
	r := AllowedIf(account.HasPermission(permission)).AddCacheContexts([]string{"user.permissions"})
	if r.HasReason() {
		r.SetReason("The '" + permission + "' permission is required.")
	}
	return r
}

// AllowedIfHasPermissions is AccessResult::allowedIfHasPermissions(); conjunction is "AND"
// (Drupal's default) or "OR".
func AllowedIfHasPermissions(account sdk.Account, permissions []string, conjunction string) *AccessResult {
	access := false
	if conjunction == "AND" && len(permissions) > 0 {
		access = true
		for _, p := range permissions {
			if !account.HasPermission(p) {
				access = false
				break
			}
		}
	} else {
		for _, p := range permissions {
			if account.HasPermission(p) {
				access = true
				break
			}
		}
	}
	var contexts []string
	if len(permissions) > 0 {
		contexts = []string{"user.permissions"}
	}
	r := AllowedIf(access).AddCacheContexts(contexts)
	if r.HasReason() {
		switch {
		case len(permissions) == 1:
			// PHP's $permission is the foreach variable, left at the last permission looked
			// at; with one permission that is the only one.
			r.SetReason("The '" + permissions[0] + "' permission is required.")
		case len(permissions) > 1:
			quoted := make([]string, len(permissions))
			for i, p := range permissions {
				quoted[i] = "'" + p + "'"
			}
			r.SetReason(fmt.Sprintf("The following permissions are required: %s.", strings.Join(quoted, " "+conjunction+" ")))
		}
	}
	return r
}

// Kind is the result's subclass.
func (r *AccessResult) Kind() Kind { return r.kind }

// IsAllowed is isAllowed().
func (r *AccessResult) IsAllowed() bool { return r.kind == KindAllowed }

// IsForbidden is isForbidden().
func (r *AccessResult) IsForbidden() bool { return r.kind == KindForbidden }

// IsNeutral is isNeutral().
func (r *AccessResult) IsNeutral() bool { return r.kind == KindNeutral }

// HasReason is `instanceof AccessResultReasonInterface`: true for neutral and forbidden
// results.
func (r *AccessResult) HasReason() bool { return r.kind != KindAllowed }

// Reason is getReason(): (string) $this->reason. An allowed result has none.
func (r *AccessResult) Reason() string { return r.reason }

// SetReason is setReason(). PHP's allowed results have no such method; here it is a no-op
// on them.
func (r *AccessResult) SetReason(reason string) *AccessResult {
	if r.HasReason() {
		r.reason = reason
	}
	return r
}

// CacheContexts is getCacheContexts().
func (r *AccessResult) CacheContexts() []string {
	if r.contexts == nil {
		return []string{}
	}
	return r.contexts
}

// CacheTags is getCacheTags().
func (r *AccessResult) CacheTags() []string {
	if r.tags == nil {
		return []string{}
	}
	return r.tags
}

// CacheMaxAge is getCacheMaxAge().
func (r *AccessResult) CacheMaxAge() int { return r.maxAge - 1 }

// ResetCacheContexts is resetCacheContexts().
func (r *AccessResult) ResetCacheContexts() *AccessResult {
	r.contexts = []string{}
	return r
}

// ResetCacheTags is resetCacheTags().
func (r *AccessResult) ResetCacheTags() *AccessResult {
	r.tags = []string{}
	return r
}

// SetCacheMaxAge is setCacheMaxAge().
func (r *AccessResult) SetCacheMaxAge(maxAge int) *AccessResult {
	r.maxAge = maxAge + 1
	return r
}

// AddCacheContexts is addCacheContexts().
func (r *AccessResult) AddCacheContexts(contexts []string) *AccessResult {
	if len(contexts) > 0 {
		r.contexts = cache.MergeContexts(r.contexts, contexts)
	}
	return r
}

// AddCacheTags is addCacheTags().
func (r *AccessResult) AddCacheTags(tags []string) *AccessResult {
	if len(tags) > 0 {
		r.tags = cache.MergeTags(r.tags, tags)
	}
	return r
}

// MergeCacheMaxAge is mergeCacheMaxAge().
func (r *AccessResult) MergeCacheMaxAge(maxAge int) *AccessResult {
	return r.SetCacheMaxAge(cache.MergeMaxAges(r.CacheMaxAge(), maxAge))
}

// AddCacheableDependency is addCacheableDependency(): an object that is not a
// cache.Dependency makes the result uncacheable.
func (r *AccessResult) AddCacheableDependency(other any) *AccessResult {
	d, ok := other.(cache.Dependency)
	if !ok {
		return r.SetCacheMaxAge(0)
	}
	r.AddCacheContexts(d.CacheContexts())
	r.AddCacheTags(d.CacheTags())
	return r.MergeCacheMaxAge(d.CacheMaxAge())
}

// CachePerPermissions is cachePerPermissions().
func (r *AccessResult) CachePerPermissions() *AccessResult {
	return r.AddCacheContexts([]string{"user.permissions"})
}

// CachePerUser is cachePerUser().
func (r *AccessResult) CachePerUser() *AccessResult {
	return r.AddCacheContexts([]string{"user"})
}

// reasonOf is `$x instanceof AccessResultReasonInterface` and its getReason().
func reasonOf(r Result) (string, bool) {
	if a, ok := r.(*AccessResult); ok {
		return a.reason, a.HasReason()
	}
	if rr, ok := r.(ReasonResult); ok {
		return rr.Reason(), true
	}
	return "", false
}

// maxAgeOf is `$x instanceof CacheableDependencyInterface && $x->getCacheMaxAge()`.
func maxAgeOf(r Result) (int, bool) {
	if d, ok := r.(cache.Dependency); ok {
		return d.CacheMaxAge(), true
	}
	return 0, false
}

// OrIf is orIf() as a Result, for AccessResultInterface.
func (r *AccessResult) OrIf(other Result) Result { return r.Or(other) }

// AndIf is andIf() as a Result, for AccessResultInterface.
func (r *AccessResult) AndIf(other Result) Result { return r.And(other) }

// Or is orIf(), returning the concrete result.
func (r *AccessResult) Or(other Result) *AccessResult {
	mergeOther := false
	var result *AccessResult
	if r.IsForbidden() || other.IsForbidden() {
		result = Forbidden()
		if !r.IsForbidden() || (r.CacheMaxAge() == 0 && other.IsForbidden()) {
			mergeOther = true
		}
		if r.IsForbidden() && r.HasReason() && r.Reason() != "" {
			result.SetReason(r.Reason())
		} else if reason, ok := reasonOf(other); other.IsForbidden() && ok && reason != "" {
			result.SetReason(reason)
		}
	} else if r.IsAllowed() || other.IsAllowed() {
		result = Allowed()
		if !r.IsAllowed() || (r.CacheMaxAge() == 0 && other.IsAllowed()) {
			mergeOther = true
		} else if m, ok := maxAgeOf(other); r.CacheMaxAge() != 0 && ok && m != 0 {
			mergeOther = true
		}
	} else {
		result = Neutral()
		if m, ok := maxAgeOf(other); r.CacheMaxAge() == 0 || (ok && m != 0) {
			mergeOther = true
		}
		if r.HasReason() && r.Reason() != "" {
			result.SetReason(r.Reason())
		} else if reason, ok := reasonOf(other); ok && reason != "" {
			result.SetReason(reason)
		}
	}
	result.InheritCacheability(r)
	if mergeOther {
		result.InheritCacheability(other)
	}
	return result
}

// And is andIf(), returning the concrete result.
func (r *AccessResult) And(other Result) *AccessResult {
	mergeOther := false
	var result *AccessResult
	if r.IsForbidden() || other.IsForbidden() {
		result = Forbidden()
		if !r.IsForbidden() {
			if reason, ok := reasonOf(other); ok {
				result.SetReason(reason)
			}
			mergeOther = true
		} else if r.HasReason() {
			result.SetReason(r.Reason())
		}
	} else if r.IsAllowed() && other.IsAllowed() {
		result = Allowed()
		mergeOther = true
	} else {
		result = Neutral()
		if !r.IsNeutral() {
			mergeOther = true
			if reason, ok := reasonOf(other); ok {
				result.SetReason(reason)
			}
		} else if r.HasReason() {
			result.SetReason(r.Reason())
		}
	}
	result.InheritCacheability(r)
	if mergeOther {
		result.InheritCacheability(other)
		// If this access result is not cacheable, then an AND with another access result
		// must also not be cacheable, except if the other access result has
		// isForbidden() === TRUE.
		if r.CacheMaxAge() == 0 && !result.IsForbidden() {
			result.SetCacheMaxAge(0)
		}
	}
	return result
}

// InheritCacheability is inheritCacheability(): other's cacheability, or none at all when
// other is not a cache.Dependency.
func (r *AccessResult) InheritCacheability(other Result) *AccessResult {
	d, ok := other.(cache.Dependency)
	if !ok {
		return r.SetCacheMaxAge(0)
	}
	r.AddCacheableDependency(d)
	if r.CacheMaxAge() != 0 && d.CacheMaxAge() != 0 {
		r.SetCacheMaxAge(cache.MergeMaxAges(r.CacheMaxAge(), d.CacheMaxAge()))
	} else {
		r.SetCacheMaxAge(d.CacheMaxAge())
	}
	return r
}

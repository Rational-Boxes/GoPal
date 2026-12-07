package access

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Accessible is AccessibleInterface. PHP's $return_as_object flag is gone: Access always
// returns the result object, and callers that want a boolean call IsAllowed(). A nil account
// means the current user.
type Accessible interface {
	Access(ctx context.Context, operation string, account sdk.Account) Result
}

// AccessGroupAnd is Drupal\Core\Access\AccessGroupAnd: an AND group of accessible
// dependencies.
//
// Drupal 11.4.14 starts from AccessResult::neutral() and skips the first dependency
// (array_slice($this->dependencies, 1)), so a group is never allowed and ignores its first
// member. That is reproduced here; see drupal-bug-log.md.
type AccessGroupAnd struct {
	dependencies []Accessible
}

var _ Accessible = (*AccessGroupAnd)(nil)

// AddDependency is addDependency().
func (g *AccessGroupAnd) AddDependency(dependency Accessible) *AccessGroupAnd {
	g.dependencies = append(g.dependencies, dependency)
	return g
}

// Access is access().
func (g *AccessGroupAnd) Access(ctx context.Context, operation string, account sdk.Account) Result {
	var result Result = Neutral()
	if len(g.dependencies) > 1 {
		for _, dependency := range g.dependencies[1:] {
			result = result.AndIf(dependency.Access(ctx, operation, account))
		}
	}
	return result
}

// Dependencies is getDependencies().
func (g *AccessGroupAnd) Dependencies() []Accessible { return g.dependencies }

// DependentAccess is DependentAccessInterface.
type DependentAccess interface {
	AccessDependency() Accessible
}

// RefinableDependentAccess is RefinableDependentAccessTrait, embeddable in a type that
// implements RefinableDependentAccessInterface.
type RefinableDependentAccess struct {
	accessDependency Accessible
}

// SetAccessDependency is setAccessDependency().
func (d *RefinableDependentAccess) SetAccessDependency(dependency Accessible) *RefinableDependentAccess {
	d.accessDependency = dependency
	return d
}

// AccessDependency is getAccessDependency(); nil when there is none.
func (d *RefinableDependentAccess) AccessDependency() Accessible { return d.accessDependency }

// AddAccessDependency is addAccessDependency(): the first dependency is kept as is; a second
// one makes an AccessGroupAnd of both.
func (d *RefinableDependentAccess) AddAccessDependency(dependency Accessible) *RefinableDependentAccess {
	if d.accessDependency == nil {
		d.accessDependency = dependency
		return d
	}
	group, ok := d.accessDependency.(*AccessGroupAnd)
	if !ok {
		group = (&AccessGroupAnd{}).AddDependency(d.accessDependency)
		d.accessDependency = group
	}
	group.AddDependency(dependency)
	return d
}

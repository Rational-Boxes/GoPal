package user

import (
	"context"
	"slices"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

func init() {
	entity.RegisterClass(entity.Class{Name: ClassUserAccessControlHandler, Parent: entity.ClassEntityAccessControlHandler,
		Handler: func(s *entity.Services, et entity.EntityTypeInterface) (any, error) {
			h := NewUserAccessControlHandler(et)
			h.SetModuleHandler(s.ModuleHandler)
			return h, nil
		},
	})
}

// UserAccessControlHandler is Drupal\user\UserAccessControlHandler.
type UserAccessControlHandler struct {
	entity.EntityAccessControlHandler
}

// NewUserAccessControlHandler is new UserAccessControlHandler($entity_type).
func NewUserAccessControlHandler(et entity.EntityTypeInterface) *UserAccessControlHandler {
	h := &UserAccessControlHandler{}
	h.SetThis(h)
	h.Init(et)
	// The user label is not privileged information ($viewLabelOperation).
	h.ViewLabelOperation = true
	return h
}

// userEntity is what checkAccess() asks of the user entity.
type userEntity interface {
	entity.EntityInterface
	IsAnonymous() bool
	IsActive() bool
}

// CheckAccess is checkAccess().
func (h *UserAccessControlHandler) CheckAccess(_ context.Context, e entity.EntityInterface, operation string, account sdk.Account) (access.Result, error) {
	// We don't treat the user label as privileged information, so this check has to be
	// the first one in order to allow labels for all users to be viewed, including the
	// special anonymous user.
	if operation == "view label" {
		return access.Allowed(), nil
	}
	u, _ := e.(userEntity)
	// The anonymous user's profile can neither be viewed, updated nor deleted.
	if u != nil && u.IsAnonymous() {
		return access.Forbidden(), nil
	}
	// Administrators can view/update/delete all user profiles.
	if account.HasPermission("administer users") {
		return access.Allowed().CachePerPermissions(), nil
	}
	own := entity.ToString(e.ID()) == entity.ToString(account.ID())
	switch operation {
	case "view", "view linked label":
		// Only allow view access if the account is active.
		result := access.AllowedIfHasPermission(account, "access user profiles")
		if result.IsAllowed() {
			result = result.And(access.AllowedIf(u != nil && u.IsActive()).AddCacheableDependency(e))
			result.SetReason("The 'access user profiles' permission is required and the user must be active.")
			if result.IsAllowed() {
				return result, nil
			}
		}
		if operation == "view linked label" {
			// For cacheability and consistent user experience, the 'view linked label'
			// operation can be used for checking access to view the user name as a link
			// to the profile, in contexts such as displaying an entity's author
			// information. This ignores whether the viewing user is the author.
			return result, nil
		}
		// Users can view own profiles at all times.
		return result.Or(access.AllowedIf(own).AddCacheContexts([]string{"user"})), nil
	case "update":
		// Users can always edit their own account.
		result := access.AllowedIf(own).CachePerUser()
		if !result.IsAllowed() {
			result.SetReason("Users can only update their own account, unless they have the 'administer users' permission.")
		}
		return result, nil
	case "delete":
		// Users with 'cancel account' permission can cancel their own account.
		return access.AllowedIfHasPermission(account, "cancel account").
			And(access.AllowedIf(own).CachePerUser()), nil
	}
	// No opinion.
	return access.Neutral(), nil
}

// CheckFieldAccess is checkFieldAccess().
func (h *UserAccessControlHandler) CheckFieldAccess(ctx context.Context, operation string, d entity.AccessFieldDefinition, account sdk.Account, items entity.AccessFieldItemList) (access.Result, error) {
	// Fields that are not implicitly allowed to administrative users.
	explicitCheckFields := []string{"pass"}
	// Administrative users are allowed to edit and view all fields.
	if !slices.Contains(explicitCheckFields, d.Name()) && account.HasPermission("administer users") {
		return access.Allowed().CachePerPermissions(), nil
	}
	// Flag to indicate if this user entity is the own user account.
	isOwnAccount := false
	var e entity.EntityInterface
	if items != nil {
		e = items.Entity()
		isOwnAccount = e != nil && entity.ToString(e.ID()) == entity.ToString(account.ID())
	}
	switch d.Name() {
	case "name":
		// Allow view access to anyone with access to the entity. The username field is
		// editable during the registration process.
		if operation == "view" || (e != nil && e.IsNew()) {
			return access.Allowed().CachePerPermissions(), nil
		}
		// Allow edit access for the own user name if the permission is satisfied.
		if isOwnAccount && account.HasPermission("change own username") {
			return access.Allowed().CachePerPermissions().CachePerUser(), nil
		}
		return access.Neutral(), nil
	case "mail", "preferred_langcode", "preferred_admin_langcode", "timezone":
		// Only check for the 'view user email addresses' permission and a view operation.
		// Use case fall-through for all other cases.
		if d.Name() == "mail" && operation == "view" && account.HasPermission("view user email addresses") {
			return access.Allowed().CachePerPermissions(), nil
		}
		// Allow view access to own mail address and other personalization settings.
		if operation == "view" {
			return access.AllowedIf(isOwnAccount).CachePerUser(), nil
		}
		// Anyone that can edit the user can also edit this field.
		return access.Allowed().CachePerPermissions(), nil
	case "pass":
		// Allow editing the password, but not viewing it.
		if operation == "edit" {
			return access.Allowed(), nil
		}
		return access.Forbidden(), nil
	case "created":
		// Allow viewing the created date, but not editing it.
		if operation == "view" {
			return access.Allowed(), nil
		}
		return access.Neutral(), nil
	case "roles", "status", "access", "login", "init":
		return access.Neutral(), nil
	}
	return h.EntityAccessControlHandler.CheckFieldAccess(ctx, operation, d, account, items)
}

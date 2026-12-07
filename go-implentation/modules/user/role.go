package user

import (
	"context"
	"log/slog"
	"slices"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	cfgentity "github.com/Rational-Boxes/GoPal/go-implentation/core/config/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
)

// The user_role config entity type (Drupal\user\Entity\Role) and its classes.
const (
	ClassRole                     = `Drupal\user\Entity\Role`
	ClassRoleStorage              = `Drupal\user\RoleStorage`
	ClassRoleAccessControlHandler = `Drupal\user\RoleAccessControlHandler`
	InterfaceRole                 = `Drupal\user\RoleInterface`
)

// ServicePermissions is user.permissions (the permission handler): its permissions by
// name, each with provider and, optionally, dependencies.
const ServicePermissions = "user.permissions"

// ServiceLoggerChannel is logger.channel.user (\Drupal::logger('user')).
const ServiceLoggerChannel = "logger.channel.user"

// PermissionHandler is the part of user.permissions Role uses.
type PermissionHandler interface {
	// Permissions is getPermissions(): name => definition (title, provider, dependencies
	// …).
	Permissions(ctx context.Context) (*phparray.Array, error)
}

// RoleEntityTypeDefinition is the #[ConfigEntityType] attribute of Role.
func RoleEntityTypeDefinition() *cfgentity.ConfigEntityType {
	et, err := cfgentity.NewConfigEntityType(phparray.Of(
		"id", "user_role",
		"label", tr("Role"),
		"label_collection", tr("Roles"),
		"label_singular", tr("role"),
		"label_plural", tr("roles"),
		"config_prefix", "role",
		"static_cache", true,
		"entity_keys", phparray.Of("id", "id", "weight", "weight", "label", "label"),
		"handlers", phparray.Of(
			"storage", ClassRoleStorage,
			"access", ClassRoleAccessControlHandler,
			"list_builder", `Drupal\user\RoleListBuilder`,
			"form", phparray.Of(
				"default", `Drupal\user\RoleForm`,
				"delete", `Drupal\Core\Entity\EntityDeleteForm`,
			),
		),
		"links", phparray.Of(
			"delete-form", "/admin/people/roles/manage/{user_role}/delete",
			"edit-form", "/admin/people/roles/manage/{user_role}",
			"edit-permissions-form", "/admin/people/permissions/{user_role}",
			"collection", "/admin/people/roles",
		),
		"admin_permission", "administer permissions",
		"label_count", phparray.Of("singular", "@count role", "plural", "@count roles"),
		"config_export", phparray.List("id", "label", "weight", "is_admin", "permissions"),
		"class", ClassRole,
		"provider", "user",
	))
	if err != nil {
		panic(err)
	}
	return et
}

// Role is Drupal\user\Entity\Role.
type Role struct {
	cfgentity.ConfigEntityBase
}

var _ session.Role = (*Role)(nil)

// roleDefaults are Role's declared property defaults.
func roleDefaults() *phparray.Array {
	return phparray.Of("id", nil, "label", nil, "weight", nil, "permissions", phparray.New(), "is_admin", false)
}

// NewRole is `new Role($values, 'user_role')`.
func NewRole(values *phparray.Array, entityTypeID string, s *entity.Services) *Role {
	r := &Role{}
	r.InitConfig(r, roleDefaults(), values, entityTypeID, s)
	return r
}

func init() {
	entity.RegisterClass(entity.Class{Name: ClassRole, Parent: cfgentity.ClassConfigEntityBase,
		Interfaces: []string{InterfaceRole},
		New: func(values *phparray.Array, entityTypeID string, s *entity.Services) entity.EntityInterface {
			return NewRole(values, entityTypeID, s)
		},
		Static: &entity.StaticMethods{PostLoad: rolePostLoad},
	})
	entity.RegisterClass(entity.Class{Name: ClassRoleStorage, Parent: cfgentity.ClassConfigEntityStorage,
		Interfaces: []string{`Drupal\user\RoleStorageInterface`},
		Handler: func(s *entity.Services, et entity.EntityTypeInterface) (any, error) {
			return NewRoleStorage(s, et)
		},
	})
}

// ID is the role ID as a string.
func (r *Role) RoleID() string { return phparray.ScalarString(r.ID()) }

func (r *Role) permissionList() []string {
	var out []string
	if a, ok := r.Property("permissions").(*phparray.Array); ok {
		for _, v := range a.Values() {
			out = append(out, phparray.ScalarString(v))
		}
	}
	return out
}

func (r *Role) setPermissionList(list []string) {
	a := phparray.New()
	for _, p := range list {
		a.Append(p)
	}
	r.SetProperty("permissions", a)
}

// Permissions is getPermissions(): none for an admin role, which has them all.
func (r *Role) Permissions() []string {
	if r.IsAdmin() {
		return []string{}
	}
	if p := r.permissionList(); p != nil {
		return p
	}
	return []string{}
}

// Weight is getWeight().
func (r *Role) Weight() any { return r.Get("weight") }

// SetWeight is setWeight().
func (r *Role) SetWeight(weight any) *Role {
	_, _ = r.Set("weight", weight)
	return r
}

// HasPermission is hasPermission().
func (r *Role) HasPermission(permission string) bool {
	if r.IsAdmin() {
		return true
	}
	return slices.Contains(r.permissionList(), permission)
}

// GrantPermission is grantPermission().
func (r *Role) GrantPermission(permission string) *Role {
	if r.IsAdmin() {
		return r
	}
	if !r.HasPermission(permission) {
		r.setPermissionList(append(r.permissionList(), permission))
	}
	return r
}

// RevokePermission is revokePermission().
func (r *Role) RevokePermission(permission string) *Role {
	if r.IsAdmin() {
		return r
	}
	r.setPermissionList(slices.DeleteFunc(r.permissionList(), func(p string) bool { return p == permission }))
	return r
}

// IsAdmin is isAdmin().
func (r *Role) IsAdmin() bool { return phparray.ToBool(r.Property("is_admin")) }

// SetIsAdmin is setIsAdmin().
func (r *Role) SetIsAdmin(isAdmin bool) *Role {
	r.SetProperty("is_admin", isAdmin)
	return r
}

// rolePostLoad is Role::postLoad(): the roles sorted by weight
// (ConfigEntityBase::sort()).
func rolePostLoad(_ entity.StorageInterface, entities []entity.EntityInterface) error {
	sort.SliceStable(entities, func(i, j int) bool {
		a, _ := entities[i].(cfgentity.ConfigEntityInterface)
		b, _ := entities[j].(cfgentity.ConfigEntityInterface)
		if a == nil || b == nil {
			return false
		}
		return cfgentity.Sort(a, b) < 0
	})
	return nil
}

// PreSave is preSave(): a new role without a weight comes last, and the permissions are
// sorted.
func (r *Role) PreSave(ctx context.Context, storage entity.StorageInterface) error {
	if err := r.ConfigEntityBase.PreSave(ctx, storage); err != nil {
		return err
	}
	if r.Property("weight") == nil {
		// Set a role weight to make this new role last.
		all, err := storage.LoadMultiple(ctx, nil)
		if err != nil {
			return err
		}
		var max any = int64(0)
		for _, e := range all {
			role, ok := e.(*Role)
			if !ok {
				continue
			}
			w := role.Property("weight")
			if !(phparray.Compare(max, w) > 0) {
				max = phparray.ToInt(w) + 1
			}
		}
		r.SetProperty("weight", max)
	}
	if !r.IsSyncing() {
		// Permissions are always ordered alphabetically to avoid conflicts in the exported
		// configuration. If the save is not trusted then the configuration will be sorted
		// by StorableConfigBase.
		p := r.permissionList()
		sort.Strings(p)
		r.setPermissionList(p)
	}
	return nil
}

// CalculateDependencies is calculateDependencies(): invalid permissions are removed, and
// the role depends on the modules providing its permissions.
func (r *Role) CalculateDependencies(ctx context.Context) (cfgentity.ConfigEntityInterface, error) {
	if _, err := r.ConfigEntityBase.CalculateDependencies(ctx); err != nil {
		return nil, err
	}
	handler, ok := r.Services().Service(ServicePermissions).(PermissionHandler)
	if !ok || handler == nil {
		// adapt: without the permission handler (no user.permissions service), the
		// permissions are kept as they are and add no dependency.
		return r, nil
	}
	// Load all permission definitions.
	definitions, err := handler.Permissions(ctx)
	if err != nil {
		return nil, err
	}
	var valid, invalid []string
	for _, p := range r.permissionList() {
		if definitions.Has(p) {
			valid = append(valid, p)
		} else {
			invalid = append(invalid, p)
		}
	}
	if len(invalid) > 0 {
		message := "Non-existent permission(s) assigned to role \"@label\" (@id) were removed. Invalid permission(s): @permissions."
		args := phparray.Of("@label", phparray.ScalarString(r.Label()), "@id", r.RoleID(), "@permissions", strings.Join(invalid, ", "))
		if l, ok := r.Services().Service(ServiceLoggerChannel).(logger.Logger); ok && l != nil {
			l.Log(ctx, logger.Error, message, args)
		} else {
			slog.Error("Non-existent permission(s) assigned to role \""+phparray.ScalarString(r.Label())+"\" ("+r.RoleID()+") were removed. Invalid permission(s): "+strings.Join(invalid, ", ")+".", "channel", "user")
		}
		r.setPermissionList(valid)
	}
	for _, p := range valid {
		def, _ := definitions.Value(p).(*phparray.Array)
		if def == nil {
			continue
		}
		// Depend on the module that is providing this permission.
		r.AddDependency("module", phparray.ScalarString(def.Value("provider")))
		// Depend on any other dependencies defined by permissions granted to this role.
		if deps, ok := def.Value("dependencies").(*phparray.Array); ok && deps.Len() > 0 {
			r.AddDependencies(deps)
		}
	}
	return r, nil
}

// RoleStorage is Drupal\user\RoleStorage.
type RoleStorage struct {
	cfgentity.ConfigEntityStorage
}

// NewRoleStorage is RoleStorage::createInstance().
func NewRoleStorage(services *entity.Services, et entity.EntityTypeInterface) (*RoleStorage, error) {
	cf, mc, err := cfgentity.ConfigStorageServices(services)
	if err != nil {
		return nil, err
	}
	s := &RoleStorage{}
	s.InitConfigStorage(s, et, cf, services.UUID, services.LanguageManager, mc, services)
	return s, nil
}

// IsPermissionInRoles is isPermissionInRoles().
func (s *RoleStorage) IsPermissionInRoles(ctx context.Context, permission string, rids []string) (bool, error) {
	roles, err := s.LoadRoles(ctx, rids)
	if err != nil {
		return false, err
	}
	for _, r := range roles {
		if r.(*Role).HasPermission(permission) {
			return true, nil
		}
	}
	return false, nil
}

// LoadRoles is loadMultiple($rids) as session.Role values, for UserRolesAccessPolicy.
func (s *RoleStorage) LoadRoles(ctx context.Context, rids []string) ([]session.Role, error) {
	ids := make([]any, len(rids))
	for i, r := range rids {
		ids[i] = r
	}
	entities, err := s.LoadMultiple(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]session.Role, 0, len(entities))
	for _, e := range entities {
		if r, ok := e.(*Role); ok {
			out = append(out, r)
		}
	}
	return out, nil
}

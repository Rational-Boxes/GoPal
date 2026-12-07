package site

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
)

// EntityKernel is the Entity API of a database as the user module's kernel tests use it
// (KernelTestBase with $this->installEntitySchema('user')): the site's entity services
// over a database that has the key_value and config tables and the user entity type's
// tables, without the rest of a site (no user_install()).
type EntityKernel struct {
	Types    *entity.EntityTypeManager
	Fields   *entity.EntityFieldManager
	Services *entity.Services
	Config   *config.Factory
	UserData *user.UserData
	e        *entityServices
}

// NewEntityKernel prepares conn (key_value, config, installEntitySchema('user') and
// user_schema()'s users_data) and returns its entity services. permissions is
// user.permissions (nil: none).
func NewEntityKernel(ctx context.Context, conn *db.Connection, src ModuleSource, permissions user.PermissionHandler) (*EntityKernel, error) {
	if err := InstallKeyValue(ctx, conn); err != nil {
		return nil, err
	}
	cs := NewConfigServices(conn, src)
	if err := cs.Active.EnsureTableExists(ctx); err != nil {
		return nil, err
	}
	cs.entityDeps.Permissions = permissions
	e := cs.entities()
	for _, et := range hostEntityTypes() {
		if et.Provider() != "user" {
			continue
		}
		if err := e.Updates.InstallEntityType(ctx, et); err != nil {
			return nil, err
		}
	}
	if err := createUsersData(ctx, conn); err != nil {
		return nil, err
	}
	return &EntityKernel{Types: e.Types, Fields: e.Fields, Services: e.Services, Config: cs.Factory, UserData: e.UserData, e: e}, nil
}

// Users is the user storage.
func (k *EntityKernel) Users() (*user.UserStorage, error) { return k.e.users() }

// Roles is the user_role storage.
func (k *EntityKernel) Roles() (*user.RoleStorage, error) { return k.e.roles() }

// SetService sets a service the entities read (\Drupal::service($id)).
func (k *EntityKernel) SetService(id string, service any) { k.Services.Extra[id] = service }

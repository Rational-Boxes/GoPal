package user

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	entitysql "github.com/Rational-Boxes/GoPal/go-implentation/core/entity/sql"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/field"
)

func init() {
	entity.RegisterClass(entity.Class{
		Name:       ClassUserStorage,
		Parent:     entity.ClassSqlContentEntityStorage,
		Interfaces: []string{`Drupal\user\UserStorageInterface`},
		Handler: func(s *entity.Services, et entity.EntityTypeInterface) (any, error) {
			return NewUserStorage(s, et)
		},
	})
	entitysql.RegisterStorageSchema(ClassUserStorageSchema, entitysql.StorageSchemaHooks{
		EntitySchema:           userEntitySchema,
		SharedTableFieldSchema: userSharedTableFieldSchema,
	})
}

// UserStorage is Drupal\user\UserStorage, the user entity's SQL storage.
type UserStorage struct {
	*entitysql.Storage
}

// NewUserStorage is UserStorage::createInstance().
func NewUserStorage(s *entity.Services, et entity.EntityTypeInterface) (*UserStorage, error) {
	base, err := entitysql.CreateInstance(s, et)
	if err != nil {
		return nil, err
	}
	us := &UserStorage{Storage: base}
	// The storage's $this is the UserStorage, so that the base classes call its
	// doSaveFieldItems().
	deps := entity.ContentStorageDeps{
		EntityFieldManager: base.EntityFieldManager(),
		Cache:              base.CacheBackend(),
		MemoryCache:        base.MemoryCache(),
		Services:           s,
	}
	deps.BundleInfo, _ = s.Service(entitysql.ServiceBundleInfo).(entity.EntityTypeBundleInfoInterface)
	us.InitContentStorage(us, et, deps)
	return us, nil
}

// DoSaveFieldItems is doSaveFieldItems().
//
// adapt: Drupal sets MySQL's NO_AUTO_VALUE_ON_ZERO to save the anonymous user with the
// ID 0; on PostgreSQL there is nothing to do (the SQL storage keeps the user ID 0 in the
// record, as mapToStorageRecord() does).
func (s *UserStorage) DoSaveFieldItems(ctx context.Context, e entity.ContentEntityInterface, names []string) error {
	return s.Storage.DoSaveFieldItems(ctx, e, names)
}

// UpdateLastLoginTimestamp is updateLastLoginTimestamp().
func (s *UserStorage) UpdateLastLoginTimestamp(ctx context.Context, account *User) error {
	q, err := s.Connection().Update(s.DataTable(), nil).
		Fields(phparray.Of("login", account.LastLoginTime())).
		AddCondition("uid", account.ID(), "")
	if err != nil {
		return err
	}
	if _, err := q.Execute(ctx); err != nil {
		return err
	}
	// Ensure that the entity cache is cleared.
	s.ResetCache([]any{account.ID()})
	return nil
}

// UpdateLastAccessTimestamp is updateLastAccessTimestamp().
func (s *UserStorage) UpdateLastAccessTimestamp(ctx context.Context, uid any, timestamp int64) error {
	q, err := s.Connection().Update(s.DataTable(), nil).
		Fields(phparray.Of("access", timestamp)).
		AddCondition("uid", uid, "")
	if err != nil {
		return err
	}
	if _, err := q.Execute(ctx); err != nil {
		return err
	}
	// Ensure that the entity cache is cleared.
	s.ResetCache([]any{uid})
	return nil
}

// DeleteRoleReferences is deleteRoleReferences(): the roles are removed from all users.
func (s *UserStorage) DeleteRoleReferences(ctx context.Context, rids []string) error {
	ids := phparray.New()
	for _, r := range rids {
		ids.Append(r)
	}
	q, err := s.Connection().Delete("user__roles", nil).AddCondition("roles_target_id", ids, "IN")
	if err != nil {
		return err
	}
	if _, err := q.Execute(ctx); err != nil {
		return err
	}
	s.ResetCache(nil)
	return nil
}

// LoadUser is load($id) as a *User (nil when there is none).
func (s *UserStorage) LoadUser(ctx context.Context, id any) (*User, error) {
	e, err := s.Load(ctx, id)
	if err != nil || e == nil {
		return nil, err
	}
	u, _ := e.(*User)
	return u, nil
}

// --- UserStorageSchema ---

// userEntitySchema is UserStorageSchema::getEntitySchema(): user__name is unique per
// language.
func userEntitySchema(b *entitysql.SchemaBuilder, schema *phparray.Array) error {
	if dataTable := b.DataTable(); dataTable != "" {
		table, _ := schema.Value(dataTable).(*phparray.Array)
		if table == nil {
			return nil
		}
		keys, _ := table.Value("unique keys").(*phparray.Array)
		if keys == nil {
			keys = phparray.New()
			table.Set("unique keys", keys)
		}
		if !keys.Has("user__name") {
			keys.Set("user__name", phparray.List("name", "langcode"))
		}
	}
	return nil
}

// userSharedTableFieldSchema is UserStorageSchema::getSharedTableFieldSchema().
func userSharedTableFieldSchema(b *entitysql.SchemaBuilder, d field.FieldStorageDefinitionInterface, table string, _, schema *phparray.Array) error {
	if table != "users_field_data" {
		return nil
	}
	fieldName := d.Name()
	switch fieldName {
	case "name":
		if fields, ok := schema.Value("fields").(*phparray.Array); ok {
			if f, ok := fields.Value(fieldName).(*phparray.Array); ok {
				// Improves the performance of the user__name index defined in
				// getEntitySchema().
				f.Set("not null", true)
				// Make sure the field is no longer than 191 characters so we can add a
				// unique constraint in MySQL.
				f.Set("length", int64(UsernameMaxLength))
			}
		}
	case "mail":
		b.AddSharedTableFieldIndex(d, schema, false, 0)
	case "access", "created":
		b.AddSharedTableFieldIndex(d, schema, true, 0)
	}
	return nil
}

// nullMemoryCache is a memory cache that keeps nothing.
type nullMemoryCache struct{}

func (nullMemoryCache) Get(context.Context, string, bool) (*cache.Item, error)  { return nil, nil }
func (nullMemoryCache) Set(context.Context, string, any, int64, []string) error { return nil }
func (nullMemoryCache) Delete(context.Context, string) error                    { return nil }
func (nullMemoryCache) InvalidateTags(context.Context, []string) error          { return nil }

// NullMemoryCache is entity.memory_cache for a host whose services outlive a request: it
// keeps nothing, so that no entity object is shared between requests.
var NullMemoryCache entity.MemoryCacheInterface = nullMemoryCache{}

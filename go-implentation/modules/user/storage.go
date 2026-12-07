package user

import (
	"context"
	"fmt"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/uuid"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// AdminRole is the role with is_admin in the standard install profile.
const AdminRole = "administrator"

// DBStorage is the user entity's SQL storage: the users, users_field_data and user__roles
// tables, with Drupal's columns. Only the base fields the login and account pages use are
// read and written; there is no entity API yet.
type DBStorage struct {
	DB *db.Connection
}

var _ Storage = (*DBStorage)(nil)

func a(kv ...any) *phparray.Array { return phparray.Of(kv...) }

// Schema are the tables' definitions, as SqlContentEntityStorageSchema creates them.
func Schema() map[string]*phparray.Array {
	varchar := func(length int64, notNull bool) *phparray.Array {
		return a("type", "varchar", "length", length, "not null", notNull)
	}
	return map[string]*phparray.Array{
		"users": a(
			"fields", a(
				"uid", a("type", "serial", "not null", true),
				"uuid", a("type", "varchar_ascii", "length", int64(128), "not null", true),
				"langcode", a("type", "varchar_ascii", "length", int64(12), "not null", true),
			),
			"primary key", phparray.List("uid"),
			"unique keys", a("user_field__uuid__value", phparray.List("uuid")),
		),
		"users_field_data": a(
			"fields", a(
				"uid", a("type", "int", "unsigned", true, "not null", true),
				"langcode", a("type", "varchar_ascii", "length", int64(12), "not null", true),
				"preferred_langcode", a("type", "varchar_ascii", "length", int64(12), "not null", false),
				"preferred_admin_langcode", a("type", "varchar_ascii", "length", int64(12), "not null", false),
				"name", varchar(60, true),
				"pass", varchar(255, false),
				"mail", varchar(254, false),
				"timezone", varchar(32, false),
				"status", a("type", "int", "size", "tiny", "not null", false),
				"created", a("type", "int", "not null", true),
				"changed", a("type", "int", "not null", false),
				"access", a("type", "int", "not null", true, "default", int64(0)),
				"login", a("type", "int", "not null", false),
				"init", varchar(254, false),
				"default_langcode", a("type", "int", "size", "tiny", "not null", true),
			),
			"primary key", phparray.List("uid", "langcode"),
			"unique keys", a("user__name", phparray.List("name", "langcode")),
		),
		"user__roles": a(
			"fields", a(
				"bundle", a("type", "varchar_ascii", "length", int64(128), "not null", true, "default", ""),
				"deleted", a("type", "int", "size", "tiny", "not null", true, "default", int64(0)),
				"entity_id", a("type", "int", "unsigned", true, "not null", true),
				"revision_id", a("type", "int", "unsigned", true, "not null", true),
				"langcode", a("type", "varchar_ascii", "length", int64(32), "not null", true, "default", ""),
				"delta", a("type", "int", "unsigned", true, "not null", true),
				"roles_target_id", a("type", "varchar_ascii", "length", int64(255), "not null", true),
			),
			"primary key", phparray.List("entity_id", "deleted", "delta", "langcode"),
		),
	}
}

// Install creates the tables and the anonymous user (uid 0), when missing.
func (s *DBStorage) Install(ctx context.Context) error {
	for _, name := range []string{"users", "users_field_data", "user__roles"} {
		exists, err := s.DB.Schema().TableExists(ctx, name, true)
		if err != nil {
			return err
		}
		if !exists {
			if err := s.DB.Schema().CreateTable(ctx, name, Schema()[name]); err != nil {
				return fmt.Errorf("user: creating %s: %w", name, err)
			}
		}
	}
	if anon, err := s.Load(ctx, 0); err != nil || anon != nil {
		return err
	}
	return s.insert(ctx, &Account{UID: 0, Name: "", Status: false}, 0)
}

// Create adds an account and returns its uid. account.Pass must be a hash already.
func (s *DBStorage) Create(ctx context.Context, account *Account, now int64) (int64, error) {
	st, err := s.DB.Query(ctx, "SELECT COALESCE(MAX(uid), 0) + 1 FROM {users}", nil, nil)
	if err != nil {
		return 0, err
	}
	v, _, err := st.FetchField(0)
	if err != nil {
		return 0, err
	}
	account.UID = phparray.ToInt(v)
	return account.UID, s.insert(ctx, account, now)
}

func (s *DBStorage) insert(ctx context.Context, account *Account, now int64) error {
	if _, err := s.DB.Query(ctx, "INSERT INTO {users} (uid, uuid, langcode) VALUES (:uid, :uuid, 'en')",
		a(":uid", account.UID, ":uuid", uuid.Random{}.Generate()), nil); err != nil {
		return err
	}
	status := int64(0)
	if account.Status {
		status = 1
	}
	if _, err := s.DB.Query(ctx, `INSERT INTO {users_field_data} (uid, langcode, preferred_langcode, preferred_admin_langcode, name, pass, mail, timezone, status, created, changed, access, login, init, default_langcode)
		VALUES (:uid, 'en', 'en', NULL, :name, :pass, :mail, 'UTC', :status, :now, :now, 0, 0, :mail, 1)`,
		a(":uid", account.UID, ":name", account.Name, ":pass", account.Pass, ":mail", account.Mail, ":status", status, ":now", now), nil); err != nil {
		return err
	}
	for i, role := range account.RoleIDs {
		if _, err := s.DB.Query(ctx, `INSERT INTO {user__roles} (bundle, deleted, entity_id, revision_id, langcode, delta, roles_target_id)
			VALUES ('user', 0, :uid, :uid, 'en', :delta, :role)`, a(":uid", account.UID, ":delta", int64(i), ":role", role), nil); err != nil {
			return err
		}
	}
	return nil
}

func (s *DBStorage) loadWhere(ctx context.Context, where string, args *phparray.Array) (*Account, error) {
	st, err := s.DB.Query(ctx, "SELECT uid, name, pass, mail, status, created, login FROM {users_field_data} WHERE default_langcode = 1 AND "+where, args, nil)
	if err != nil {
		return nil, err
	}
	row, ok, err := st.FetchAssoc()
	if err != nil || !ok {
		return nil, err
	}
	account := &Account{
		UID:     phparray.ToInt(row.Value("uid")),
		Name:    phparray.ScalarString(row.Value("name")),
		Pass:    phparray.ScalarString(row.Value("pass")),
		Mail:    phparray.ScalarString(row.Value("mail")),
		Status:  phparray.ToInt(row.Value("status")) == 1,
		Created: phparray.ToInt(row.Value("created")),
		Login:   phparray.ToInt(row.Value("login")),
	}
	roles, err := s.DB.Query(ctx, "SELECT roles_target_id FROM {user__roles} WHERE entity_id = :uid AND deleted = 0 ORDER BY delta", a(":uid", account.UID), nil)
	if err != nil {
		return nil, err
	}
	ids, err := roles.FetchCol(0)
	if err != nil {
		return nil, err
	}
	for _, r := range ids {
		role := phparray.ScalarString(r)
		account.RoleIDs = append(account.RoleIDs, role)
		if role == AdminRole {
			account.Admin = true
		}
	}
	return account, nil
}

// LoadByName is loadByProperties(['name' => $name]). The name field is not case
// sensitive: the entity query's "=" becomes LIKE of the escaped value (ILIKE on
// PostgreSQL).
func (s *DBStorage) LoadByName(ctx context.Context, name string) (*Account, error) {
	if name == "" {
		return nil, nil
	}
	return s.loadWhere(ctx, "name ILIKE :name ORDER BY uid LIMIT 1", a(":name", db.EscapeLike(name)))
}

// LoadByMail is loadByProperties(['mail' => $mail]): the first account (lowest ID) with the
// email address, compared without case as the email field is not case sensitive.
func (s *DBStorage) LoadByMail(ctx context.Context, mail string) (*Account, error) {
	if mail == "" {
		return nil, nil
	}
	return s.loadWhere(ctx, "mail ILIKE :mail ORDER BY uid LIMIT 1", a(":mail", db.EscapeLike(mail)))
}

// Load is load().
func (s *DBStorage) Load(ctx context.Context, uid int64) (*Account, error) {
	return s.loadWhere(ctx, "uid = :uid", a(":uid", uid))
}

// SetPassword is setPassword() and save().
func (s *DBStorage) SetPassword(ctx context.Context, uid int64, hash string) error {
	_, err := s.DB.Query(ctx, "UPDATE {users_field_data} SET pass = :pass WHERE uid = :uid", a(":pass", hash, ":uid", uid), nil)
	return err
}

// UpdateLastLoginTimestamp is updateLastLoginTimestamp().
func (s *DBStorage) UpdateLastLoginTimestamp(ctx context.Context, uid, login int64) error {
	_, err := s.DB.Query(ctx, "UPDATE {users_field_data} SET login = :login WHERE uid = :uid", a(":login", login, ":uid", uid), nil)
	return err
}

// UpdateLastAccessTimestamp is updateLastAccessTimestamp().
func (s *DBStorage) UpdateLastAccessTimestamp(ctx context.Context, uid, access int64) error {
	_, err := s.DB.Query(ctx, "UPDATE {users_field_data} SET access = :access WHERE uid = :uid", a(":access", access, ":uid", uid), nil)
	return err
}

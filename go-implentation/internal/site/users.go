package site

import (
	"context"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
)

// The user entity storage of a site's database (Stage 3): the user module's tables are
// those of SqlContentEntityStorage (users, users_field_data, user__roles; decision 10)
// and user_schema()'s users_data, created by module_installer when the user module is
// installed, with uid 0 and the placeholder uid 1 of user_install().

// legacyUserTables are the tables the user storage of Gopal before the Entity API
// (DBStorage) created, with their columns, which are Drupal's.
var legacyUserTables = []struct {
	table   string
	columns []string
}{
	{"users", []string{"uid", "uuid", "langcode"}},
	{"users_field_data", []string{"uid", "langcode", "preferred_langcode", "preferred_admin_langcode", "name", "pass", "mail", "timezone", "status", "created", "changed", "access", "login", "init", "default_langcode"}},
	{"user__roles", []string{"bundle", "deleted", "entity_id", "revision_id", "langcode", "delta", "roles_target_id"}},
}

// upgradeLegacyUserStorage is the one-off upgrade (an update hook, in Drupal's terms) of a
// database whose user tables DBStorage created: they have Drupal's columns but not all of
// its indexes (users_field_data's id/default_langcode/langcode, access, created and mail
// indexes, user__roles' bundle, revision_id and roles_target_id indexes), access has a
// default, users_data is missing, and the entity definitions were never installed. In
// one transaction the rows are copied aside, the tables are dropped and installed again
// through the entity definition update manager (which records the installed definitions
// and the storage schema in key_value), the rows are copied back, the uid sequence is
// moved past the largest uid, users_data is created, and the copies are dropped. It does
// nothing when there are no users tables or the user entity type is installed, and
// reports whether it ran.
func upgradeLegacyUserStorage(ctx context.Context, cs *ConfigServices) (bool, error) {
	conn := cs.Conn
	exists, err := conn.Schema().TableExists(ctx, "users", true)
	if err != nil || !exists {
		return false, err
	}
	e := cs.entities()
	installed, err := e.Installed.LastInstalledDefinition(ctx, "user")
	if err != nil || installed != nil {
		return false, err
	}
	err = conn.Tx(ctx, func(ctx context.Context) error {
		var present []int
		for i, t := range legacyUserTables {
			ok, err := conn.Schema().TableExists(ctx, t.table, true)
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			present = append(present, i)
			if _, err := conn.Query(ctx, "CREATE TABLE {gopal_upgrade_"+t.table+"} AS SELECT * FROM {"+t.table+"}", nil, nil); err != nil {
				return err
			}
			if _, err := conn.Schema().DropTable(ctx, t.table); err != nil {
				return err
			}
		}
		for _, et := range hostEntityTypes() {
			if et.Provider() != "user" {
				continue
			}
			if err := e.Updates.InstallEntityType(ctx, et); err != nil {
				return fmt.Errorf("site: installing the %s entity type: %w", et.ID(), err)
			}
		}
		for _, i := range present {
			t := legacyUserTables[i]
			cols := strings.Join(t.columns, ", ")
			if _, err := conn.Query(ctx, "INSERT INTO {"+t.table+"} ("+cols+") SELECT "+cols+" FROM {gopal_upgrade_"+t.table+"}", nil, nil); err != nil {
				return err
			}
			if _, err := conn.Schema().DropTable(ctx, "gopal_upgrade_"+t.table); err != nil {
				return err
			}
		}
		if err := syncUIDSequence(ctx, conn); err != nil {
			return err
		}
		return createUsersData(ctx, conn)
	})
	if err != nil {
		return false, err
	}
	// The rows were written past the storage: nothing it cached may survive.
	if err := e.Updates.ClearCaches(ctx); err != nil {
		return true, err
	}
	return true, nil
}

// syncUIDSequence moves the users.uid sequence past the largest uid (DBStorage inserted
// explicit uids, which PostgreSQL's serial does not see).
func syncUIDSequence(ctx context.Context, conn *db.Connection) error {
	if conn.Provider() != "pgsql" {
		return nil
	}
	table := strings.Trim(conn.PrefixTables("{users}"), `"`)
	_, err := conn.Query(ctx, "SELECT setval(pg_get_serial_sequence(:table, 'uid'), GREATEST((SELECT COALESCE(MAX(uid), 0) FROM {users}), 1))", phparray.Of(":table", table), nil)
	return err
}

// createUsersData creates user_schema()'s users_data when it is missing.
func createUsersData(ctx context.Context, conn *db.Connection) error {
	ok, err := conn.Schema().TableExists(ctx, "users_data", true)
	if err != nil || ok {
		return err
	}
	return conn.Schema().CreateTable(ctx, "users_data", user.UsersDataSchema())
}

// ensureAdministratorRole creates the administrator role (user.role.administrator, with
// is_admin) when it does not exist.
//
// adapt: Drupal's standard install profile ships this role (its config/install); Gopal
// installs no profile, and its sites have always had an administrator role.
func ensureAdministratorRole(ctx context.Context, cs *ConfigServices) error {
	roles, err := cs.entities().roles()
	if err != nil {
		return err
	}
	existing, err := roles.Load(ctx, user.AdminRole)
	if err != nil || existing != nil {
		return err
	}
	role, err := roles.Create(ctx, phparray.Of("id", user.AdminRole, "label", "Administrator", "weight", int64(2), "is_admin", true))
	if err != nil {
		return err
	}
	_, err = roles.Save(ctx, role)
	return err
}

// Accounts is the user storage of the site's database as the user module's forms use it
// (for commands and tests; a running site has its own, Site.Users).
func Accounts(conn *db.Connection, src ModuleSource) (*user.AccountStorage, error) {
	return NewConfigServices(conn, src).entities().accounts()
}

// SetUpAdministrator is the administrator account of `gopal install`: uid 1 (the
// placeholder of user_install()) gets the name, email address and password hash, and the
// administrator role. A site whose uid 1 is someone else's gets a new account. existing is
// true, and nothing changes, when an account with the name exists.
func SetUpAdministrator(ctx context.Context, conn *db.Connection, src ModuleSource, name, mail, hash string) (uid int64, existing bool, err error) {
	cs := NewConfigServices(conn, src)
	accounts, err := cs.entities().accounts()
	if err != nil {
		return 0, false, err
	}
	if a, err := accounts.LoadByName(ctx, name); err != nil {
		return 0, false, err
	} else if a != nil {
		return a.UID, true, nil
	}
	if err := ensureAdministratorRole(ctx, cs); err != nil {
		return 0, false, err
	}
	first, err := accounts.Load(ctx, 1)
	if err != nil {
		return 0, false, err
	}
	if first == nil || first.Name == "placeholder-for-uid-1" {
		uid, err = accounts.SetUpAdmin(ctx, name, mail, hash, []string{user.AdminRole})
		return uid, false, err
	}
	uid, err = accounts.Create(ctx, &user.Account{Name: name, Mail: mail, Pass: hash, Status: true, RoleIDs: []string{user.AdminRole}}, 0)
	return uid, false, err
}

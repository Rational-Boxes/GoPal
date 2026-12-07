package site_test

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// userTablesDDL is the user module's tables as PostgreSQL describes them (columns,
// constraints and indexes), by testdata/user_tables_ddl.sql.
func userTablesDDL(t *testing.T, conn *db.Connection) string {
	t.Helper()
	q, err := os.ReadFile("testdata/user_tables_ddl.sql")
	if err != nil {
		t.Fatal(err)
	}
	st, err := conn.Query(context.Background(), string(q), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for {
		v, ok, err := st.FetchField(0)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			break
		}
		lines = append(lines, phparray.ScalarString(v))
	}
	return strings.Join(lines, "\n") + "\n"
}

func referenceUserTablesDDL(t *testing.T) string {
	t.Helper()
	want, err := os.ReadFile("testdata/user_tables_ddl_reference.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(want)
}

// TestUserTablesMatchDrupal: a new site's users, users_field_data, user__roles and
// users_data are the reference site's, column for column, with the same constraints and
// indexes (decision 10). The reference was captured from the reference database with
// testdata/user_tables_ddl.sql.
func TestUserTablesMatchDrupal(t *testing.T) {
	conn := pgtest.Open(t)
	ctx := context.Background()
	if err := site.InstallWith(ctx, conn, site.ModuleSource{DrupalRoot: testkit.DrupalRoot(t)}); err != nil {
		t.Fatal(err)
	}
	if got, want := userTablesDDL(t, conn), referenceUserTablesDDL(t); got != want {
		t.Fatalf("user tables:\n%s\nwant:\n%s", got, want)
	}
	// user_install(): the anonymous user and the placeholder for uid 1.
	accounts, err := site.Accounts(conn, site.ModuleSource{DrupalRoot: testkit.DrupalRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	anonymous, err := accounts.Load(ctx, 0)
	if err != nil || anonymous == nil || anonymous.Name != "" || anonymous.Status {
		t.Fatalf("uid 0: %+v %v", anonymous, err)
	}
	placeholder, err := accounts.Load(ctx, 1)
	if err != nil || placeholder == nil || placeholder.Name != "placeholder-for-uid-1" || !placeholder.Status {
		t.Fatalf("uid 1: %+v %v", placeholder, err)
	}
}

// legacySchema are the tables of the user storage before the Entity API (DBStorage).
func legacySchema() map[string]*phparray.Array {
	a := phparray.Of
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

// makeLegacy turns an installed site's database into one the user storage before the
// Entity API made: DBStorage's tables and rows (explicit uids, so the uid sequence is
// stale), no users_data, no installed entity definitions, no administrator role.
func makeLegacy(t *testing.T, conn *db.Connection, hash string) {
	t.Helper()
	ctx := context.Background()
	exec := func(q string, args *phparray.Array) {
		t.Helper()
		if _, err := conn.Query(ctx, q, args, nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, table := range []string{"users", "users_field_data", "user__roles", "users_data"} {
		if _, err := conn.Schema().DropTable(ctx, table); err != nil {
			t.Fatal(err)
		}
	}
	exec("DELETE FROM {key_value} WHERE collection IN ('entity.definitions.installed', 'entity.storage_schema.sql') AND (name LIKE 'user.%' OR name LIKE 'user_role.%')", nil)
	exec("DELETE FROM {config} WHERE name = 'user.role.administrator'", nil)
	schema := legacySchema()
	for _, table := range []string{"users", "users_field_data", "user__roles"} {
		if err := conn.Schema().CreateTable(ctx, table, schema[table]); err != nil {
			t.Fatal(err)
		}
	}
	insert := func(uid int64, name, mail, pass string, status int64, roles ...string) {
		exec("INSERT INTO {users} (uid, uuid, langcode) VALUES (:uid, :uuid, 'en')", phparray.Of(":uid", uid, ":uuid", "00000000-0000-4000-8000-00000000000"+phparray.ScalarString(uid)))
		exec(`INSERT INTO {users_field_data} (uid, langcode, preferred_langcode, preferred_admin_langcode, name, pass, mail, timezone, status, created, changed, access, login, init, default_langcode)
			VALUES (:uid, 'en', 'en', NULL, :name, :pass, :mail, 'UTC', :status, 1700000000, 1700000000, 0, 0, :mail, 1)`,
			phparray.Of(":uid", uid, ":name", name, ":pass", pass, ":mail", mail, ":status", status))
		for i, role := range roles {
			exec(`INSERT INTO {user__roles} (bundle, deleted, entity_id, revision_id, langcode, delta, roles_target_id)
				VALUES ('user', 0, :uid, :uid, 'en', :delta, :role)`, phparray.Of(":uid", uid, ":delta", int64(i), ":role", role))
		}
	}
	insert(0, "", "", "", 0)
	insert(1, "admin", "admin@example.com", hash, 1, user.AdminRole)
	insert(2, "editor", "editor@example.com", hash, 1)
}

// TestUpgradeLegacyUserStorage: `gopal install` on a database whose user tables the
// storage before the Entity API created adopts them (users.go upgradeLegacyUserStorage):
// the tables become the reference site's, the accounts keep their rows, the uid sequence
// continues after the largest uid, and the administrator role exists. Running it again
// changes nothing.
func TestUpgradeLegacyUserStorage(t *testing.T) {
	conn := pgtest.Open(t)
	ctx := context.Background()
	src := site.ModuleSource{DrupalRoot: testkit.DrupalRoot(t)}
	if err := site.InstallWith(ctx, conn, src); err != nil {
		t.Fatal(err)
	}
	hash, _ := password.PHPPassword{}.Hash(adminPass)
	makeLegacy(t, conn, hash)
	if got := userTablesDDL(t, conn); got == referenceUserTablesDDL(t) {
		t.Fatal("the legacy tables are already Drupal's")
	}

	for range 2 {
		if err := site.InstallWith(ctx, conn, src); err != nil {
			t.Fatal(err)
		}
		if got, want := userTablesDDL(t, conn), referenceUserTablesDDL(t); got != want {
			t.Fatalf("user tables:\n%s\nwant:\n%s", got, want)
		}
	}
	accounts, err := site.Accounts(conn, src)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := accounts.LoadByName(ctx, "ADMIN")
	if err != nil || admin == nil || admin.UID != 1 || !admin.Admin || admin.Pass != hash || !slices.Equal(admin.RoleIDs, []string{user.AdminRole}) || admin.Created != 1700000000 {
		t.Fatalf("admin: %+v %v", admin, err)
	}
	if editor, err := accounts.LoadByMail(ctx, "editor@example.com"); err != nil || editor == nil || editor.UID != 2 || editor.Admin {
		t.Fatalf("editor: %+v %v", editor, err)
	}
	if anonymous, err := accounts.Load(ctx, 0); err != nil || anonymous == nil || anonymous.Name != "" {
		t.Fatalf("anonymous: %+v %v", anonymous, err)
	}
	// The uid sequence continues after the largest uid.
	uid, err := accounts.Create(ctx, &user.Account{Name: "writer", Mail: "writer@example.com", Pass: hash, Status: true}, 0)
	if err != nil || uid != 3 {
		t.Fatalf("new account: %d %v", uid, err)
	}
	// SetUpAdministrator finds the administrator by name.
	if uid, existing, err := site.SetUpAdministrator(ctx, conn, src, "admin", "admin@example.com", hash); err != nil || !existing || uid != 1 {
		t.Fatalf("SetUpAdministrator: %d %v %v", uid, existing, err)
	}
}

// TestSetUpAdministrator: `gopal install`'s administrator is uid 1, the placeholder of
// user_install(), with the administrator role (is_admin); its password is saved as given
// (pre-hashed), and a second account with another name gets the next uid.
func TestSetUpAdministrator(t *testing.T) {
	conn := pgtest.Open(t)
	ctx := context.Background()
	src := site.ModuleSource{DrupalRoot: testkit.DrupalRoot(t)}
	if err := site.InstallWith(ctx, conn, src); err != nil {
		t.Fatal(err)
	}
	hash, _ := password.PHPPassword{}.Hash(adminPass)
	uid, existing, err := site.SetUpAdministrator(ctx, conn, src, "admin", "admin@example.com", hash)
	if err != nil || existing || uid != 1 {
		t.Fatalf("SetUpAdministrator: %d %v %v", uid, existing, err)
	}
	accounts, err := site.Accounts(conn, src)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := accounts.Load(ctx, 1)
	if err != nil || admin == nil || admin.Name != "admin" || admin.Mail != "admin@example.com" || admin.Pass != hash || !admin.Admin || !admin.Status {
		t.Fatalf("admin: %+v %v", admin, err)
	}
	if !(password.PHPPassword{}).Check(adminPass, admin.Pass) {
		t.Fatal("the password hash was hashed again")
	}
	uid, existing, err = site.SetUpAdministrator(ctx, conn, src, "root", "root@example.com", hash)
	if err != nil || existing || uid != 2 {
		t.Fatalf("second administrator: %d %v %v", uid, existing, err)
	}
}

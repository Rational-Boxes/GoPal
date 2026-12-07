package site_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

// TestMenuTreeSchemaMatchesDrupal: `gopal install` creates the menu_tree table as Drupal's
// MenuTreeStorage::schemaDefinition() does on PostgreSQL: columns, defaults, indexes and
// comments as information_schema and pg_indexes report them on the reference site
// (testdata/menu_tree_schema_php.txt, from `drush sql:query`).
func TestMenuTreeSchemaMatchesDrupal(t *testing.T) {
	ctx := context.Background()
	conn := pgtest.Open(t)
	if err := site.InstallWith(ctx, conn, site.ModuleSource{DrupalRoot: testkit.DrupalRoot(t)}); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for i, q := range []string{
		"select column_name, data_type, character_maximum_length, is_nullable, column_default from information_schema.columns where table_name='menu_tree' order by ordinal_position",
		"select indexname, indexdef from pg_indexes where tablename='menu_tree' order by indexname",
		"select a.attname, col_description(a.attrelid, a.attnum) from pg_attribute a where a.attrelid='menu_tree'::regclass and a.attnum>0 order by a.attnum",
		"select obj_description('menu_tree'::regclass)",
	} {
		if i > 0 {
			fmt.Fprintln(&b)
		}
		writeRows(t, &b, conn, q)
	}
	want, err := os.ReadFile("testdata/menu_tree_schema_php.txt")
	if err != nil {
		t.Fatal(err)
	}
	// drush prints no trailing tab for a NULL last column.
	trim := func(s string) string {
		lines := strings.Split(strings.TrimSpace(s), "\n")
		for i, l := range lines {
			lines[i] = strings.TrimRight(l, " \t")
		}
		return strings.Join(lines, "\n")
	}
	if got := b.String(); trim(got) != trim(string(want)) {
		t.Errorf("menu_tree schema differs\n got:\n%s\nwant:\n%s", got, want)
	}
}

// TestMenuTreeRowsMatchDrupal: the rebuilt static links are stored as on the reference site
// (with ban enabled there): parents, depth, weight, provider, classes and the PHP-serialized
// TranslatableMarkup titles and descriptions.
func TestMenuTreeRowsMatchDrupal(t *testing.T) {
	ctx := context.Background()
	conn := pgtest.Open(t)
	if err := site.InstallWith(ctx, conn, site.ModuleSource{DrupalRoot: testkit.DrupalRoot(t)}); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	writeRows(t, &b, conn, `select id, parent, menu_name, route_name, weight, depth, has_children, discovered, provider, class, form_class, route_param_key, url, enabled, expanded,
		encode(title, 'escape') as title, encode(description, 'escape') as d, encode(options, 'escape') as o, encode(route_parameters, 'escape') as rp, encode(metadata, 'escape') as md
		from menu_tree where id in ('ban.admin_page', 'user.admin_index', 'system.admin_config') order by id`)
	tm := func(s string) string {
		return fmt.Sprintf(`O:48:"Drupal\\Core\\StringTranslation\\TranslatableMarkup":3:{s:9:"\000*\000string";s:%d:"%s";s:12:"\000*\000arguments";a:0:{}s:10:"\000*\000options";a:0:{}}`, len(s), s)
	}
	row := func(cols ...string) string { return strings.Join(cols, "\t") + "\n" }
	const def, form = `Drupal\Core\Menu\MenuLinkDefault`, `Drupal\Core\Menu\Form\MenuLinkDefaultForm`
	// The rows of `drush sql:query` on the reference site (mlid and p1..p9 left out).
	want := row("ban.admin_page", "user.admin_index", "admin", "ban.admin_page", "10", "4", "0", "1", "ban", def, form, "", "", "1", "0", tm("IP address bans"), tm("Ban visits from specific IP addresses."), "a:0:{}", "a:0:{}", "a:0:{}") +
		row("system.admin_config", "system.admin", "admin", "system.admin_config", "0", "2", "1", "1", "system", def, form, "", "", "1", "0", tm("Configuration"), tm("Administer settings."), "a:0:{}", "a:0:{}", "a:0:{}") +
		row("user.admin_index", "system.admin_config", "admin", "user.admin_index", "-20", "3", "1", "1", "user", def, form, "", "", "1", "0", tm("People"), tm("Configure user accounts."), "a:0:{}", "a:0:{}", "a:0:{}")
	if got := b.String(); got != want {
		t.Errorf("menu_tree rows differ\n got:\n%s\nwant:\n%s", got, want)
	}
}

// writeRows writes the rows of query, tab-separated (as `drush sql:query` prints them).
func writeRows(t *testing.T, b *strings.Builder, conn *db.Connection, query string) {
	t.Helper()
	st, err := conn.Query(context.Background(), query, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	list := db.FetchList
	rows, err := st.FetchAll(&list, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		var cols []string
		for _, v := range r.([]any) {
			cols = append(cols, phparray.ScalarString(v))
		}
		fmt.Fprintln(b, strings.Join(cols, "\t"))
	}
}

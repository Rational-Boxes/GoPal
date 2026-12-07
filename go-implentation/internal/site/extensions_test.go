package site_test

// Not ported Drupal tests: the site's extension system (internal/site/extensions.go):
// core.extension as gopal install writes it, the installers' validators, gopal theme, and
// the migration of the legacy state module list.

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/pgtest"
)

func keysOf(a *phparray.Array) []string {
	var out []string
	for _, k := range a.Keys() {
		out = append(out, phparray.ScalarString(k))
	}
	return out
}

func coreExtension(t *testing.T, cs *site.ConfigServices) *phparray.Array {
	t.Helper()
	data, err := cs.Active.Read(t.Context(), "core.extension")
	if err != nil || data == nil {
		t.Fatalf("core.extension: %v %v", data, err)
	}
	return data
}

// TestCoreExtensionAfterInstall: gopal install writes core.extension as Drupal's installer
// does for a site installed without a profile on PostgreSQL (the reference site, installed
// from the standard recipe, has the same shape): _core, module, theme, no profile key; the
// modules by weight, then name.
func TestCoreExtensionAfterInstall(t *testing.T) {
	ctx := context.Background()
	conn := pgtest.Open(t)
	src := site.ModuleSource{DrupalRoot: testkit.DrupalRoot(t)}
	if err := site.InstallWith(ctx, conn, src); err != nil {
		t.Fatal(err)
	}
	// Installing an installed module changes nothing.
	if err := site.InstallModule(ctx, conn, "ban", src); err != nil {
		t.Fatal(err)
	}
	cs := site.NewConfigServices(conn, src)
	ext := coreExtension(t, cs)
	assert.Equal(t, []string{"_core", "module", "theme"}, keysOf(ext))
	modules := ext.Value("module").(*phparray.Array)
	assert.Equal(t, []string{"ban", "block", "help", "path_alias", "pgsql", "system", "user"}, keysOf(modules))
	for _, k := range modules.Keys() {
		assert.Same(t, int64(0), modules.Value(k), phparray.ScalarString(k))
	}
	assert.Equal(t, []string{"claro"}, keysOf(ext.Value("theme").(*phparray.Array)))
	names, ok, err := site.EnabledModules(ctx, conn)
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, site.DefaultModules, names)

	// The schema version of each installed module (UpdateHookRegistry).
	st, err := conn.Query(ctx, "SELECT value FROM {key_value} WHERE collection = 'system.schema' AND name = 'ban'", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	v, _, _ := st.FetchField(0)
	assert.Equal(t, "8000", phparray.ScalarString(v))

	// The uninstall validators.
	for module, reason := range map[string]string{
		"user":  "The User module is required",
		"pgsql": "The module 'PostgreSQL' is providing the database driver 'pgsql'.",
		"block": "The Block module is part of the Gopal host",
	} {
		err := site.UninstallModule(ctx, conn, module, src)
		assert.ErrorIs(t, err, extension.ErrModuleUninstallValidator, module)
		assert.ErrorContains(t, err, "The following reasons prevent the modules from being uninstalled: "+reason)
	}
	assert.Error(t, site.UninstallModule(ctx, conn, "no_such_module", src))

	// gopal theme: a theme with its configuration; the default theme stays.
	assert.NoError(t, site.InstallTheme(ctx, conn, "stark", src))
	themes, err := site.InstalledThemes(ctx, conn)
	assert.NoError(t, err)
	assert.Equal(t, []string{"claro", "stark"}, themes)
	assert.NoError(t, site.UninstallTheme(ctx, conn, "stark", src))
	themes, _ = site.InstalledThemes(ctx, conn)
	assert.Equal(t, []string{"claro"}, themes)
	err = site.UninstallTheme(ctx, conn, "claro", src)
	assert.ErrorIs(t, err, extension.ErrInvalidArgument)
	assert.ErrorContains(t, err, "The current default theme claro cannot be uninstalled.")
	assert.ErrorIs(t, site.InstallTheme(ctx, conn, "no_such_theme", src), extension.ErrUnknownExtension)

	// Uninstalling ban removes it, its table and its schema version.
	assert.NoError(t, site.UninstallModule(ctx, conn, "ban", src))
	ext = coreExtension(t, site.NewConfigServices(conn, src))
	assert.False(t, ext.Value("module").(*phparray.Array).Has("ban"), "ban left core.extension")
	exists, _ := conn.Schema().TableExists(ctx, "ban_ip", true)
	assert.False(t, exists, "ban_ip is dropped")
	err = site.UninstallModule(ctx, conn, "ban", src)
	assert.True(t, err != nil && strings.Contains(err.Error(), "not installed"), "uninstalling twice")
}

// TestLegacyModuleListMigration: a site whose module list is the legacy state key (and
// whose module tables exist) gets core.extension from it, and the key is deleted.
func TestLegacyModuleListMigration(t *testing.T) {
	ctx := context.Background()
	conn := pgtest.Open(t)
	src := site.ModuleSource{DrupalRoot: testkit.DrupalRoot(t)}
	if err := site.InstallKeyValue(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Query(ctx, "INSERT INTO {key_value} (collection, name, value) VALUES ('state', 'gopal.module_list', :v)",
		phparray.Of(":v", `["ban","block","help","system","user"]`), nil); err != nil {
		t.Fatal(err)
	}
	// ban's table, as the legacy install made it.
	if err := conn.Schema().CreateTable(ctx, "ban_ip", phparray.Of(
		"fields", phparray.Of("iid", phparray.Of("type", "serial", "not null", true), "ip", phparray.Of("type", "varchar_ascii", "length", int64(40), "not null", true, "default", "")),
		"primary key", phparray.List("iid"))); err != nil {
		t.Fatal(err)
	}
	names, ok, err := site.EnabledModules(ctx, conn)
	assert.NoError(t, err)
	assert.True(t, ok, "the legacy list is read")
	assert.Equal(t, []string{"ban", "block", "help", "system", "user"}, names)
	if err := site.InstallWith(ctx, conn, src); err != nil {
		t.Fatal(err)
	}
	ext := coreExtension(t, site.NewConfigServices(conn, src))
	assert.True(t, slices.Contains(keysOf(ext.Value("module").(*phparray.Array)), "ban"), "ban in core.extension")
	st, err := conn.Query(ctx, "SELECT COUNT(*) FROM {key_value} WHERE collection = 'state' AND name = 'gopal.module_list'", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	n, _, _ := st.FetchField(0)
	assert.Equal(t, "0", phparray.ScalarString(n), "the legacy key is deleted")
}

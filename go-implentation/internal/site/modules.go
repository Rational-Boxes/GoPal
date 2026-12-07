package site

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/form"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/block"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/help"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/system"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// The module set (doc 03 §7). Two kinds of module make up a site:
//
//   - the host's own (system, user, block, help, path_alias, pgsql), wired by hand in this
//     package (or, for path_alias and pgsql, with nothing to wire yet) and always installed;
//   - sdk modules (ban so far), which declare themselves through sdk.Module.Register. Each
//     is compiled in (ext.RegisterStatic, see internal/staticmodules) or loaded from a Go
//     plugin in Config.PluginDir (ext.Load).
//
// The installed modules are core.extension's module list, in the config table, which
// module_installer (`gopal module install|uninstall`, extensions.go) changes; a running
// site does not see the change until it restarts (no kernel snapshot swap yet).

// hostModules are the modules the host provides, with their paths. system, user and
// path_alias are Drupal's required modules, pgsql the database driver's module (Drupal
// installs it first on PostgreSQL).
var hostModules = map[string]string{
	"block": block.Path, "help": help.Path, "system": system.Path, "user": user.Path,
	"path_alias": "core/modules/path_alias", "pgsql": "core/modules/pgsql",
}

// IsHostModule is whether name is one of the host's own modules (always installed).
func IsHostModule(name string) bool {
	_, ok := hostModules[name]
	return ok
}

// DefaultModules is the module list of a new site: the host's modules and ban. Install
// installs the sdk modules of it that are compiled in; the others need `gopal module
// install`.
var DefaultModules = []string{"ban", "block", "help", "path_alias", "pgsql", "system", "user"}

// ModuleSource is where sdk modules that are not compiled in come from: the plugin directory
// (dist/modules, holding <name>/<name>.so and <name>/<name>.module.json) and the host's ABI
// fingerprint the plugins must match (internal/buildinfo.ABI).
type ModuleSource struct {
	PluginDir string
	HostABI   string
	// DrupalRoot is the Drupal checkout with the modules' *.links.menu.yml: when set,
	// Install, InstallModule and UninstallModule rebuild the menu links (menu.go).
	DrupalRoot string
}

// ModuleInfo is an enabled module, in module order.
type ModuleInfo struct {
	Name, Path string
	// Origin is "host" (wired by internal/site), "static" (compiled in) or "plugin" (loaded
	// from File).
	Origin string
	File   string
	// Module is the sdk module (nil for the host's own).
	Module sdk.Module
}

// Permission is a static permission from an enabled module's *.permissions.yml.
type Permission struct {
	Name, Title, Description, Provider string
	RestrictAccess                     bool
}

// resolveModule finds the sdk module name: compiled in first (doc 03 §8: a static
// registration skips plugin.Open), then as a plugin.
func resolveModule(name string, src ModuleSource) (ModuleInfo, error) {
	if f := ext.Static(name); f != nil {
		m, err := newModule(name, f)
		return ModuleInfo{Name: name, Origin: "static", Module: m}, err
	}
	if src.PluginDir == "" {
		return ModuleInfo{}, fmt.Errorf("site: module %s is not compiled into this binary and no plugin directory is set", name)
	}
	f, file, err := ext.Load(src.PluginDir, name, src.HostABI)
	if err != nil {
		return ModuleInfo{}, fmt.Errorf("site: %w", err)
	}
	m, err := newModule(name, f)
	return ModuleInfo{Name: name, Origin: "plugin", File: file, Module: m}, err
}

func newModule(name string, f func() sdk.Module) (m sdk.Module, err error) {
	defer sdk.Recover(name, &err)
	m = f()
	if m == nil || m.Name() != name {
		return nil, fmt.Errorf("site: module %s's entry point returned another module", name)
	}
	return m, nil
}

// resolveModules is the installed modules (name => weight) as ModuleInfos in module order
// (module_config_sort(): weight, then name). The host's modules are there even when the
// list misses them, at weight 0.
func resolveModules(weights *phparray.Array, src ModuleSource) ([]ModuleInfo, error) {
	weights = orEmpty(weights).Copy()
	for name := range hostModules {
		if !weights.Has(name) {
			weights.Set(name, int64(0))
		}
	}
	var names []string
	for _, k := range extension.ModuleConfigSort(weights).Keys() {
		names = append(names, phparray.ScalarString(k))
	}
	return resolveOrdered(names, src)
}

// resolveOrdered is the modules named, in that order, as ModuleInfos.
func resolveOrdered(names []string, src ModuleSource) ([]ModuleInfo, error) {
	var list []ModuleInfo
	for _, name := range names {
		if path, ok := hostModules[name]; ok {
			list = append(list, ModuleInfo{Name: name, Path: path, Origin: "host"})
			continue
		}
		info, err := resolveModule(name, src)
		if err != nil {
			return nil, err
		}
		info.Path = info.Module.Path()
		list = append(list, info)
	}
	return list, nil
}

// register runs Register for the sdk modules, in module order.
func register(modules []ModuleInfo, c *sdk.Container) (*sdk.Registrations, error) {
	regs := sdk.NewRegistrations(c)
	for _, m := range modules {
		if m.Module == nil {
			continue
		}
		if err := callRegister(m.Module, regs); err != nil {
			return nil, fmt.Errorf("site: registering module %s: %w", m.Name, err)
		}
	}
	return regs, nil
}

func callRegister(m sdk.Module, regs *sdk.Registrations) (err error) {
	defer sdk.Recover(m.Name(), &err)
	return m.Register(sdk.NewRegistrar(m.Name(), regs))
}

// setUpModules resolves the enabled modules and runs their Register; the routing, blocks
// and assets are then built for s.modules.
func (s *Site) setUpModules(ctx context.Context) error {
	weights := phparray.New()
	for _, n := range s.cfg.Modules {
		weights.Set(n, int64(0))
	}
	if s.cfg.Modules == nil {
		var err error
		if weights, err = s.storedModules(ctx); err != nil {
			return err
		}
	}
	var err error
	if s.modules, err = resolveModules(weights, ModuleSource{PluginDir: s.cfg.PluginDir, HostABI: s.cfg.HostABI}); err != nil {
		return err
	}
	s.Modules = s.modules
	c := sdk.NewContainer()
	if s.cfg.DB != nil {
		c.Set("database", s.cfg.DB)
	}
	c.Set("logger", s.cfg.Logger)
	if s.Registrations, err = register(s.modules, c); err != nil {
		return err
	}
	if s.cfg.DB != nil {
		for _, schema := range s.Registrations.Schemas {
			exists, err := s.cfg.DB.Schema().TableExists(ctx, schema.Table, true)
			if err != nil {
				return err
			}
			if !exists {
				return fmt.Errorf("site: module %s's table %s is missing: run `gopal module install %s`", schema.Module, schema.Table, schema.Module)
			}
		}
	}
	return s.loadPermissions()
}

// storedModules is core.extension's module list (name => weight); a site without one has
// the host's modules and the compiled-in default modules.
func (s *Site) storedModules(ctx context.Context) (*phparray.Array, error) {
	if s.cfg.DB != nil {
		weights, ok, err := storedModuleWeights(ctx, s.cfg.DB)
		if err != nil || ok {
			return weights, err
		}
	}
	weights := phparray.New()
	for _, n := range defaultModuleList() {
		weights.Set(n, int64(0))
	}
	return weights, nil
}

func defaultModuleList() []string {
	var names []string
	for _, name := range DefaultModules {
		if _, ok := hostModules[name]; ok || ext.Static(name) != nil {
			names = append(names, name)
		}
	}
	return names
}

// loadPermissions reads the enabled modules' *.permissions.yml (PermissionHandler's YAML
// discovery; permission_callbacks are not supported yet).
func (s *Site) loadPermissions() error {
	s.Permissions = nil
	for _, m := range s.modules {
		data, err := fs.ReadFile(s.root, m.Path+"/"+m.Name+".permissions.yml")
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		decoded, err := serialization.YAMLDecode(string(data))
		if err != nil {
			return fmt.Errorf("site: %s.permissions.yml: %w", m.Name, err)
		}
		perms, _ := decoded.(*phparray.Array)
		if perms == nil {
			continue
		}
		for k, v := range perms.All() {
			name := phparray.ScalarString(k)
			def, ok := v.(*phparray.Array)
			if !ok || name == "permission_callbacks" {
				continue
			}
			s.Permissions = append(s.Permissions, Permission{
				Name: name, Provider: m.Name,
				Title:          phparray.ScalarString(def.Value("title")),
				Description:    phparray.ScalarString(def.Value("description")),
				RestrictAccess: phparray.ToBool(def.Value("restrict access")),
			})
		}
	}
	return nil
}

// wireModules builds what the sdk modules registered once the routing exists: their forms
// under the routes' _form names and their middlewares. Like the ban wiring before it, this
// needs the database; a site without one serves the modules' routes without controllers.
func (s *Site) wireModules() error {
	c := s.Registrations.Container
	c.Set("url_generator", s.URLs)
	if s.cfg.DB == nil {
		return nil
	}
	for _, def := range s.Registrations.Forms {
		v, err := build(def.Module, func() (any, error) { return def.Factory(c) })
		if err != nil {
			return fmt.Errorf("site: form %s: %w", def.Name, err)
		}
		f, ok := v.(form.Form)
		if !ok {
			return fmt.Errorf("site: form %s of module %s is a %T, not a form", def.Name, def.Module, v)
		}
		s.controllers[def.Name] = s.formController(f)
	}
	for _, def := range s.Registrations.Middlewares {
		wrap, err := build(def.Module, func() (func(next http.Handler) http.Handler, error) { return def.Factory(c) })
		if err != nil {
			return fmt.Errorf("site: middleware %s: %w", def.ID, err)
		}
		s.moduleMiddlewares = append(s.moduleMiddlewares, Middleware{ID: def.ID, Priority: def.Priority, Wrap: wrap})
	}
	return nil
}

func build[T any](module string, f func() (T, error)) (v T, err error) {
	defer sdk.Recover(module, &err)
	return f()
}

// helpHooks are the enabled modules' hook_help() implementations, in module order. A panic
// in one is an error naming the module.
func (s *Site) helpHooks() []help.Implementation {
	var list []help.Implementation
	for _, impl := range sdk.Implementations(s.Registrations, help.Hook) {
		fn, module := impl.Fn, impl.Module
		list = append(list, help.Implementation{Module: module, Help: func(ctx context.Context, routeName string, m *routing.Match) (out any, err error) {
			defer sdk.Recover(module, &err)
			return fn(ctx, routeName, m)
		}})
	}
	return list
}

// InstallWith is `gopal install` for the site's database: the host's tables (sessions,
// key_value), the config table, core's default configuration, then the modules
// in the order Drupal's installer installs them (the database driver's module, system,
// the required modules, the others) through module_installer, and Claro through
// theme_installer as the default and administration theme. src.DrupalRoot is required:
// the modules' info and configuration are read from the checkout.
//
// A site with no core.extension gets the modules of the legacy state list
// gopal.module_list when it has one (the module list before core.extension; the state
// key is then deleted), else DefaultModules' modules that Gopal has. A site that has
// core.extension keeps its modules; missing tables of its modules are created, so the
// command can run again.
func InstallWith(ctx context.Context, conn *db.Connection, src ModuleSource) error {
	if src.DrupalRoot == "" {
		return errors.New("site: installing needs the Drupal checkout (ModuleSource.DrupalRoot)")
	}
	if err := (&session.Manager{DB: conn}).Install(ctx); err != nil {
		return err
	}
	if err := InstallKeyValue(ctx, conn); err != nil {
		return err
	}
	cs := NewConfigServices(conn, src)
	if err := cs.Active.EnsureTableExists(ctx); err != nil {
		return err
	}
	// A database whose user tables Gopal's storage before the Entity API created gets the
	// user entity's tables and installed definitions (users.go).
	if _, err := upgradeLegacyUserStorage(ctx, cs); err != nil {
		return err
	}
	exists, err := cs.Active.Exists(ctx, "core.extension")
	if err != nil {
		return err
	}
	legacy, hasLegacy, err := legacyModuleList(ctx, conn)
	if err != nil {
		return err
	}
	if exists {
		if hasLegacy {
			if err := deleteLegacyModuleList(ctx, conn); err != nil {
				return err
			}
		}
		x, err := cs.bootExtensions(ctx)
		if err != nil {
			return err
		}
		if err := createTables(ctx, conn, x.kernel.regs.Schemas); err != nil {
			return err
		}
		if err := ensureAdministratorRole(ctx, cs); err != nil {
			return err
		}
		return installMenu(ctx, conn, src, x.kernel.modules)
	}
	names := defaultModuleList()
	if hasLegacy {
		names = legacy
		// The modules of a legacy list have their tables already.
		cs.keepExistingTables = true
	}
	if err := cs.installSite(ctx, names); err != nil {
		return err
	}
	if err := ensureAdministratorRole(ctx, cs); err != nil {
		return err
	}
	if hasLegacy {
		return deleteLegacyModuleList(ctx, conn)
	}
	return nil
}

// installMenu creates the menu_tree table and, with a Drupal root, rebuilds the menu links
// of modules (what Drupal's module installer gets from the router rebuild).
func installMenu(ctx context.Context, conn *db.Connection, src ModuleSource, modules []ModuleInfo) error {
	if src.DrupalRoot == "" {
		storage, _ := newMenuLinkManager(conn, nil, nil, nil, nil)
		return storage.EnsureTableExists(ctx)
	}
	return rebuildMenu(ctx, conn, src.DrupalRoot, modules)
}

// InstallModule is `gopal module install NAME`: module_installer->install([name]), with
// the modules it depends on. The module is resolved first (compiled in, else a plugin of
// src.PluginDir), so a module the host cannot load changes nothing. Installing an
// installed module does nothing. A running site sees the module after a restart.
func InstallModule(ctx context.Context, conn *db.Connection, name string, src ModuleSource) error {
	if _, ok := hostModules[name]; !ok {
		if _, err := resolveModule(name, src); err != nil {
			return err
		}
	}
	cs, err := installedConfigServices(ctx, conn, src)
	if err != nil {
		return err
	}
	return cs.InstallModules(ctx, []string{name}, true)
}

// UninstallModule is `gopal module uninstall NAME`: module_installer->uninstall([name]),
// with the installed modules that depend on it. The uninstall validators can refuse
// (required modules, the database driver's, modules a theme needs, the host's own). A
// plugin's code stays mapped until the process ends (a Go plugin cannot be unloaded); a
// running site drops the module after a restart.
func UninstallModule(ctx context.Context, conn *db.Connection, name string, src ModuleSource) error {
	cs, err := installedConfigServices(ctx, conn, src)
	if err != nil {
		return err
	}
	return cs.UninstallModules(ctx, []string{name}, true)
}

// InstallTheme is `gopal theme install NAME`: theme_installer->install([name]), with its
// base themes.
func InstallTheme(ctx context.Context, conn *db.Connection, name string, src ModuleSource) error {
	cs, err := installedConfigServices(ctx, conn, src)
	if err != nil {
		return err
	}
	return cs.InstallThemes(ctx, []string{name}, true)
}

// UninstallTheme is `gopal theme uninstall NAME`: theme_installer->uninstall([name]).
func UninstallTheme(ctx context.Context, conn *db.Connection, name string, src ModuleSource) error {
	cs, err := installedConfigServices(ctx, conn, src)
	if err != nil {
		return err
	}
	return cs.UninstallThemes(ctx, []string{name})
}

func createTables(ctx context.Context, conn *db.Connection, schemas []sdk.SchemaDefinition) error {
	for _, schema := range schemas {
		exists, err := conn.Schema().TableExists(ctx, schema.Table, true)
		if err != nil {
			return err
		}
		if !exists {
			if err := conn.Schema().CreateTable(ctx, schema.Table, schema.Spec); err != nil {
				return fmt.Errorf("site: module %s: creating %s: %w", schema.Module, schema.Table, err)
			}
		}
	}
	return nil
}

func moduleNames(modules []ModuleInfo) []string {
	names := make([]string, len(modules))
	for i, m := range modules {
		names[i] = m.Name
	}
	return names
}

// KeyValueSchema is the key_value table (DatabaseStorage's schema), where the site keeps its
// state: the private key, the hash salt, the site name and the module list.
func KeyValueSchema() *phparray.Array {
	return phparray.Of(
		"fields", phparray.Of(
			"collection", phparray.Of("type", "varchar_ascii", "length", int64(128), "not null", true, "default", ""),
			"name", phparray.Of("type", "varchar_ascii", "length", int64(128), "not null", true, "default", ""),
			"value", phparray.Of("type", "blob", "not null", true, "size", "big"),
		),
		"primary key", phparray.List("collection", "name"),
	)
}

// InstallKeyValue creates the key_value table when it is missing.
func InstallKeyValue(ctx context.Context, conn *db.Connection) error {
	exists, err := conn.Schema().TableExists(ctx, "key_value", true)
	if err != nil || exists {
		return err
	}
	return conn.Schema().CreateTable(ctx, "key_value", KeyValueSchema())
}

// EnabledModules is the installed modules, in core.extension's order (weight, then name),
// and false when the site has no module list yet. A site installed before core.extension
// was the source of truth has its legacy state list until `gopal install` runs again.
func EnabledModules(ctx context.Context, conn *db.Connection) ([]string, bool, error) {
	weights, ok, err := storedModuleWeights(ctx, conn)
	if err != nil || !ok {
		return nil, ok, err
	}
	var names []string
	for _, k := range weights.Keys() {
		names = append(names, phparray.ScalarString(k))
	}
	return names, true, nil
}

// storedModuleWeights is core.extension's module list (name => weight), else the legacy
// state list at weight 0.
func storedModuleWeights(ctx context.Context, conn *db.Connection) (*phparray.Array, bool, error) {
	exists, err := conn.Schema().TableExists(ctx, ConfigTable, true)
	if err != nil {
		return nil, false, err
	}
	if exists {
		data, err := config.NewDatabaseStorage(conn, ConfigTable, nil, config.DefaultCollection).Read(ctx, "core.extension")
		if err != nil {
			return nil, false, err
		}
		if data != nil {
			modules, _ := data.Value("module").(*phparray.Array)
			return extension.ModuleConfigSort(orEmpty(modules)), true, nil
		}
	}
	names, ok, err := legacyModuleList(ctx, conn)
	if err != nil || !ok {
		return nil, false, err
	}
	weights := phparray.New()
	for _, n := range names {
		weights.Set(n, int64(0))
	}
	return extension.ModuleConfigSort(weights), true, nil
}

// legacyModuleListState is the state key of the module list before core.extension.
const legacyModuleListState = "gopal.module_list"

// legacyModuleList is the legacy state list, and false when there is none.
func legacyModuleList(ctx context.Context, conn *db.Connection) ([]string, bool, error) {
	exists, err := conn.Schema().TableExists(ctx, "key_value", true)
	if err != nil || !exists {
		return nil, false, err
	}
	st, err := conn.Query(ctx, "SELECT value FROM {key_value} WHERE collection = 'state' AND name = :name", phparray.Of(":name", legacyModuleListState), nil)
	if err != nil {
		return nil, false, err
	}
	v, ok, err := st.FetchField(0)
	if err != nil || !ok {
		return nil, false, err
	}
	var names []string
	if err := json.Unmarshal([]byte(phparray.ScalarString(v)), &names); err != nil {
		return nil, false, fmt.Errorf("site: state %s: %w", legacyModuleListState, err)
	}
	return names, true, nil
}

func deleteLegacyModuleList(ctx context.Context, conn *db.Connection) error {
	_, err := conn.Query(ctx, "DELETE FROM {key_value} WHERE collection = 'state' AND name = :name", phparray.Of(":name", legacyModuleListState), nil)
	return err
}

// InstalledThemes is core.extension's theme list.
func InstalledThemes(ctx context.Context, conn *db.Connection) ([]string, error) {
	exists, err := conn.Schema().TableExists(ctx, ConfigTable, true)
	if err != nil || !exists {
		return nil, err
	}
	data, err := config.NewDatabaseStorage(conn, ConfigTable, nil, config.DefaultCollection).Read(ctx, "core.extension")
	if err != nil || data == nil {
		return nil, err
	}
	themes, _ := data.Value("theme").(*phparray.Array)
	var names []string
	for _, k := range orEmpty(themes).Keys() {
		names = append(names, phparray.ScalarString(k))
	}
	return names, nil
}

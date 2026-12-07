package site

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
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
//   - the host's own (system, user, block, help), wired by hand in this package and always
//     enabled;
//   - sdk modules (ban so far), which declare themselves through sdk.Module.Register. Each
//     is compiled in (ext.RegisterStatic, see internal/staticmodules) or loaded from a Go
//     plugin in Config.PluginDir (ext.Load).
//
// The enabled modules are stored in the key_value table (state gopal.module_list, a JSON
// list), Drupal's core.extension module list. `gopal module install|uninstall` changes it;
// a running site does not see the change until it restarts (no kernel snapshot swap yet).

// hostModules are the modules the host wires itself, with their paths.
var hostModules = map[string]string{
	"block": block.Path, "help": help.Path, "system": system.Path, "user": user.Path,
}

// IsHostModule is whether name is one of the host's own modules (always enabled).
func IsHostModule(name string) bool {
	_, ok := hostModules[name]
	return ok
}

// DefaultModules is the module list of a new site: the host's modules and ban (the modules
// Gopal had before the list was stored). Install enables the sdk modules of it that are
// compiled in; the others need `gopal module install`.
var DefaultModules = []string{"ban", "block", "help", "system", "user"}

// moduleListState is the state key of the enabled module list.
const moduleListState = "gopal.module_list"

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

// resolveModules is the enabled module list as ModuleInfos, in the list's (sorted) order.
func resolveModules(names []string, src ModuleSource) ([]ModuleInfo, error) {
	names = slices.Clone(names)
	slices.Sort(names)
	names = slices.Compact(names)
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
	// The host's modules are required: they are there even when the list misses them.
	for name, path := range hostModules {
		if !slices.ContainsFunc(list, func(m ModuleInfo) bool { return m.Name == name }) {
			list = append(list, ModuleInfo{Name: name, Path: path, Origin: "host"})
		}
	}
	slices.SortFunc(list, func(a, b ModuleInfo) int { return strings.Compare(a.Name, b.Name) })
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
	names := s.cfg.Modules
	if names == nil {
		var err error
		if names, err = s.storedModules(ctx); err != nil {
			return err
		}
	}
	var err error
	if s.modules, err = resolveModules(names, ModuleSource{PluginDir: s.cfg.PluginDir, HostABI: s.cfg.HostABI}); err != nil {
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

// storedModules is the stored module list; a site without one has the host's modules and
// the compiled-in default modules.
func (s *Site) storedModules(ctx context.Context) ([]string, error) {
	if s.cfg.DB != nil {
		names, ok, err := EnabledModules(ctx, s.cfg.DB)
		if err != nil || ok {
			return names, err
		}
	}
	return defaultModuleList(), nil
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

// Install creates the tables of the host's modules (users, sessions, key_value) and of
// the enabled sdk modules (hook_schema()). Tables that exist are kept, so it can run again
// after modules were added. A site with no module list gets DefaultModules' compiled-in
// modules.
func Install(ctx context.Context, conn *db.Connection) error {
	return InstallWith(ctx, conn, ModuleSource{})
}

// InstallWith is Install with plugin modules found in src.
func InstallWith(ctx context.Context, conn *db.Connection, src ModuleSource) error {
	if err := (&user.DBStorage{DB: conn}).Install(ctx); err != nil {
		return err
	}
	if err := (&session.Manager{DB: conn}).Install(ctx); err != nil {
		return err
	}
	if err := InstallKeyValue(ctx, conn); err != nil {
		return err
	}
	names, ok, err := EnabledModules(ctx, conn)
	if err != nil {
		return err
	}
	if !ok {
		names = defaultModuleList()
	}
	modules, err := resolveModules(names, src)
	if err != nil {
		return err
	}
	regs, err := register(modules, nil)
	if err != nil {
		return err
	}
	if err := createTables(ctx, conn, regs.Schemas); err != nil {
		return err
	}
	if !ok {
		if err := setEnabledModules(ctx, conn, moduleNames(modules)); err != nil {
			return err
		}
	}
	return installMenu(ctx, conn, src, modules)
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

// reinstallMenu is installMenu for the stored module list.
func reinstallMenu(ctx context.Context, conn *db.Connection, src ModuleSource) error {
	names, err := storedOrDefault(ctx, conn)
	if err != nil {
		return err
	}
	modules, err := resolveModules(names, src)
	if err != nil {
		return err
	}
	return installMenu(ctx, conn, src, modules)
}

// InstallModule installs the sdk module name (doc 03 §7, reduced to what ban needs): its
// hook_schema() tables are created and it is added to the module list. On a site with a
// config table it is added to core.extension and its default configuration installed. Installing an
// installed module creates its missing tables only. A running site sees the module after
// a restart.
func InstallModule(ctx context.Context, conn *db.Connection, name string, src ModuleSource) error {
	if _, ok := hostModules[name]; ok {
		return fmt.Errorf("site: %s is part of the host and always installed", name)
	}
	info, err := resolveModule(name, src)
	if err != nil {
		return err
	}
	regs, err := register([]ModuleInfo{info}, nil)
	if err != nil {
		return err
	}
	if err := createTables(ctx, conn, regs.Schemas); err != nil {
		return err
	}
	names, err := storedOrDefault(ctx, conn)
	if err != nil {
		return err
	}
	if !slices.Contains(names, name) {
		names = append(names, name)
	}
	if err := setEnabledModules(ctx, conn, names); err != nil {
		return err
	}
	if cs, err := configServicesFor(ctx, conn, src); err != nil {
		return err
	} else if cs != nil {
		if err := cs.installModuleConfig(ctx, name); err != nil {
			return fmt.Errorf("site: installing the configuration of %s: %w", name, err)
		}
	}
	return reinstallMenu(ctx, conn, src)
}

// UninstallModule uninstalls the sdk module name: its tables are dropped and it leaves the
// module list (and core.extension, its configuration removed, on a site with a config
// table). A plugin's code stays mapped until the process ends (a Go plugin cannot be
// unloaded); a running site drops the module after a restart.
func UninstallModule(ctx context.Context, conn *db.Connection, name string, src ModuleSource) error {
	if _, ok := hostModules[name]; ok {
		return fmt.Errorf("site: %s is part of the host and cannot be uninstalled", name)
	}
	names, err := storedOrDefault(ctx, conn)
	if err != nil {
		return err
	}
	if !slices.Contains(names, name) {
		return fmt.Errorf("site: module %s is not installed", name)
	}
	info, err := resolveModule(name, src)
	if err != nil {
		return err
	}
	regs, err := register([]ModuleInfo{info}, nil)
	if err != nil {
		return err
	}
	for _, schema := range regs.Schemas {
		exists, err := conn.Schema().TableExists(ctx, schema.Table, true)
		if err != nil {
			return err
		}
		if exists {
			if _, err := conn.Schema().DropTable(ctx, schema.Table); err != nil {
				return fmt.Errorf("site: dropping %s: %w", schema.Table, err)
			}
		}
	}
	if cs, err := configServicesFor(ctx, conn, src); err != nil {
		return err
	} else if cs != nil {
		if err := cs.uninstallModuleConfig(ctx, name); err != nil {
			return fmt.Errorf("site: removing the configuration of %s: %w", name, err)
		}
	}
	if err := setEnabledModules(ctx, conn, slices.DeleteFunc(names, func(n string) bool { return n == name })); err != nil {
		return err
	}
	return reinstallMenu(ctx, conn, src)
}

func storedOrDefault(ctx context.Context, conn *db.Connection) ([]string, error) {
	if err := InstallKeyValue(ctx, conn); err != nil {
		return nil, err
	}
	names, ok, err := EnabledModules(ctx, conn)
	if err != nil || ok {
		return names, err
	}
	return defaultModuleList(), nil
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

// EnabledModules is the stored module list, and false when the site has none yet.
func EnabledModules(ctx context.Context, conn *db.Connection) ([]string, bool, error) {
	exists, err := conn.Schema().TableExists(ctx, "key_value", true)
	if err != nil || !exists {
		return nil, false, err
	}
	st, err := conn.Query(ctx, "SELECT value FROM {key_value} WHERE collection = 'state' AND name = :name", phparray.Of(":name", moduleListState), nil)
	if err != nil {
		return nil, false, err
	}
	v, ok, err := st.FetchField(0)
	if err != nil || !ok {
		return nil, false, err
	}
	var names []string
	if err := json.Unmarshal([]byte(phparray.ScalarString(v)), &names); err != nil {
		return nil, false, fmt.Errorf("site: state %s: %w", moduleListState, err)
	}
	return names, true, nil
}

func setEnabledModules(ctx context.Context, conn *db.Connection, names []string) error {
	names = slices.Clone(names)
	slices.Sort(names)
	names = slices.Compact(names)
	encoded, _ := json.Marshal(names)
	if _, err := conn.Query(ctx, "DELETE FROM {key_value} WHERE collection = 'state' AND name = :name", phparray.Of(":name", moduleListState), nil); err != nil {
		return err
	}
	_, err := conn.Query(ctx, "INSERT INTO {key_value} (collection, name, value) VALUES ('state', :name, :value)",
		phparray.Of(":name", moduleListState, ":value", string(encoded)), nil)
	return err
}

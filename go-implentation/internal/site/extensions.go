package site

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// The extension system of a site (Drupal\Core\Extension): extension.list.module,
// extension.list.theme and extension.list.profile over the Drupal checkout's info files,
// theme_handler, module_installer and theme_installer, with core.extension (in the config
// table) as the list of installed extensions.
//
// The module list holds the modules Gopal can run: the host's own, the compiled-in sdk
// modules and those in the plugin directory, with their info from the checkout. A module
// of the checkout without Go code does not exist for Gopal. The theme list is the
// checkout's themes; Gopal renders Claro whatever themes are installed.

// siteState is the state service the extension lists keep their paths in
// (system.<type>.files). The lists are rebuilt in each process, so it is a memory store.
type siteState map[string]any

func (s siteState) Get(_ context.Context, key string, def any) (any, error) {
	if v, ok := s[key]; ok {
		return v, nil
	}
	return def, nil
}
func (s siteState) Set(_ context.Context, key string, value any) error { s[key] = value; return nil }
func (s siteState) Delete(_ context.Context, key string) error         { delete(s, key); return nil }

// kernelModules is the kernel's module list as the module handler holds it
// (getModuleList()/setModuleList()), and the module handler's alter() for the extension
// lists.
//
// adapt: hook_system_info_alter() has no sdk hook yet, so alter() does nothing.
type kernelModules struct {
	list *extension.Extensions
}

func (k *kernelModules) ModuleList() *extension.Extensions        { return k.list }
func (k *kernelModules) SetModuleList(list *extension.Extensions) { k.list = list }
func (k *kernelModules) Alter(context.Context, string, any, any, any) error {
	return nil
}
func (k *kernelModules) BuildModuleDependencies(modules *extension.Extensions) *extension.Extensions {
	return extension.BuildModuleDependencies(modules)
}

// Extensions are a site's extension services.
type Extensions struct {
	root     fs.FS
	rootDir  string
	src      ModuleSource
	conn     *db.Connection
	cs       *ConfigServices
	handler  *kernelModules
	Modules  *extension.ModuleList
	Themes   *extension.ThemeList
	Profiles *extension.List
	Engines  *extension.List
	// ThemeHandler is theme_handler.
	ThemeHandler *extension.ThemeHandler
	// ModuleInstaller is module_installer, ThemeInstaller theme_installer.
	ModuleInstaller *extension.ModuleInstaller
	ThemeInstaller  *extension.ThemeInstaller
	// kernel is the modules the installer's kernel runs: their sdk registrations give
	// hook_schema(), hook_install() and the other install hooks.
	kernel *installerKernel
}

// discoveryOptions are the settings of extension discovery: no tests directories, and no
// install profile (Gopal installs no profile, so profiles' modules are not found).
func discoveryOptions() extension.DiscoveryOptions {
	return extension.DiscoveryOptions{ProfileDirectoriesFromSettings: func() []extension.ProfileDirectory {
		return []extension.ProfileDirectory{{Key: "0", Path: extension.NoProfileDirectory}}
	}}
}

// newExtensions builds the extension lists of cs's site.
func newExtensions(cs *ConfigServices) *Extensions {
	root := os.DirFS(cs.DrupalRoot)
	x := &Extensions{root: root, rootDir: cs.DrupalRoot, src: cs.src, conn: cs.Conn, cs: cs, handler: &kernelModules{list: extension.NewExtensions(nil)}}
	parser := extension.NewInfoParser(root)
	st := siteState{}
	x.Profiles = extension.NewProfileList(root, "profile", cache.NewNullBackend("default"), parser, x.handler, st, "")
	x.Profiles.DiscoveryOptions = discoveryOptions()
	x.Modules = extension.NewModuleList(root, "module", cache.NewNullBackend("default"), parser, x.handler, st, cs.Factory, x.Profiles, "", nil)
	x.Modules.DiscoveryOptions = discoveryOptions()
	scan := x.Modules.DoScanExtensions
	x.Modules.DoScanExtensions = func(ctx context.Context) ([]*extension.Extension, error) {
		all, err := scan(ctx)
		if err != nil {
			return nil, err
		}
		available := x.availableModules()
		return slices.DeleteFunc(all, func(e *extension.Extension) bool { return !available[e.Name()] }), nil
	}
	x.Engines = extension.NewThemeEngineList(root, "theme_engine", cache.NewNullBackend("default"), parser, x.handler, st)
	x.Engines.DiscoveryOptions = discoveryOptions()
	x.Themes = extension.NewThemeList(root, "theme", cache.NewNullBackend("default"), parser, x.handler, st, cs.Factory, x.Engines, "")
	x.Themes.DiscoveryOptions = discoveryOptions()
	x.ThemeHandler = extension.NewThemeHandler(root, cs.Factory, x.Themes)
	x.kernel = &installerKernel{x: x}
	t := stringtranslation.Translation(nil)
	validators := []extension.ModuleUninstallValidator{
		extension.NewRequiredModuleUninstallValidator(t, x.Modules),
		extension.NewModuleRequiredByThemesUninstallValidator(t, x.Modules, x.Themes),
		extension.NewDatabaseDriverUninstallValidator(t, x.Modules, cs.Conn),
		hostModuleUninstallValidator{modules: x.Modules},
	}
	x.ModuleInstaller = &extension.ModuleInstaller{
		Root: root, Config: cs.Factory, ConfigInstaller: cs.Installer, ConfigManager: cs.Manager,
		Modules: x.Modules, Themes: x.Themes, ModuleHandler: x.handler, Hooks: x.kernel,
		Connection: cs.Conn, UpdateRegistry: updateHookRegistry{conn: cs.Conn},
		UninstallValidators: validators, Logger: cs.logger(),
		UpdateKernel:  x.kernel.update,
		RebuildRouter: x.kernel.rebuildRouter,
		ResetSystem:   func(context.Context) error { cs.resetSchema(); return nil },
		FlushCaches:   x.kernel.flushCaches,
		EntityTypes:   entityTypeInstaller{cs: cs},
	}
	x.ThemeInstaller = &extension.ThemeInstaller{
		ThemeHandler: x.ThemeHandler, Config: cs.Factory, ConfigInstaller: cs.Installer, Hooks: x.kernel,
		ConfigManager: cs.Manager, Modules: x.Modules, Themes: x.Themes, Logger: cs.logger(),
		ResetSystem: func(context.Context, *extension.Extensions) error { cs.resetSchema(); return nil },
	}
	x.ThemeInstaller.Translation = t
	return x
}

// boot is the kernel's start: the module handler gets core.extension's modules, and the
// installer's kernel their registrations.
func (x *Extensions) boot(ctx context.Context) error {
	data, err := x.cs.Active.Read(ctx, "core.extension")
	if err != nil {
		return err
	}
	var list []*extension.Extension
	if data != nil {
		modules, _ := data.Value("module").(*phparray.Array)
		for _, k := range extension.ModuleConfigSort(orEmpty(modules)).Keys() {
			name := phparray.ScalarString(k)
			p, err := x.Modules.Path(ctx, name)
			if err != nil {
				return fmt.Errorf("site: core.extension lists %s: %w", name, err)
			}
			list = append(list, extension.NewExtension(x.root, "module", p+"/"+name+".info.yml", ""))
		}
	}
	x.handler.SetModuleList(extension.NewExtensions(list))
	return x.kernel.update(ctx, x.handler.ModuleList())
}

func orEmpty(a *phparray.Array) *phparray.Array {
	if a == nil {
		return phparray.New()
	}
	return a
}

// availableModules are the modules Gopal can run: the host's, the compiled-in ones and
// those in the plugin directory.
func (x *Extensions) availableModules() map[string]bool {
	out := map[string]bool{}
	for n := range hostModules {
		out[n] = true
	}
	for _, n := range ext.StaticNames() {
		out[n] = true
	}
	if x.src.PluginDir != "" {
		entries, _ := os.ReadDir(x.src.PluginDir)
		for _, e := range entries {
			if _, err := ext.ReadManifest(x.src.PluginDir, e.Name()); err == nil {
				out[e.Name()] = true
			}
		}
	}
	return out
}

func (x *Extensions) list(ctx context.Context, typ string) (*extension.Extensions, error) {
	switch typ {
	case "module":
		return x.Modules.GetList(ctx, false)
	case "theme":
		return x.Themes.GetList(ctx, false)
	case "profile":
		return x.Profiles.GetList(ctx, false)
	}
	return extension.NewExtensions(nil), nil
}

// Reset is the reset() of the lists and the theme handler.
func (x *Extensions) Reset(ctx context.Context) error {
	if err := x.Modules.Reset(ctx); err != nil {
		return err
	}
	if err := x.Profiles.Reset(ctx); err != nil {
		return err
	}
	return x.ThemeHandler.Reset(ctx)
}

var _ config.ExtensionLists = (*Extensions)(nil)
var _ config.ExtensionLister = (*Extensions)(nil)

// ExtensionList is getList() as the config importer and its validators read it.
func (x *Extensions) ExtensionList(ctx context.Context, typ string) (map[string]config.ExtensionData, error) {
	list, err := x.list(ctx, typ)
	if err != nil {
		return nil, err
	}
	out := map[string]config.ExtensionData{}
	for _, e := range list.All() {
		d := config.ExtensionData{
			Label:     phparray.ScalarString(e.Info.Value("name")),
			Sort:      int(phparray.ToInt(e.Value("sort"))),
			Required:  phparray.ToBool(e.Info.Value("required")),
			Installed: phparray.ToInt(e.Value("status")) == 1,
		}
		if r, ok := e.Value("requires").(*phparray.Array); ok {
			for _, k := range r.Keys() {
				d.Requires = append(d.Requires, phparray.ScalarString(k))
			}
		}
		if r, ok := e.Value("required_by").(*phparray.Array); ok {
			for _, k := range r.Keys() {
				d.RequiredBy = append(d.RequiredBy, phparray.ScalarString(k))
			}
		}
		out[e.Name()] = d
	}
	return out, nil
}

// Scan is ExtensionDiscovery::scan($type) for the install storages.
func (x *Extensions) Scan(ctx context.Context, kind string) ([]config.ExtensionFiles, error) {
	list, err := x.list(ctx, kind)
	if err != nil {
		return nil, err
	}
	var out []config.ExtensionFiles
	for _, e := range list.All() {
		out = append(out, config.ExtensionFiles{Name: e.Name(), Files: x.dir(e.Path())})
	}
	return out, nil
}

func (x *Extensions) dir(p string) fs.FS {
	return os.DirFS(filepath.Join(x.rootDir, filepath.FromSlash(p)))
}

// Files is the extension's files (ExtensionPathResolver::getPath() as an FS); "core" is
// the core directory.
func (x *Extensions) Files(typ, name string) fs.FS {
	if typ == "core" || name == "core" {
		return x.dir("core")
	}
	list, err := x.list(context.Background(), typ)
	if err != nil {
		return nil
	}
	if e := list.Get(name); e != nil {
		return x.dir(e.Path())
	}
	return nil
}

// hostModuleUninstallValidator refuses to uninstall block and help: Gopal wires them by
// hand, so it cannot run without them (Drupal can). system, user and path_alias are
// refused by RequiredModuleUninstallValidator, pgsql by DatabaseDriverUninstallValidator.
type hostModuleUninstallValidator struct {
	modules *extension.ModuleList
}

func (v hostModuleUninstallValidator) Validate(ctx context.Context, module string) ([]render.Markup, error) {
	if _, ok := hostModules[module]; !ok || module == "system" || module == "user" || module == "path_alias" || module == "pgsql" {
		return nil, nil
	}
	name, err := v.modules.Name(ctx, module)
	if err != nil {
		return nil, err
	}
	return []render.Markup{render.NewFormattableMarkup("The @module module is part of the Gopal host", render.Args{"@module": name})}, nil
}

// updateHookRegistry is update.update_hook_registry: each installed module's schema
// version in the key_value collection system.schema. Go modules have no hook_update_N(),
// so no updates are available.
type updateHookRegistry struct{ conn *db.Connection }

func (updateHookRegistry) AvailableUpdates(context.Context, string) ([]int64, error) { return nil, nil }

func (r updateHookRegistry) SetInstalledVersion(ctx context.Context, module string, version int64) error {
	if err := r.DeleteInstalledVersion(ctx, module); err != nil {
		return err
	}
	encoded, _ := json.Marshal(version)
	_, err := r.conn.Query(ctx, "INSERT INTO {key_value} (collection, name, value) VALUES ('system.schema', :name, :value)",
		phparray.Of(":name", module, ":value", string(encoded)), nil)
	return err
}

func (r updateHookRegistry) DeleteInstalledVersion(ctx context.Context, module string) error {
	_, err := r.conn.Query(ctx, "DELETE FROM {key_value} WHERE collection = 'system.schema' AND name = :name", phparray.Of(":name", module), nil)
	return err
}

// installerKernel is the DrupalKernel as the installers drive it: updateKernel() resolves
// the module list and runs the sdk modules' Register, and the hooks come from those
// registrations.
type installerKernel struct {
	x       *Extensions
	modules []ModuleInfo
	regs    *sdk.Registrations
}

// update is updateKernel($module_filenames); nil keeps the module list (resetContainer()).
func (k *installerKernel) update(_ context.Context, list *extension.Extensions) error {
	if list == nil {
		if k.regs != nil {
			return nil
		}
		list = k.x.handler.ModuleList()
	}
	var names []string
	for _, e := range list.All() {
		names = append(names, e.Name())
	}
	modules, err := resolveOrdered(names, k.x.src)
	if err != nil {
		return err
	}
	c := sdk.NewContainer()
	c.Set("database", k.x.conn)
	c.Set("logger", k.x.cs.logger())
	regs, err := register(modules, c)
	if err != nil {
		return err
	}
	k.modules, k.regs = modules, regs
	return nil
}

// Invoke is ModuleInstaller::invoke(): hook_schema() from the module's r.Schema tables,
// hook_install() and hook_uninstall() from its sdk.HookInstall and sdk.HookUninstall.
func (k *installerKernel) Invoke(ctx context.Context, module, hook string, args ...any) (any, error) {
	if k.regs == nil {
		return nil, nil
	}
	switch hook {
	case "schema":
		var tables *phparray.Array
		for _, s := range k.regs.Schemas {
			if s.Module == module {
				if k.x.cs.keepExistingTables {
					exists, err := k.x.conn.Schema().TableExists(ctx, s.Table, true)
					if err != nil {
						return nil, err
					}
					if exists {
						continue
					}
				}
				if tables == nil {
					tables = phparray.New()
				}
				tables.Set(s.Table, s.Spec)
			}
		}
		if module == "user" {
			// user_schema(): users_data.
			keep := false
			if k.x.cs.keepExistingTables {
				var err error
				if keep, err = k.x.conn.Schema().TableExists(ctx, "users_data", true); err != nil {
					return nil, err
				}
			}
			if !keep {
				if tables == nil {
					tables = phparray.New()
				}
				tables.Set("users_data", user.UsersDataSchema())
			}
		}
		if tables == nil {
			return nil, nil
		}
		return tables, nil
	case "install", "uninstall":
		h := sdk.HookInstall
		if hook == "uninstall" {
			h = sdk.HookUninstall
		}
		syncing, _ := args[0].(bool)
		if hook == "install" && module == "system" {
			// system_install(): populate the cron key state variable.
			if err := (stateService{conn: k.x.conn}).Set(ctx, "system.cron_key", utility.RandomBytesBase64(55)); err != nil {
				return nil, err
			}
		}
		if hook == "install" && module == "user" {
			if err := k.userInstall(ctx); err != nil {
				return nil, err
			}
		}
		for _, impl := range sdk.Implementations(k.regs, h) {
			if impl.Module == module {
				return nil, callHook(module, func() error { return impl.Fn(ctx, syncing) })
			}
		}
	}
	return nil, nil
}

// userInstall is user_install(): the anonymous user and the placeholder for uid 1.
// A legacy module list's site has its users (see InstallWith).
func (k *installerKernel) userInstall(ctx context.Context) error {
	users, err := k.x.cs.entities().users()
	if err != nil {
		return err
	}
	if k.x.cs.keepExistingTables {
		if anonymous, err := users.LoadUser(ctx, int64(0)); err != nil || anonymous != nil {
			return err
		}
	}
	return user.Install(ctx, users)
}

// InvokeAll is ModuleHandler::invokeAll() for the hooks the installers call that have an
// sdk hook; the others have no implementations.
func (k *installerKernel) InvokeAll(ctx context.Context, hook string, args ...any) error {
	if k.regs == nil {
		return nil
	}
	switch hook {
	case "module_preinstall", "module_preuninstall":
		h := sdk.HookModulePreinstall
		if hook == "module_preuninstall" {
			h = sdk.HookModulePreuninstall
		}
		module, _ := args[0].(string)
		syncing, _ := args[1].(bool)
		for _, impl := range sdk.Implementations(k.regs, h) {
			if err := callHook(impl.Module, func() error { return impl.Fn(ctx, module, syncing) }); err != nil {
				return err
			}
		}
	case "modules_installed", "modules_uninstalled":
		h := sdk.HookModulesInstalled
		if hook == "modules_uninstalled" {
			h = sdk.HookModulesUninstalled
		}
		modules, _ := args[0].([]string)
		syncing, _ := args[1].(bool)
		if hook == "modules_uninstalled" && len(modules) > 0 {
			// UserHooks::modulesUninstalled(): remove the uninstalled modules' user data.
			list := phparray.New()
			for _, m := range modules {
				list.Append(m)
			}
			if err := k.x.cs.entities().UserData.Delete(ctx, list, nil, nil); err != nil {
				return err
			}
		}
		for _, impl := range sdk.Implementations(k.regs, h) {
			if err := callHook(impl.Module, func() error { return impl.Fn(ctx, slices.Clone(modules), syncing) }); err != nil {
				return err
			}
		}
	}
	return nil
}

func callHook(module string, f func() error) (err error) {
	defer sdk.Recover(module, &err)
	return f()
}

// rebuildRouter is router.builder->rebuild(): Gopal builds its routes when the site
// starts, and what the rebuild leads to here is the menu links' (menu.go).
func (k *installerKernel) rebuildRouter(ctx context.Context) error {
	return installMenu(ctx, k.x.conn, k.x.src, k.modules)
}

// flushCaches is deleteAll() on every cache bin: the cache_* tables.
func (k *installerKernel) flushCaches(ctx context.Context) error {
	tables, err := k.x.conn.Schema().FindTables(ctx, "cache%")
	if err != nil {
		return err
	}
	for _, t := range tables.Keys() {
		name := phparray.ScalarString(t)
		if !strings.HasPrefix(name, "cache_") {
			continue // cachetags holds the tag invalidations, not a bin
		}
		if _, err := k.x.conn.Query(ctx, "DELETE FROM {"+name+"}", nil, nil); err != nil {
			return err
		}
	}
	return nil
}

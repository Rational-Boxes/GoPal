package extension

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"slices"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
)

// EditableConfigFactory is the part of config.factory the installers use; *config.Factory
// implements it.
type EditableConfigFactory interface {
	ConfigGetter
	GetEditable(ctx context.Context, name string) (*config.Config, error)
}

// InstallerConfigInstaller is the part of config.installer the installers use;
// *config.ConfigInstaller implements it.
type InstallerConfigInstaller interface {
	IsSyncing() bool
	CheckConfigurationToInstall(ctx context.Context, typ string, names []string) error
	InstallDefaultConfigMode(ctx context.Context, typ, name string, mode config.DefaultConfigMode) error
}

// ConfigUninstaller is config.manager's uninstall(); *config.ConfigManager implements it.
type ConfigUninstaller interface {
	Uninstall(ctx context.Context, typ, name string) error
}

// ExtensionLister is the part of an extension list the installers use; *List, *ModuleList
// and *ThemeList implement it.
type ExtensionLister interface {
	Reset(ctx context.Context) error
	GetList(ctx context.Context, skipCache bool) (*Extensions, error)
	Path(ctx context.Context, name string) (string, error)
}

// InstallerModuleHandler is the part of the module handler the module installer changes:
// the installed modules. *ModuleHandler implements it.
type InstallerModuleHandler interface {
	ModuleList() *Extensions
	SetModuleList(list *Extensions)
}

// InstallerHooks are the hooks the installers call.
type InstallerHooks interface {
	// Invoke is ModuleInstaller::invoke(): the module's own implementation of a procedural
	// install-time hook (schema, install, uninstall, update_last_removed); nil, nil when it
	// has none. hook_schema() returns table name => Schema API array (*phparray.Array).
	Invoke(ctx context.Context, module, hook string, args ...any) (any, error)
	// InvokeAll is ModuleHandler::invokeAll($hook, $args) for module_preinstall,
	// modules_installed, module_preuninstall, modules_uninstalled, cache_flush,
	// themes_installed and themes_uninstalled.
	InvokeAll(ctx context.Context, hook string, args ...any) error
}

// UpdateHookRegistry is the part of update.update_hook_registry the module installer uses.
type UpdateHookRegistry interface {
	AvailableUpdates(ctx context.Context, module string) ([]int64, error)
	SetInstalledVersion(ctx context.Context, module string, version int64) error
	DeleteInstalledVersion(ctx context.Context, module string) error
}

// CoreMinimumSchemaVersion is \Drupal::CORE_MINIMUM_SCHEMA_VERSION.
const CoreMinimumSchemaVersion = int64(8000)

// ModuleInstaller is Drupal\Core\Extension\ModuleInstaller (module_installer): it records
// modules in core.extension, installs and removes their schema and configuration, and
// rebuilds what depends on the module list.
//
// Drupal reaches most of these services through \Drupal; here they are fields. The kernel
// steps (updateKernel(), the router rebuild, the plugin, theme registry, theme info and
// library caches, the cache bins) are funcs the host provides; nil skips one. The entity
// type and field storage installation steps go through EntityTypes (the entity definition
// update manager, *sql.DefinitionUpdateManager); nil skips them. No module declares cache
// bins in a services.yml that Gopal reads, so removeCacheBins() has nothing to remove. Loading the .module and
// .install files is a no-op: Go modules are compiled in or plugins.
type ModuleInstaller struct {
	Root            fs.FS
	Config          EditableConfigFactory
	ConfigInstaller InstallerConfigInstaller
	ConfigManager   ConfigUninstaller
	// Modules is extension.list.module, Themes extension.list.theme.
	Modules       ExtensionLister
	Themes        ExtensionLister
	ModuleHandler InstallerModuleHandler
	Hooks         InstallerHooks
	// Connection is the database whose schema() gets the modules' tables.
	Connection interface{ Schema() db.Schema }
	// UpdateRegistry may be nil.
	UpdateRegistry UpdateHookRegistry
	// UninstallValidators are the module_install.uninstall_validator services.
	UninstallValidators []ModuleUninstallValidator
	Logger              *slog.Logger

	// UpdateKernel is updateKernel($module_filenames): the kernel rebuilt with the module
	// list; nil modules is resetContainer().
	UpdateKernel func(ctx context.Context, modules *Extensions) error
	// RebuildRouter is router.builder->rebuild().
	RebuildRouter func(ctx context.Context) error
	// ResetSystem is what follows a change of the module list: plugin.cache_clearer,
	// theme.registry->reset(), theme_handler->refreshInfo() and library.discovery->clear().
	ResetSystem func(ctx context.Context) error
	// InvalidateTags is Cache::invalidateTags().
	InvalidateTags func(ctx context.Context, tags []string) error
	// FlushCaches is deleteAll() on every cache bin (Cache::getBins()).
	FlushCaches func(ctx context.Context) error
	// Deprecated receives E_USER_DEPRECATED messages (nil: dropped).
	Deprecated func(message string)
	// EntityTypes installs and uninstalls the modules' entity types and field storage
	// definitions (EntityTypeListener and FieldStorageDefinitionListener through
	// entity.definition_update_manager); nil skips the step.
	EntityTypes ModuleEntityTypeInstaller
}

// ModuleEntityTypeInstaller is the entity step of doInstall() and uninstall();
// *sql.DefinitionUpdateManager implements it.
type ModuleEntityTypeInstaller interface {
	// InstallModuleEntityTypes installs the entity types the module provides and the field
	// storage definitions it adds to other entity types, except those of
	// providersToInstall (the modules installed after it in the same call).
	InstallModuleEntityTypes(ctx context.Context, module string, providersToInstall []string) error
	// UninstallModuleEntityTypes uninstalls the module's entity types and field storage
	// definitions.
	UninstallModuleEntityTypes(ctx context.Context, module string) error
}

func (m *ModuleInstaller) logger() *slog.Logger {
	if m.Logger != nil {
		return m.Logger
	}
	return slog.Default()
}

func call(ctx context.Context, f func(ctx context.Context) error) error {
	if f == nil {
		return nil
	}
	return f(ctx)
}

// extensionList is core.extension's list of a type (?: []).
func extensionList(c *config.Config, typ string) *phparray.Array {
	if a, ok := c.Get(typ).(*phparray.Array); ok {
		return a
	}
	return phparray.New()
}

// requiresOf is array_keys($extension->$property) for requires and required_by.
func requiresOf(e *Extension, property string) []string {
	a, _ := e.Value(property).(*phparray.Array)
	var out []string
	for _, k := range a.Keys() {
		out = append(out, phpString(k))
	}
	return out
}

// sortOf is $extension->sort.
func sortOf(e *Extension) int64 { return phparray.ToInt(e.Value("sort")) }

// Install is install($module_list, $enable_dependencies): the modules (and, with
// enableDependencies, the modules they need) are installed, the most depended-on first.
// It reports true, also when every module was installed already.
func (m *ModuleInstaller) Install(ctx context.Context, moduleList []string, enableDependencies bool) (bool, error) {
	extensionConfig, err := m.Config.GetEditable(ctx, "core.extension")
	if err != nil {
		return false, err
	}
	installed := extensionList(extensionConfig, "module")
	var list []string // array_diff($module_list, array_keys($installed_modules))
	for _, module := range moduleList {
		if !installed.Has(module) {
			list = append(list, module)
		}
	}
	if len(list) == 0 {
		return true, nil
	}
	if err := m.Modules.Reset(ctx); err != nil {
		return false, err
	}
	data, err := m.Modules.GetList(ctx, false)
	if err != nil {
		return false, err
	}
	for _, module := range list {
		e := data.Get(module)
		if e == nil {
			continue // PHP reads info of NULL: a warning, and the checks are false
		}
		if phparray.ToBool(e.Info.Value("core_incompatible")) {
			return false, newInstallerError(ErrMissingDependency, fmt.Sprintf("Unable to install modules: module '%s' is incompatible with this version of Drupal core.", module))
		}
		switch e.Info.Value(LifecycleIdentifier) {
		case LifecycleObsolete:
			return false, newInstallerError(ErrObsoleteExtension, fmt.Sprintf("Unable to install modules: module '%s' is obsolete.", module))
		case LifecycleDeprecated:
			if m.Deprecated != nil {
				m.Deprecated(fmt.Sprintf("The module '%s' is deprecated. See %s", module, phpString(e.Info.Value("lifecycle_link"))))
			}
		}
	}
	if enableDependencies {
		list = uniqueStrings(list) // array_combine($module_list, $module_list)
		var missing []string
		for _, module := range list {
			if data.Get(module) == nil {
				missing = append(missing, module)
			}
		}
		if len(missing) > 0 {
			return false, newInstallerError(ErrMissingDependency, fmt.Sprintf("Unable to install modules %s due to missing modules %s.", strings.Join(list, ", "), strings.Join(missing, ", ")))
		}
		// Add dependencies to the list. The new modules are processed as the loop
		// continues.
		for i := 0; i < len(list); i++ {
			module := list[i]
			for _, dependency := range requiresOf(data.Get(module), "requires") {
				dep := data.Get(dependency)
				if dep == nil {
					return false, newInstallerError(ErrMissingDependency, fmt.Sprintf("Unable to install modules: module '%s' is missing its dependency module %s.", module, dependency))
				}
				if !slices.Contains(list, dependency) && !installed.Has(dependency) {
					if phparray.ToBool(dep.Info.Value("core_incompatible")) {
						return false, newInstallerError(ErrMissingDependency, fmt.Sprintf("Unable to install modules: module '%s'. Its dependency module '%s' is incompatible with this version of Drupal core.", module, dependency))
					}
					list = append(list, dependency)
				}
			}
		}
		// arsort() of the dependency weights: the most depended-on module first; ties
		// keep their order.
		sort.SliceStable(list, func(a, b int) bool { return sortOf(data.Get(list[a])) > sortOf(data.Get(list[b])) })
	}

	syncStatus := m.ConfigInstaller.IsSyncing()
	for _, module := range list {
		if len(module) > ExtensionNameMaxLength {
			return false, newInstallerError(ErrExtensionNameLength, fmt.Sprintf("Module name '%s' is over the maximum allowed length of %d characters", module, ExtensionNameMaxLength))
		}
		if extensionList(extensionConfig, "theme").Has(module) {
			return false, newInstallerError(ErrExtensionNameReserved, fmt.Sprintf("Module name %s is already in use by an installed theme.", module))
		}
	}
	if err := m.ConfigInstaller.CheckConfigurationToInstall(ctx, "module", list); err != nil {
		return false, err
	}

	// Modules that need a container rebuild before and after install are installed in a
	// group of their own.
	var groups [][]string
	index := 0
	for _, module := range list {
		rebuild := false
		if e := data.Get(module); e != nil {
			rebuild = phparray.ToBool(e.Info.Value("container_rebuild_required"))
		}
		if rebuild && index < len(groups) && len(groups[index]) > 0 {
			index++
		}
		for len(groups) <= index {
			groups = append(groups, nil)
		}
		groups[index] = append(groups[index], module)
		if rebuild {
			index++
		}
	}
	for _, modules := range groups {
		if len(modules) == 0 {
			continue
		}
		if err := m.doInstall(ctx, modules, installed, syncStatus); err != nil {
			return false, err
		}
		// Refresh the installed modules from configuration to keep the module weights.
		if extensionConfig, err = m.Config.GetEditable(ctx, "core.extension"); err != nil {
			return false, err
		}
		installed = extensionList(extensionConfig, "module")
	}
	if err := call(ctx, m.RebuildRouter); err != nil {
		return false, err
	}
	if err := m.invokeAll(ctx, "modules_installed", list, syncStatus); err != nil {
		return false, err
	}
	return true, nil
}

func uniqueStrings(list []string) []string {
	var out []string
	for _, s := range list {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

func (m *ModuleInstaller) invokeAll(ctx context.Context, hook string, args ...any) error {
	if m.Hooks == nil {
		return nil
	}
	return m.Hooks.InvokeAll(ctx, hook, args...)
}

func (m *ModuleInstaller) invoke(ctx context.Context, module, hook string, args ...any) (any, error) {
	if m.Hooks == nil {
		return nil, nil
	}
	return m.Hooks.Invoke(ctx, module, hook, args...)
}

// doInstall is doInstall($module_list, $installed_modules, $sync_status).
func (m *ModuleInstaller) doInstall(ctx context.Context, list []string, installed *phparray.Array, syncStatus bool) error {
	extensionConfig, err := m.Config.GetEditable(ctx, "core.extension")
	if err != nil {
		return err
	}
	merged := phparray.New() // array_merge(array_fill_keys($module_list, 0), $installed_modules)
	for _, module := range list {
		merged.Set(module, int64(0))
	}
	for _, k := range installed.Keys() {
		merged.Set(k, installed.Value(k))
	}
	if err := extensionConfig.Set("module", ModuleConfigSort(merged)); err != nil {
		return err
	}
	if err := extensionConfig.Save(ctx); err != nil {
		return err
	}

	// The new module list, sorted by weight, with the modules' files: modules the handler
	// has but core.extension lacks get weight 0.
	var currentFilenames *Extensions
	if m.ModuleHandler != nil {
		currentFilenames = m.ModuleHandler.ModuleList()
	}
	current := phparray.New()
	for _, e := range currentFilenames.All() {
		current.Set(e.Name(), int64(0))
	}
	configured := extensionList(extensionConfig, "module")
	for _, k := range configured.Keys() {
		current.Set(k, configured.Value(k))
	}
	current = ModuleConfigSort(current)
	var filenames []*Extension
	for _, k := range current.Keys() {
		name := phpString(k)
		if e := currentFilenames.Get(name); e != nil {
			filenames = append(filenames, e)
			continue
		}
		modulePath, err := m.Modules.Path(ctx, name)
		if err != nil {
			return err
		}
		filename := ""
		if m.Root != nil {
			if _, err := fs.Stat(m.Root, modulePath+"/"+name+".module"); err == nil {
				filename = name + ".module"
			}
		}
		filenames = append(filenames, NewExtension(m.Root, "module", modulePath+"/"+name+".info.yml", filename))
	}
	moduleFilenames := NewExtensions(filenames)
	if m.ModuleHandler != nil {
		m.ModuleHandler.SetModuleList(moduleFilenames)
	}
	if err := m.Modules.Reset(ctx); err != nil {
		return err
	}
	if m.UpdateKernel != nil {
		if err := m.UpdateKernel(ctx, moduleFilenames); err != nil {
			return err
		}
	}

	for _, module := range list {
		if err := m.invokeAll(ctx, "module_preinstall", module, syncStatus); err != nil {
			return err
		}
		if err := m.installSchema(ctx, module); err != nil {
			return err
		}
	}

	if m.EntityTypes != nil {
		// Notify interested components that this module's entity types and field storage
		// definitions are new. For example, a SQL-based storage handler can use this as an
		// opportunity to create the necessary database tables.
		for i, module := range list {
			if err := m.EntityTypes.InstallModuleEntityTypes(ctx, module, list[i+1:]); err != nil {
				return err
			}
		}
	}

	for _, module := range list {
		if err := m.ConfigInstaller.InstallDefaultConfigMode(ctx, "module", module, config.DefaultConfigModeInstallSimple); err != nil {
			return err
		}
		// The schema version is the module's last update, at least the core minimum, or
		// hook_update_last_removed().
		version := CoreMinimumSchemaVersion
		if m.UpdateRegistry != nil {
			versions, err := m.UpdateRegistry.AvailableUpdates(ctx, module)
			if err != nil {
				return err
			}
			for _, v := range versions {
				version = max(version, v)
			}
		}
		lastRemoved, err := m.invoke(ctx, module, "update_last_removed")
		if err != nil {
			return err
		}
		if phparray.ToBool(lastRemoved) {
			version = max(version, phparray.ToInt(lastRemoved))
		}
		if m.UpdateRegistry != nil {
			if err := m.UpdateRegistry.SetInstalledVersion(ctx, module, version); err != nil {
				return err
			}
		}
	}

	if err := call(ctx, m.ResetSystem); err != nil {
		return err
	}

	for _, module := range list {
		if err := m.ConfigInstaller.InstallDefaultConfigMode(ctx, "module", module, config.DefaultConfigModeInstallEntities); err != nil {
			return err
		}
		if _, err := m.invoke(ctx, module, "install", syncStatus); err != nil {
			return err
		}
		m.logger().Info(module+" module installed.", "channel", "system")
	}
	for _, module := range list {
		if err := m.ConfigInstaller.InstallDefaultConfigMode(ctx, "module", module, config.DefaultConfigModeOptional); err != nil {
			return err
		}
	}
	for _, module := range list {
		if err := m.ConfigInstaller.InstallDefaultConfigMode(ctx, "module", module, config.DefaultConfigModeSiteOptional); err != nil {
			return err
		}
	}
	if len(list) > 1 {
		if m.UpdateKernel != nil {
			if err := m.UpdateKernel(ctx, nil); err != nil {
				return err
			}
		}
		if m.InvalidateTags != nil {
			if err := m.InvalidateTags(ctx, []string{"config:core.extension"}); err != nil {
				return err
			}
		}
	}
	return nil
}

// Uninstall is uninstall($module_list, $uninstall_dependents): the modules (and, with
// uninstallDependents, the installed modules that depend on them) are uninstalled,
// dependents first. It is false when a module, or a dependent, does not exist, and an
// ErrModuleUninstallValidator error when a validator refuses.
func (m *ModuleInstaller) Uninstall(ctx context.Context, moduleList []string, uninstallDependents bool) (bool, error) {
	data, err := m.Modules.GetList(ctx, false)
	if err != nil {
		return false, err
	}
	syncStatus := m.ConfigInstaller.IsSyncing()
	list := uniqueStrings(moduleList)
	for _, module := range list {
		if data.Get(module) == nil {
			return false, nil
		}
	}
	extensionConfig, err := m.Config.GetEditable(ctx, "core.extension")
	if err != nil {
		return false, err
	}
	installed := extensionList(extensionConfig, "module")
	list = slices.DeleteFunc(list, func(module string) bool { return !installed.Has(module) })
	if len(list) == 0 {
		return true, nil
	}
	if uninstallDependents {
		var themes *Extensions
		if m.Themes != nil {
			if themes, err = m.Themes.GetList(ctx, false); err != nil {
				return false, err
			}
		}
		for i := 0; i < len(list); i++ {
			for _, dependent := range requiresOf(data.Get(list[i]), "required_by") {
				if data.Get(dependent) == nil && themes.Get(dependent) == nil {
					return false, nil
				}
				if installed.Has(dependent) && !slices.Contains(list, dependent) {
					list = append(list, dependent)
				}
			}
		}
	}
	reasons, err := m.ValidateUninstall(ctx, list)
	if err != nil {
		return false, err
	}
	if len(reasons) > 0 {
		var messages []string
		for _, r := range reasons {
			parts := make([]string, len(r.Reasons))
			for i, reason := range r.Reasons {
				parts[i] = reason.String()
			}
			messages = append(messages, strings.Join(parts, ", "))
		}
		return false, newInstallerError(ErrModuleUninstallValidator, "The following reasons prevent the modules from being uninstalled: "+strings.Join(messages, "; "))
	}
	// asort() of the dependency weights: dependents first; ties keep their order.
	sort.SliceStable(list, func(a, b int) bool { return sortOf(data.Get(list[a])) < sortOf(data.Get(list[b])) })

	for _, module := range list {
		if err := m.invokeAll(ctx, "module_preuninstall", module, syncStatus); err != nil {
			return false, err
		}
		if _, err := m.invoke(ctx, module, "uninstall", syncStatus); err != nil {
			return false, err
		}
		if m.ConfigManager != nil {
			if err := m.ConfigManager.Uninstall(ctx, "module", module); err != nil {
				return false, err
			}
		}
		if m.EntityTypes != nil {
			// Notify interested components that this module's entity types are being
			// deleted. For example, a SQL-based storage handler can use this as an
			// opportunity to drop the corresponding database tables.
			if err := m.EntityTypes.UninstallModuleEntityTypes(ctx, module); err != nil {
				return false, err
			}
		}
		if err := m.uninstallSchema(ctx, module); err != nil {
			return false, err
		}
		coreExtension, err := m.Config.GetEditable(ctx, "core.extension")
		if err != nil {
			return false, err
		}
		if err := coreExtension.Clear("module." + module); err != nil {
			return false, err
		}
		if p, ok := coreExtension.Get("profile").(string); ok && p == module {
			if err := coreExtension.Clear("profile"); err != nil {
				return false, err
			}
		}
		if err := coreExtension.Save(ctx); err != nil {
			return false, err
		}
		var filenames []*Extension
		if m.ModuleHandler != nil {
			for _, e := range m.ModuleHandler.ModuleList().All() {
				if e.Name() != module {
					filenames = append(filenames, e)
				}
			}
			m.ModuleHandler.SetModuleList(NewExtensions(filenames))
		}
		if err := m.Modules.Reset(ctx); err != nil {
			return false, err
		}
		if m.UpdateKernel != nil {
			if err := m.UpdateKernel(ctx, NewExtensions(filenames)); err != nil {
				return false, err
			}
		}
		if err := call(ctx, m.ResetSystem); err != nil {
			return false, err
		}
		m.logger().Info(module+" module uninstalled.", "channel", "system")
		if m.UpdateRegistry != nil {
			if err := m.UpdateRegistry.DeleteInstalledVersion(ctx, module); err != nil {
				return false, err
			}
		}
	}
	if err := call(ctx, m.RebuildRouter); err != nil {
		return false, err
	}
	if err := m.invokeAll(ctx, "modules_uninstalled", list, syncStatus); err != nil {
		return false, err
	}
	if err := m.invokeAll(ctx, "cache_flush"); err != nil {
		return false, err
	}
	if err := call(ctx, m.FlushCaches); err != nil {
		return false, err
	}
	return true, nil
}

// UninstallReasons are a module's reasons not to be uninstalled.
type UninstallReasons struct {
	Module  string
	Reasons []render.Markup
}

// ValidateUninstall is validateUninstall($module_list): each module's reasons from every
// validator, for the modules that have some, in list order.
func (m *ModuleInstaller) ValidateUninstall(ctx context.Context, list []string) ([]UninstallReasons, error) {
	var out []UninstallReasons
	for _, module := range list {
		var reasons []render.Markup
		for _, v := range m.UninstallValidators {
			r, err := v.Validate(ctx, module)
			if err != nil {
				return nil, err
			}
			reasons = append(reasons, r...)
		}
		if len(reasons) > 0 {
			out = append(out, UninstallReasons{Module: module, Reasons: reasons})
		}
	}
	return out, nil
}

// schemaOf is invoke($module, 'schema') ?? [].
func (m *ModuleInstaller) schemaOf(ctx context.Context, module string) (*phparray.Array, error) {
	v, err := m.invoke(ctx, module, "schema")
	if err != nil {
		return nil, err
	}
	tables, _ := v.(*phparray.Array)
	if tables == nil {
		tables = phparray.New()
	}
	return tables, nil
}

// installSchema is installSchema(): the tables of hook_schema() are created.
func (m *ModuleInstaller) installSchema(ctx context.Context, module string) error {
	tables, err := m.schemaOf(ctx, module)
	if err != nil || tables.Len() == 0 {
		return err
	}
	schema := m.Connection.Schema()
	for _, k := range tables.Keys() {
		spec, _ := tables.Value(k).(*phparray.Array)
		if err := schema.CreateTable(ctx, phpString(k), spec); err != nil {
			return fmt.Errorf("module %s: creating %s: %w", module, phpString(k), err)
		}
	}
	return nil
}

// uninstallSchema is uninstallSchema(): the tables of hook_schema() that exist are
// dropped.
func (m *ModuleInstaller) uninstallSchema(ctx context.Context, module string) error {
	tables, err := m.schemaOf(ctx, module)
	if err != nil || tables.Len() == 0 {
		return err
	}
	schema := m.Connection.Schema()
	for _, k := range tables.Keys() {
		exists, err := schema.TableExists(ctx, phpString(k), true)
		if err != nil {
			return err
		}
		if exists {
			if _, err := schema.DropTable(ctx, phpString(k)); err != nil {
				return fmt.Errorf("module %s: dropping %s: %w", module, phpString(k), err)
			}
		}
	}
	return nil
}

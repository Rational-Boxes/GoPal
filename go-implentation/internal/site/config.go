package site

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/uuid"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/config/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/ext"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/validation/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/system"
)

// The configuration system of a site (Stage 3): the active configuration lives in the
// `config` table (DatabaseStorage, Drupal's schema), typed by the schema files of the
// enabled extensions in the Drupal checkout. The site still reads its name and mail from
// state at start-up (cmd/gopal prefers system.site when it exists); the services here are
// what `gopal install`, `gopal module` and `gopal config:*` use.

// ConfigTable is the table of config.storage.
const ConfigTable = "config"

// Themes are the themes Gopal can run (the admin theme, Claro), with their paths.
var Themes = map[string]string{"claro": "core/themes/claro"}

// ConfigServices are the configuration services of a site: config.storage, config.typed,
// config.factory, config.manager, config.installer, the event dispatcher with the config
// import validators, and the extension lists.
type ConfigServices struct {
	Conn        *db.Connection
	DrupalRoot  string
	Active      *config.DatabaseStorage
	Events      *config.Dispatcher
	Schema      *config.InstallStorage
	TypedConfig *schema.TypedConfigManager
	Factory     *config.Factory
	Manager     *config.ConfigManager
	Installer   *config.ConfigInstaller
	Extensions  *ExtensionLists
	src         ModuleSource
}

// NewConfigServices builds the configuration services over conn; src.DrupalRoot is where
// extensions' configuration and schema files are read from.
func NewConfigServices(conn *db.Connection, src ModuleSource) *ConfigServices {
	c := &ConfigServices{Conn: conn, DrupalRoot: src.DrupalRoot, src: src}
	c.Active = config.NewDatabaseStorage(conn, ConfigTable, nil, config.DefaultCollection)
	c.Events = &config.Dispatcher{}
	c.Extensions = &ExtensionLists{conn: conn, root: src.DrupalRoot, src: src, active: c.Active}
	c.Schema = config.NewExtensionInstallStorage(c.Active, os.DirFS(filepath.Join(src.DrupalRoot, "core")), c.Extensions, config.SchemaDirectory, config.DefaultCollection, true, "")
	constraints := validation.NewConstraintManager([]string{`Drupal\Core\TypedData`, `Drupal\Core\Validation`, `Drupal\Core\Config`}, nil)
	c.TypedConfig = schema.NewTypedConfigManager(c.Active, c.Schema, constraints)
	c.Factory = config.NewFactory(config.Deps{Storage: c.Active, Events: c.Events, TypedConfig: c.TypedConfig})
	c.Events.AddListener(config.EventSave, func(ctx context.Context, event any) error {
		c.Factory.OnConfigSave(ctx, event.(*config.CrudEvent))
		return nil
	}, 0)
	c.Events.AddListener(config.EventDelete, func(ctx context.Context, event any) error {
		c.Factory.OnConfigDelete(ctx, event.(*config.CrudEvent))
		return nil
	}, 0)
	raw := &config.RawEntityStorage{Active: c.Active, Events: c.Events, TypedConfig: c.TypedConfig}
	c.Manager = &config.ConfigManager{
		EntityTypes: &schemaEntityTypes{typed: c.TypedConfig, raw: raw},
		Factory:     c.Factory, TypedConfig: c.TypedConfig, Active: c.Active, Events: c.Events,
	}
	c.Installer = &config.ConfigInstaller{
		Factory: c.Factory, Active: c.Active, TypedConfig: c.TypedConfig, Manager: c.Manager, Events: c.Events,
		Extension: c.Extensions.Files,
	}
	system.SystemConfigSubscriber{}.Register(c.Events)
	(&eventsubscriber.ConfigImportSubscriber{Extensions: c.Extensions}).Register(c.Events)
	return c
}

// schemaEntityTypes are the config entity types the schema declares; Gopal has no config
// entity classes for them yet, so their objects are imported as raw data.
type schemaEntityTypes struct {
	typed *schema.TypedConfigManager
	raw   *config.RawEntityStorage
}

func (t *schemaEntityTypes) ConfigEntityTypes() []config.ConfigEntityTypeInfo {
	return t.typed.ConfigEntityTypes()
}

func (t *schemaEntityTypes) ImportableStorage(string) (config.ImportableEntityStorage, error) {
	return t.raw, nil
}

// resetSchema is what a module install or uninstall does to config.typed: the schema of
// the changed extension list is read again.
func (c *ConfigServices) resetSchema() {
	c.Schema.Reset()
	c.TypedConfig.ClearCachedDefinitions()
	c.Factory.Reset("")
}

// NewImporter is config.importer for a source storage (the sync directory): a storage
// comparer of source and the active storage, with the changelist calculated.
func (c *ConfigServices) NewImporter(ctx context.Context, source config.Storage) (*config.ConfigImporter, error) {
	comparer := config.NewStorageComparer(source, c.Active)
	if err := comparer.CreateChangelist(ctx); err != nil {
		return nil, err
	}
	return config.NewConfigImporter(ctx, comparer, config.ImporterDeps{
		Events: c.Events, Manager: c.Manager, Lock: &lock.Null{}, TypedConfig: c.TypedConfig,
		Installer: c.Installer, Extensions: c.Extensions, ExtensionInstaller: c,
	})
}

// ExportStorage is config.storage.export: the active configuration after the export
// transformers, read-only.
func (c *ConfigServices) ExportStorage() config.Storage {
	return config.NewManagedStorage(config.NewExportStorageManager(c.Active, c.Conn, c.Events, &lock.Null{}))
}

// ImportTransformer is config.import_transformer.
func (c *ConfigServices) ImportTransformer() *config.ImportStorageTransformer {
	return config.NewImportStorageTransformer(c.Events, c.Conn, &lock.Null{}, &lock.Null{})
}

// InstallExtensions is module_installer->install($names, FALSE) for the config importer.
//
// adapt: Drupal's installer, while syncing, takes the module's simple configuration from
// the sync storage and leaves its config entities to the import; InstallModule installs
// the module's own default configuration, which the import then updates (or, for config
// entities whose UUID differs, deletes and creates again).
func (c *ConfigServices) InstallExtensions(ctx context.Context, typ string, names []string) error {
	if typ != "module" {
		return fmt.Errorf("site: installing themes (%s) is not supported", strings.Join(names, ", "))
	}
	for _, n := range names {
		if err := InstallModule(ctx, c.Conn, n, c.src); err != nil {
			return err
		}
	}
	c.resetSchema()
	return nil
}

// UninstallExtensions is module_installer->uninstall($names, FALSE) for the config
// importer.
func (c *ConfigServices) UninstallExtensions(ctx context.Context, typ string, names []string) error {
	if typ != "module" {
		return fmt.Errorf("site: uninstalling themes (%s) is not supported", strings.Join(names, ", "))
	}
	for _, n := range names {
		if err := UninstallModule(ctx, c.Conn, n, c.src); err != nil {
			return err
		}
	}
	c.resetSchema()
	return nil
}

// configServicesFor is the site's configuration services when it has them: a Drupal root
// to read schema from and a config table (made by `gopal install`).
func configServicesFor(ctx context.Context, conn *db.Connection, src ModuleSource) (*ConfigServices, error) {
	if src.DrupalRoot == "" {
		return nil, nil
	}
	exists, err := conn.Schema().TableExists(ctx, ConfigTable, true)
	if err != nil || !exists {
		return nil, err
	}
	return NewConfigServices(conn, src), nil
}

// InstallConfig is the configuration part of `gopal install` (see
// ConfigServices.InstallConfig) for the site's enabled modules.
func InstallConfig(ctx context.Context, conn *db.Connection, src ModuleSource, siteName, siteMail string) error {
	names, err := storedOrDefault(ctx, conn)
	if err != nil {
		return err
	}
	return NewConfigServices(conn, src).InstallConfig(ctx, names, siteName, siteMail)
}

// coreExtension reads core.extension (empty lists when missing).
func (c *ConfigServices) coreExtension(ctx context.Context) (*phparray.Array, error) {
	data, err := c.Active.Read(ctx, "core.extension")
	if err != nil {
		return nil, err
	}
	if data == nil {
		return phparray.Of("module", phparray.New(), "theme", phparray.New(), "profile", nil), nil
	}
	return data, nil
}

// moduleConfigSort is module_config_sort(): by weight, then by name.
func moduleConfigSort(modules *phparray.Array) *phparray.Array {
	names := []string{}
	for _, k := range modules.Keys() {
		names = append(names, phparray.ScalarString(k))
	}
	sort.SliceStable(names, func(a, b int) bool {
		wa, wb := phparray.ToInt(modules.Value(names[a])), phparray.ToInt(modules.Value(names[b]))
		if wa != wb {
			return wa < wb
		}
		return names[a] < names[b]
	})
	out := phparray.New()
	for _, n := range names {
		out.Set(n, modules.Value(n))
	}
	return out
}

// setExtension adds (or with remove, drops) an extension in core.extension, as
// ModuleInstaller::install() and ThemeInstaller::install() save it.
func (c *ConfigServices) setExtension(ctx context.Context, typ, name string, remove bool) error {
	ext, err := c.coreExtension(ctx)
	if err != nil {
		return err
	}
	list, _ := ext.Value(typ).(*phparray.Array)
	if list == nil {
		list = phparray.New()
	}
	if remove {
		list.Delete(name)
	} else if !list.Has(name) {
		list.Set(name, int64(0))
	}
	if typ == "module" {
		list = moduleConfigSort(list)
	}
	ext.Set(typ, list)
	cfg, err := c.Factory.GetEditable(ctx, "core.extension")
	if err != nil {
		return err
	}
	if err := cfg.SetData(ext); err != nil {
		return err
	}
	if err := cfg.Save(ctx); err != nil {
		return err
	}
	c.resetSchema()
	return nil
}

// installModuleConfig adds the module to core.extension and installs its default
// configuration (ModuleInstaller::install()'s config part). A module already in
// core.extension is left alone.
func (c *ConfigServices) installModuleConfig(ctx context.Context, name string) error {
	ext, err := c.coreExtension(ctx)
	if err != nil {
		return err
	}
	if l, _ := ext.Value("module").(*phparray.Array); l != nil && l.Has(name) {
		return nil
	}
	if err := c.setExtension(ctx, "module", name, false); err != nil {
		return err
	}
	return c.Installer.InstallDefaultConfig(ctx, "module", name)
}

// uninstallModuleConfig is ModuleInstaller::uninstall()'s config part: the module's
// configuration and its dependents are removed and it leaves core.extension.
func (c *ConfigServices) uninstallModuleConfig(ctx context.Context, name string) error {
	ext, err := c.coreExtension(ctx)
	if err != nil {
		return err
	}
	if l, _ := ext.Value("module").(*phparray.Array); l == nil || !l.Has(name) {
		return nil
	}
	if err := c.Manager.Uninstall(ctx, "module", name); err != nil {
		return err
	}
	return c.setExtension(ctx, "module", name, true)
}

// InstallConfig is the configuration part of `gopal install`: the config table, core's
// default configuration, then each enabled module's (system first) and Claro's, and the
// site information Drupal's installer sets (system.site uuid, name and mail). A site
// that has core.extension already only gets the modules it lacks.
func (c *ConfigServices) InstallConfig(ctx context.Context, modules []string, siteName, siteMail string) error {
	if err := c.Active.EnsureTableExists(ctx); err != nil {
		return err
	}
	exists, err := c.Active.Exists(ctx, "core.extension")
	if err != nil {
		return err
	}
	fresh := !exists
	if fresh {
		if err := c.Installer.InstallDefaultConfig(ctx, "core", "core"); err != nil {
			return err
		}
	}
	ordered := slices.Clone(modules)
	slices.Sort(ordered)
	if i := slices.Index(ordered, "system"); i > 0 {
		ordered = append([]string{"system"}, slices.Delete(ordered, i, i+1)...)
	}
	for _, m := range ordered {
		if err := c.installModuleConfig(ctx, m); err != nil {
			return fmt.Errorf("site: installing the configuration of %s: %w", m, err)
		}
	}
	if !fresh {
		return nil
	}
	for _, th := range []string{"claro"} {
		if err := c.setExtension(ctx, "theme", th, false); err != nil {
			return err
		}
		if err := c.Installer.InstallDefaultConfig(ctx, "theme", th); err != nil {
			return fmt.Errorf("site: installing the configuration of %s: %w", th, err)
		}
	}
	// system_install() gives the site a UUID; the installer's site form sets the name, the
	// mail and the default time zone. Gopal serves Claro for every page.
	site, err := c.Factory.GetEditable(ctx, "system.site")
	if err != nil {
		return err
	}
	for k, v := range map[string]string{"uuid": uuid.Random{}.Generate(), "name": siteName, "mail": siteMail} {
		if err := site.Set(k, v); err != nil {
			return err
		}
	}
	if err := site.Save(ctx); err != nil {
		return err
	}
	theme, err := c.Factory.GetEditable(ctx, "system.theme")
	if err != nil {
		return err
	}
	if err := theme.Set("default", "claro"); err != nil {
		return err
	}
	if err := theme.Set("admin", "claro"); err != nil {
		return err
	}
	if err := theme.Save(ctx); err != nil {
		return err
	}
	// The installer's regional settings: Gopal runs in UTC, as the reference site.
	date, err := c.Factory.GetEditable(ctx, "system.date")
	if err != nil {
		return err
	}
	if err := date.Set("timezone.default", "UTC"); err != nil {
		return err
	}
	return date.Save(ctx)
}

// ExtensionLists is extension.list.module and extension.list.theme of a site, and the
// extension discovery of the config install storages: the modules Gopal can run (the
// host's, the compiled-in ones and those in the plugin directory) and its theme, with
// their info files from the Drupal checkout.
//
// adapt: the dependency weights (sort) are not computed; every extension has weight 0.
type ExtensionLists struct {
	conn   *db.Connection
	root   string
	src    ModuleSource
	active config.Storage
}

var _ config.ExtensionLists = (*ExtensionLists)(nil)
var _ config.ExtensionLister = (*ExtensionLists)(nil)

// available is the machine names and paths of the modules or themes Gopal has.
func (l *ExtensionLists) available(typ string) map[string]string {
	out := map[string]string{}
	if typ == "theme" {
		for n, p := range Themes {
			out[n] = p
		}
		return out
	}
	if typ != "module" {
		return out
	}
	for n, p := range hostModules {
		out[n] = p
	}
	for _, n := range ext.StaticNames() {
		out[n] = "core/modules/" + n
		if m, err := newModule(n, ext.Static(n)); err == nil {
			out[n] = m.Path()
		}
	}
	if l.src.PluginDir != "" {
		entries, _ := os.ReadDir(l.src.PluginDir)
		for _, e := range entries {
			if _, err := ext.ReadManifest(l.src.PluginDir, e.Name()); err == nil {
				if _, ok := out[e.Name()]; !ok {
					out[e.Name()] = "core/modules/" + e.Name()
				}
			}
		}
	}
	// The core module "core" is not an extension; core's files come from core/ itself.
	return out
}

// Files is the extension's files (ExtensionPathResolver::getPath() as an FS); "core" is
// the core directory.
func (l *ExtensionLists) Files(typ, name string) fs.FS {
	if typ == "core" || name == "core" {
		return os.DirFS(filepath.Join(l.root, "core"))
	}
	p, ok := l.available(typ)[name]
	if !ok {
		return nil
	}
	return os.DirFS(filepath.Join(l.root, filepath.FromSlash(p)))
}

// Scan is ExtensionDiscovery::scan($type) for the install storages.
func (l *ExtensionLists) Scan(_ context.Context, kind string) ([]config.ExtensionFiles, error) {
	avail := l.available(kind)
	names := make([]string, 0, len(avail))
	for n := range avail {
		names = append(names, n)
	}
	slices.Sort(names)
	var out []config.ExtensionFiles
	for _, n := range names {
		out = append(out, config.ExtensionFiles{Name: n, Files: os.DirFS(filepath.Join(l.root, filepath.FromSlash(avail[n])))})
	}
	return out, nil
}

// ExtensionList is getList(): info from <name>.info.yml (name, required, dependencies),
// installed when core.extension lists it.
func (l *ExtensionLists) ExtensionList(ctx context.Context, typ string) (map[string]config.ExtensionData, error) {
	installed := phparray.New()
	if data, err := l.active.Read(ctx, "core.extension"); err != nil {
		return nil, err
	} else if list, ok := data.Value(typ).(*phparray.Array); ok {
		installed = list
	}
	out := map[string]config.ExtensionData{}
	for name, p := range l.available(typ) {
		d := config.ExtensionData{Label: name, Installed: installed.Has(name)}
		if raw, err := os.ReadFile(filepath.Join(l.root, filepath.FromSlash(p), name+".info.yml")); err == nil {
			if v, err := serialization.YAMLDecode(string(raw)); err == nil {
				if info, ok := v.(*phparray.Array); ok {
					if s, ok := info.Value("name").(string); ok {
						d.Label = s
					}
					d.Required = phparray.ToBool(info.Value("required"))
					key := "dependencies"
					if typ == "theme" {
						key = "base theme"
					}
					switch deps := info.Value(key).(type) {
					case *phparray.Array:
						for _, v := range deps.Values() {
							dep := phparray.ScalarString(v)
							if _, after, ok := strings.Cut(dep, ":"); ok {
								dep = after
							}
							dep, _, _ = strings.Cut(dep, " ")
							d.Requires = append(d.Requires, dep)
						}
					case string:
						if deps != "" && deps != "false" {
							d.Requires = append(d.Requires, deps)
						}
					}
				}
			}
		}
		out[name] = d
	}
	for name, d := range out {
		for _, r := range d.Requires {
			if dep, ok := out[r]; ok {
				dep.RequiredBy = append(dep.RequiredBy, name)
				out[r] = dep
			}
		}
	}
	return out, nil
}

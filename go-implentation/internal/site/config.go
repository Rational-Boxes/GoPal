package site

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/uuid"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/config/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/db"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/eventsubscriber"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/extension"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/validation/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/system"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// The configuration system of a site (Stage 3): the active configuration lives in the
// `config` table (DatabaseStorage, Drupal's schema), typed by the schema files of the
// enabled extensions in the Drupal checkout. The site still reads its name and mail from
// state at start-up (cmd/gopal prefers system.site when it exists); the services here are
// what `gopal install`, `gopal module` and `gopal config:*` use.

// ConfigTable is the table of config.storage.
const ConfigTable = "config"

// ConfigServices are the configuration services of a site: config.storage, config.typed,
// config.factory, config.manager, config.installer, the event dispatcher with the config
// import validators, and the extension services (extensions.go).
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
	Extensions  *Extensions
	// Logger receives the installers' messages ("ban module installed."); nil discards
	// them (Drupal writes them to the system log, not to the console).
	Logger *slog.Logger
	src    ModuleSource
	// keepExistingTables makes hook_schema() leave out the tables that exist: the modules
	// of a legacy module list (see InstallWith) have theirs already.
	keepExistingTables bool
	booted             bool
	// entityDeps are what the Entity API services are built over (the site sets its cache
	// services and module list); ents are those services, built on first use (entity.go).
	entityDeps entityServiceDeps
	entsOnce   sync.Once
	ents       *entityServices
}

// entities are the Entity API services of the site (entity.go).
func (c *ConfigServices) entities() *entityServices {
	c.entsOnce.Do(func() {
		d := c.entityDeps
		d.Conn, d.Config = c.Conn, c.Factory
		if d.Modules == nil {
			d.Modules = func() []string {
				var names []string
				if c.Extensions != nil && c.Extensions.handler.ModuleList() != nil {
					for _, e := range c.Extensions.handler.ModuleList().All() {
						names = append(names, e.Name())
					}
				}
				return names
			}
		}
		if d.Registrations == nil {
			d.Registrations = func() *sdk.Registrations {
				if c.Extensions == nil || c.Extensions.kernel == nil {
					return nil
				}
				return c.Extensions.kernel.regs
			}
		}
		c.ents = newEntityServices(d)
	})
	return c.ents
}

// extensionScanner is the extension discovery of the install storages, which exist before
// the extension lists (those read core.extension through config.factory).
type extensionScanner struct{ c *ConfigServices }

func (s extensionScanner) Scan(ctx context.Context, kind string) ([]config.ExtensionFiles, error) {
	return s.c.Extensions.Scan(ctx, kind)
}

// NewConfigServices builds the configuration services over conn; src.DrupalRoot is where
// extensions' configuration and schema files are read from.
func NewConfigServices(conn *db.Connection, src ModuleSource) *ConfigServices {
	c := &ConfigServices{Conn: conn, DrupalRoot: src.DrupalRoot, src: src}
	c.Active = config.NewDatabaseStorage(conn, ConfigTable, nil, config.DefaultCollection)
	c.Events = &config.Dispatcher{}
	coreFiles := os.DirFS(filepath.Join(src.DrupalRoot, "core"))
	c.Schema = config.NewExtensionInstallStorage(c.Active, coreFiles, extensionScanner{c}, config.SchemaDirectory, config.DefaultCollection, true, "")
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
		Extension: func(typ, name string) fs.FS { return c.Extensions.Files(typ, name) },
		SiteOptionalStorage: func() config.Storage {
			return config.NewExtensionInstallStorage(c.Active, coreFiles, extensionScanner{c}, config.OptionalDirectory, config.DefaultCollection, false, "")
		},
	}
	c.Extensions = newExtensions(c)
	system.SystemConfigSubscriber{}.Register(c.Events)
	(&eventsubscriber.ConfigImportSubscriber{
		Extensions:           c.Extensions,
		UninstallValidators:  moduleUninstallValidators(c.Extensions.ModuleInstaller.UninstallValidators),
		DatabaseDriverModule: conn.Provider(),
	}).Register(c.Events)
	return c
}

func moduleUninstallValidators(list []extension.ModuleUninstallValidator) []eventsubscriber.ModuleUninstallValidator {
	out := make([]eventsubscriber.ModuleUninstallValidator, len(list))
	for i, v := range list {
		out[i] = v
	}
	return out
}

func (c *ConfigServices) logger() *slog.Logger {
	if c.Logger != nil {
		return c.Logger
	}
	return slog.New(slog.DiscardHandler)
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

// bootExtensions boots the extension services once: the kernel's module list is
// core.extension's.
func (c *ConfigServices) bootExtensions(ctx context.Context) (*Extensions, error) {
	if !c.booted {
		if err := c.Extensions.boot(ctx); err != nil {
			return nil, err
		}
		c.booted = true
	}
	return c.Extensions, nil
}

// InstallModules is module_installer->install($names, $enable_dependencies).
func (c *ConfigServices) InstallModules(ctx context.Context, names []string, enableDependencies bool) error {
	x, err := c.bootExtensions(ctx)
	if err != nil {
		return err
	}
	_, err = x.ModuleInstaller.Install(ctx, names, enableDependencies)
	return err
}

// UninstallModules is module_installer->uninstall($names, $uninstall_dependents). A module
// that is not installed is an error (Drupal's installer does nothing; drush refuses).
func (c *ConfigServices) UninstallModules(ctx context.Context, names []string, uninstallDependents bool) error {
	x, err := c.bootExtensions(ctx)
	if err != nil {
		return err
	}
	for _, n := range names {
		if x.handler.ModuleList().Get(n) == nil {
			return fmt.Errorf("site: module %s is not installed", n)
		}
	}
	ok, err := x.ModuleInstaller.Uninstall(ctx, names, uninstallDependents)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("site: cannot uninstall %s: it, or a module or theme depending on it, does not exist", strings.Join(names, ", "))
	}
	return nil
}

// InstallThemes is theme_installer->install($names, $install_dependencies).
func (c *ConfigServices) InstallThemes(ctx context.Context, names []string, installDependencies bool) error {
	x, err := c.bootExtensions(ctx)
	if err != nil {
		return err
	}
	ok, err := x.ThemeInstaller.Install(ctx, names, installDependencies)
	if err == nil && !ok && installDependencies {
		themes, _ := x.Themes.GetList(ctx, false)
		for _, n := range names {
			if themes.Get(n) == nil {
				return fmt.Errorf("site: theme %s does not exist", n)
			}
		}
	}
	return err
}

// UninstallThemes is theme_installer->uninstall($names).
func (c *ConfigServices) UninstallThemes(ctx context.Context, names []string) error {
	x, err := c.bootExtensions(ctx)
	if err != nil {
		return err
	}
	return x.ThemeInstaller.Uninstall(ctx, names)
}

// InstallExtensions is module_installer->install($names, FALSE) and
// theme_installer->install($names, FALSE) for the config importer, which has set the
// config installer to sync from its source storage.
func (c *ConfigServices) InstallExtensions(ctx context.Context, typ string, names []string) error {
	if typ == "theme" {
		return c.InstallThemes(ctx, names, false)
	}
	return c.InstallModules(ctx, names, false)
}

// UninstallExtensions is module_installer->uninstall($names, FALSE) and
// theme_installer->uninstall($names) for the config importer.
func (c *ConfigServices) UninstallExtensions(ctx context.Context, typ string, names []string) error {
	x, err := c.bootExtensions(ctx)
	if err != nil {
		return err
	}
	if typ == "theme" {
		return x.ThemeInstaller.Uninstall(ctx, names)
	}
	ok, err := x.ModuleInstaller.Uninstall(ctx, names, false)
	if err == nil && !ok {
		return fmt.Errorf("site: cannot uninstall %s", strings.Join(names, ", "))
	}
	return err
}

// installedConfigServices is the configuration services of an installed site: one with a
// Drupal root and core.extension (made by `gopal install`).
func installedConfigServices(ctx context.Context, conn *db.Connection, src ModuleSource) (*ConfigServices, error) {
	if src.DrupalRoot == "" {
		return nil, errors.New("site: changing extensions needs the Drupal checkout (ModuleSource.DrupalRoot)")
	}
	exists, err := conn.Schema().TableExists(ctx, ConfigTable, true)
	if err != nil {
		return nil, err
	}
	cs := NewConfigServices(conn, src)
	if exists {
		exists, err = cs.Active.Exists(ctx, "core.extension")
		if err != nil {
			return nil, err
		}
	}
	if !exists {
		return nil, errors.New("site: the site has no core.extension: run `gopal install`")
	}
	return cs, nil
}

// installSite is the extension part of Drupal's installer for a site without an install
// profile (as a recipe install): core's default configuration, core.extension without a
// profile; the database driver's module, then system (drupal_install_system()); the
// required modules (install_recipe_required_modules()); the other modules; Claro, as the
// default and administration theme, with the regional settings (UTC).
func (c *ConfigServices) installSite(ctx context.Context, modules []string) error {
	if err := c.Installer.InstallDefaultConfig(ctx, "core", "core"); err != nil {
		return err
	}
	ext, err := c.Factory.GetEditable(ctx, "core.extension")
	if err != nil {
		return err
	}
	if err := ext.Clear("profile"); err != nil {
		return err
	}
	if err := ext.Save(ctx); err != nil {
		return err
	}
	x, err := c.bootExtensions(ctx)
	if err != nil {
		return err
	}
	if provider := c.Conn.Provider(); provider != "core" {
		if _, err := x.ModuleInstaller.Install(ctx, []string{provider}, true); err != nil {
			return fmt.Errorf("site: installing %s: %w", provider, err)
		}
	}
	if _, err := x.ModuleInstaller.Install(ctx, []string{"system"}, false); err != nil {
		return fmt.Errorf("site: installing system: %w", err)
	}
	files, err := x.Modules.GetList(ctx, false)
	if err != nil {
		return err
	}
	var required []string
	for _, e := range files.All() {
		if phparray.ToBool(e.Info.Value("required")) && e.Name() != "system" {
			required = append(required, e.Name())
		}
	}
	// arsort($required): the most depended-on first.
	sort.SliceStable(required, func(a, b int) bool {
		return phparray.ToInt(files.Get(required[a]).Value("sort")) > phparray.ToInt(files.Get(required[b]).Value("sort"))
	})
	if len(required) > 0 {
		if _, err := x.ModuleInstaller.Install(ctx, required, true); err != nil {
			return fmt.Errorf("site: installing the required modules: %w", err)
		}
	}
	if _, err := x.ModuleInstaller.Install(ctx, modules, true); err != nil {
		return fmt.Errorf("site: installing %s: %w", strings.Join(modules, ", "), err)
	}
	if _, err := x.ThemeInstaller.Install(ctx, []string{"claro"}, true); err != nil {
		return fmt.Errorf("site: installing claro: %w", err)
	}
	// Gopal serves Claro for every page.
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

// InstallConfig is the site information part of `gopal install`, after InstallWith: a
// site without a UUID gets one (system_install()) and the name and mail the installer's
// site form sets in system.site.
func InstallConfig(ctx context.Context, conn *db.Connection, src ModuleSource, siteName, siteMail string) error {
	cs, err := installedConfigServices(ctx, conn, src)
	if err != nil {
		return err
	}
	site, err := cs.Factory.GetEditable(ctx, "system.site")
	if err != nil {
		return err
	}
	if phparray.ScalarString(site.Get("uuid")) != "" {
		return nil
	}
	for k, v := range map[string]string{"uuid": uuid.Random{}.Generate(), "name": siteName, "mail": siteMail} {
		if err := site.Set(k, v); err != nil {
			return err
		}
	}
	return site.Save(ctx)
}

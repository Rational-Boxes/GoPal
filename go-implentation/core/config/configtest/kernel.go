package configtest

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/uuid"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/config/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config/schema"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/typeddata"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/validation"
	_ "github.com/Rational-Boxes/GoPal/go-implentation/core/validation/constraint"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// DefaultSchemaExclusions is KernelTestBase::$configSchemaCheckerExclusions.
var DefaultSchemaExclusions = []string{
	"config_schema_test.no_schema",
	"config_schema_test.some_schema",
	"config_schema_test.schema_data_types",
	"config_schema_test.no_schema_data_types",
	"config_test.dynamic.system",
}

// ConfigEntityPrefixes are the config prefixes of the config entity types of the modules
// the harness knows. adapt: Gopal has no entity storage for these test modules, so
// installConfig() writes their default configuration to the active storage as it is
// (with a UUID) instead of saving entities.
var ConfigEntityPrefixes = map[string][]string{
	"config_test":        {"config_test.dynamic.", "config_test.query.", "config_test.no_status."},
	"config_schema_test": {"config_test.dynamic."},
	"system":             {"core.date_format.", "system.menu.", "system.action."},
	"image":              {"image.style."},
	"block":              {"block.block."},
}

// Kernel is the part of a KernelTestBase container the config schema tests use: the active
// config storage, the schema storage of core and the enabled modules, config.typed,
// typed_data_manager, config.factory and the testing schema checker.
//
// adapt: Gopal has no kernel container and no config DatabaseStorage; the services are
// built directly over a MemoryStorage, and modules are found by their *.info.yml files in
// the Drupal checkout.
type Kernel struct {
	T           testing.TB
	Root        string
	Active      *config.MemoryStorage
	Schema      *config.InstallStorage
	TypedConfig *schema.TypedConfigManager
	TypedData   *typeddata.TypedDataManager
	Constraints *validation.ConstraintManager
	Factory     *config.Factory
	Events      *Dispatcher
	// Checker is testing.config_schema_checker (nil when strictConfigSchema is FALSE).
	Checker *schema.ConfigSchemaChecker
	// State is the state service.
	State map[string]any
	// Services is the container the constraint validators get services from.
	Services validation.ServiceMap
	// Alter is called as hook_config_schema_info_alter() of the enabled modules, after the
	// built-in implementations (config_schema_test's).
	Alter func(definitions *phparray.Array)

	modules []string
	themes  []string
}

// KernelOptions configures NewKernel.
type KernelOptions struct {
	// Exclusions are the test class's $configSchemaCheckerExclusions.
	Exclusions []string
	// NoStrictConfigSchema is $strictConfigSchema = FALSE.
	NoStrictConfigSchema bool
}

// Dispatcher is the event dispatcher: listeners by event name, called in order.
type Dispatcher struct {
	listeners map[string][]func(ctx context.Context, event any) error
}

// AddListener adds a listener.
func (d *Dispatcher) AddListener(name string, l func(ctx context.Context, event any) error) {
	if d.listeners == nil {
		d.listeners = map[string][]func(context.Context, any) error{}
	}
	d.listeners[name] = append(d.listeners[name], l)
}

// Dispatch calls the listeners of the event; the first error stops it.
func (d *Dispatcher) Dispatch(ctx context.Context, name string, event any) error {
	for _, l := range d.listeners[name] {
		if err := l(ctx, event); err != nil {
			return err
		}
	}
	return nil
}

var (
	moduleDirsOnce sync.Once
	moduleDirs     map[string]string
)

// ModuleDir is the directory of a module of the Drupal checkout ("" when unknown).
func ModuleDir(t testing.TB, name string) string {
	root := testkit.DrupalRoot(t)
	moduleDirsOnce.Do(func() {
		moduleDirs = map[string]string{}
		_ = filepath.WalkDir(filepath.Join(root, "core", "modules"), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if !d.IsDir() && strings.HasSuffix(d.Name(), ".info.yml") {
				n := strings.TrimSuffix(d.Name(), ".info.yml")
				if _, dup := moduleDirs[n]; !dup {
					moduleDirs[n] = filepath.Dir(path)
				}
			}
			return nil
		})
	})
	return moduleDirs[name]
}

// lister is ExtensionDiscovery over the checkout's modules.
type lister struct {
	t testing.TB
	k *Kernel
}

func (l lister) Scan(_ context.Context, kind string) ([]config.ExtensionFiles, error) {
	if kind != "module" {
		return nil, nil
	}
	var out []config.ExtensionFiles
	for _, m := range l.k.modules {
		if dir := ModuleDir(l.t, m); dir != "" {
			out = append(out, config.ExtensionFiles{Name: m, Files: os.DirFS(dir)})
		}
	}
	return out, nil
}

// NewKernel is KernelTestBase::setUp() with $modules enabled: core.extension lists them
// (with weight 0, in order).
func NewKernel(t testing.TB, modules []string, opts KernelOptions) *Kernel {
	t.Helper()
	root := testkit.DrupalRoot(t)
	k := &Kernel{T: t, Root: root, State: map[string]any{}, Services: validation.ServiceMap{"app.root": root, `Drupal\Core\Locale\CountryManagerInterface`: CountryManager{}, "stream_wrapper_manager": StreamWrapperManager{},
		"image.toolkit.manager": PluginManagerStub{"gd": phparray.Of("id", "gd")},
		"plugin.manager.mail":   PluginManagerStub{"php_mail": phparray.Of("id", "php_mail"), "test_mail_collector": phparray.Of("id", "test_mail_collector")},
		"plugin.manager.block":  BlockPluginManager}}
	k.Services["module_handler"] = k
	k.Services["theme_handler"] = &ThemeHandler{k: k}
	k.Active = config.NewMemoryStorage(config.DefaultCollection)
	k.Schema = config.NewExtensionInstallStorage(k.Active, os.DirFS(filepath.Join(root, "core")), lister{t: t, k: k}, config.SchemaDirectory, config.DefaultCollection, true, "")
	k.Events = &Dispatcher{}
	k.build()
	if !opts.NoStrictConfigSchema {
		exclusions := append(append([]string(nil), opts.Exclusions...), DefaultSchemaExclusions...)
		k.Checker = schema.NewConfigSchemaChecker(k.TypedConfig, exclusions, true)
		k.Events.AddListener(config.EventSave, func(ctx context.Context, event any) error {
			return k.Checker.OnConfigSave(ctx, event.(*config.CrudEvent))
		})
	}
	k.Events.AddListener(config.EventSave, func(ctx context.Context, event any) error {
		k.Factory.OnConfigSave(ctx, event.(*config.CrudEvent))
		return nil
	})
	k.modules = append(k.modules, modules...)
	k.writeExtensions()
	return k
}

// namespaces is container.namespaces: core's subsystems and the enabled modules.
func (k *Kernel) namespaces() []string {
	ns := []string{`Drupal\Core\TypedData`, `Drupal\Core\Validation`, `Drupal\Core\Config`, `Drupal\Core\Plugin`, `Drupal\Core\Extension`}
	for _, m := range k.modules {
		ns = append(ns, `Drupal\`+m)
	}
	return ns
}

// build creates the services that depend on the module list.
func (k *Kernel) build() {
	k.Constraints = validation.NewConstraintManager(k.namespaces(), nil)
	k.Constraints.Container = k.Services
	k.TypedConfig = schema.NewTypedConfigManager(k.Active, k.Schema, k.Constraints)
	k.TypedConfig.Container = k.Services
	k.TypedConfig.AlterInfo = k.alterInfo
	k.TypedData = typeddata.NewTypedDataManager(k.namespaces(), nil)
	k.TypedData.SetValidationConstraintManager(k.Constraints)
	k.TypedData.Container = k.Services
	k.Services["config.typed"] = k.TypedConfig
	k.Services["typed_data_manager"] = k.TypedData
	if k.Checker != nil {
		*k.Checker = *schema.NewConfigSchemaChecker(k.TypedConfig, k.checkerExclusions(), true)
	}
	k.Factory = config.NewFactory(config.Deps{Storage: k.Active, Events: k.Events, TypedConfig: k.TypedConfig})
}

func (k *Kernel) checkerExclusions() []string { return k.Checker.Exclusions() }

// HasModule is moduleExists().
func (k *Kernel) HasModule(name string) bool {
	for _, m := range k.modules {
		if m == name {
			return true
		}
	}
	return false
}

// alterInfo is hook_config_schema_info_alter() of the enabled test modules.
func (k *Kernel) alterInfo(definitions *phparray.Array) error {
	if k.HasModule("config_schema_test") {
		configSchemaTestAlter(k.State, definitions)
	}
	if k.Alter != nil {
		k.Alter(definitions)
	}
	return nil
}

// configSchemaTestAlter is ConfigSchemaTestHooks::configSchemaInfoAlter().
func configSchemaTestAlter(state map[string]any, definitions *phparray.Array) {
	if phparray.ToBool(state["config_schema_test_exception_add"]) {
		definitions.Set("config_schema_test.hook_added_definition", copyValue(definitions.Value("config_schema_test.hook")))
	}
	if phparray.ToBool(state["config_schema_test_exception_remove"]) {
		definitions.Delete("config_schema_test.hook")
	}
	if d, ok := definitions.Value("config_schema_test.hook").(*phparray.Array); ok {
		d.Set("additional_metadata", "new schema info")
	}
	fullyValidatable := func(stateKey, typ string) {
		if phparray.ToBool(state[stateKey]) {
			d, ok := definitions.Value(typ).(*phparray.Array)
			if !ok {
				d = phparray.New()
				definitions.Set(typ, d)
			}
			c, ok := d.Value("constraints").(*phparray.Array)
			if !ok {
				c = phparray.New()
				d.Set("constraints", c)
			}
			c.Set("FullyValidatable", nil)
		} else if d, ok := definitions.Value(typ).(*phparray.Array); ok {
			d.Delete("constraints")
		}
	}
	fullyValidatable("config_schema_test_block_fully_validatable", "block.block.*")
	fullyValidatable("config_schema_test_menu_ui_third_party_settings_fully_validatable", "node.type.*.third_party.menu_ui")
}

func copyValue(v any) any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Copy()
	}
	return v
}

// writeExtensions writes core.extension for the module list.
func (k *Kernel) writeExtensions() {
	modules := phparray.New()
	for _, m := range k.modules {
		modules.Set(m, int64(0))
	}
	themes := phparray.New()
	for _, th := range k.themes {
		themes.Set(th, int64(0))
	}
	if _, err := k.Active.Write(context.Background(), "core.extension", phparray.Of("module", modules, "theme", themes)); err != nil {
		k.T.Fatal(err)
	}
	k.Schema.Reset()
}

// ModuleExists is the module_handler service's moduleExists().
func (k *Kernel) ModuleExists(name string) bool { return k.HasModule(name) }

// InstallThemes is $this->container->get('theme_installer')->install($themes). adapt: the
// themes are only added to core.extension (and so to the theme_handler service); their
// configuration is not installed.
func (k *Kernel) InstallThemes(themes ...string) {
	k.T.Helper()
	for _, th := range themes {
		if !(&ThemeHandler{k: k}).ThemeExists(th) {
			k.themes = append(k.themes, th)
		}
	}
	k.writeExtensions()
}

// EnableModules is enableModules(): the modules are added to core.extension and the
// services rebuilt.
func (k *Kernel) EnableModules(modules ...string) {
	k.T.Helper()
	for _, m := range modules {
		if !k.HasModule(m) {
			k.modules = append(k.modules, m)
		}
	}
	k.writeExtensions()
	k.build()
}

// InstallConfig is installConfig($modules): ConfigInstaller::installDefaultConfig() for
// each module's config/install directory (default collection only). Simple configuration
// gets _core.default_config_hash and is saved (cast, then checked against its schema).
func (k *Kernel) InstallConfig(modules ...string) error {
	k.T.Helper()
	ctx := context.Background()
	for _, module := range modules {
		if !k.HasModule(module) {
			k.T.Fatalf("%s module is not installed.", module)
		}
		dir := filepath.Join(ModuleDir(k.T, module), "config", "install")
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		var names []string
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".yml") {
				names = append(names, strings.TrimSuffix(e.Name(), ".yml"))
			}
		}
		sort.Strings(names)
		for _, name := range names {
			raw, err := os.ReadFile(filepath.Join(dir, name+".yml"))
			if err != nil {
				return err
			}
			decoded, err := serialization.YAMLDecode(string(raw))
			if err != nil {
				return err
			}
			data, _ := decoded.(*phparray.Array)
			if data == nil {
				data = phparray.New()
			}
			if k.isConfigEntity(module, name) {
				if !data.Has("uuid") {
					data.Set("uuid", uuid.Random{}.Generate())
				}
				if _, err := k.Active.Write(ctx, name, data); err != nil {
					return err
				}
				continue
			}
			serialized, err := serialization.PHPSerialize(data)
			if err != nil {
				return err
			}
			withCore := phparray.Of("_core", phparray.Of("default_config_hash", utility.HashBase64(serialized)))
			for kk, v := range data.All() {
				if !withCore.Has(kk) {
					withCore.Set(kk, v)
				}
			}
			cfg, err := k.Factory.GetEditable(ctx, name)
			if err != nil {
				return err
			}
			if err := cfg.SetData(withCore); err != nil {
				return err
			}
			if err := cfg.Save(ctx); err != nil {
				return &InstallError{Module: module, Err: err}
			}
		}
	}
	return nil
}

func (k *Kernel) isConfigEntity(module, name string) bool {
	for _, p := range ConfigEntityPrefixes[module] {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// InstallError is the exception installConfig() wraps errors in.
type InstallError struct {
	Module string
	Err    error
}

func (e *InstallError) Error() string {
	return "Exception when installing config for module " + e.Module + ", message was: " + e.Err.Error()
}

func (e *InstallError) Unwrap() error { return e.Err }

// Config is $this->config($name) / \Drupal::configFactory()->getEditable($name).
func (k *Kernel) Config(name string) *config.Config {
	k.T.Helper()
	c, err := k.Factory.GetEditable(context.Background(), name)
	if err != nil {
		k.T.Fatal(err)
	}
	return c
}

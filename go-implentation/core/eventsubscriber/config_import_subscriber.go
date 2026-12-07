package eventsubscriber

import (
	"context"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
)

// ConfigImportSubscriber is Drupal\Core\EventSubscriber\ConfigImportSubscriber: the
// config.importer.validate listener that checks names, extensions and dependencies.
//
// UninstallValidators are the module_install.uninstall_validator services and
// DatabaseDriverModule is the database connection's getProvider() (its module may be
// required by the modules that stay).
type ConfigImportSubscriber struct {
	Extensions           config.ExtensionLists
	UninstallValidators  []ModuleUninstallValidator
	DatabaseDriverModule string
}

// ModuleUninstallValidator is ModuleUninstallValidatorInterface (core/extension's
// validators implement it).
type ModuleUninstallValidator interface {
	Validate(ctx context.Context, module string) ([]render.Markup, error)
}

// ConfigImportModuleUninstallValidator is ConfigImportModuleUninstallValidatorInterface: a
// validator that judges an uninstall against the configuration being imported.
type ConfigImportModuleUninstallValidator interface {
	ValidateConfigImport(ctx context.Context, module string, source config.Storage) ([]render.Markup, error)
}

// Register adds the listener (priority 0).
func (s *ConfigImportSubscriber) Register(d *config.Dispatcher) {
	d.AddListener(config.EventImportValidate, func(ctx context.Context, event any) error {
		return s.OnConfigImporterValidate(ctx, event.(*config.ImporterEvent))
	}, 0)
}

// placeholder is a %placeholder of t(): escaped and emphasised.
func placeholder(s string) string {
	return `<em class="placeholder">` + utility.Escape(s) + `</em>`
}

// OnConfigImporterValidate is onConfigImporterValidate().
func (s *ConfigImportSubscriber) OnConfigImporterValidate(ctx context.Context, event *config.ImporterEvent) error {
	importer := event.Importer
	for _, op := range []string{"delete", "create", "update"} {
		for _, name := range importer.UnprocessedConfiguration(op, config.DefaultCollection) {
			if config.ValidateName(name) != nil {
				importer.LogError("The config name " + utility.Escape(name) + " is invalid.")
			}
		}
	}
	source := importer.StorageComparer().SourceStorage(config.DefaultCollection)
	exists, err := source.Exists(ctx, "core.extension")
	if err != nil {
		return err
	}
	if !exists {
		importer.LogError("The core.extension configuration does not exist.")
		return nil
	}
	if err := s.validateModules(ctx, importer); err != nil {
		return err
	}
	if err := s.validateThemes(ctx, importer); err != nil {
		return err
	}
	return s.validateDependencies(ctx, importer)
}

func (s *ConfigImportSubscriber) list(ctx context.Context, typ string, coreExtension *phparray.Array) (map[string]config.ExtensionData, error) {
	if s.Extensions != nil {
		return s.Extensions.ExtensionList(ctx, typ)
	}
	out := map[string]config.ExtensionData{}
	if l, ok := coreExtension.Value(typ).(*phparray.Array); ok {
		for _, k := range l.Keys() {
			n := phparray.ScalarString(k)
			out[n] = config.ExtensionData{Label: n}
		}
	}
	return out, nil
}

func keysOf(a *phparray.Array, key string) *phparray.Array {
	if l, ok := a.Value(key).(*phparray.Array); ok {
		return l
	}
	return phparray.New()
}

func label(data map[string]config.ExtensionData, name string) string {
	if d, ok := data[name]; ok && d.Label != "" {
		return d.Label
	}
	return name
}

func (s *ConfigImportSubscriber) validateModules(ctx context.Context, importer *config.ConfigImporter) error {
	comparer := importer.StorageComparer()
	coreExtension, err := comparer.SourceStorage(config.DefaultCollection).Read(ctx, "core.extension")
	if err != nil {
		return err
	}
	current, err := comparer.TargetStorage(config.DefaultCollection).Read(ctx, "core.extension")
	if err != nil {
		return err
	}
	installProfile, _ := current.Value("profile").(string)
	newProfile, _ := coreExtension.Value("profile").(string)
	modules := keysOf(coreExtension, "module")
	// Ensure the profile is not changing.
	if installProfile != newProfile {
		if newProfile != "" {
			importer.LogError("Cannot change the install profile from " + placeholder(installProfile) + " to " + placeholder(newProfile) + " once Drupal is installed.")
		}
	} else if newProfile != "" && !modules.Has(newProfile) {
		importer.LogError("The install profile " + placeholder(newProfile) + " is not in the list of installed modules.")
	}
	moduleData, err := s.list(ctx, "module", coreExtension)
	if err != nil {
		return err
	}
	for _, k := range modules.Keys() {
		if _, ok := moduleData[phparray.ScalarString(k)]; !ok {
			importer.LogError("Unable to install the " + placeholder(phparray.ScalarString(k)) + " module since it does not exist.")
		}
	}
	// Ensure that all modules being installed have their dependencies met.
	for _, module := range importer.ExtensionChangelist("module", "install") {
		var missing []string
		for _, required := range moduleData[module].Requires {
			if !modules.Has(required) {
				missing = append(missing, label(moduleData, required))
			}
		}
		if len(missing) == 1 {
			importer.LogError("Unable to install the " + placeholder(label(moduleData, module)) + " module since it requires the " + placeholder(missing[0]) + " module.")
		} else if len(missing) > 1 {
			importer.LogError("Unable to install the " + placeholder(label(moduleData, module)) + " module since it requires the " + placeholder(strings.Join(missing, ", ")) + " modules.")
		}
	}
	// Ensure that all modules being uninstalled are not required by modules that will be
	// installed after the import.
	uninstalls := importer.ExtensionChangelist("module", "uninstall")
	for _, module := range uninstalls {
		for _, dependent := range moduleData[module].RequiredBy {
			if moduleData[dependent].Installed && !slices.Contains(uninstalls, dependent) && dependent != installProfile && dependent != s.DatabaseDriverModule {
				importer.LogError("Unable to uninstall the " + placeholder(label(moduleData, module)) + " module since the " + placeholder(label(moduleData, dependent)) + " module is installed.")
			}
		}
		// Ensure that modules can be uninstalled.
		for _, validator := range s.UninstallValidators {
			var reasons []render.Markup
			var err error
			if v, ok := validator.(ConfigImportModuleUninstallValidator); ok {
				reasons, err = v.ValidateConfigImport(ctx, module, comparer.SourceStorage(config.DefaultCollection))
			} else {
				reasons, err = validator.Validate(ctx, module)
			}
			if err != nil {
				return err
			}
			for _, reason := range reasons {
				importer.LogError("Unable to uninstall the " + placeholder(label(moduleData, module)) + " module because: " + reason.String() + ".")
			}
		}
	}
	return nil
}

func (s *ConfigImportSubscriber) validateThemes(ctx context.Context, importer *config.ConfigImporter) error {
	comparer := importer.StorageComparer()
	coreExtension, err := comparer.SourceStorage(config.DefaultCollection).Read(ctx, "core.extension")
	if err != nil {
		return err
	}
	themeData, err := s.list(ctx, "theme", coreExtension)
	if err != nil {
		return err
	}
	moduleData, err := s.list(ctx, "module", coreExtension)
	if err != nil {
		return err
	}
	themes, modules := keysOf(coreExtension, "theme"), keysOf(coreExtension, "module")
	for _, k := range themes.Keys() {
		if _, ok := themeData[phparray.ScalarString(k)]; !ok {
			importer.LogError("Unable to install the " + placeholder(phparray.ScalarString(k)) + " theme since it does not exist.")
		}
	}
	for _, theme := range importer.ExtensionChangelist("theme", "install") {
		for _, required := range themeData[theme].Requires {
			if _, isModule := moduleData[required]; isModule {
				if !modules.Has(required) {
					importer.LogError("Unable to install the " + placeholder(label(themeData, theme)) + " theme since it requires the " + placeholder(label(moduleData, required)) + " module.")
				}
			} else if !themes.Has(required) {
				importer.LogError("Unable to install the " + placeholder(label(themeData, theme)) + " theme since it requires the " + placeholder(label(themeData, required)) + " theme.")
			}
		}
	}
	uninstalls := importer.ExtensionChangelist("theme", "uninstall")
	for _, theme := range uninstalls {
		for _, dependent := range themeData[theme].RequiredBy {
			if themeData[dependent].Installed && !slices.Contains(uninstalls, dependent) {
				importer.LogError("Unable to uninstall the " + placeholder(label(themeData, theme)) + " theme since the " + placeholder(label(themeData, dependent)) + " theme is installed.")
			}
		}
	}
	return nil
}

func (s *ConfigImportSubscriber) validateDependencies(ctx context.Context, importer *config.ConfigImporter) error {
	source := importer.StorageComparer().SourceStorage(config.DefaultCollection)
	coreExtension, err := source.Read(ctx, "core.extension")
	if err != nil {
		return err
	}
	names, err := source.ListAll(ctx, "")
	if err != nil {
		return err
	}
	modules, themes := keysOf(coreExtension, "module"), keysOf(coreExtension, "theme")
	existing := map[string][]string{"config": names}
	for typ, l := range map[string]*phparray.Array{"module": modules, "theme": themes} {
		for _, k := range l.Keys() {
			existing[typ] = append(existing[typ], phparray.ScalarString(k))
		}
	}
	themeData, err := s.list(ctx, "theme", coreExtension)
	if err != nil {
		return err
	}
	moduleData, err := s.list(ctx, "module", coreExtension)
	if err != nil {
		return err
	}
	for _, name := range names {
		// Ensure that the config owner is installed.
		owner, _, _ := strings.Cut(name, ".")
		if owner != "core" {
			message := ""
			_, isModule := moduleData[owner]
			_, isTheme := themeData[owner]
			switch {
			case !modules.Has(owner) && isModule:
				message = "Configuration " + placeholder(name) + " depends on the " + placeholder(label(moduleData, owner)) + " module that will not be installed after import."
			case !themes.Has(owner) && isTheme:
				message = "Configuration " + placeholder(name) + " depends on the " + placeholder(label(themeData, owner)) + " theme that will not be installed after import."
			case !modules.Has(owner) && !themes.Has(owner):
				message = "Configuration " + placeholder(name) + " depends on the " + placeholder(owner) + " extension that will not be installed after import."
			}
			if message != "" {
				importer.LogError(message)
				continue
			}
		}
		data, err := source.Read(ctx, name)
		if err != nil {
			return err
		}
		deps, ok := data.Value("dependencies").(*phparray.Array)
		if !ok || data.Value("uuid") == nil {
			continue
		}
		for _, typ := range []string{"module", "theme", "config"} {
			list, ok := deps.Value(typ).(*phparray.Array)
			if !ok {
				continue
			}
			var diffs []string
			for _, v := range list.Values() {
				if d := phparray.ScalarString(v); !slices.Contains(existing[typ], d) {
					diffs = append(diffs, d)
				}
			}
			if len(diffs) == 0 {
				continue
			}
			named := func(data map[string]config.ExtensionData) string {
				out := make([]string, len(diffs))
				for i, d := range diffs {
					out[i] = label(data, d)
				}
				return strings.Join(out, ", ")
			}
			one := len(diffs) == 1
			switch typ {
			case "module":
				if one {
					importer.LogError("Configuration " + placeholder(name) + " depends on the " + placeholder(named(moduleData)) + " module that will not be installed after import.")
				} else {
					importer.LogError("Configuration " + placeholder(name) + " depends on modules (" + placeholder(named(moduleData)) + ") that will not be installed after import.")
				}
			case "theme":
				if one {
					importer.LogError("Configuration " + placeholder(name) + " depends on the " + placeholder(named(themeData)) + " theme that will not be installed after import.")
				} else {
					importer.LogError("Configuration " + placeholder(name) + " depends on themes (" + placeholder(named(themeData)) + ") that will not be installed after import.")
				}
			case "config":
				if one {
					importer.LogError("Configuration " + placeholder(name) + " depends on the " + placeholder(strings.Join(diffs, ", ")) + " configuration that will not exist after import.")
				} else {
					importer.LogError("Configuration " + placeholder(name) + " depends on configuration (" + placeholder(strings.Join(diffs, ", ")) + ") that will not exist after import.")
				}
			}
		}
	}
	return nil
}

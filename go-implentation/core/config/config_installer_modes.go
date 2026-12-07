package config

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// DefaultConfigMode is Drupal\Core\Config\DefaultConfigMode: which of an extension's
// default configuration installDefaultConfig() creates. ModuleInstaller installs a module's
// simple configuration, then (after its entity types exist) its config entities, then its
// optional configuration, then other extensions' optional configuration that depends on it.
type DefaultConfigMode int

const (
	// DefaultConfigModeAll is DefaultConfigMode::All.
	DefaultConfigModeAll DefaultConfigMode = iota
	// DefaultConfigModeInstallSimple is DefaultConfigMode::InstallSimple.
	DefaultConfigModeInstallSimple
	// DefaultConfigModeInstallEntities is DefaultConfigMode::InstallEntities.
	DefaultConfigModeInstallEntities
	// DefaultConfigModeOptional is DefaultConfigMode::Optional.
	DefaultConfigModeOptional
	// DefaultConfigModeSiteOptional is DefaultConfigMode::SiteOptional.
	DefaultConfigModeSiteOptional
)

// CreateInstallConfig is createInstallConfig(): config/install is installed.
func (m DefaultConfigMode) CreateInstallConfig() bool {
	return m == DefaultConfigModeAll || m == DefaultConfigModeInstallSimple || m == DefaultConfigModeInstallEntities
}

// CreateOptionalConfig is createOptionalConfig(): the extension's config/optional is
// installed.
func (m DefaultConfigMode) CreateOptionalConfig() bool {
	return m == DefaultConfigModeAll || m == DefaultConfigModeOptional
}

// CreateSiteOptionalConfig is createSiteOptionalConfig(): the installed extensions'
// config/optional entities that depend on the extension are installed.
func (m DefaultConfigMode) CreateSiteOptionalConfig() bool {
	return m == DefaultConfigModeAll || m == DefaultConfigModeSiteOptional
}

// ErrPreExistingConfig is PreExistingConfigException; errors.As gives the
// *PreExistingConfigError.
var ErrPreExistingConfig = errors.New("pre-existing configuration")

// PreExistingConfigError is PreExistingConfigException: configuration an extension
// provides already exists in the active storage.
type PreExistingConfigError struct {
	Extension string
	// ConfigObjects is collection => names.
	ConfigObjects map[string][]string
	collections   []string
}

func (e *PreExistingConfigError) Error() string {
	return fmt.Sprintf("Configuration objects (%s) provided by %s already exist in active configuration",
		strings.Join(e.flatten(), ", "), e.Extension)
}

func (e *PreExistingConfigError) Is(target error) bool { return target == ErrPreExistingConfig }

// flatten is flattenConfigObjects(): names outside the default collection are prefixed
// with the collection's directory.
func (e *PreExistingConfigError) flatten() []string {
	var out []string
	for _, collection := range e.collections {
		for _, name := range e.ConfigObjects[collection] {
			if collection != DefaultCollection {
				name = strings.ReplaceAll(collection, ".", "/") + "/" + name
			}
			out = append(out, name)
		}
	}
	return out
}

// ErrUnmetDependencies is UnmetDependenciesException; errors.As gives the
// *UnmetDependenciesError.
var ErrUnmetDependencies = errors.New("unmet configuration dependencies")

// UnmetDependenciesError is UnmetDependenciesException: configuration an extension
// provides depends on extensions or configuration that are not there.
type UnmetDependenciesError struct {
	Extension string
	// ConfigObjects is config name => its missing dependencies, in order.
	ConfigObjects *phparray.Array
}

// Error is the exception's message. Drupal formats it with FormattableMarkup's %
// placeholders, which wrap each value in <em class="placeholder">.
func (e *UnmetDependenciesError) Error() string {
	var list []string
	for _, k := range e.ConfigObjects.Keys() {
		missing, _ := e.ConfigObjects.Value(k).([]string)
		list = append(list, phpKeyString(k)+" ("+strings.Join(missing, ", ")+")")
	}
	return fmt.Sprintf(`Configuration objects provided by <em class="placeholder">%s</em> have unmet dependencies: <em class="placeholder">%s</em>`,
		utility.Escape(e.Extension), utility.Escape(strings.Join(list, ", ")))
}

func (e *UnmetDependenciesError) Is(target error) bool { return target == ErrUnmetDependencies }

// CheckConfigurationToInstall is checkConfigurationToInstall($type, $name): the default
// configuration of the extensions about to be installed has its dependencies met (the
// extensions themselves counting as installed) and does not exist yet. While syncing the
// importer's validators have checked it already.
//
// adapt: install profiles' override storages are not ported (Gopal has no profile), and
// only the default collection is checked, as InstallDefaultConfig installs only it.
func (c *ConfigInstaller) CheckConfigurationToInstall(ctx context.Context, typ string, names []string) error {
	if c.syncing {
		return nil
	}
	enabled, err := c.enabledExtensions(ctx)
	if err != nil {
		return err
	}
	var previous []string // $previous_config_names[default]
	for _, name := range names {
		enabled = append(enabled, name)
		files := c.extensionFiles(typ, name)
		if files == nil || !isDir(files, InstallDirectory) {
			continue
		}
		storage := NewFSStorage(files, InstallDirectory, DefaultCollection)
		toCreate, err := getConfigToCreate(ctx, storage, DefaultCollection, "")
		if err != nil {
			return err
		}
		// findDefaultConfigWithUnmetDependencies()
		all, err := c.Factory.ListAll(ctx, "")
		if err != nil {
			return err
		}
		for _, k := range toCreate.Keys() {
			all = append(all, phpKeyString(k))
		}
		all = append(all, previous...)
		missingDeps := phparray.New()
		for _, k := range toCreate.Keys() {
			n := phpKeyString(k)
			data, _ := toCreate.Value(k).(*phparray.Array)
			if missing := missingDependencies(n, data, enabled, all); len(missing) > 0 {
				missingDeps.Set(n, missing)
			}
		}
		if missingDeps.Len() > 0 {
			return &UnmetDependenciesError{Extension: name, ConfigObjects: missingDeps}
		}
		if name != c.Profile {
			// findPreExistingConfiguration()
			var existing []string
			for _, k := range toCreate.Keys() {
				n := phpKeyString(k)
				ok, err := c.Active.Exists(ctx, n)
				if err != nil {
					return err
				}
				if ok || slices.Contains(previous, n) {
					existing = append(existing, n)
				}
			}
			if len(existing) > 0 {
				return &PreExistingConfigError{Extension: name, ConfigObjects: map[string][]string{DefaultCollection: existing}, collections: []string{DefaultCollection}}
			}
		}
		for _, k := range toCreate.Keys() {
			previous = append(previous, phpKeyString(k))
		}
	}
	return nil
}

// missingDependencies is getMissingDependencies(): the module, theme and config
// dependencies (enforced ones included, and the provider of the name) that are missing.
func missingDependencies(name string, data *phparray.Array, enabled, allConfig []string) []string {
	var missing []string
	if data == nil {
		return nil
	}
	deps, ok := data.Value("dependencies").(*phparray.Array)
	if !ok || deps == nil {
		return nil
	}
	provider, _, _ := strings.Cut(name, ".")
	all := deps.Copy()
	if enforced, ok := all.Value("enforced").(*phparray.Array); ok {
		all = utility.MergeDeep(all, enforced)
		all.Delete("enforced")
	}
	modules, _ := all.Value("module").(*phparray.Array)
	if modules == nil {
		modules = phparray.New()
	}
	hasProvider := false
	for _, v := range modules.Values() {
		if phparray.ScalarString(v) == provider {
			hasProvider = true
		}
	}
	if !hasProvider {
		modules.Append(provider)
	}
	all.Set("module", modules)
	for _, k := range all.Keys() {
		var list []string
		switch phpKeyString(k) {
		case "module", "theme":
			list = enabled
		case "config":
			list = allConfig
		}
		if len(list) == 0 {
			continue
		}
		values, _ := all.Value(k).(*phparray.Array)
		for _, v := range values.Values() {
			if s := phparray.ScalarString(v); !slices.Contains(list, s) {
				missing = append(missing, s)
			}
		}
	}
	return missing
}

// filterByMode is the InstallSimple/InstallEntities filter of installDefaultConfig().
func (c *ConfigInstaller) filterByMode(toCreate *phparray.Array, mode DefaultConfigMode) {
	if mode != DefaultConfigModeInstallSimple && mode != DefaultConfigModeInstallEntities {
		return
	}
	for _, k := range toCreate.Keys() {
		isEntity := c.Manager.EntityTypeIDByName(phpKeyString(k)) != ""
		if isEntity != (mode == DefaultConfigModeInstallEntities) {
			toCreate.Delete(k)
		}
	}
}

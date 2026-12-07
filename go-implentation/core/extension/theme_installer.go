package extension

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
)

// InstallerThemeHandler is the part of theme_handler the theme installer uses;
// *ThemeHandler implements it.
type InstallerThemeHandler interface {
	ListInfo(ctx context.Context) (*Extensions, error)
	Reset(ctx context.Context) error
}

var _ InstallerThemeHandler = (*ThemeHandler)(nil)

// ThemeInstaller is Drupal\Core\Extension\ThemeInstaller (theme_installer): it records
// themes in core.extension with their dependencies (base themes, and the modules they need
// installed) and installs and removes their configuration.
type ThemeInstaller struct {
	ModuleDependencyMessageTrait
	ThemeHandler    InstallerThemeHandler
	Config          EditableConfigFactory
	ConfigInstaller InstallerConfigInstaller
	Hooks           InstallerHooks
	ConfigManager   ConfigUninstaller
	// Modules is extension.list.module, Themes extension.list.theme.
	Modules ExtensionLister
	Themes  ExtensionLister
	Logger  *slog.Logger

	// DeleteCSSAggregates is asset.css.collection_optimizer->deleteAll().
	DeleteCSSAggregates func(ctx context.Context) error
	// ResetSystem is resetSystem($register_themes) after the theme registry reset:
	// kernel->updateThemes(), the stream wrappers, plugin.cache_clearer and
	// router.builder->setRebuildNeeded().
	ResetSystem func(ctx context.Context, themes *Extensions) error
	// Deprecated receives E_USER_DEPRECATED messages (nil: dropped).
	Deprecated func(message string)
}

func (t *ThemeInstaller) logger() *slog.Logger {
	if t.Logger != nil {
		return t.Logger
	}
	return slog.Default()
}

// Install is install($theme_list, $install_dependencies): the themes and, with
// installDependencies, their base themes, the most depended-on first. A theme whose
// modules are not installed is refused. It is true when a theme was installed.
func (t *ThemeInstaller) Install(ctx context.Context, themeList []string, installDependencies bool) (bool, error) {
	extensionConfig, err := t.Config.GetEditable(ctx, "core.extension")
	if err != nil {
		return false, err
	}
	if err := t.Themes.Reset(ctx); err != nil {
		return false, err
	}
	themeData, err := t.Themes.GetList(ctx, false)
	if err != nil {
		return false, err
	}
	installedThemes := extensionList(extensionConfig, "theme")
	installedModules := extensionList(extensionConfig, "module")
	list := slices.Clone(themeList)

	if installDependencies {
		list = uniqueStrings(list)
		var missing []string
		for _, theme := range list {
			if themeData.Get(theme) == nil {
				missing = append(missing, theme)
			}
		}
		if len(missing) > 0 {
			return false, &unknownExtensionError{"Unknown themes: " + strings.Join(missing, ", ") + "."}
		}
		list = slices.DeleteFunc(list, func(theme string) bool { return installedThemes.Has(theme) })
		if len(list) == 0 {
			return true, nil
		}
		moduleList, err := t.Modules.GetList(ctx, false)
		if err != nil {
			return false, err
		}
		for i := 0; i < len(list); i++ {
			theme := themeData.Get(list[i])
			moduleDeps, _ := theme.Value("module_dependencies").(*phparray.Array)
			if moduleDeps == nil {
				moduleDeps = phparray.New()
			}
			requires, _ := theme.Value("requires").(*phparray.Array)
			var themeDeps, unmet []string
			for _, k := range requires.Keys() {
				if !moduleDeps.Has(k) {
					themeDeps = append(themeDeps, phpString(k))
				}
			}
			for _, k := range moduleDeps.Keys() {
				if !installedModules.Has(k) {
					unmet = append(unmet, phpString(k))
				}
			}
			if theme.Info.Value(LifecycleIdentifier) == LifecycleDeprecated && t.Deprecated != nil {
				t.Deprecated(fmt.Sprintf("The theme '%s' is deprecated. See %s", list[i], phpString(theme.Info.Value("lifecycle_link"))))
			}
			if len(unmet) > 0 {
				return false, newInstallerError(ErrMissingDependency, fmt.Sprintf("Unable to install theme: '%s' due to unmet module dependencies: '%s'.", list[i], strings.Join(unmet, ", ")))
			}
			for _, k := range moduleDeps.Keys() {
				var dep Dependency
				switch d := moduleDeps.Value(k).(type) {
				case *Dependency:
					dep = *d
				case Dependency:
					dep = d
				}
				if msg := t.CheckDependencyMessage(moduleList, phpString(k), dep); msg != nil {
					sanitized := utility.DecodeEntities(utility.StripTags(msg.String()))
					return false, newInstallerError(ErrMissingDependency, "Unable to install theme: "+sanitized)
				}
			}
			for _, dependency := range themeDeps {
				if themeData.Get(dependency) == nil {
					return false, nil
				}
				if !slices.Contains(list, dependency) && !installedThemes.Has(dependency) {
					list = append(list, dependency)
				}
			}
		}
		// arsort() of the dependency weights.
		sort.SliceStable(list, func(a, b int) bool { return sortOf(themeData.Get(list[a])) > sortOf(themeData.Get(list[b])) })
	}

	var themesInstalled []string
	for _, key := range list {
		if extensionConfig.Get("theme."+key) != nil {
			continue
		}
		if len(key) > ExtensionNameMaxLength {
			return false, newInstallerError(ErrExtensionNameLength, fmt.Sprintf("Theme name %s is over the maximum allowed length of %d characters.", key, ExtensionNameMaxLength))
		}
		if extensionList(extensionConfig, "module").Has(key) {
			return false, newInstallerError(ErrExtensionNameReserved, fmt.Sprintf("Theme name %s is already in use by an installed module.", key))
		}
		if err := t.ConfigInstaller.CheckConfigurationToInstall(ctx, "theme", []string{key}); err != nil {
			return false, err
		}
		// The value is not used; the weight is ignored for themes currently.
		if err := extensionConfig.Set("theme."+key, int64(0)); err != nil {
			return false, err
		}
		if err := extensionConfig.Save(ctx); err != nil {
			return false, err
		}
		if err := t.ThemeHandler.Reset(ctx); err != nil {
			return false, err
		}
		if !installedThemes.Has(key) {
			if err := t.ConfigInstaller.InstallDefaultConfigMode(ctx, "theme", key, config.DefaultConfigModeAll); err != nil {
				return false, err
			}
		}
		themesInstalled = append(themesInstalled, key)
		t.logger().Info(key+" theme installed.", "channel", "default")
	}

	register := make([]string, 0, installedThemes.Len()+len(themesInstalled))
	for _, k := range installedThemes.Keys() {
		register = append(register, phpString(k))
	}
	register = append(register, themesInstalled...)
	if err := t.resetSystem(ctx, themeData, register); err != nil {
		return false, err
	}
	if t.Hooks != nil {
		if err := t.Hooks.InvokeAll(ctx, "themes_installed", themesInstalled); err != nil {
			return false, err
		}
	}
	return len(themesInstalled) > 0, nil
}

// resetSystem is resetSystem() with array_intersect_key($theme_data, array_flip($names)):
// the theme list's extensions among names, in the list's order.
func (t *ThemeInstaller) resetSystem(ctx context.Context, themeData *Extensions, names []string) error {
	if t.ResetSystem == nil {
		return nil
	}
	var themes []*Extension
	for _, e := range themeData.All() {
		if slices.Contains(names, e.Name()) {
			themes = append(themes, e)
		}
	}
	return t.ResetSystem(ctx, NewExtensions(themes))
}

// Uninstall is uninstall($theme_list): the default and the administration theme cannot be
// uninstalled, nor a base theme whose installed sub-themes stay.
func (t *ThemeInstaller) Uninstall(ctx context.Context, themeList []string) error {
	extensionConfig, err := t.Config.GetEditable(ctx, "core.extension")
	if err != nil {
		return err
	}
	themeConfig, err := t.Config.GetEditable(ctx, "system.theme")
	if err != nil {
		return err
	}
	list, err := t.ThemeHandler.ListInfo(ctx)
	if err != nil {
		return err
	}
	installedThemes := extensionList(extensionConfig, "theme")
	if err := t.Themes.Reset(ctx); err != nil {
		return err
	}
	themeData, err := t.Themes.GetList(ctx, false)
	if err != nil {
		return err
	}
	for _, key := range themeList {
		if extensionConfig.Get("theme."+key) == nil {
			return &unknownExtensionError{"Unknown theme: " + key + "."}
		}
		if d, ok := themeConfig.Get("default").(string); ok && d == key {
			return newInstallerError(ErrInvalidArgument, fmt.Sprintf("The current default theme %s cannot be uninstalled.", key))
		}
		if a, ok := themeConfig.Get("admin").(string); ok && a == key {
			return newInstallerError(ErrInvalidArgument, fmt.Sprintf("The current administration theme %s cannot be uninstalled.", key))
		}
		if theme := list.Get(key); theme != nil {
			if subs, ok := theme.Value("sub_themes").(*phparray.Array); ok {
				for _, k := range subs.Keys() {
					sub := phpString(k)
					if list.Get(sub) != nil && !slices.Contains(themeList, sub) {
						return newInstallerError(ErrInvalidArgument, fmt.Sprintf("The base theme %s cannot be uninstalled, because theme %s depends on it.", key, sub))
					}
				}
			}
		}
	}
	if t.DeleteCSSAggregates != nil {
		if err := t.DeleteCSSAggregates(ctx); err != nil {
			return err
		}
	}
	for _, key := range themeList {
		if err := extensionConfig.Clear("theme." + key); err != nil {
			return err
		}
		if t.ConfigManager != nil {
			if err := t.ConfigManager.Uninstall(ctx, "theme", key); err != nil {
				return err
			}
		}
	}
	if err := extensionConfig.Save(ctx); err != nil {
		return err
	}
	if err := t.ThemeHandler.Reset(ctx); err != nil {
		return err
	}
	var register []string
	for _, k := range installedThemes.Keys() {
		if !slices.Contains(themeList, phpString(k)) {
			register = append(register, phpString(k))
		}
	}
	if err := t.resetSystem(ctx, themeData, register); err != nil {
		return err
	}
	if t.Hooks != nil {
		return t.Hooks.InvokeAll(ctx, "themes_uninstalled", themeList)
	}
	return nil
}

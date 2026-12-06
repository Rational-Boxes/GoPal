package extension

import (
	"context"
	"io/fs"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
)

// MinimumPHP is \Drupal::MINIMUM_PHP, the default of info files' "php" key.
const MinimumPHP = "8.3.0"

// ConfigGetter reads a configuration object; *config.Factory is one.
type ConfigGetter interface {
	Get(ctx context.Context, name string) (*config.Config, error)
}

// ThemeModuleHandler is the part of ModuleHandlerInterface the theme list uses.
type ThemeModuleHandler interface {
	Alterer
	BuildModuleDependencies(modules *Extensions) *Extensions
}

// Theme is Drupal\Core\Extension\Theme: an Extension of type theme with its info.
type Theme struct{ *Extension }

// NewTheme is `new Theme($root, $pathname, $info, $filename)`.
func NewTheme(root fs.FS, pathname string, info *phparray.Array, filename string) Theme {
	e := NewExtension(root, "theme", pathname, filename)
	e.Info = info
	return Theme{e}
}

// AllRegions is listAllRegions(): region => label (the untranslated source string of its
// TranslatableMarkup until core/stringtranslation exists).
func (t Theme) AllRegions() *phparray.Array {
	out := phparray.New()
	if regions, ok := t.Info.Value("regions").(*phparray.Array); ok {
		for _, k := range regions.Keys() {
			out.Set(k, phpString(regions.Value(k)))
		}
	}
	return out
}

// VisibleRegions is listVisibleRegions(): the regions not listed in regions_hidden.
func (t Theme) VisibleRegions() *phparray.Array {
	hidden := map[string]bool{}
	if h, ok := t.Info.Value("regions_hidden").(*phparray.Array); ok {
		for _, v := range h.Values() {
			hidden[phpString(v)] = true
		}
	}
	out := phparray.New()
	all := t.AllRegions()
	for _, k := range all.Keys() {
		if !hidden[phpString(k)] {
			out.Set(k, all.Value(k))
		}
	}
	return out
}

// DefaultRegion is getDefaultRegion(): the first visible region, "" for none.
func (t Theme) DefaultRegion() string {
	keys := t.VisibleRegions().Keys()
	if len(keys) == 0 {
		return ""
	}
	return phpString(keys[0])
}

// themeDefaults is ThemeExtensionList::$defaults.
func themeDefaults() *phparray.Array {
	regions := phparray.New()
	for _, r := range [][2]string{
		{"sidebar_first", "Left sidebar"}, {"sidebar_second", "Right sidebar"}, {"content", "Content"},
		{"header", "Header"}, {"primary_menu", "Primary menu"}, {"secondary_menu", "Secondary menu"},
		{"footer", "Footer"}, {"highlighted", "Highlighted"}, {"help", "Help"},
		{"page_top", "Page top"}, {"page_bottom", "Page bottom"}, {"breadcrumb", "Breadcrumb"},
	} {
		regions.Set(r[0], r[1])
	}
	features := phparray.New()
	for _, f := range []string{"favicon", "logo", "node_user_picture", "comment_user_picture", "comment_user_verification"} {
		features.Append(f)
	}
	d := phparray.New()
	d.Set("engine", "twig")
	d.Set("regions", regions)
	d.Set("description", "")
	d.Set("features", features)
	d.Set("screenshot", "screenshot.png")
	d.Set("version", nil)
	d.Set("php", MinimumPHP)
	d.Set("libraries", phparray.New())
	d.Set("libraries_extend", phparray.New())
	d.Set("libraries_override", phparray.New())
	d.Set("dependencies", phparray.New())
	return d
}

// NewThemeEngineList is ThemeEngineExtensionList: the theme engines. Its installed
// engines are the ones listed.
func NewThemeEngineList(root fs.FS, kind string, c cache.Backend, parser InfoParserInterface, mh Alterer, st StateStore) *List {
	l := NewList(root, kind, c, parser, mh, st, "")
	d := phparray.New()
	d.Set("dependencies", phparray.New())
	d.Set("description", "")
	d.Set("package", "Other")
	d.Set("version", nil)
	d.Set("php", MinimumPHP)
	l.Defaults = d
	l.InstalledNames = func(context.Context) ([]string, error) {
		var names []string
		for _, e := range l.extensions.All() { // array_keys($this->extensions)
			names = append(names, e.Name())
		}
		return names, nil
	}
	return l
}

// ThemeList is Drupal\Core\Extension\ThemeExtensionList: the themes, with their engine,
// base and sub-themes, installed status and dependencies.
type ThemeList struct {
	*List
	config        ConfigGetter
	engines       *List
	moduleHandler ThemeModuleHandler

	// Deprecated receives E_USER_DEPRECATED messages (nil: dropped).
	Deprecated func(message string)

	installed *phparray.Array // nil until read from core.extension
}

// NewThemeList is ThemeExtensionList::__construct().
func NewThemeList(root fs.FS, kind string, c cache.Backend, parser InfoParserInterface, mh ThemeModuleHandler, st StateStore, cfg ConfigGetter, engines *List, installProfile string) *ThemeList {
	t := &ThemeList{List: NewList(root, kind, c, parser, mh, st, installProfile), config: cfg, engines: engines, moduleHandler: mh}
	t.Defaults = themeDefaults()
	t.InstalledNames = t.installedNames
	t.SubClassExtension = func(e *Extension) *Extension {
		return NewTheme(t.root, e.Pathname(), e.Info, e.ExtensionFilename()).Extension
	}
	t.AlterInfo = t.alterInfo
	t.AfterList = t.afterList
	return t
}

// installedThemeData is core.extension's theme (?: []).
func (t *ThemeList) installedThemeData(ctx context.Context) (*phparray.Array, error) {
	cfg, err := t.config.Get(ctx, "core.extension")
	if err != nil {
		return nil, err
	}
	if a, ok := cfg.Get("theme").(*phparray.Array); ok && a.Len() > 0 {
		return a, nil
	}
	return phparray.New(), nil
}

// installedNames is getInstalledExtensionNames().
func (t *ThemeList) installedNames(ctx context.Context) ([]string, error) {
	if t.installed == nil {
		a, err := t.installedThemeData(ctx)
		if err != nil {
			return nil, err
		}
		t.installed = a
	}
	names := make([]string, 0, t.installed.Len())
	for _, k := range t.installed.Keys() {
		names = append(names, phpString(k))
	}
	return names, nil
}

// Reset is reset().
func (t *ThemeList) Reset(ctx context.Context) error {
	err := t.List.Reset(ctx)
	t.installed = nil
	return err
}

// alterInfo is ThemeExtensionList::createExtensionInfo() after the parent's.
func (t *ThemeList) alterInfo(e *Extension, info *phparray.Array) (*phparray.Array, error) {
	if !info.Has("base theme") || info.Value("base theme") == nil {
		return nil, infoErrorf(`Missing required key ("base theme") in %s, see https://www.drupal.org/node/3066038`, e.Pathname())
	}
	if info.Value("base theme") == false {
		info.Delete("base theme")
	}
	if base := info.Value("base theme"); phparray.ToBool(base) {
		deps, ok := info.Value("dependencies").(*phparray.Array)
		if !ok {
			deps = phparray.New()
			info.Set("dependencies", deps)
		}
		deps.Append(base)
	}
	if s := info.Value("screenshot"); phparray.ToBool(s) {
		info.Set("screenshot", e.Path()+"/"+phpString(s))
	}
	return info, nil
}

// afterList is ThemeExtensionList::doList() after parent::doList().
func (t *ThemeList) afterList(ctx context.Context, themes *Extensions) (*Extensions, error) {
	engines, err := t.engines.GetList(ctx, false)
	if err != nil {
		return nil, err
	}
	if t.installed, err = t.installedThemeData(ctx); err != nil {
		return nil, err
	}
	var subThemes []string
	for _, theme := range themes.All() {
		if engine := engines.Get(phpString(theme.Info.Value("engine"))); engine != nil {
			theme.Set("owner", engine.ExtensionPathname())
			theme.Set("prefix", engine.Name())
		}
		if phparray.ToBool(theme.Info.Value("base theme")) {
			subThemes = append(subThemes, theme.Name())
		}
		status := int64(0)
		if t.installed.Value(theme.Name()) != nil {
			status = 1
		}
		theme.Set("status", status)
	}
	themes = t.moduleHandler.BuildModuleDependencies(themes)
	t.fillInSubThemeData(themes, subThemes)
	for _, theme := range themes.All() {
		if requires, ok := theme.Value("requires").(*phparray.Array); ok {
			moduleDeps := phparray.New() // array_diff_key($theme->requires, $themes)
			for _, k := range requires.Keys() {
				if themes.Get(phpString(k)) == nil {
					moduleDeps.Set(k, requires.Value(k))
				}
			}
			theme.Set("module_dependencies", moduleDeps)
		} else {
			theme.Set("requires", phparray.New())
			theme.Set("module_dependencies", phparray.New())
		}
	}
	return themes, nil
}

// fillInSubThemeData is fillInSubThemeData().
func (t *ThemeList) fillInSubThemeData(themes *Extensions, subThemes []string) {
	for _, name := range subThemes {
		sub := themes.Get(name)
		bases := t.DoGetBaseThemes(themes, name)
		sub.Set("base_themes", bases)
		keys := bases.Keys()
		if len(keys) == 0 || !phparray.ToBool(bases.Value(keys[0])) { // !current()
			continue
		}
		rootKey := phpString(keys[0])
		for _, k := range keys {
			base := themes.Get(phpString(k))
			if base == nil { // PHP: an Error (property on null); bases are all present here
				continue
			}
			subs, ok := base.Value("sub_themes").(*phparray.Array)
			if !ok {
				subs = phparray.New()
				base.Set("sub_themes", subs)
			}
			subs.Set(name, sub.Info.Value("name"))
		}
		if root := themes.Get(rootKey); root.Value("owner") != nil {
			sub.Info.Set("engine", root.Info.Value("engine"))
			sub.Set("owner", root.Value("owner"))
			sub.Set("prefix", root.Value("prefix"))
		}
	}
}

// GetBaseThemes is the deprecated getBaseThemes().
func (t *ThemeList) GetBaseThemes(themes *Extensions, theme string) *phparray.Array {
	if t.Deprecated != nil {
		t.Deprecated(`\Drupal\Core\Extension\ThemeExtensionList::getBaseThemes() is deprecated in drupal:10.3.0 and is removed from drupal:12.0.0. There is no direct replacement. See https://www.drupal.org/node/3413187`)
	}
	return t.DoGetBaseThemes(themes, theme)
}

// DoGetBaseThemes is doGetBaseThemes(): the theme's base themes, root first, name =>
// human name; a missing base, or a loop, gives name => nil.
func (t *ThemeList) DoGetBaseThemes(themes *Extensions, theme string) *phparray.Array {
	return doGetBaseThemes(themes, theme, map[string]bool{})
}

func doGetBaseThemes(themes *Extensions, theme string, used map[string]bool) *phparray.Array {
	this := themes.Get(theme)
	if this == nil || this.Info.Value("base theme") == nil {
		return phparray.New()
	}
	baseKey := phpString(this.Info.Value("base theme"))
	base := themes.Get(baseKey)
	if base == nil {
		return single(baseKey, nil)
	}
	current := single(baseKey, base.Info.Value("name"))
	if base.Info.Value("base theme") != nil {
		if bt, ok := base.Value("base_themes").(*phparray.Array); ok {
			return union(bt.Copy(), current)
		}
		if used[baseKey] {
			return single(baseKey, nil)
		}
		used[baseKey] = true
		return union(doGetBaseThemes(themes, baseKey, used), current)
	}
	return current
}

func single(k string, v any) *phparray.Array {
	a := phparray.New()
	a.Set(k, v)
	return a
}

// union is $a + $b.
func union(a, b *phparray.Array) *phparray.Array {
	for _, k := range b.Keys() {
		if !a.Has(k) {
			a.Set(k, b.Value(k))
		}
	}
	return a
}

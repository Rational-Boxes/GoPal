package extension

import (
	"context"
	"fmt"
	"io/fs"
	"sort"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// ModuleConfigSort is module_config_sort(): core.extension's module list (name => weight)
// sorted by weight, then name, the way Drupal writes it. Drupal sorts strings made of
// "[1 for weight >= 0, else 0][abs(weight) as 19 digits][name]", so a negative weight
// sorts before the non-negative ones but, among negative weights, by absolute value: -5
// before -10.
func ModuleConfigSort(data *phparray.Array) *phparray.Array {
	type entry struct {
		key  string
		name any
	}
	entries := make([]entry, 0, data.Len())
	for _, k := range data.Keys() {
		w := phparray.ToInt(data.Value(k))
		prefix := 0
		if w >= 0 {
			prefix = 1
		}
		abs := w
		if abs < 0 {
			abs = -abs
		}
		entries = append(entries, entry{key: fmt.Sprintf("%d%019d%s", prefix, abs, phpString(k)), name: k})
	}
	sort.SliceStable(entries, func(a, b int) bool { return entries[a].key < entries[b].key })
	out := phparray.New()
	for _, e := range entries {
		out.Set(e.name, data.Value(e.name))
	}
	return out
}

// ModuleExtensionHandler is the part of ModuleHandlerInterface ModuleExtensionList uses:
// alter() and getModuleList() (the installed modules). *ModuleHandler implements it.
type ModuleExtensionHandler interface {
	Alterer
	ModuleList() *Extensions
}

var _ ModuleExtensionHandler = (*ModuleHandler)(nil)

// ModuleList is Drupal\Core\Extension\ModuleExtensionList (extension.list.module): every
// available module with its info, weight and status from core.extension, its dependencies,
// and the install profile's handling.
type ModuleList struct {
	*List
	stringtranslation.StringTranslationTrait
	config        ConfigGetter
	profileList   *List
	moduleHandler ModuleExtensionHandler
}

// moduleDefaults is ModuleExtensionList::$defaults.
func moduleDefaults() *phparray.Array {
	d := phparray.New()
	d.Set("dependencies", phparray.New())
	d.Set("description", "")
	d.Set("package", "Other")
	d.Set("version", nil)
	d.Set("php", MinimumPHP)
	return d
}

// NewModuleList is ModuleExtensionList::__construct(): containerModules is the container's
// module list (name => info file path), which wins over discovery for those modules.
func NewModuleList(root fs.FS, kind string, c cache.Backend, parser InfoParserInterface, mh ModuleExtensionHandler, st StateStore, cfg ConfigGetter, profileList *List, installProfile string, containerModules map[string]string) *ModuleList {
	l := &ModuleList{List: NewList(root, kind, c, parser, mh, st, installProfile), config: cfg, profileList: profileList, moduleHandler: mh}
	l.Defaults = moduleDefaults()
	for name, pathname := range containerModules {
		l.SetPathname(name, pathname)
	}
	l.Discovery = l.extensionDiscovery
	l.DoScanExtensions = l.doScanExtensions
	l.AfterList = l.afterList
	l.InstalledNames = func(context.Context) ([]string, error) {
		var names []string
		if l.moduleHandler != nil {
			for _, e := range l.moduleHandler.ModuleList().All() {
				names = append(names, e.Name())
			}
		}
		return names, nil
	}
	return l
}

// installedModules is core.extension's module (?: []).
func (l *ModuleList) installedModules(ctx context.Context) (*phparray.Array, error) {
	if l.config == nil {
		return phparray.New(), nil
	}
	cfg, err := l.config.Get(ctx, "core.extension")
	if err != nil {
		return nil, err
	}
	if a, ok := cfg.Get("module").(*phparray.Array); ok && a.Len() > 0 {
		return a, nil
	}
	return phparray.New(), nil
}

// extensionDiscovery is getExtensionDiscovery(): with an active profile, the discovery is
// limited to the directories of the installed profiles.
func (l *ModuleList) extensionDiscovery() Scanner {
	d := NewExtensionDiscovery(l.root, true, nil, l.DiscoveryOptions)
	if profile, _ := l.activeProfile(context.Background()); profile != nil {
		if dirs, err := l.profileDirectories(context.Background(), d); err == nil {
			d.SetProfileDirectories(dirs)
		}
	}
	return d
}

// profileDirectories is getProfileDirectories(): the paths of the profiles core.extension
// installs (the active profile when it lists no modules), keyed by name.
func (l *ModuleList) profileDirectories(ctx context.Context, d *ExtensionDiscovery) ([]ProfileDirectory, error) {
	d.SetProfileDirectories([]ProfileDirectory{})
	all, err := d.Scan("profile")
	if err != nil {
		return nil, err
	}
	installed, err := l.installedModules(ctx)
	if err != nil {
		return nil, err
	}
	if installed.Len() == 0 {
		installed = phparray.Of(l.installProfile, int64(0))
	}
	var out []ProfileDirectory
	for _, p := range all {
		if installed.Has(p.Name()) {
			out = append(out, ProfileDirectory{Key: p.Name(), Path: p.Path()})
		}
	}
	return out, nil
}

// activeProfile is getActiveProfile(): the install profile's extension, nil without one.
func (l *ModuleList) activeProfile(ctx context.Context) (*Extension, error) {
	if l.installProfile == "" || l.profileList == nil {
		return nil, nil
	}
	profiles, err := l.profileList.GetList(ctx, false)
	if err != nil {
		return nil, err
	}
	return profiles.Get(l.installProfile), nil
}

// doScanExtensions is doScanExtensions(): the modules, and the active profile from the
// profile list in its place.
func (l *ModuleList) doScanExtensions(ctx context.Context) ([]*Extension, error) {
	exts, err := l.discovery().Scan(l.kind)
	if err != nil {
		return nil, err
	}
	profile, err := l.activeProfile(ctx)
	if err != nil {
		return nil, err
	}
	if profile != nil {
		replaced := false
		for i, e := range exts {
			if e.Name() == profile.Name() {
				exts[i], replaced = profile, true
			}
		}
		if !replaced {
			exts = append(exts, profile)
		}
	}
	return exts, nil
}

// afterList is ModuleExtensionList::doList() after parent::doList(): required modules'
// dependencies become required, each module gets weight, status and schema_version from
// core.extension, the dependencies are built, and the active profile comes last (weight
// 1000), hidden, with a distribution name.
func (l *ModuleList) afterList(ctx context.Context, exts *Extensions) (*Extensions, error) {
	for _, e := range exts.All() {
		l.ensureRequiredDependencies(e, exts)
	}
	installed, err := l.installedModules(ctx)
	if err != nil {
		return nil, err
	}
	for _, m := range exts.All() {
		weight := any(int64(0))
		if v := installed.Value(m.Name()); v != nil {
			weight = v
		}
		m.Set("weight", weight)
		status := int64(0)
		if installed.Has(m.Name()) {
			status = 1
		}
		m.Set("status", status)
		m.Set("schema_version", SchemaUninstalled)
	}
	exts = BuildModuleDependencies(exts)
	if l.installProfile != "" {
		if profile := exts.Get(l.installProfile); profile != nil {
			profile.Set("weight", int64(1000))
			if !profile.Info.Has("hidden") || profile.Info.Value("hidden") == nil {
				profile.Info.Set("hidden", true)
			}
			dist, ok := profile.Info.Value("distribution").(*phparray.Array)
			if !ok {
				dist = phparray.New()
				profile.Info.Set("distribution", dist)
			}
			if dist.Value("name") == nil {
				dist.Set("name", "Drupal")
			}
		}
	}
	return exts, nil
}

// ensureRequiredDependencies is ensureRequiredDependencies(): the dependencies of a
// required module are required too, with an explanation.
func (l *ModuleList) ensureRequiredDependencies(module *Extension, modules *Extensions) {
	if module.Info == nil || !phparray.ToBool(module.Info.Value("required")) {
		return
	}
	deps, _ := module.Info.Value("dependencies").(*phparray.Array)
	for _, d := range deps.Values() {
		name := ParseDependency(phpString(d)).Name
		dep := modules.Get(name)
		if dep == nil || dep.Info == nil || dep.Info.Value("required") != nil {
			continue
		}
		dep.Info.Set("required", true)
		dep.Info.Set("explanation", l.T("Dependency of required module @module", render.Args{"@module": module.Info.Value("name")}, nil))
		l.ensureRequiredDependencies(dep, modules)
	}
}

// SchemaUninstalled is UpdateHookRegistry::SCHEMA_UNINSTALLED.
const SchemaUninstalled = int64(-1)

// NewProfileList is ProfileExtensionList (extension.list.profile): the install profiles;
// the installed one is the site's install profile.
func NewProfileList(root fs.FS, kind string, c cache.Backend, parser InfoParserInterface, mh Alterer, st StateStore, installProfile string) *List {
	l := NewList(root, kind, c, parser, mh, st, installProfile)
	d := phparray.New()
	d.Set("dependencies", phparray.New())
	d.Set("install", phparray.New())
	d.Set("description", "")
	d.Set("package", "Other")
	d.Set("version", nil)
	d.Set("php", MinimumPHP)
	l.Defaults = d
	l.InstalledNames = func(context.Context) ([]string, error) { return []string{installProfile}, nil }
	return l
}

package theme

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// Registry is Drupal\Core\Theme\Registry for one theme: each theme hook's entry (an array with
// PHP's keys: variables or render element, template, path, base hook, type, theme path,
// initial preprocess, preprocess functions), and the preprocess functions those entries name.
type Registry struct {
	hooks *phparray.Array
	// invokes maps a preprocess function name (system_preprocess_block) to its implementation:
	// PREPROCESS_INVOKES.
	invokes map[string]PreprocessFunc
	// global lists the hook_preprocess() implementations: GLOBAL_PREPROCESS.
	global []string
}

// Has is has().
func (r *Registry) Has(hook string) bool { return r.hooks.Has(hook) }

// Get is get(): the hook's entry, or nil.
func (r *Registry) Get(hook string) *phparray.Array {
	info, _ := r.hooks.Value(hook).(*phparray.Array)
	return info
}

// Hooks is the whole registry (getRuntime()'s data), keyed by hook.
func (r *Registry) Hooks() *phparray.Array { return r.hooks }

// GlobalPreprocess is getGlobalPreprocess().
func (r *Registry) GlobalPreprocess() []string { return r.global }

// Invoke is the implementation of a preprocess function name, or nil.
func (r *Registry) Invoke(name string) PreprocessFunc { return r.invokes[name] }

// TemplateFinder is a theme engine's hook_theme(): drupal_find_theme_templates() for the Twig
// engine.
type TemplateFinder interface {
	FindTemplates(existing *phparray.Array, path string) (*phparray.Array, error)
}

// BuildRegistry is Registry::build(): modules' hook_theme() in module order, then the base
// themes', then the theme engine's template discovery and the theme's own, then the
// suggestion preprocess functions (postProcessExtension()).
func BuildRegistry(modules []*Extension, theme *ActiveTheme, engine TemplateFinder) (*Registry, error) {
	b := &registryBuilder{
		r:       &Registry{hooks: phparray.New(), invokes: map[string]PreprocessFunc{}},
		modules: modules,
		engine:  engine,
	}
	b.r.global = b.collectModulePreprocess("preprocess")
	for _, m := range modules {
		if m.Theme == nil {
			continue
		}
		if err := b.processExtension(m, "module", m.Name, m.Path); err != nil {
			return nil, err
		}
	}
	for i := len(theme.BaseThemes) - 1; i >= 0; i-- {
		base := theme.BaseThemes[i]
		if theme.Engine != "" {
			if err := b.processEngine(base.Name, base.Path, "base_theme_engine"); err != nil {
				return nil, err
			}
		}
		if err := b.processExtension(base, "base_theme", base.Name, base.Path); err != nil {
			return nil, err
		}
	}
	if theme.Engine != "" {
		if err := b.processEngine(theme.Name(), theme.Path(), "theme_engine"); err != nil {
			return nil, err
		}
	}
	if err := b.processExtension(theme.Extension, "theme", theme.Name(), theme.Path()); err != nil {
		return nil, err
	}
	b.postProcessExtension(theme)
	// moduleHandler->alter('theme_registry'), then themeManager->alterForTheme(): base themes
	// (furthest first), then the theme.
	alters := slices.Clone(modules)
	for i := len(theme.BaseThemes) - 1; i >= 0; i-- {
		alters = append(alters, theme.BaseThemes[i])
	}
	for _, ext := range append(alters, theme.Extension) {
		if ext.RegistryAlter != nil {
			if err := ext.RegistryAlter(b.r.hooks); err != nil {
				return nil, fmt.Errorf("theme: %s hook_theme_registry_alter(): %w", ext.Name, err)
			}
		}
	}
	for _, hook := range b.r.hooks.Keys() {
		info := b.entry(hook)
		if pf, ok := info.Value("preprocess functions").(*phparray.Array); ok && pf.Len() == 0 {
			info.Delete("preprocess functions")
		}
	}
	return b.r, nil
}

type registryBuilder struct {
	r       *Registry
	modules []*Extension
	engine  TemplateFinder
	themes  []*Extension
}

func (b *registryBuilder) entry(hook any) *phparray.Array {
	info, _ := b.r.hooks.Value(hook).(*phparray.Array)
	return info
}

// collectModulePreprocess is collectModulePreprocess(): MODULE_HOOK for every module
// implementing hook (preprocess or preprocess_HOOK).
func (b *registryBuilder) collectModulePreprocess(hook string) []string {
	var out []string
	for _, m := range b.modules {
		if fn, ok := m.Preprocess[hook]; ok {
			name := m.Name + "_" + hook
			b.r.invokes[name] = fn
			out = append(out, name)
		}
	}
	return out
}

// processEngine is processExtension() for a theme engine: its hook_theme() is the template
// discovery in the theme's directory.
func (b *registryBuilder) processEngine(theme, path, typ string) error {
	if b.engine == nil {
		return nil
	}
	return b.process(&Extension{Name: "twig"}, typ, theme, path, func(existing *phparray.Array) (*phparray.Array, error) {
		return b.engine.FindTemplates(existing, path)
	})
}

func (b *registryBuilder) processExtension(ext *Extension, typ, theme, path string) error {
	if typ == "theme" || typ == "base_theme" {
		b.themes = append(b.themes, ext)
	}
	return b.process(ext, typ, theme, path, func(existing *phparray.Array) (*phparray.Array, error) {
		if ext.Theme == nil {
			return nil, nil
		}
		return ext.Theme(existing, typ, theme, path)
	})
}

var hookDefaults = []string{"variables", "render element", "pattern", "base hook"}

// process is processExtension().
func (b *registryBuilder) process(ext *Extension, typ, theme, path string, invoke func(*phparray.Array) (*phparray.Array, error)) error {
	cache := b.r.hooks
	result, err := invoke(cache.Copy())
	if err != nil {
		return fmt.Errorf("theme: %s hook_theme(): %w", ext.Name, err)
	}
	if result != nil && result.Len() > 0 {
		for hook, v := range result.All() {
			info, ok := v.(*phparray.Array)
			if !ok {
				return fmt.Errorf("theme: %s hook_theme(): %v is not an array", ext.Name, hook)
			}
			info = info.Copy()
			result.Set(hook, info)
			entry := info.Copy()
			info.Set("type", typ)
			info.Set("theme path", path)
			if phparray.ToBool(info.Value("base hook")) {
				info.Set("incomplete preprocess functions", true)
			}
			existing := b.entry(hook)
			if !entry.Has("template") {
				t := strings.ReplaceAll(fmt.Sprint(hook), "_", "-")
				entry.Set("template", t)
				info.Set("template", t)
			}
			if info.Has("template") && !entry.Has("path") {
				info.Set("path", path+"/templates")
			}
			if existing != nil {
				for _, k := range hookDefaults {
					if v, ok := existing.Get(k); ok && !info.Has(k) {
						info.Set(k, v)
					}
				}
			}
			var preprocess []string
			if pf, ok := entry.Value("preprocess functions").(*phparray.Array); ok {
				preprocess = stringsOf(pf)
			} else {
				switch typ {
				case "module":
					// template_preprocess_HOOK() functions are deprecated; Gopal has none.
					preprocess = append(preprocess, b.collectModulePreprocess("preprocess_"+fmt.Sprint(hook))...)
				case "theme_engine", "base_theme_engine":
					// ENGINE_engine_preprocess functions are deprecated; Gopal has none.
				default:
					preprocess = append(preprocess, b.themePreprocess(ext, fmt.Sprint(hook))...)
				}
			}
			if phparray.ToBool(entry.Value("override preprocess functions")) {
				info.Delete("override preprocess functions")
			} else if existing != nil {
				if pf, ok := existing.Value("preprocess functions").(*phparray.Array); ok {
					preprocess = append(stringsOf(pf), preprocess...)
				}
			}
			info.Set("preprocess functions", listOf(preprocess))
		}
		b.r.hooks = utility.MergeDeep(cache, result)
		cache = b.r.hooks
	}
	if typ == "theme" || typ == "base_theme" {
		for hook, v := range cache.All() {
			if result != nil && phparray.ToBool(result.Value(hook)) {
				continue
			}
			info := v.(*phparray.Array)
			if !info.Has("preprocess functions") {
				info.Set("preprocess functions", phparray.New())
			}
			pf := info.Value("preprocess functions").(*phparray.Array)
			if fn, ok := ext.Preprocess["preprocess"]; ok {
				name := ext.Name + "_preprocess"
				b.r.invokes[name] = fn
				pf.Append(name)
			}
			if fn, ok := ext.Preprocess["preprocess_"+fmt.Sprint(hook)]; ok {
				name := ext.Name + "_preprocess_" + fmt.Sprint(hook)
				b.r.invokes[name] = fn
				pf.Append(name)
				info.Set("theme path", path)
			}
		}
	}
	return nil
}

// themePreprocess is the theme branch of processExtension(): THEME_preprocess and
// THEME_preprocess_HOOK, where implemented.
func (b *registryBuilder) themePreprocess(ext *Extension, hook string) []string {
	var out []string
	if fn, ok := ext.Preprocess["preprocess"]; ok {
		name := ext.Name + "_preprocess"
		b.r.invokes[name] = fn
		out = append(out, name)
	}
	if fn, ok := ext.Preprocess["preprocess_"+hook]; ok {
		name := ext.Name + "_preprocess_" + hook
		b.r.invokes[name] = fn
		out = append(out, name)
	}
	return out
}

// postProcessExtension is postProcessExtension(): preprocess functions for suggestions
// (PREFIX_preprocess_HOOK__SUGGESTION), then the completion of suggestion entries.
func (b *registryBuilder) postProcessExtension(theme *ActiveTheme) {
	type candidate struct {
		name, hook string
		fn         PreprocessFunc
	}
	var exts []*Extension
	exts = append(exts, b.modules...)
	for i := len(theme.BaseThemes) - 1; i >= 0; i-- {
		exts = append(exts, theme.BaseThemes[i])
	}
	exts = append(exts, theme.Extension)
	levels := map[int][]candidate{}
	for _, ext := range exts {
		// PHP walks the extension's functions in definition order; Go's map has none, so the
		// suggestion functions are taken in name order.
		keys := make([]string, 0, len(ext.Preprocess))
		for k := range ext.Preprocess {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			suggestion, ok := strings.CutPrefix(k, "preprocess_")
			if !ok {
				continue
			}
			pos := strings.Index(suggestion, "__")
			if pos <= 0 {
				continue
			}
			if !b.r.hooks.Has(suggestion[:pos]) {
				continue
			}
			level := strings.Count(suggestion, "__")
			levels[level] = append(levels[level], candidate{ext.Name + "_" + k, suggestion, ext.Preprocess[k]})
		}
	}
	var order []int
	for l := range levels {
		order = append(order, l)
	}
	sort.Ints(order)
	for _, l := range order {
		for _, c := range levels[l] {
			if info := b.entry(c.hook); info != nil {
				if pf, ok := info.Value("preprocess functions").(*phparray.Array); ok && !slices.Contains(stringsOf(pf), c.name) {
					pf.Append(c.name)
					b.r.invokes[c.name] = c.fn
				}
			} else if strings.Index(c.hook, "__") > 0 {
				b.completeSuggestion(c.hook)
				info := b.entry(c.hook)
				if info == nil {
					info = phparray.New()
					b.r.hooks.Set(c.hook, info)
				}
				pf, ok := info.Value("preprocess functions").(*phparray.Array)
				if !ok {
					pf = phparray.New()
					info.Set("preprocess functions", pf)
				}
				pf.Append(c.name)
				b.r.invokes[c.name] = c.fn
			}
		}
	}
	for _, hook := range b.r.hooks.Keys() {
		info := b.entry(hook)
		if info.Has("incomplete preprocess functions") {
			b.completeSuggestion(fmt.Sprint(hook))
			info = b.entry(hook)
			info.Delete("incomplete preprocess functions")
		}
		if pf, ok := info.Value("preprocess functions").(*phparray.Array); ok {
			if pf.Len() == 0 {
				info.Delete("preprocess functions")
			} else {
				info.Set("preprocess functions", arrayUnique(pf))
			}
		}
	}
}

// completeSuggestion is completeSuggestion().
func (b *registryBuilder) completeSuggestion(hook string) {
	previous := hook
	var incompletePrevious *phparray.Array
	for {
		prev := b.entry(previous)
		if !(prev == nil || prev.Has("incomplete preprocess functions")) {
			break
		}
		pos := strings.LastIndex(previous, "__")
		if pos <= 0 {
			break
		}
		if prev != nil && incompletePrevious == nil && prev.Has("incomplete preprocess functions") {
			incompletePrevious = prev.Copy()
			incompletePrevious.Delete("incomplete preprocess functions")
		}
		previous = previous[:pos]
		b.mergePreprocessFunctions(hook, previous, incompletePrevious)
	}
	if info := b.entry(hook); info != nil && info.Has("base hook") {
		b.mergePreprocessFunctions(hook, fmt.Sprint(info.Value("base hook")), info)
	}
}

// mergePreprocessFunctions is mergePreprocessFunctions(): destination's entry becomes parent
// with source's entry as defaults, and source's preprocess functions first.
func (b *registryBuilder) mergePreprocessFunctions(destination, source string, parent *phparray.Array) {
	src := b.entry(source)
	if src == nil {
		return
	}
	dst := b.entry(destination)
	if src.Has("incomplete preprocess functions") && dst != nil && dst.Has("incomplete preprocess functions") {
		return
	}
	merged := phparray.New()
	if parent != nil {
		merged = parent.Copy()
	}
	for k, v := range src.All() {
		if !merged.Has(k) {
			if a, ok := v.(*phparray.Array); ok {
				v = a.Copy()
			}
			merged.Set(k, v)
		}
	}
	if parent != nil {
		if ppf, ok := parent.Value("preprocess functions").(*phparray.Array); ok {
			var srcPF []string
			if spf, ok := src.Value("preprocess functions").(*phparray.Array); ok {
				srcPF = stringsOf(spf)
			}
			out := slices.Clone(srcPF)
			for _, f := range stringsOf(ppf) {
				if !slices.Contains(srcPF, f) {
					out = append(out, f)
				}
			}
			merged.Set("preprocess functions", listOf(out))
		}
	}
	if !src.Has("base hook") {
		merged.Set("base hook", source)
	}
	b.r.hooks.Set(destination, merged)
}

// arrayUnique is array_unique() of a list of strings: first occurrences, keys kept.
func arrayUnique(a *phparray.Array) *phparray.Array {
	out := phparray.New()
	seen := map[string]bool{}
	for k, v := range a.All() {
		s := fmt.Sprint(v)
		if !seen[s] {
			seen[s] = true
			out.Set(k, v)
		}
	}
	return out
}

func stringsOf(a *phparray.Array) []string {
	out := make([]string, 0, a.Len())
	for _, v := range a.Values() {
		out = append(out, fmt.Sprint(v))
	}
	return out
}

func listOf(s []string) *phparray.Array {
	out := phparray.New()
	for _, v := range s {
		out.Append(v)
	}
	return out
}

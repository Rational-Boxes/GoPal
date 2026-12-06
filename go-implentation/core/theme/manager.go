package theme

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
)

// Engine renders a template file (a path from the Drupal root, without the extension).
type Engine interface {
	RenderTemplate(ctx context.Context, templateFile string, variables *phparray.Array) (crender.Markup, error)
}

// BubbleableRenderer is the renderer's render(), which the manager uses to bubble the
// #attached and #cache that preprocess functions add.
type BubbleableRenderer interface {
	Render(ctx context.Context, elements *phparray.Array) (crender.Markup, error)
}

// Manager is Drupal\Core\Theme\ThemeManager for one active theme.
type Manager struct {
	Theme    *ActiveTheme
	Registry *Registry
	Engine   Engine
	// Modules are the installed modules, in module order: their theme suggestions hooks run.
	Modules []*Extension
	// Callables resolves "initial preprocess" names (Drupal\Core\Theme\ThemePreprocess:
	// preprocessHtml) to their implementations.
	Callables map[string]PreprocessFunc
	// Renderer bubbles preprocess functions' #attached and #cache; it may be nil until it is
	// set, since the renderer itself uses the manager.
	Renderer BubbleableRenderer
	// Logger receives "Theme hook %hook not found." warnings; nil means slog.Default().
	Logger *slog.Logger
}

// ActiveTheme is getActiveTheme(), for the Twig extension.
func (m *Manager) ActiveTheme(ctx context.Context) coretemplate.ActiveTheme { return m.Theme }

// RenderHook is ThemeManagerInterface::render(): the markup of hook (a theme hook name, or a
// list of candidate names as a *phparray.Array or []string) with variables, and false when no
// candidate is implemented. variables is a render element when it has #theme or
// #theme_wrappers.
func (m *Manager) RenderHook(ctx context.Context, hookArg any, variables *phparray.Array) (crender.Markup, bool, error) {
	reg := m.Registry
	var hook string
	candidates := false
	switch h := hookArg.(type) {
	case string:
		hook = h
	case []string:
		candidates = true
		for _, c := range h {
			hook = c
			if reg.Has(c) {
				break
			}
		}
	case *phparray.Array:
		candidates = true
		for _, c := range h.Values() {
			hook = fmt.Sprint(c)
			if reg.Has(hook) {
				break
			}
		}
	default:
		return nil, false, fmt.Errorf("theme: invalid theme hook %T", hookArg)
	}
	originalHook := hook
	if !reg.Has(hook) {
		for {
			pos := strings.LastIndex(hook, "__")
			if pos <= 0 {
				break
			}
			hook = hook[:pos]
			if reg.Has(hook) {
				break
			}
		}
		if !reg.Has(hook) {
			if !candidates {
				m.logger().Warn(fmt.Sprintf("Theme hook %s not found.", hook), "channel", "theme")
			}
			return nil, false, nil
		}
	}
	info := reg.Get(hook)
	if variables == nil {
		variables = phparray.New()
	}
	if variables.Has("#theme") || variables.Has("#theme_wrappers") {
		element := variables
		variables = phparray.New()
		if vars, ok := info.Value("variables").(*phparray.Array); ok {
			for _, name := range vars.Keys() {
				if v, ok := element.Get(fmt.Sprintf("#%v", name)); ok {
					variables.Set(name, v)
				}
			}
		} else {
			el := element.Copy()
			el.Set("#render_children", true)
			variables.Set(fmt.Sprint(info.Value("render element")), el)
		}
	} else {
		variables = variables.Copy()
	}
	if vars, ok := info.Value("variables").(*phparray.Array); ok && vars.Len() > 0 {
		addDefaults(variables, vars)
	} else if re, ok := info.Value("render element").(string); ok && re != "" {
		if !variables.Has(re) {
			variables.Set(re, phparray.New())
		}
	}
	if !variables.Has("theme_hook_original") {
		variables.Set("theme_hook_original", originalHook)
	}
	baseHook, _ := info.Value("base hook").(string)
	suggestions, err := m.buildThemeHookSuggestions(ctx, hook, baseHook, variables)
	if err != nil {
		return nil, false, err
	}
	for i := len(suggestions) - 1; i >= 0; i-- {
		if reg.Has(suggestions[i]) {
			info = reg.Get(suggestions[i])
			break
		}
	}
	var themeHookSuggestion string
	if base, ok := info.Value("base hook").(string); ok {
		if bi := reg.Get(base); bi != nil && bi.Has("preprocess functions") {
			themeHookSuggestion = hook
		}
	}
	defaults, err := m.DefaultTemplateVariables(ctx)
	if err != nil {
		return nil, false, err
	}
	addDefaults(variables, defaults)
	if key, ok := info.Value("render element").(string); ok {
		if el, ok := variables.Value(key).(*phparray.Array); ok {
			if attrs, ok := el.Get("#attributes"); ok && attrs != nil {
				merged, err := coretemplate.MergeCollections(variables.Value("attributes"), attrs)
				if err != nil {
					return nil, false, err
				}
				variables.Set("attributes", merged)
			}
		}
	}
	if name, ok := info.Value("initial preprocess").(string); ok && name != "" {
		fn, found := m.Callables[name]
		if !found {
			m.logger().Warn(fmt.Sprintf("Preprocess callback is not valid: %s.", name), "channel", "theme")
		} else if err := fn(ctx, variables, hook, info); err != nil {
			return nil, false, err
		}
	}
	invoke := func(name string) error {
		if fn := reg.Invoke(name); fn != nil {
			return fn(ctx, variables, hook, info)
		}
		return nil
	}
	globalCalled := false
	if pf, ok := info.Value("preprocess functions").(*phparray.Array); ok {
		for _, f := range pf.Values() {
			name := fmt.Sprint(f)
			if !globalCalled && !strings.HasPrefix(name, "template_") {
				globalCalled = true
				for _, g := range reg.GlobalPreprocess() {
					if err := invoke(g); err != nil {
						return nil, false, err
					}
				}
			}
			if err := invoke(name); err != nil {
				return nil, false, err
			}
		}
	}
	if !globalCalled {
		for _, g := range reg.GlobalPreprocess() {
			if err := invoke(g); err != nil {
				return nil, false, err
			}
		}
	}
	bubbleable := phparray.New()
	for _, key := range []string{"#attached", "#cache"} {
		if v, ok := variables.Get(key); ok && v != nil {
			bubbleable.Set(key, copyValue(v))
		}
	}
	if c, ok := bubbleable.Value("#cache").(*phparray.Array); ok {
		c.Delete("keys")
	}
	if bubbleable.Len() > 0 && m.Renderer != nil {
		if _, err := m.Renderer.Render(ctx, bubbleable); err != nil {
			return nil, false, err
		}
	}
	for _, key := range []string{"attributes", "title_attributes", "content_attributes"} {
		v, ok := variables.Get(key)
		if !ok || v == nil {
			continue
		}
		if _, isAttr := v.(*coretemplate.Attribute); isAttr {
			continue
		}
		a, _ := v.(*phparray.Array)
		if phparray.ToBool(v) && a != nil {
			variables.Set(key, coretemplate.NewAttribute(a))
		} else {
			variables.Set(key, coretemplate.NewAttribute(nil))
		}
	}
	templateFile := fmt.Sprint(info.Value("template"))
	if p, ok := info.Get("path"); ok && p != nil {
		templateFile = fmt.Sprint(p) + "/" + templateFile
	}
	variables.Set("theme_hook_suggestions", listOf(suggestions))
	variables.Set("theme_hook_suggestions__DEPRECATED", phparray.New())
	if themeHookSuggestion != "" {
		variables.Set("theme_hook_suggestion", themeHookSuggestion)
	}
	out, err := m.Engine.RenderTemplate(ctx, templateFile, variables)
	if err != nil {
		return nil, false, err
	}
	return out, true, nil
}

// buildThemeHookSuggestions is buildThemeHookSuggestions(): hook_theme_suggestions_HOOK() of
// every module, the hook itself for a suggestion entry, then the modules' and the theme's
// theme_suggestions alters.
func (m *Manager) buildThemeHookSuggestions(ctx context.Context, hook, infoBaseHook string, variables *phparray.Array) ([]string, error) {
	base := infoBaseHook
	if base == "" {
		base = hook
	}
	var suggestions []string
	for _, mod := range m.Modules {
		if fn, ok := mod.Suggestions[base]; ok {
			s, err := fn(ctx, variables)
			if err != nil {
				return nil, err
			}
			suggestions = append(suggestions, s...)
		}
	}
	if infoBaseHook != "" {
		suggestions = append(suggestions, hook)
	}
	alter := func(exts []*Extension) error {
		// ModuleHandler::alter() with several types runs, per extension, the general alter then
		// the specific one.
		for _, ext := range exts {
			for _, key := range []string{"", base} {
				if fn, ok := ext.SuggestionsAlter[key]; ok {
					if err := fn(ctx, &suggestions, variables, base); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	if err := alter(m.Modules); err != nil {
		return nil, err
	}
	themes := slices.Clone(m.Theme.BaseThemes)
	slices.Reverse(themes)
	if err := alter(append(themes, m.Theme.Extension)); err != nil {
		return nil, err
	}
	return suggestions, nil
}

// DefaultTemplateVariables is getDefaultTemplateVariables(), altered by
// hook_template_preprocess_default_variables_alter(). PHP computes it once per request; Gopal
// computes it for each render, as the manager outlives a request.
func (m *Manager) DefaultTemplateVariables(ctx context.Context) (*phparray.Array, error) {
	vars := phparray.Of(
		"attributes", phparray.New(),
		"title_attributes", phparray.New(),
		"content_attributes", phparray.New(),
		"title_prefix", phparray.New(),
		"title_suffix", phparray.New(),
		"db_is_active", true,
		"is_admin", false,
		"logged_in", false,
	)
	for _, mod := range m.Modules {
		if mod.DefaultVariablesAlter != nil {
			if err := mod.DefaultVariablesAlter(ctx, vars); err != nil {
				return nil, err
			}
		}
	}
	vars.Set("directory", m.Theme.Path())
	return vars, nil
}

func (m *Manager) logger() *slog.Logger {
	if m.Logger != nil {
		return m.Logger
	}
	return slog.Default()
}

// addDefaults is $a += $defaults.
func addDefaults(a, defaults *phparray.Array) {
	for k, v := range defaults.All() {
		if !a.Has(k) {
			a.Set(k, copyValue(v))
		}
	}
}

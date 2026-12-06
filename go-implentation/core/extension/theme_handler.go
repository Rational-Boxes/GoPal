package extension

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// ThemeLister is the part of ThemeExtensionList the theme handler uses; *ThemeList
// implements it.
type ThemeLister interface {
	Reset(ctx context.Context) error
	GetList(ctx context.Context, skipCache bool) (*Extensions, error)
	Name(ctx context.Context, name string) (any, error)
	DoGetBaseThemes(themes *Extensions, theme string) *phparray.Array
}

var _ ThemeLister = (*ThemeList)(nil)

// ThemeHandler is Drupal\Core\Extension\ThemeHandler: the installed themes. A theme is an
// Extension of type "theme" (PHP's instanceof Theme); addTheme()'s libraries, engine and
// base_theme are its dynamic properties. Not safe for concurrent use.
type ThemeHandler struct {
	root   fs.FS
	config ConfigGetter
	themes ThemeLister

	// Deprecated receives E_USER_DEPRECATED messages.
	Deprecated func(message string)

	list *Extensions // nil until listed
}

// NewThemeHandler is ThemeHandler::__construct().
func NewThemeHandler(root fs.FS, cfg ConfigGetter, themes ThemeLister) *ThemeHandler {
	return &ThemeHandler{root: root, config: cfg, themes: themes}
}

func (h *ThemeHandler) configValue(ctx context.Context, name, key string) (any, error) {
	c, err := h.config.Get(ctx, name)
	if err != nil {
		return nil, err
	}
	return c.Get(key), nil
}

// Default is getDefault(): system.theme's default.
func (h *ThemeHandler) Default(ctx context.Context) (any, error) {
	return h.configValue(ctx, "system.theme", "default")
}

// ListInfo is listInfo(): the installed themes found by the theme list, in core.extension
// order.
func (h *ThemeHandler) ListInfo(ctx context.Context) (*Extensions, error) {
	if h.list != nil {
		return h.list, nil
	}
	h.list = NewExtensions(nil)
	v, err := h.configValue(ctx, "core.extension", "theme")
	if err != nil {
		h.list = nil
		return nil, err
	}
	installed, _ := v.(*phparray.Array)
	if installed.Len() > 0 {
		list, err := h.themes.GetList(ctx, false)
		if err != nil {
			h.list = nil
			return nil, err
		}
		for _, k := range installed.Keys() {
			if t := list.Get(phpString(k)); t != nil && t.Type() == "theme" {
				h.AddTheme(t)
			}
		}
	}
	return h.list, nil
}

// AddTheme is addTheme().
func (h *ThemeHandler) AddTheme(t *Extension) {
	if h.list == nil {
		h.list = NewExtensions(nil)
	}
	if t.Info != nil {
		if libs := t.Info.Value("libraries"); phparray.ToBool(libs) {
			own, _ := t.Value("libraries").(*phparray.Array)
			if own == nil {
				own = phparray.New()
			}
			if a, ok := libs.(*phparray.Array); ok {
				for _, k := range a.Keys() {
					own.Set(k, a.Value(k))
				}
			}
			t.Set("libraries", own)
		}
		if v, ok := t.Info.Get("engine"); ok && v != nil {
			t.Set("engine", v)
		}
		if v, ok := t.Info.Get("base theme"); ok && v != nil {
			t.Set("base_theme", v)
		}
	}
	h.list.put(t)
}

// RefreshInfo is refreshInfo().
func (h *ThemeHandler) RefreshInfo(ctx context.Context) error {
	v, err := h.configValue(ctx, "core.extension", "theme")
	if err != nil {
		return err
	}
	if !phparray.ToBool(v) && (h.list == nil || h.list.Len() == 0) {
		return nil
	}
	return h.Reset(ctx)
}

// Reset is reset().
func (h *ThemeHandler) Reset(ctx context.Context) error {
	if err := h.themes.Reset(ctx); err != nil {
		return err
	}
	h.list = nil
	return nil
}

// RebuildThemeData is the deprecated rebuildThemeData().
func (h *ThemeHandler) RebuildThemeData(ctx context.Context) (*Extensions, error) {
	if h.Deprecated != nil {
		h.Deprecated(`\Drupal\Core\Extension\ThemeHandlerInterface::rebuildThemeData() is deprecated in drupal:10.3.0 and is removed from drupal:12.0.0. Use \Drupal::service('extension.list.theme')->reset()->getList() instead. See https://www.drupal.org/node/3413196`)
	}
	if err := h.themes.Reset(ctx); err != nil {
		return nil, err
	}
	return h.themes.GetList(ctx, false)
}

// BaseThemes is the deprecated getBaseThemes().
func (h *ThemeHandler) BaseThemes(themes *Extensions, theme string) *phparray.Array {
	if h.Deprecated != nil {
		h.Deprecated(`\Drupal\Core\Extension\ThemeHandlerInterface::getBaseThemes() is deprecated in drupal:10.3.0 and is removed from drupal:12.0.0. There is no direct replacement. See https://www.drupal.org/node/3413187`)
	}
	return h.themes.DoGetBaseThemes(themes, theme)
}

// Name is getName().
func (h *ThemeHandler) Name(ctx context.Context, theme string) (any, error) {
	return h.themes.Name(ctx, theme)
}

// ThemeDirectories is getThemeDirectories(): theme => directory relative to the root (PHP
// prefixes the root's absolute path).
func (h *ThemeHandler) ThemeDirectories(ctx context.Context) (*phparray.Array, error) {
	themes, err := h.ListInfo(ctx)
	if err != nil {
		return nil, err
	}
	out := phparray.New()
	for _, t := range themes.All() {
		out.Set(t.Name(), t.Path())
	}
	return out, nil
}

// ThemeExists is themeExists().
func (h *ThemeHandler) ThemeExists(ctx context.Context, theme string) (bool, error) {
	themes, err := h.ListInfo(ctx)
	if err != nil {
		return false, err
	}
	return themes.Get(theme) != nil, nil
}

// Theme is getTheme(): ErrUnknownExtension when the theme is not installed.
func (h *ThemeHandler) Theme(ctx context.Context, name string) (*Extension, error) {
	themes, err := h.ListInfo(ctx)
	if err != nil {
		return nil, err
	}
	if t := themes.Get(name); t != nil {
		return t, nil
	}
	return nil, &unknownExtensionError{fmt.Sprintf("The theme %s does not exist.", name)}
}

// HasUI is hasUi(): an installed theme that is not hidden, or is the default or admin theme.
func (h *ThemeHandler) HasUI(ctx context.Context, name string) (bool, error) {
	themes, err := h.ListInfo(ctx)
	if err != nil {
		return false, err
	}
	t := themes.Get(name)
	if t == nil {
		return false, nil
	}
	if t.Info != nil && phparray.ToBool(t.Info.Value("hidden")) {
		def, err := h.configValue(ctx, "system.theme", "default")
		if err != nil {
			return false, err
		}
		admin, _ := h.configValue(ctx, "system.theme", "admin")
		return phparray.LooseEqual(name, def) || phparray.LooseEqual(name, admin), nil
	}
	return true, nil
}

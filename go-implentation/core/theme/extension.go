// Package theme is Drupal\Core\Theme: the theme registry, the theme manager and the Twig theme
// engine. Modules and themes take part through Extension values, which hold what PHP code
// provides as hook implementations (hook_theme, hook_preprocess_HOOK, theme suggestions).
package theme

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// PreprocessFunc is a preprocess callback: an initial preprocess, hook_preprocess() or
// hook_preprocess_HOOK(). variables is changed in place ($variables is by reference in PHP);
// info is the hook's registry entry.
type PreprocessFunc func(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error

// SuggestionsFunc is hook_theme_suggestions_HOOK(): template suggestions for variables.
type SuggestionsFunc func(ctx context.Context, variables *phparray.Array) ([]string, error)

// SuggestionsAlterFunc is hook_theme_suggestions_alter() and hook_theme_suggestions_HOOK_alter().
type SuggestionsAlterFunc func(ctx context.Context, suggestions *[]string, variables *phparray.Array, hook string) error

// ThemeFunc is hook_theme(): hook definitions, keyed by hook name, in order. existing is the
// registry built so far; typ is "module", "theme_engine", "theme", ...; path is the
// extension's directory relative to the Drupal root.
type ThemeFunc func(existing *phparray.Array, typ, theme, path string) (*phparray.Array, error)

// Extension is what one module or theme contributes to the theme system: its hook
// implementations, keyed by hook name as PHP names them.
type Extension struct {
	// Name is the machine name (system, claro); Path the directory relative to the Drupal root.
	Name string
	Path string
	// Theme is hook_theme(), or nil.
	Theme ThemeFunc
	// Preprocess holds hook_preprocess (key "preprocess") and hook_preprocess_HOOK (key
	// "preprocess_HOOK", HOOK possibly a suggestion such as form_element__password).
	Preprocess map[string]PreprocessFunc
	// Suggestions holds hook_theme_suggestions_HOOK(), keyed by HOOK.
	Suggestions map[string]SuggestionsFunc
	// SuggestionsAlter holds hook_theme_suggestions_alter (key "") and
	// hook_theme_suggestions_HOOK_alter (key HOOK).
	SuggestionsAlter map[string]SuggestionsAlterFunc
	// RegistryAlter is hook_theme_registry_alter(), or nil.
	RegistryAlter func(registry *phparray.Array) error
	// DefaultVariablesAlter is hook_template_preprocess_default_variables_alter(), or nil. It runs
	// for every render, since the values (such as logged_in) depend on the request.
	DefaultVariablesAlter func(ctx context.Context, variables *phparray.Array) error
}

// ActiveTheme is Drupal\Core\Theme\ActiveTheme: the theme being rendered with.
type ActiveTheme struct {
	// Name and Path (relative to the Drupal root) of the theme.
	Extension *Extension
	// Engine is the theme engine, "twig".
	Engine string
	// BaseThemes are the base themes, nearest first (getBaseThemeExtensions()).
	BaseThemes []*Extension
	// Regions are the theme's regions, in order (machine name to label).
	Regions *phparray.Array
	// Libraries are the libraries the theme attaches to every page (info.yml libraries).
	Libraries []string
}

// Name is getName().
func (t *ActiveTheme) Name() string { return t.Extension.Name }

// Path is getPath().
func (t *ActiveTheme) Path() string { return t.Extension.Path }

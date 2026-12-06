// Package system is Drupal's system module (core/modules/system).
package system

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/breadcrumb"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/block"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Path is the module's directory relative to the Drupal root.
const Path = "core/modules/system"

// ThemeExtension is the module's part in the theme system: hook_theme() and the hooks of
// SystemThemeHooks. Not ported yet: theme_suggestions_maintenance_page and
// theme_suggestions_field.
func ThemeExtension() *theme.Extension {
	return &theme.Extension{
		Name: "system",
		Path: Path,
		Theme: func(existing *phparray.Array, typ, th, path string) (*phparray.Array, error) {
			return hookTheme(), nil
		},
		Preprocess: map[string]theme.PreprocessFunc{
			"preprocess_block": preprocessBlock,
		},
		Suggestions: map[string]theme.SuggestionsFunc{
			"html":   suggestionsHTML,
			"page":   suggestionsPage,
			"region": suggestionsRegion,
		},
	}
}

func pathArgs(ctx context.Context) (args []string, front bool) {
	path := "/"
	if r := sdk.FromContext(ctx); r != nil {
		path, front = r.CurrentPath, r.FrontPage
	}
	return strings.Split(strings.Trim(path, "/"), "/"), front
}

// suggestionsHTML is SystemThemeHooks::themeSuggestionsHtml().
func suggestionsHTML(ctx context.Context, variables *phparray.Array) ([]string, error) {
	args, front := pathArgs(ctx)
	return theme.GetSuggestions(args, "html", "__", front), nil
}

// suggestionsPage is SystemThemeHooks::themeSuggestionsPage().
func suggestionsPage(ctx context.Context, variables *phparray.Array) ([]string, error) {
	args, front := pathArgs(ctx)
	suggestions := theme.GetSuggestions(args, "page", "__", front)
	if r := sdk.FromContext(ctx); r != nil {
		if e, ok := r.Error.(sdk.HTTPError); ok {
			switch code := e.StatusCode(); code {
			case 401, 403, 404:
				suggestions = append(suggestions, "page__4xx", "page__"+phparray.ScalarString(int64(code)))
			}
		}
	}
	return suggestions, nil
}

// suggestionsRegion is SystemThemeHooks::themeSuggestionsRegion().
func suggestionsRegion(ctx context.Context, variables *phparray.Array) ([]string, error) {
	elements, _ := variables.Value("elements").(*phparray.Array)
	if elements != nil && phparray.ToBool(elements.Value("#region")) {
		return []string{"region__" + phparray.ScalarString(elements.Value("#region"))}, nil
	}
	return nil, nil
}

// preprocessBlock is SystemThemeHooks::preprocessBlock().
func preprocessBlock(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	if variables.Value("base_plugin_id") != "system_branding_block" {
		return nil
	}
	content, _ := variables.Value("content").(*phparray.Array)
	part := func(name string) *phparray.Array {
		if content == nil {
			return phparray.New()
		}
		p, _ := content.Value(name).(*phparray.Array)
		if p == nil {
			return phparray.New()
		}
		return p
	}
	variables.Set("site_logo", "")
	if logo := part("site_logo"); phparray.ToBool(logo.Value("#access")) && phparray.ToBool(logo.Value("#uri")) {
		variables.Set("site_logo", logo.Value("#uri"))
	}
	variables.Set("site_name", "")
	if name := part("site_name"); phparray.ToBool(name.Value("#access")) && phparray.ToBool(name.Value("#markup")) {
		variables.Set("site_name", name.Value("#markup"))
	}
	variables.Set("site_slogan", "")
	if slogan := part("site_slogan"); phparray.ToBool(slogan.Value("#access")) && phparray.ToBool(slogan.Value("#markup")) {
		variables.Set("site_slogan", phparray.Of("#markup", slogan.Value("#markup")))
	}
	return nil
}

// BlockPlugins are the system module's block plugins: system_main_block,
// system_messages_block and system_breadcrumb_block.
func BlockPlugins(breadcrumbs *breadcrumb.PathBasedBuilder) map[string]*block.Plugin {
	return map[string]*block.Plugin{
		"system_main_block": {
			Provider:    "system",
			MainContent: true,
			Build: func(ctx context.Context, b *block.Block, page *block.Page) (*phparray.Array, error) {
				if page == nil || page.MainContent == nil {
					return phparray.New(), nil
				}
				return page.MainContent, nil
			},
		},
		"system_messages_block": {
			Provider: "system",
			Messages: true,
			Build: func(ctx context.Context, b *block.Block, page *block.Page) (*phparray.Array, error) {
				return phparray.Of("#type", "status_messages", "#include_fallback", true), nil
			},
		},
		"system_breadcrumb_block": {
			Provider:          "system",
			CreatePlaceholder: true,
			Build: func(ctx context.Context, b *block.Block, page *block.Page) (*phparray.Array, error) {
				return breadcrumbs.Build(ctx)
			},
		},
	}
}

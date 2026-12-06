// Package block is Drupal's block module (core/modules/block).
package block

import (
	"context"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
)

// Path is the module's directory relative to the Drupal root.
const Path = "core/modules/block"

// ThemeExtension is the module's part in the theme system: hook_theme() and
// BlockThemeHooks.
func ThemeExtension() *theme.Extension {
	return &theme.Extension{
		Name: "block",
		Path: Path,
		Theme: func(existing *phparray.Array, typ, th, path string) (*phparray.Array, error) {
			return hookTheme(), nil
		},
		Suggestions: map[string]theme.SuggestionsFunc{"block": suggestionsBlock},
	}
}

// Callables are the module's initial preprocess callbacks by their PHP names.
func Callables() map[string]theme.PreprocessFunc {
	return map[string]theme.PreprocessFunc{
		`Drupal\block\Hook\BlockHooks:preprocessBlock`: preprocessBlock,
	}
}

func arrayOf(v any) *phparray.Array {
	if a, ok := v.(*phparray.Array); ok {
		return a
	}
	return phparray.New()
}

// suggestionsBlock is BlockThemeHooks::themeSuggestionsBlock().
func suggestionsBlock(ctx context.Context, variables *phparray.Array) ([]string, error) {
	elements := arrayOf(variables.Value("elements"))
	provider := phparray.ScalarString(arrayOf(elements.Value("#configuration")).Value("provider"))
	suggestions := []string{"block__" + provider}
	suggestion := "block"
	for _, part := range strings.Split(phparray.ScalarString(elements.Value("#plugin_id")), ":") {
		// while ($part = array_shift($parts)) stops at a falsy part ('' or '0').
		if part == "" || part == "0" {
			break
		}
		suggestion += "__" + strings.ReplaceAll(part, "-", "_")
		suggestions = append(suggestions, suggestion)
	}
	if id := elements.Value("#id"); phparray.ToBool(id) {
		suggestions = append(suggestions, "block__"+phparray.ScalarString(id))
	}
	return suggestions, nil
}

// preprocessBlock is BlockHooks::preprocessBlock().
func preprocessBlock(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	elements := arrayOf(variables.Value("elements"))
	configuration := elements.Value("#configuration")
	variables.Set("configuration", configuration)
	variables.Set("plugin_id", elements.Value("#plugin_id"))
	variables.Set("base_plugin_id", elements.Value("#base_plugin_id"))
	variables.Set("derivative_plugin_id", elements.Value("#derivative_plugin_id"))
	inPreview := elements.Value("#in_preview")
	if inPreview == nil {
		inPreview = false
	}
	variables.Set("in_preview", inPreview)
	config := arrayOf(configuration)
	labelDisplay := phparray.ToBool(config.Value("label_display"))
	var label any = ""
	if labelDisplay {
		label = config.Value("label")
	}
	variables.Set("content", elements.Value("content"))
	if content, ok := elements.Value("content").(*phparray.Array); ok && content.Value("#title") != nil && labelDisplay {
		label = content.Value("#title")
	}
	variables.Set("label", label)
	ids := render.HTMLIDs(ctx)
	if id := elements.Value("#id"); phparray.ToBool(id) {
		theme.SetAttribute(variables, "attributes", "id", ids.UniqueID("block-"+phparray.ScalarString(id)))
	}
	if _, hasRole := theme.AttributeValue(variables, "attributes", "role"); phparray.ToBool(label) && hasRole {
		titleID := ids.UniqueID(stringOf(label))
		theme.SetAttribute(variables, "title_attributes", "id", titleID)
		theme.SetAttribute(variables, "attributes", "aria-describedby", titleID)
	}
	return nil
}

func stringOf(v any) string {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	return phparray.ScalarString(v)
}

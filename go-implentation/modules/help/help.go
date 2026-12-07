// Package help is Drupal's help module (core/modules/help). Ported so far: the help_block
// plugin with hook_help(), and its preprocess_block; the help pages and help topics are not
// ported.
package help

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/block"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// HookHelp is a hook_help() implementation: the help of the route (a string of HTML or a
// render array), or nil.
type HookHelp func(ctx context.Context, routeName string, match *routing.Match) (any, error)

// Hook is hook_help() for sdk.Implement: modules register their HookHelp with
// sdk.Implement(r, help.Hook, fn), and the host passes the implementations to BlockPlugins.
var Hook = sdk.DefineHook[HookHelp]("help")

// Implementation is a module's hook_help(), in module order.
type Implementation struct {
	Module string
	Help   HookHelp
}

// BlockPlugins are the module's block plugins: help_block (HelpBlock), showing the help of
// the given hook_help() implementations.
func BlockPlugins(hooks ...Implementation) map[string]*block.Plugin {
	return map[string]*block.Plugin{
		"help_block": {
			Provider: "help",
			Build: func(ctx context.Context, b *block.Block, page *block.Page) (*phparray.Array, error) {
				return build(ctx, hooks)
			},
		},
	}
}

// build is HelpBlock::build().
func build(ctx context.Context, hooks []Implementation) (*phparray.Array, error) {
	// Do not show on a 403 or 404 page.
	if req := sdk.FromContext(ctx); req != nil && req.Error != nil {
		return phparray.New(), nil
	}
	out := phparray.New()
	match := routing.CurrentMatch(ctx)
	if match == nil {
		return out, nil
	}
	for _, hook := range hooks {
		help, err := hook.Help(ctx, match.RouteName(), match)
		if err != nil {
			return nil, err
		}
		// Don't add empty strings; convert strings to #markup render arrays so that they
		// will be XSS admin filtered.
		switch h := help.(type) {
		case nil:
		case *phparray.Array:
			if h.Len() > 0 {
				out.Append(h)
			}
		default:
			if phparray.ToBool(h) {
				out.Append(phparray.Of("#markup", h))
			}
		}
	}
	return out, nil
}

// Path is the module's directory relative to the Drupal root.
const Path = "core/modules/help"

// ThemeExtension is the module's part in the theme system: HelpThemeHooks::preprocessBlock().
// hook_theme() (help_section, help_topic) is not ported: the help pages are not.
func ThemeExtension() *theme.Extension {
	return &theme.Extension{
		Name: "help",
		Path: Path,
		Preprocess: map[string]theme.PreprocessFunc{
			"preprocess_block": preprocessBlock,
		},
	}
}

// preprocessBlock is HelpThemeHooks::preprocessBlock().
func preprocessBlock(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	if variables.Value("plugin_id") == "help_block" {
		theme.SetAttribute(variables, "attributes", "role", "complementary")
	}
	return nil
}

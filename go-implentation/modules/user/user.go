// Package user is Drupal's user module (core/modules/user).
package user

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// Path is the module's directory relative to the Drupal root.
const Path = "core/modules/user"

// ThemeExtension is the module's part in the theme system: hook_theme(),
// UserThemeHooks::preprocessBlock() and
// UserHooks::templatePreprocessDefaultVariablesAlter().
func ThemeExtension() *theme.Extension {
	return &theme.Extension{
		Name: "user",
		Path: Path,
		Theme: func(existing *phparray.Array, typ, th, path string) (*phparray.Array, error) {
			return hookTheme(), nil
		},
		Preprocess: map[string]theme.PreprocessFunc{
			"preprocess_block": preprocessBlock,
		},
		DefaultVariablesAlter: defaultVariablesAlter,
	}
}

// preprocessBlock is UserThemeHooks::preprocessBlock().
func preprocessBlock(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	config, _ := variables.Value("configuration").(*phparray.Array)
	elements, _ := variables.Value("elements").(*phparray.Array)
	if config == nil || elements == nil || config.Value("provider") != "user" {
		return nil
	}
	if elements.Value("#plugin_id") == "user_login_block" {
		theme.SetAttribute(variables, "attributes", "role", "form")
	}
	return nil
}

// defaultVariablesAlter is UserHooks::templatePreprocessDefaultVariablesAlter(): user,
// is_admin and logged_in from the current user.
func defaultVariablesAlter(ctx context.Context, variables *phparray.Array) error {
	r := sdk.FromContext(ctx)
	if r == nil || r.User == nil {
		return nil
	}
	variables.Set("user", r.User)
	variables.Set("is_admin", r.User.HasPermission("access administration pages"))
	variables.Set("logged_in", r.User.IsAuthenticated())
	return nil
}

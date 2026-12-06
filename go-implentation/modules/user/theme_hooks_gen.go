// Code generated from Drupal 11.4.14 by dumping user's hook_theme(); DO NOT EDIT.
// The source is core/modules/user (the Hook classes and, for system, ThemeCommonElements).

package user

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// hookTheme is user's hook_theme() result.
func hookTheme() *phparray.Array {
	return phparray.Of(
		"user", phparray.Of(
			"render element", "elements",
			"initial preprocess", "Drupal\\user\\Hook\\UserThemeHooks:preprocessUser",
		),
		"username", phparray.Of(
			"variables", phparray.Of(
				"account", nil,
				"attributes", phparray.New(),
				"link_options", phparray.New(),
			),
			"initial preprocess", "Drupal\\user\\Hook\\UserThemeHooks:preprocessUsername",
		),
	)
}

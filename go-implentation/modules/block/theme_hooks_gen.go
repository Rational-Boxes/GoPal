// Code generated from Drupal 11.4.14 by dumping block's hook_theme(); DO NOT EDIT.
// The source is core/modules/block (the Hook classes and, for system, ThemeCommonElements).

package block

import "github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"

// hookTheme is block's hook_theme() result.
func hookTheme() *phparray.Array {
	return phparray.Of(
		"block", phparray.Of(
			"render element", "elements",
			"initial preprocess", "Drupal\\block\\Hook\\BlockHooks:preprocessBlock",
		),
	)
}

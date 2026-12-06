// Package help is Drupal's help module (core/modules/help). Ported so far: the help_block
// plugin, which shows no help yet (hook_help and help topics are not ported).
package help

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/block"
)

// BlockPlugins are the module's block plugins: help_block (HelpBlock).
func BlockPlugins() map[string]*block.Plugin {
	return map[string]*block.Plugin{
		"help_block": {
			Provider: "help",
			Build: func(ctx context.Context, b *block.Block, page *block.Page) (*phparray.Array, error) {
				// HelpBlock::build() with no hook_help output for the route.
				return phparray.New(), nil
			},
		},
	}
}

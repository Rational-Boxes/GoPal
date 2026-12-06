// Package menu is Drupal\Core\Menu: menu links, local tasks and actions.
package menu

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/theme"
)

// Callables are MenuPreprocess's initial preprocess callbacks by their PHP names. Ported so
// far: menu_local_task.
func Callables() map[string]theme.PreprocessFunc {
	return map[string]theme.PreprocessFunc{
		`Drupal\Core\Menu\MenuPreprocess:preprocessMenuLocalTask`: PreprocessMenuLocalTask,
	}
}

// PreprocessMenuLocalTask is MenuPreprocess::preprocessMenuLocalTask(): the task's link as a
// link element. element['#link'] holds title, url and localized_options.
func PreprocessMenuLocalTask(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	element, _ := variables.Value("element").(*phparray.Array)
	if element == nil {
		element = phparray.New()
	}
	link, _ := element.Value("#link").(*phparray.Array)
	if link == nil {
		link = phparray.New()
	} else {
		link = link.Copy()
	}
	options, _ := link.Value("localized_options").(*phparray.Array)
	if options == nil {
		options = phparray.New()
	} else {
		options = options.Copy()
	}
	if phparray.ToBool(element.Value("#active")) {
		variables.Set("is_active", true)
	}
	options.Set("set_active_class", true)
	variables.Set("link", phparray.Of(
		"#type", "link",
		"#title", link.Value("title"),
		"#url", link.Value("url"),
		"#options", options,
	))
	return nil
}

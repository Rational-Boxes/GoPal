package block

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/menu"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// CorePlugins are the block plugins core provides: page_title_block (PageTitleBlock),
// local_tasks_block (LocalTasksBlock) and local_actions_block (LocalActionsBlock).
func CorePlugins(tasks *menu.LocalTaskManager) map[string]*Plugin {
	return map[string]*Plugin{
		"page_title_block": {
			Provider: "core",
			Title:    true,
			Build: func(ctx context.Context, b *Block, page *Page) (*phparray.Array, error) {
				var title any
				if page != nil {
					title = page.Title
				}
				return phparray.Of("#type", "page_title", "#title", title), nil
			},
		},
		"local_tasks_block": {
			Provider:          "core",
			CreatePlaceholder: true,
			DefaultConfiguration: func() *phparray.Array {
				return phparray.Of("label_display", false, "primary", true, "secondary", true)
			},
			Build: func(ctx context.Context, b *Block, page *Page) (*phparray.Array, error) {
				conf := (&Plugin{Provider: "core"}).Configuration(b)
				match := routing.CurrentMatch(ctx)
				tabs := phparray.Of("#theme", "menu_local_tasks")
				for i, key := range []string{"primary", "secondary"} {
					if v, ok := conf.Get(key); ok && !phparray.ToBool(v) {
						continue
					}
					links, err := tasks.LocalTasks(ctx, match, i)
					if err != nil {
						return nil, err
					}
					visible, err := render.VisibleChildren(links)
					if err != nil {
						return nil, err
					}
					if len(visible) > 1 {
						tabs.Set("#"+key, links)
					} else {
						tabs.Set("#"+key, phparray.New())
					}
				}
				build := phparray.Of("#cache", phparray.Of("contexts", phparray.List("route")))
				if !phparray.ToBool(tabs.Value("#primary")) && !phparray.ToBool(tabs.Value("#secondary")) {
					return build, nil
				}
				for k, v := range tabs.All() {
					build.Set(k, v)
				}
				return build, nil
			},
		},
		// LocalActionManager is not ported; no page Gopal serves has local actions yet.
		"local_actions_block": {
			Provider:          "core",
			CreatePlaceholder: true,
			Build: func(ctx context.Context, b *Block, page *Page) (*phparray.Array, error) {
				return phparray.Of("#cache", phparray.Of("contexts", phparray.List("route"))), nil
			},
		},
	}
}

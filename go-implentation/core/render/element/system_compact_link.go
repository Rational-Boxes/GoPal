package element

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
)

// systemCompactLinkInfo is SystemCompactLink::getInfo().
func systemCompactLinkInfo() *phparray.Array {
	return phparray.Of(
		"#pre_render", callables("SystemCompactLink", "preRenderCompactLink", "preRenderLink"),
		"#theme_wrappers", phparray.Of(
			"container", phparray.Of("#attributes", phparray.Of("class", phparray.List("compact-link"))),
		),
	)
}

// CompactLink is what SystemCompactLink needs from the request: system_admin_compact_mode()
// and the redirect.destination service.
type CompactLink struct {
	Links *routing.LinkGenerator
	// CompactMode is system_admin_compact_mode().
	CompactMode func(ctx context.Context) bool
	// Destination is \Drupal::destination()->getAsArray().
	Destination func(ctx context.Context) (*phparray.Array, error)
}

// Callbacks are SystemCompactLink's pre-render callbacks (preRenderLink is Link's).
func (c *CompactLink) Callbacks() map[string]any {
	return map[string]any{
		ns + "SystemCompactLink::preRenderCompactLink": render.PreRenderFunc(c.preRenderCompactLink),
		ns + "SystemCompactLink::preRenderLink": render.PreRenderFunc(func(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
			return preRenderLink(ctx, c.Links, element)
		}),
	}
}

// preRenderCompactLink is SystemCompactLink::preRenderCompactLink(): the link to switch the
// compact mode of the administration pages.
func (c *CompactLink) preRenderCompactLink(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	if !element.Has("#options") {
		element.Set("#options", phparray.New())
	}
	query := phparray.New()
	if c.Destination != nil {
		var err error
		if query, err = c.Destination(ctx); err != nil {
			return nil, err
		}
	}
	t := func(s string) *stringtranslation.TranslatableMarkup {
		return stringtranslation.NewTranslatableMarkup(s, nil, nil, nil)
	}
	if c.CompactMode != nil && c.CompactMode(ctx) {
		element.Set("#title", t("Show descriptions"))
		element.Set("#url", routing.FromRoute("system.admin_compact_page", phparray.Of("mode", "off"), nil))
		element.Set("#options", phparray.Of(
			"attributes", phparray.Of("title", t("Expand layout to include descriptions.")),
			"query", query,
		))
	} else {
		element.Set("#title", t("Hide descriptions"))
		element.Set("#url", routing.FromRoute("system.admin_compact_page", phparray.Of("mode", "on"), nil))
		element.Set("#options", phparray.Of(
			"attributes", phparray.Of("title", t("Compress layout by hiding descriptions.")),
			"query", query,
		))
	}
	u := element.Value("#url").(*routing.URL)
	u.SetOptions(utility.MergeDeep(u.Options(), element.Value("#options").(*phparray.Array)))
	link, err := c.Links.Generate(ctx, element.Value("#title"), u)
	if err != nil {
		return nil, err
	}
	element.Set("#markup", link)
	return element, nil
}

package element

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/messenger"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
)

// pageTypes are the element types of pages: html, page, page_title, status_messages, link.
func pageTypes() map[string]render.ElementType {
	return map[string]render.ElementType{
		"html": {Class: ns + "Html", Info: func() *phparray.Array { return phparray.Of("#theme", "html") }},
		"page": {Class: ns + "Page", Info: func() *phparray.Array {
			return phparray.Of(
				"#theme", "page",
				"#title", "",
				"#theme_wrappers", phparray.Of("off_canvas_page_wrapper", phparray.Of("#weight", int64(-1000))),
			)
		}},
		"page_title": {Class: ns + "PageTitle", Info: func() *phparray.Array {
			return phparray.Of("#theme", "page_title", "#title", nil)
		}},
		"status_messages": {Class: ns + "StatusMessages", Info: func() *phparray.Array {
			return phparray.Of(
				"#display", nil,
				"#pre_render", callables("StatusMessages", "generatePlaceholder"),
				"#include_fallback", false,
			)
		}},
		"link": {Class: ns + "Link", Info: func() *phparray.Array {
			return phparray.Of("#pre_render", callables("Link", "preRenderLink"))
		}},
	}
}

// PageCallbacks are the callbacks of the page element types, which need the link generator.
func PageCallbacks(links *routing.LinkGenerator) map[string]any {
	return map[string]any{
		ns + "Link::preRenderLink": render.PreRenderFunc(func(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
			return preRenderLink(ctx, links, element)
		}),
		ns + "StatusMessages::generatePlaceholder": render.PreRenderFunc(generateMessagesPlaceholder),
		ns + "StatusMessages::renderMessages":      render.LazyBuilderFunc(renderMessages),
	}
}

// preRenderLink is Link::preRenderLink() (#states and #ajax are not ported).
func preRenderLink(ctx context.Context, links *routing.LinkGenerator, element *phparray.Array) (*phparray.Array, error) {
	if phparray.ToBool(element.Value("#states")) {
		return nil, errNotPorted("#states")
	}
	options := ensure(element, "#options")
	if attrs, ok := element.Value("#attributes").(*phparray.Array); ok {
		optAttrs := ensure(options, "attributes")
		classes := phparray.New()
		for _, src := range []any{optAttrs.Value("class"), attrs.Value("class")} {
			switch c := src.(type) {
			case *phparray.Array:
				for _, v := range c.Values() {
					classes.Append(v)
				}
			case nil:
			default:
				classes.Append(c)
			}
		}
		optAttrs.Set("class", classes)
		for k, v := range attrs.All() {
			if !optAttrs.Has(k) {
				optAttrs.Set(k, v)
			}
		}
	}
	if attrs, ok := options.Value("attributes").(*phparray.Array); ok && isset(attrs, "id") {
		element.Set("#id", attrs.Value("id"))
	} else if isset(element, "#id") {
		ensure(options, "attributes").Set("id", element.Value("#id"))
	}
	if element.Has("#ajax") {
		return nil, errNotPorted("#ajax")
	}
	u, ok := element.Value("#url").(*routing.URL)
	if !ok {
		return element, nil
	}
	merged := utility.MergeDeep(u.Options(), options)
	link, err := links.Generate(ctx, element.Value("#title"), u.Clone().SetOptions(merged))
	if err != nil {
		return nil, err
	}
	element.Set("#markup", link)
	link.ApplyTo(element)
	return element, nil
}

// generateMessagesPlaceholder is StatusMessages::generatePlaceholder(). The renderer renders
// #create_placeholder elements in place, so no placeholder tag is made; since the main content
// is built before the page renders, the messages it adds are there.
func generateMessagesPlaceholder(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	build := phparray.Of(
		"#lazy_builder", phparray.List(ns+"StatusMessages::renderMessages", phparray.List(element.Value("#display"))),
		"#create_placeholder", true,
	)
	if phparray.ToBool(element.Value("#include_fallback")) {
		return phparray.Of(
			"fallback", phparray.Of("#markup", `<div data-drupal-messages-fallback class="hidden"></div>`),
			"messages", build,
		), nil
	}
	return build, nil
}

// renderMessages is StatusMessages::renderMessages() (all types; #display is not ported).
func renderMessages(ctx context.Context, args []any) (*phparray.Array, error) {
	order, byType := messenger.Messenger{}.DeleteAll(ctx)
	if len(order) == 0 {
		return phparray.New(), nil
	}
	list := phparray.New()
	for _, typ := range order {
		items := phparray.New()
		for _, m := range byType[typ] {
			items.Append(m)
		}
		list.Set(typ, items)
	}
	return phparray.Of(
		"#theme", "status_messages",
		"#message_list", list,
		"#status_headings", phparray.Of(
			"status", crender.NewFormattableMarkup("Status message", nil),
			"error", crender.NewFormattableMarkup("Error message", nil),
			"warning", crender.NewFormattableMarkup("Warning message", nil),
		),
	), nil
}

package element

import (
	"context"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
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
		"system_compact_link": {Class: ns + "SystemCompactLink", Info: systemCompactLinkInfo},
		"html_tag": {Class: ns + "HtmlTag", Info: func() *phparray.Array {
			return phparray.Of("#pre_render", callables("HtmlTag", "preRenderHtmlTag"), "#attributes", phparray.New(), "#value", nil)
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
		ns + "HtmlTag::preRenderHtmlTag":           render.PreRenderFunc(preRenderHTMLTag),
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
	if v, ok := element.Get("#ajax"); ok && v != nil { // isset(): preprocessLinks() sets #ajax to NULL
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

// generateMessagesPlaceholder is StatusMessages::generatePlaceholder().
func generateMessagesPlaceholder(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	build, err := render.CreatePlaceholder(phparray.Of(
		"#lazy_builder", phparray.List(ns+"StatusMessages::renderMessages", phparray.List(element.Value("#display"))),
		"#create_placeholder", true,
	))
	if err != nil {
		return nil, err
	}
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

// voidElements are HtmlTag::$voidElements.
var voidElements = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true,
	"keygen": true, "link": true, "meta": true, "param": true, "source": true, "track": true, "wbr": true,
	"rect": true, "circle": true, "polygon": true, "ellipse": true, "stop": true, "use": true, "path": true,
}

// preRenderHTMLTag is HtmlTag::preRenderHtmlTag().
func preRenderHTMLTag(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	attributes := ""
	if attrs, ok := element.Value("#attributes").(*phparray.Array); ok {
		attributes = coretemplate.NewAttribute(attrs).String()
	}
	tag := phparray.ScalarString(element.Value("#tag"))
	escaped := utility.Escape(tag)
	open := "<" + escaped + attributes
	closing := "</" + escaped + ">\n"
	if voidElements[tag] {
		open += " />"
		closing = "\n"
	} else {
		open += ">"
		switch v := element.Value("#value").(type) {
		case nil:
			element.Set("#markup", "")
		case crender.Markup:
			element.Set("#markup", v)
		default:
			element.Set("#markup", render.CreateMarkup(utility.XssFilterAdmin(phparray.ScalarString(v), nil)))
		}
	}
	prefix, suffix := open, closing
	if isset(element, "#prefix") {
		prefix = phparray.ScalarString(stringValue(element.Value("#prefix"))) + open
	}
	if isset(element, "#suffix") {
		suffix = closing + phparray.ScalarString(stringValue(element.Value("#suffix")))
	}
	if phparray.ToBool(element.Value("#noscript")) {
		prefix = "<noscript>" + prefix
		suffix += "</noscript>"
	}
	element.Set("#prefix", render.CreateMarkup(prefix))
	element.Set("#suffix", render.CreateMarkup(suffix))
	return element, nil
}

func stringValue(v any) any {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	return v
}

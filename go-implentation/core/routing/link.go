package routing

import (
	"context"
	"sort"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// Renderer renders link text given as a render array.
type Renderer interface {
	Render(ctx context.Context, elements *phparray.Array) (crender.Markup, error)
}

// LinkGenerator is Drupal\Core\Utility\LinkGenerator. hook_link_alter is not invoked.
type LinkGenerator struct {
	URLs     *Generator
	Renderer Renderer
}

// Generate is generate(): the <a> element for text and url.
func (l *LinkGenerator) Generate(ctx context.Context, text any, u *URL) (*render.GeneratedLink, error) {
	u = u.Clone()
	if build, ok := text.(*phparray.Array); ok {
		m, err := l.Renderer.Render(ctx, build)
		if err != nil {
			return nil, err
		}
		text = m
	}
	options := u.Options()
	for _, d := range []struct {
		k string
		v any
	}{{"attributes", phparray.New()}, {"query", phparray.New()}, {"language", nil}, {"set_active_class", false}, {"absolute", false}} {
		if !options.Has(d.k) {
			options.Set(d.k, d.v)
		}
	}
	attrs, _ := options.Value("attributes").(*phparray.Array)
	if attrs == nil {
		attrs = phparray.New()
	}
	if phparray.ToBool(options.Value("set_active_class")) && !u.IsExternal() {
		if query, ok := options.Value("query").(*phparray.Array); ok && query.Len() > 0 {
			keys := query.Keys()
			sort.Slice(keys, func(i, j int) bool { return phparray.ScalarString(keys[i]) < phparray.ScalarString(keys[j]) })
			sorted := phparray.New()
			for _, k := range keys {
				sorted.Set(k, query.Value(k))
			}
			encoded, err := serialization.JSONEncode(sorted)
			if err != nil {
				return nil, err
			}
			attrs.Set("data-drupal-link-query", encoded)
		}
		if u.IsRouted() && !attrs.Has("data-drupal-link-system-path") {
			systemPath, err := l.URLs.InternalPath(ctx, u.RouteName(), u.RouteParameters())
			if err != nil {
				return nil, err
			}
			if u.RouteName() == "<front>" {
				systemPath = "<front>"
			}
			if systemPath != "" {
				attrs.Set("data-drupal-link-system-path", systemPath)
			}
		}
	}
	if title, ok := attrs.Value("title").(string); ok && strings.Contains(title, "<") {
		attrs.Set("title", utility.StripTags(title))
	}
	all := phparray.Of("href", "")
	for k, v := range attrs.All() {
		if !all.Has(k) || k == "href" {
			all.Set(k, v)
		}
	}
	options.Delete("attributes")
	u.SetOptions(options)
	link := render.NewGeneratedLink()
	switch {
	case u.IsRouted() && u.RouteName() == "<nolink>":
		all.Delete("href")
		all.Delete("hreflang")
		return doGenerate(link, "span", all, text), nil
	case u.IsRouted() && u.RouteName() == "<button>":
		all.Set("type", "button")
		all.Delete("href")
		all.Delete("hreflang")
		return doGenerate(link, "button", all, text), nil
	}
	href, err := l.URLs.ToString(ctx, u)
	if err != nil {
		return nil, err
	}
	all.Set("href", href)
	return doGenerate(link, "a", all, text), nil
}

// doGenerate is doGenerate().
func doGenerate(link *render.GeneratedLink, tag string, attributes *phparray.Array, text any) *render.GeneratedLink {
	var s string
	if m, ok := text.(crender.Markup); ok {
		s = m.String()
	} else {
		s = utility.Escape(phparray.ScalarString(text))
	}
	return link.SetGeneratedLink("<" + tag + coretemplate.NewAttribute(attributes).String() + ">" + s + "</" + tag + ">")
}

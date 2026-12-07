// Package maincontent is Drupal\Core\Render\MainContent with HtmlResponseAttachmentsProcessor:
// a controller's render array turned into a full HTML page.
package maincontent

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/asset"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// HookFunc is a hook_page_attachments(_alter), hook_page_top or hook_page_bottom
// implementation.
type HookFunc func(ctx context.Context, build *phparray.Array) error

// HTMLRenderer is HtmlRenderer with HtmlResponseAttachmentsProcessor. Not ported yet: the
// SELECT_PAGE_DISPLAY_VARIANT event (the variant is given), feeds and HTTP headers from
// #attached.
type HTMLRenderer struct {
	Renderer *render.Renderer
	// Regions are the active theme's regions.
	Regions []string
	// Variant is the page display variant's build() (BlockPageVariant).
	Variant func(ctx context.Context, mainContent *phparray.Array, title any) (*phparray.Array, error)
	// PageAttachments are hook_page_attachments implementations, then the module and theme
	// hook_page_attachments_alter implementations.
	PageAttachments, PageAttachmentsAlter []HookFunc
	PageTop, PageBottom                   []HookFunc

	Assets *asset.AssetResolver
	CSS    *asset.CSSCollectionRenderer
	JS     *asset.JSCollectionRenderer
	// OptimizeCSS and OptimizeJS are system.performance css.preprocess and js.preprocess
	// (aggregation; the maintenance mode, which turns it off, is not ported).
	OptimizeCSS, OptimizeJS bool
}

// Render is renderResponse() and processAttachments(): the HTML document for the main
// content, with the page title title (the main content's #title when it has one).
func (h *HTMLRenderer) Render(ctx context.Context, mainContent *phparray.Array, title any) (string, error) {
	page, title, err := h.prepare(ctx, mainContent, title)
	if err != nil {
		return "", err
	}
	page.Set("#title", title)
	html := phparray.Of("#type", "html", "page", page)
	if err := h.buildPageTopAndBottom(ctx, html, mainContent); err != nil {
		return "", err
	}
	rc := render.NewRenderContext()
	if err := h.Renderer.ExecuteInRenderContext(ctx, rc, func(ctx context.Context) error {
		_, err := h.Renderer.Render(ctx, html)
		return err
	}); err != nil {
		return "", err
	}
	if !rc.IsEmpty() {
		rc.Pop().ApplyTo(html)
	}
	return h.processAttachments(ctx, stringOf(html.Value("#markup")), arrayOf(html.Value("#attached")))
}

// prepare is prepare().
func (h *HTMLRenderer) prepare(ctx context.Context, main *phparray.Array, title any) (*phparray.Array, any, error) {
	if main.Value("#type") == "page" {
		if t, ok := main.Get("#title"); ok && t != nil {
			title = t
		}
		return main, title, nil
	}
	if main.Len() > 0 {
		if err := h.Renderer.ExecuteInRenderContext(ctx, render.NewRenderContext(), func(ctx context.Context) error {
			_, err := h.Renderer.Render(ctx, main)
			return err
		}); err != nil {
			return nil, nil, err
		}
		cacheable := cacheableRenderArray(main)
		cacheable.Set("#title", main.Value("#title"))
		main = cacheable
	}
	if t, ok := main.Get("#title"); ok && t != nil {
		title = t
	}
	page := phparray.Of("#type", "page")
	built, err := h.Variant(ctx, main, title)
	if err != nil {
		return nil, nil, err
	}
	for k, v := range built.All() {
		if !page.Has(k) {
			page.Set(k, v)
		}
	}
	for _, region := range h.Regions {
		if r, ok := page.Value(region).(*phparray.Array); ok && r.Len() > 0 {
			wrappers, _ := r.Value("#theme_wrappers").(*phparray.Array)
			if wrappers == nil {
				wrappers = phparray.New()
				r.Set("#theme_wrappers", wrappers)
			}
			wrappers.Append("region")
			r.Set("#region", region)
		}
	}
	attachments := phparray.New()
	for _, hook := range h.PageAttachments {
		if err := hook(ctx, attachments); err != nil {
			return nil, nil, err
		}
	}
	for _, hook := range h.PageAttachmentsAlter {
		if err := hook(ctx, attachments); err != nil {
			return nil, nil, err
		}
	}
	for k := range attachments.All() {
		if k != "#attached" && k != "#cache" {
			return nil, nil, fmt.Errorf("%w: Only #attached and #cache may be set in hook_page_attachments().", render.ErrLogic)
		}
	}
	return render.MergeBubbleableMetadata(page, attachments), title, nil
}

// cacheableRenderArray is RenderCache::getCacheableRenderArray().
func cacheableRenderArray(elements *phparray.Array) *phparray.Array {
	c := arrayOf(elements.Value("#cache"))
	return phparray.Of(
		"#markup", elements.Value("#markup"),
		"#attached", elements.Value("#attached"),
		"#cache", phparray.Of(
			"contexts", c.Value("contexts"),
			"tags", c.Value("tags"),
			"max-age", c.Value("max-age"),
		),
	)
}

// buildPageTopAndBottom is buildPageTopAndBottom().
func (h *HTMLRenderer) buildPageTopAndBottom(ctx context.Context, html, main *phparray.Array) error {
	attached := arrayOf(main.Value("#attached"))
	for _, part := range []struct {
		key   string
		hooks []HookFunc
	}{{"page_top", h.PageTop}, {"page_bottom", h.PageBottom}} {
		build := arrayOf(attached.Value(part.key)).Copy()
		for _, hook := range part.hooks {
			if err := hook(ctx, build); err != nil {
				return err
			}
		}
		if build.Len() > 0 {
			html.Set(part.key, build)
		}
	}
	return nil
}

// processAttachments is HtmlResponseAttachmentsProcessor::processAttachments().
func (h *HTMLRenderer) processAttachments(ctx context.Context, content string, attached *phparray.Array) (string, error) {
	build := phparray.Of("#markup", render.CreateMarkup(content), "#attached", attached)
	if _, err := h.Renderer.RenderRoot(ctx, build); err != nil {
		return "", err
	}
	content = stringOf(build.Value("#markup"))
	attached = arrayOf(build.Value("#attached"))
	supported := map[string]bool{"html_head": true, "feed": true, "html_head_link": true, "http_header": true, "library": true,
		"html_response_attachment_placeholders": true, "placeholders": true, "drupalSettings": true, "page_top": true, "page_bottom": true}
	for k := range attached.All() {
		if !supported[phparray.ScalarString(k)] {
			return "", fmt.Errorf("%w: You are not allowed to use %v in #attached.", render.ErrLogic, k)
		}
	}
	placeholders, _ := attached.Value("html_response_attachment_placeholders").(*phparray.Array)
	if placeholders == nil || placeholders.Len() == 0 {
		return content, nil
	}
	attached.Delete("html_response_attachment_placeholders")
	assets, err := asset.AttachedAssetsFromRenderArray(phparray.Of("#attached", attached))
	if err != nil {
		return "", err
	}
	assets.SetAlreadyLoadedLibraries([]string{})
	variables := map[string]*phparray.Array{}
	if placeholders.Has("styles") {
		css, err := h.Assets.CSSAssets(ctx, assets, h.OptimizeCSS)
		if err != nil {
			return "", err
		}
		if variables["styles"], err = h.CSS.Render(css); err != nil {
			return "", err
		}
	}
	if placeholders.Has("scripts") || placeholders.Has("scripts_bottom") {
		header, footer, err := h.Assets.JSAssets(ctx, assets, h.OptimizeJS)
		if err != nil {
			return "", err
		}
		if variables["scripts"], err = h.JS.Render(header); err != nil {
			return "", err
		}
		if variables["scripts_bottom"], err = h.JS.Render(footer); err != nil {
			return "", err
		}
	}
	fonts, err := h.Assets.FontAssets(ctx, assets)
	if err != nil {
		return "", err
	}
	for _, f := range fonts.Values() {
		font := arrayOf(f)
		if phparray.ToBool(font.Value("preload")) {
			data := phparray.ScalarString(font.Value("data"))
			links := ensure(attached, "html_head_link")
			links.Append(phparray.List(phparray.Of(
				"href", h.CSS.FileURL(data),
				"rel", "preload",
				"as", "font",
				"type", "font/"+strings.TrimPrefix(path.Ext(data), "."),
				"crossorigin", "anonymous",
			), false))
		}
	}
	if placeholders.Has("head") {
		if links, ok := attached.Value("html_head_link").(*phparray.Array); ok && links.Len() > 0 {
			head := ensure(attached, "html_head")
			for _, item := range links.Values() {
				attrs := arrayOf(arrayOf(item).Value(int64(0)))
				key := "html_head_link:" + phparray.ScalarString(attrs.Value("rel")) + ":"
				if attrs.Has("hreflang") {
					key += phparray.ScalarString(attrs.Value("hreflang")) + ":"
				}
				key += phparray.ScalarString(attrs.Value("href"))
				head.Append(phparray.List(phparray.Of("#tag", "link", "#attributes", attrs), key))
			}
			attached.Delete("html_head_link")
		}
		if head, ok := attached.Value("html_head").(*phparray.Array); ok && head.Len() > 0 {
			out := phparray.New()
			for _, item := range head.Values() {
				pair := arrayOf(item)
				data := arrayOf(pair.Value(int64(0))).Copy()
				if !data.Has("#type") {
					data.Set("#type", "html_tag")
				}
				out.Set(pair.Value(int64(1)), data)
			}
			variables["head"] = out
		}
	}
	for typ, placeholder := range placeholders.All() {
		v, ok := variables[phparray.ScalarString(typ)]
		if !ok {
			continue
		}
		markup, err := h.Renderer.RenderInIsolation(ctx, v)
		if err != nil {
			return "", err
		}
		content = strings.ReplaceAll(content, phparray.ScalarString(placeholder), markup.String())
	}
	return content, nil
}

func arrayOf(v any) *phparray.Array {
	if a, ok := v.(*phparray.Array); ok {
		return a
	}
	return phparray.New()
}

func ensure(a *phparray.Array, key string) *phparray.Array {
	if v, ok := a.Value(key).(*phparray.Array); ok {
		return v
	}
	v := phparray.New()
	a.Set(key, v)
	return v
}

func stringOf(v any) string {
	if s, ok := v.(interface{ String() string }); ok {
		return s.String()
	}
	return phparray.ScalarString(v)
}

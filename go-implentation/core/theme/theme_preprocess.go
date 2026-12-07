package theme

import (
	"context"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/routing"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/coretemplate"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
)

// SiteInfo is the part of the system.site configuration templates show.
type SiteInfo struct {
	Name   string
	Slogan string
}

// ThemePreprocess is Drupal\Core\Theme\ThemePreprocess: the initial preprocess of core's
// theme hooks. The services it needs are functions, so it can be built before the services
// that provide them.
type ThemePreprocess struct {
	// Site reads system.site.
	Site func(ctx context.Context) (SiteInfo, error)
	// Renderer renders a render array #title.
	Renderer BubbleableRenderer
	// Manager gives the active theme's regions.
	Manager *Manager
	// BasePath is base_path(), "/" for a site at the web root.
	BasePath string
	// FrontURL is Url::fromRoute('<front>')->toString().
	FrontURL func(ctx context.Context) (string, error)
	// Language is the current interface language: its code and direction (ltr, rtl).
	Language func(ctx context.Context) (langcode, direction string)
	// Translation translates t('Home').
	Translation stringtranslation.Translation
	// InternalPath is Url::getInternalPath() of a routed URL, for links with
	// set_active_class (preprocessLinks()); nil leaves data-drupal-link-system-path out.
	InternalPath func(ctx context.Context, url *routing.URL) (string, error)
}

// Callables are ThemePreprocess's initial preprocess callbacks by their PHP names.
func (p *ThemePreprocess) Callables() map[string]PreprocessFunc {
	const class = `Drupal\Core\Theme\ThemePreprocess:`
	return map[string]PreprocessFunc{
		class + "preprocessHtml":      p.PreprocessHTML,
		class + "preprocessPage":      p.PreprocessPage,
		class + "preprocessRegion":    p.PreprocessRegion,
		class + "preprocessContainer": p.PreprocessContainer,
		class + "preprocessTable":     p.PreprocessTable,
		class + "preprocessLinks":     p.PreprocessLinks,
	}
}

func (p *ThemePreprocess) language(ctx context.Context) (string, string) {
	if p.Language == nil {
		return "en", "ltr"
	}
	return p.Language(ctx)
}

func request(ctx context.Context) *sdk.Request {
	if r := sdk.FromContext(ctx); r != nil {
		return r
	}
	return &sdk.Request{CurrentPath: "/"}
}

// PreprocessContainer is preprocessContainer().
func (p *ThemePreprocess) PreprocessContainer(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	variables.Set("has_parent", false)
	element := arrayValue(variables.Value("element")).Copy()
	if !element.Has("#attributes") {
		element.Set("#attributes", phparray.New())
	}
	if isset(element, "#array_parents") {
		attrs := ensureArray(element, "#attributes")
		if !isset(attrs, "id") {
			attrs.Set("id", element.Value("#id"))
		}
		variables.Set("has_parent", true)
	}
	variables.Set("children", element.Value("#children"))
	variables.Set("attributes", element.Value("#attributes"))
	return nil
}

// PreprocessHTML is preprocessHtml().
func (p *ThemePreprocess) PreprocessHTML(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	html := arrayValue(variables.Value("html"))
	variables.Set("page", html.Value("page"))
	html.Delete("page")
	variables.Set("page_top", nil)
	if isset(html, "page_top") {
		variables.Set("page_top", html.Value("page_top"))
		html.Delete("page_top")
	}
	variables.Set("page_bottom", nil)
	if isset(html, "page_bottom") {
		variables.Set("page_bottom", html.Value("page_bottom"))
		html.Delete("page_bottom")
	}
	langcode, direction := p.language(ctx)
	htmlAttributes := coretemplate.NewAttribute(nil)
	htmlAttributes.OffsetSet("lang", langcode)
	htmlAttributes.OffsetSet("dir", direction)
	variables.Set("html_attributes", htmlAttributes)
	if v, ok := variables.Get("db_is_active"); ok && v != nil && !phparray.ToBool(v) {
		variables.Set("db_offline", true)
	}
	req := request(ctx)
	if req.FrontPage {
		variables.Set("root_path", false)
	} else {
		parts := strings.Split(req.CurrentPath, "/")
		if len(parts) > 1 {
			variables.Set("root_path", parts[1])
		} else {
			variables.Set("root_path", nil)
		}
	}
	site := SiteInfo{}
	if p.Site != nil {
		var err error
		if site, err = p.Site(ctx); err != nil {
			return err
		}
	}
	page, _ := variables.Value("page").(*phparray.Array)
	if page != nil {
		if title, ok := page.Value("#title").(*phparray.Array); ok {
			out, err := p.Renderer.Render(ctx, title)
			if err != nil {
				return err
			}
			page.Set("#title", out.String())
		}
	}
	var headTitle *phparray.Array
	switch {
	case page != nil && phparray.ToBool(page.Value("#title")):
		headTitle = phparray.Of(
			"title", render.CreateMarkup(strings.TrimSpace(utility.StripTags(stringOf(page.Value("#title"))))),
			"name", site.Name,
		)
	case req.FrontPage:
		headTitle = phparray.Of("title", p.t("Home"), "name", site.Name)
	default:
		headTitle = phparray.Of("name", site.Name)
		if site.Slogan != "" {
			headTitle.Set("slogan", utility.StripTags(site.Slogan))
		}
	}
	variables.Set("head_title", headTitle)
	token := utility.RandomBytesBase64(55)
	variables.Set("placeholder_token", token)
	attached := ensureArray(variables, "#attached")
	placeholders := ensureArray(attached, "html_response_attachment_placeholders")
	for _, t := range [][2]string{{"styles", "css"}, {"scripts", "js"}, {"scripts_bottom", "js-bottom"}, {"head", "head"}} {
		placeholders.Set(t[0], "<"+t[1]+`-placeholder token="`+token+`">`)
	}
	return nil
}

func (p *ThemePreprocess) t(s string) any {
	if p.Translation == nil {
		return s
	}
	return stringtranslation.NewTranslatableMarkup(s, nil, nil, p.Translation)
}

// PreprocessPage is preprocessPage().
func (p *ThemePreprocess) PreprocessPage(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	page := ensureArray(variables, "page")
	if p.Manager != nil && p.Manager.Theme.Regions != nil {
		for _, region := range p.Manager.Theme.Regions.Keys() {
			if !isset(page, region) {
				page.Set(region, phparray.New())
			}
		}
	}
	basePath := p.BasePath
	if basePath == "" {
		basePath = "/"
	}
	variables.Set("base_path", basePath)
	front := basePath
	if p.FrontURL != nil {
		var err error
		if front, err = p.FrontURL(ctx); err != nil {
			return err
		}
	}
	variables.Set("front_page", front)
	langcode, direction := p.language(ctx)
	variables.Set("language", Language{ID: langcode, Direction: direction})
	variables.Set("is_front", request(ctx).FrontPage)
	return nil
}

// PreprocessRegion is preprocessRegion().
func (p *ThemePreprocess) PreprocessRegion(ctx context.Context, variables *phparray.Array, hook string, info *phparray.Array) error {
	elements := arrayValue(variables.Value("elements"))
	variables.Set("content", elements.Value("#children"))
	variables.Set("region", elements.Value("#region"))
	return nil
}

// Language is the LanguageInterface templates receive as the language variable.
type Language struct {
	ID        string
	Direction string
}

// Attribute lets templates call getId() and getDirection() (twig.AttributeObject).
func (l Language) Attribute(item string, args []any, typ string, isDefinedTest bool) (any, bool) {
	return coretemplate.ObjectAttribute(nil, []coretemplate.Method{
		{Name: "getId", Fn: func([]any) any { return l.ID }},
		{Name: "getDirection", Fn: func([]any) any { return l.Direction }},
	}, item, args, typ, isDefinedTest)
}

// ---- helpers --------------------------------------------------------------------------------

// isset is isset($a[$key]).
func isset(a *phparray.Array, key any) bool {
	if a == nil {
		return false
	}
	v, ok := a.Get(key)
	return ok && v != nil
}

// arrayValue is a value used as an array: the array, or an empty one.
func arrayValue(v any) *phparray.Array {
	if a, ok := v.(*phparray.Array); ok {
		return a
	}
	return phparray.New()
}

// ensureArray returns a[key], making it an empty array when it is not one ($a[$key][] = ...).
func ensureArray(a *phparray.Array, key any) *phparray.Array {
	if v, ok := a.Value(key).(*phparray.Array); ok {
		return v
	}
	v := phparray.New()
	a.Set(key, v)
	return v
}

// stringOf is (string) for template values.
func stringOf(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case crender.Markup:
		return x.String()
	case interface{ String() string }:
		return x.String()
	case bool:
		if x {
			return "1"
		}
		return ""
	}
	return phparray.ScalarString(v)
}

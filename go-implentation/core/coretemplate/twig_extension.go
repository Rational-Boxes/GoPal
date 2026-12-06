package coretemplate

import (
	"context"
	"fmt"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/stringtranslation"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/twig/php"
)

// Renderer is the part of RendererInterface the extension uses: render() of a render array. The
// array is the renderer's own (the extension passes a copy, as PHP passes arrays by value).
type Renderer interface {
	Render(ctx context.Context, elements *phparray.Array) (crender.Markup, error)
}

// URLGenerator is the part of UrlGeneratorInterface the extension uses.
type URLGenerator interface {
	// GenerateFromRoute is generateFromRoute($name, $parameters, $options); options carries
	// "absolute".
	GenerateFromRoute(ctx context.Context, name string, parameters, options *phparray.Array) (string, error)
}

// ActiveTheme is the part of ActiveTheme the extension uses.
type ActiveTheme interface {
	Name() string
	Path() string
}

// ThemeManager is the part of ThemeManagerInterface the extension uses.
type ThemeManager interface {
	ActiveTheme(ctx context.Context) ActiveTheme
}

// DateFormatter is DateFormatterInterface::format().
type DateFormatter interface {
	Format(ctx context.Context, timestamp int64, typ, format, timezone, langcode string) (string, error)
}

// FileURLGenerator is FileUrlGeneratorInterface::generateString().
type FileURLGenerator interface {
	GenerateString(ctx context.Context, uri string) (string, error)
}

// Renderable is RenderableInterface: an object that turns into a render array.
type Renderable interface {
	ToRenderable() *phparray.Array
}

// BubbleableObject is an object implementing CacheableDependencyInterface or AttachmentsInterface
// (GeneratedLink, GeneratedUrl, ...): ApplyTo writes its #cache and #attached into build, as
// BubbleableMetadata::createFromObject($object)->applyTo($build) does.
type BubbleableObject interface {
	ApplyTo(build *phparray.Array)
}

// TwigExtension is Drupal\Core\Template\TwigExtension: Drupal's filters, functions, node visitor
// and escaping, registered on a generic Twig environment with Register.
type TwigExtension struct {
	Renderer         Renderer
	URLGenerator     URLGenerator
	ThemeManager     ThemeManager
	DateFormatter    DateFormatter
	FileURLGenerator FileURLGenerator
	// Translation translates the t and trans filters (the string_translation service).
	Translation stringtranslation.Translation
}

// errNoService is returned by a template call whose service the extension was built without.
func errNoService(name string) error {
	return fmt.Errorf("coretemplate: the %s service is not set on the Twig extension", name)
}

// Register adds the extension to env: getFunctions(), getFilters(), getNodeVisitors() and
// getTokenParsers().
func (x *TwigExtension) Register(env *twig.Environment) {
	urlSafe := twig.CallableOptions{Params: []string{"parameters", "options"}, IsSafeFunc: isURLGenerationSafe}
	env.AddFunction("render_var", func(c *twig.Call, args []any) (any, error) {
		return x.RenderVar(c.Ctx, arg(args, 0, nil))
	}, twig.CallableOptions{Params: []string{"arg"}})
	env.AddFunction("url", func(c *twig.Call, args []any) (any, error) {
		return x.GetURL(c.Ctx, php.MustString(arg(args, 0, nil)), toArray(arg(args, 1, nil)), toArray(arg(args, 2, nil)))
	}, twig.CallableOptions{Params: append([]string{"name"}, urlSafe.Params...), IsSafeFunc: urlSafe.IsSafeFunc})
	env.AddFunction("path", func(c *twig.Call, args []any) (any, error) {
		return x.GetPath(c.Ctx, php.MustString(arg(args, 0, nil)), toArray(arg(args, 1, nil)), toArray(arg(args, 2, nil)))
	}, twig.CallableOptions{Params: append([]string{"name"}, urlSafe.Params...), IsSafeFunc: urlSafe.IsSafeFunc})
	env.AddFunction("link", func(c *twig.Call, args []any) (any, error) {
		return x.GetLink(arg(args, 0, nil), arg(args, 1, nil), arg(args, 2, nil))
	}, twig.CallableOptions{Params: []string{"text", "url", "attributes"}})
	env.AddFunction("file_url", func(c *twig.Call, args []any) (any, error) {
		return x.GetFileURL(c.Ctx, arg(args, 0, nil))
	}, twig.CallableOptions{Params: []string{"uri"}})
	env.AddFunction("attach_library", func(c *twig.Call, args []any) (any, error) {
		return nil, x.AttachLibrary(c.Ctx, php.MustString(arg(args, 0, nil)))
	}, twig.CallableOptions{Params: []string{"library"}})
	env.AddFunction("active_theme_path", func(c *twig.Call, args []any) (any, error) {
		if x.ThemeManager == nil {
			return nil, errNoService("theme manager")
		}
		return x.ThemeManager.ActiveTheme(c.Ctx).Path(), nil
	}, twig.CallableOptions{})
	env.AddFunction("active_theme", func(c *twig.Call, args []any) (any, error) {
		if x.ThemeManager == nil {
			return nil, errNoService("theme manager")
		}
		return x.ThemeManager.ActiveTheme(c.Ctx).Name(), nil
	}, twig.CallableOptions{})
	env.AddFunction("create_attribute", func(c *twig.Call, args []any) (any, error) {
		return CreateAttribute(arg(args, 0, nil))
	}, twig.CallableOptions{Params: []string{"attributes"}})

	translate := func(c *twig.Call, args []any) (any, error) {
		return x.T(args[0], arg(args, 1, nil), arg(args, 2, nil))
	}
	htmlSafe := []string{"html"}
	env.AddFilter("t", translate, twig.CallableOptions{Params: []string{"args", "options"}, IsSafe: htmlSafe})
	env.AddFilter("trans", translate, twig.CallableOptions{Params: []string{"args", "options"}, IsSafe: htmlSafe})
	env.AddFilter("placeholder", func(c *twig.Call, args []any) (any, error) {
		return x.EscapePlaceholder(c.Ctx, args[0])
	}, twig.CallableOptions{IsSafe: htmlSafe})
	escape := func(c *twig.Call, args []any) (any, error) {
		strategy := "html"
		if s := arg(args, 1, nil); s != nil {
			strategy = php.MustString(s)
		}
		return x.EscapeFilter(c.Ctx, args[0], strategy, phparray.ToBool(arg(args, 3, false)))
	}
	escapeOptions := twig.CallableOptions{Params: []string{"strategy", "charset", "autoescape"}, IsSafeFunc: EscapeFilterIsSafe}
	env.AddFilter("escape", escape, escapeOptions)
	env.AddFilter("e", escape, escapeOptions)
	env.AddFilter("drupal_escape", escape, escapeOptions)
	env.AddFilter("safe_join", func(c *twig.Call, args []any) (any, error) {
		return x.SafeJoin(c.Ctx, args[0], php.MustString(arg(args, 1, "")))
	}, twig.CallableOptions{Params: []string{"glue"}, IsSafe: htmlSafe})
	env.AddFilter("without", func(c *twig.Call, args []any) (any, error) {
		return WithoutFilter(args[0], args[1:]...), nil
	}, twig.CallableOptions{Variadic: true})
	env.AddFilter("clean_class", func(c *twig.Call, args []any) (any, error) {
		return utility.GetClass(php.MustString(args[0])), nil
	}, twig.CallableOptions{})
	env.AddFilter("clean_id", func(c *twig.Call, args []any) (any, error) {
		return utility.GetID(php.MustString(args[0])), nil
	}, twig.CallableOptions{})
	env.AddFilter("clean_unique_id", func(c *twig.Call, args []any) (any, error) {
		return render.HTMLIDs(c.Ctx).UniqueID(php.MustString(args[0])), nil
	}, twig.CallableOptions{})
	env.AddFilter("add_class", func(c *twig.Call, args []any) (any, error) {
		return AddClass(args[0], args[1:]...)
	}, twig.CallableOptions{Variadic: true})
	env.AddFilter("set_attribute", func(c *twig.Call, args []any) (any, error) {
		return SetAttribute(args[0], php.MustString(arg(args, 1, nil)), arg(args, 2, nil))
	}, twig.CallableOptions{Params: []string{"name", "value"}})
	env.AddFilter("render", func(c *twig.Call, args []any) (any, error) {
		return x.RenderVar(c.Ctx, args[0])
	}, twig.CallableOptions{})
	env.AddFilter("format_date", func(c *twig.Call, args []any) (any, error) {
		if x.DateFormatter == nil {
			return nil, errNoService("date formatter")
		}
		typ := "medium"
		if v := arg(args, 1, nil); v != nil {
			typ = php.MustString(v)
		}
		return x.DateFormatter.Format(c.Ctx, php.ToInt(args[0]), typ, php.MustString(arg(args, 2, "")),
			php.MustString(arg(args, 3, nil)), php.MustString(arg(args, 4, nil)))
	}, twig.CallableOptions{Params: []string{"type", "format", "timezone", "langcode"}})
	env.AddFilter("add_suggestion", func(c *twig.Call, args []any) (any, error) {
		return SuggestThemeHook(args[0], php.MustString(arg(args, 1, nil)))
	}, twig.CallableOptions{Params: []string{"suggestion"}})

	env.AddNodeVisitor(&renderVarVisitor{})
}

// RenderVar is renderVar(): a printed value turned into output. Scalars pass through, NULL and
// "" become "", objects are converted, and render arrays are rendered.
func (x *TwigExtension) RenderVar(ctx context.Context, v any) (any, error) {
	if isZero(v) {
		return int64(0), nil
	}
	if phparray.LooseEqual(v, nil) {
		return "", nil
	}
	if isScalar(v) {
		return v, nil
	}
	arr, isArray := v.(*phparray.Array)
	if !isArray {
		if err := x.bubbleArgMetadata(ctx, v); err != nil {
			return nil, err
		}
		switch o := v.(type) {
		case Renderable:
			arr = o.ToRenderable()
		case crender.Markup:
			return o, nil
		default:
			return objectString(v)
		}
	}
	return x.renderArray(ctx, arr)
}

// renderArray is the render-array tail of renderVar() and escapeFilter(): already printed markup
// is reused; otherwise a copy is rendered with #printed reset.
func (x *TwigExtension) renderArray(ctx context.Context, arr *phparray.Array) (any, error) {
	if p, ok := arr.Get("#printed"); ok && p != nil && phparray.LooseEqual(p, true) {
		if m, ok := arr.Get("#markup"); ok && m != nil && php.MustString(m) != "" {
			return m, nil
		}
	}
	if x.Renderer == nil {
		return nil, errNoService("renderer")
	}
	arr = arr.Copy()
	arr.Set("#printed", false)
	return x.Renderer.Render(ctx, arr)
}

// bubbleArgMetadata is bubbleArgMetadata(): the cacheability and attachments of an object being
// printed are rendered (so they bubble) through an otherwise empty render array.
func (x *TwigExtension) bubbleArgMetadata(ctx context.Context, v any) error {
	if _, ok := v.(Renderable); ok {
		return nil
	}
	b, ok := v.(BubbleableObject)
	if !ok {
		return nil
	}
	build := phparray.New()
	b.ApplyTo(build)
	if x.Renderer == nil {
		return errNoService("renderer")
	}
	_, err := x.Renderer.Render(ctx, build)
	return err
}

// EscapeFilter is escapeFilter(): Drupal's replacement for Twig's escape filter. Markup is trusted
// when auto-escaping, objects and scalars are converted and escaped, and render arrays are
// rendered.
func (x *TwigExtension) EscapeFilter(ctx context.Context, v any, strategy string, autoescape bool) (any, error) {
	if isZero(v) {
		return int64(0), nil
	}
	if phparray.LooseEqual(v, nil) {
		return nil, nil
	}
	if err := x.bubbleArgMetadata(ctx, v); err != nil {
		return nil, err
	}
	if autoescape {
		switch m := v.(type) {
		case crender.Markup:
			return m.String(), nil
		case php.Markup:
			return m, nil
		}
	}
	var ret string
	hasReturn := false
	arr, isArray := v.(*phparray.Array)
	switch {
	case isScalar(v):
		ret, hasReturn = php.MustString(v), true
	case !isArray:
		if r, ok := v.(Renderable); ok {
			arr, isArray = r.ToRenderable(), true
			v = arr
		} else {
			s, err := objectString(v)
			if err != nil {
				return nil, err
			}
			ret, hasReturn = s, true
		}
	}
	if hasReturn {
		if strategy == "html" {
			return utility.Escape(ret), nil
		}
		return php.Escape(v, strategy, autoescape)
	}
	return x.renderArray(ctx, arr)
}

// EscapeFilterIsSafe is escapeFilterIsSafe(): the escape filter's output is safe for the strategy
// it was given as a constant, for "html" when it was given none, and for nothing otherwise.
func EscapeFilterIsSafe(args []twig.Arg) []string {
	for _, a := range args {
		if c, ok := a.Value.(*twig.ConstExpr); ok {
			return []string{php.MustString(c.Value)}
		}
		return nil
	}
	return []string{"html"}
}

// isURLGenerationSafe is isUrlGenerationSafe(): url() and path() are safe for HTML when their
// parameters are absent or a literal array of at most one constant-valued pair.
func isURLGenerationSafe(args []twig.Arg) []string {
	var params twig.Expr
	for i, a := range args {
		if a.Name == "parameters" || (a.Name == "" && i == 1) {
			params = a.Value
		}
	}
	if params == nil {
		return []string{"html"}
	}
	if ae, ok := params.(*twig.ArrayExpr); ok && len(ae.Elems) <= 1 {
		if len(ae.Elems) == 0 {
			return []string{"html"}
		}
		if _, ok := ae.Elems[0].Value.(*twig.ConstExpr); ok {
			return []string{"html"}
		}
	}
	return nil
}

// EscapePlaceholder is escapePlaceholder(): the escaped value wrapped in
// <em class="placeholder">, or NULL when it escapes to nothing.
func (x *TwigExtension) EscapePlaceholder(ctx context.Context, v any) (any, error) {
	ret, err := x.EscapeFilter(ctx, v, "html", false)
	if err != nil || !phparray.ToBool(ret) {
		return nil, err
	}
	s, err := php.ToString(ret)
	if err != nil {
		return nil, err
	}
	return `<em class="placeholder">` + s + `</em>`, nil
}

// SafeJoin is safeJoin(): the items escaped (or rendered) as auto-escaping would, joined by glue.
func (x *TwigExtension) SafeJoin(ctx context.Context, value any, glue string) (string, error) {
	var items []any
	switch v := value.(type) {
	case nil:
	case *phparray.Array:
		items = v.Values()
	case php.Traversable:
		items = v.Iterate().Values()
	default:
		items = []any{v}
	}
	parts := make([]string, len(items))
	for i, item := range items {
		out, err := x.EscapeFilter(ctx, item, "html", true)
		if err != nil {
			return "", err
		}
		if parts[i], err = php.ToString(out); err != nil {
			return "", err
		}
	}
	return strings.Join(parts, glue), nil
}

// T is the t and trans filters: t($string, $args, $options), a TranslatableMarkup.
func (x *TwigExtension) T(s, args, options any) (any, error) {
	str, err := php.ToString(s)
	if err != nil {
		return nil, err
	}
	a := crender.Args{}
	if arr, ok := args.(*phparray.Array); ok {
		for k, v := range arr.All() {
			a[php.MustString(k)] = v
		}
	}
	o := stringtranslation.Options{}
	if arr, ok := options.(*phparray.Array); ok {
		for k, v := range arr.All() {
			o[php.MustString(k)] = v
		}
	}
	return stringtranslation.NewTranslatableMarkup(str, a, o, x.Translation), nil
}

// GetPath is getPath(): a relative URL for a route.
func (x *TwigExtension) GetPath(ctx context.Context, name string, parameters, options *phparray.Array) (string, error) {
	if x.URLGenerator == nil {
		return "", errNoService("URL generator")
	}
	options = copyOrNew(options)
	options.Set("absolute", false)
	return x.URLGenerator.GenerateFromRoute(ctx, name, copyOrNew(parameters), options)
}

// GetURL is getUrl(): an absolute URL for a route, as a render array so its cacheability bubbles.
func (x *TwigExtension) GetURL(ctx context.Context, name string, parameters, options *phparray.Array) (*phparray.Array, error) {
	if x.URLGenerator == nil {
		return nil, errNoService("URL generator")
	}
	options = copyOrNew(options)
	options.Set("absolute", true)
	u, err := x.URLGenerator.GenerateFromRoute(ctx, name, copyOrNew(parameters), options)
	if err != nil {
		return nil, err
	}
	return phparray.Of("#markup", u), nil
}

// LinkURL is the part of Drupal\Core\Url that link() uses.
type LinkURL interface {
	// CloneURL is clone $url.
	CloneURL() LinkURL
	// MergeOptions is mergeOptions().
	MergeOptions(options *phparray.Array)
}

// URLFromURI is Url::fromUri(), which link() calls for a string URL. The application sets it.
var URLFromURI func(uri string) (LinkURL, error)

// GetLink is getLink(): a #type link render array for text and url (a string or a Url), with
// attributes merged into the URL's options.
func (x *TwigExtension) GetLink(text, url, attributes any) (*phparray.Array, error) {
	var u LinkURL
	switch v := url.(type) {
	case LinkURL:
		u = v
	case string:
		if URLFromURI == nil {
			return nil, errNoService("Url::fromUri")
		}
		var err error
		if u, err = URLFromURI(v); err != nil {
			return nil, err
		}
	default:
		return nil, php.Throw("AssertionError", `$url must be a string or object of type \Drupal\Core\Url`)
	}
	u = u.CloneURL()
	if phparray.ToBool(attributes) {
		attrs, ok := attributes.(*phparray.Array)
		if a, isAttr := attributes.(*Attribute); isAttr {
			attrs, ok = a.ToArray(), true
		}
		if !ok {
			return nil, php.Throw("AssertionError", `$attributes, if set, must be an array or object of type \Drupal\Core\Template\Attribute`)
		}
		u.MergeOptions(phparray.Of("attributes", attrs))
	}
	if m, ok := text.(php.Markup); ok {
		text = render.CreateMarkup(m.S)
	}
	return phparray.Of("#type", "link", "#title", text, "#url", u), nil
}

// GetFileURL is getFileUrl().
func (x *TwigExtension) GetFileURL(ctx context.Context, uri any) (string, error) {
	if uri == nil {
		return "", nil
	}
	if x.FileURLGenerator == nil {
		return "", errNoService("file URL generator")
	}
	return x.FileURLGenerator.GenerateString(ctx, php.MustString(uri))
}

// AttachLibrary is attachLibrary(): the library is attached through an empty render array.
func (x *TwigExtension) AttachLibrary(ctx context.Context, library string) error {
	if x.Renderer == nil {
		return errNoService("renderer")
	}
	_, err := x.Renderer.Render(ctx, phparray.Of("#attached", phparray.Of("library", phparray.List(library))))
	return err
}

// CreateAttribute is createAttribute(): an Attribute from an array, or the Attribute given.
func CreateAttribute(v any) (*Attribute, error) {
	switch a := v.(type) {
	case nil:
		return NewAttribute(nil), nil
	case *phparray.Array:
		return NewAttribute(a), nil
	case *Attribute:
		return a, nil
	}
	return nil, php.Throw("TypeError", "Drupal\\Core\\Template\\TwigExtension::createAttribute(): Argument #1 ($attributes) must be of type Drupal\\Core\\Template\\Attribute|array, %s given", php.TypeName(v))
}

// WithoutFilter is withoutFilter(): a copy of element without the keys given (arrays of keys are
// flattened).
func WithoutFilter(element any, keys ...any) any {
	var unset func(key any)
	switch e := element.(type) {
	case *Attribute:
		c := e.Clone()
		element, unset = c, func(k any) { c.OffsetUnset(k) }
	case *phparray.Array:
		c := e.Copy()
		element, unset = c, func(k any) { c.Delete(k) }
	default:
		return element
	}
	var walk func(v any)
	walk = func(v any) {
		if a, ok := v.(*phparray.Array); ok {
			for _, x := range a.Values() {
				walk(x)
			}
			return
		}
		unset(v)
	}
	for _, k := range keys {
		walk(k)
	}
	return element
}

// SuggestThemeHook is suggestThemeHook(): every theme hook of element gets the suggestion
// hook__suggestion added in front of it.
func SuggestThemeHook(element any, suggestion string) (any, error) {
	e, ok := element.(*phparray.Array)
	if element != nil && !ok {
		return nil, php.Throw("TypeError", "Drupal\\Core\\Template\\TwigExtension::suggestThemeHook(): Argument #1 ($element) must be of type ?array, %s given", php.TypeName(element))
	}
	if e == nil || !phparray.ToBool(e.Value("#theme")) {
		return element, nil
	}
	e = e.Copy()
	suggestion = strings.ReplaceAll(suggestion, "-", "_")
	hooks, ok := e.Value("#theme").(*phparray.Array)
	if !ok {
		hooks = phparray.List(e.Value("#theme"))
	}
	original := hooks.Values()
	out := phparray.New()
	for _, h := range original {
		out.Append(php.MustString(h) + "__" + suggestion)
	}
	for _, h := range original {
		out.Append(h)
	}
	e.Set("#theme", out)
	e.Delete("#printed")
	if c, ok := e.Value("#cache").(*phparray.Array); ok {
		if keys, ok := c.Value("keys").(*phparray.Array); ok {
			keys.Append(suggestion)
		}
	}
	return e, nil
}

// AddClass is addClass(): element's #attributes with the classes added.
func AddClass(element any, classes ...any) (*phparray.Array, error) {
	e, ok := element.(*phparray.Array)
	if !ok {
		return nil, php.Throw("TypeError", "Drupal\\Core\\Template\\TwigExtension::addClass(): Argument #1 ($element) must be of type array, %s given", php.TypeName(element))
	}
	e = e.Copy()
	attrs, _ := e.Value("#attributes").(*phparray.Array)
	attributes := NewAttribute(attrs)
	attributes.AddClass(classes...)
	e.Set("#attributes", attributes.ToArray())
	e.Delete("#printed")
	return e, nil
}

// SetAttribute is setAttribute(): element's #attributes with name set to value.
func SetAttribute(element any, name string, value any) (*phparray.Array, error) {
	e, ok := element.(*phparray.Array)
	if !ok {
		return nil, php.Throw("TypeError", "Drupal\\Core\\Template\\TwigExtension::setAttribute(): Argument #1 ($element) must be of type array, %s given", php.TypeName(element))
	}
	e = e.Copy()
	var attrs any = phparray.New()
	if v, ok := e.Get("#attributes"); ok && v != nil {
		attrs = v
	}
	merged, err := MergeCollections(attrs, NewAttribute(phparray.Of(name, value)))
	if err != nil {
		return nil, err
	}
	e.Set("#attributes", merged)
	e.Delete("#printed")
	return e, nil
}

// renderVarVisitor is TwigNodeVisitor: every print is wrapped in render_var(), except the first
// one after an escape, e or drupal_escape filter (whose output is already final). As in Drupal,
// the flag is kept on the visitor, across nodes and templates.
type renderVarVisitor struct {
	skip bool
}

func (v *renderVarVisitor) Enter(env *twig.Environment, n any) any { return n }

func (v *renderVarVisitor) Leave(env *twig.Environment, n any) any {
	switch node := n.(type) {
	case *twig.PrintNode:
		if v.skip {
			v.skip = false
			return node
		}
		line := node.Line()
		return twig.NewPrintNode(env.NewFunctionExpr("render_var", []twig.Arg{{Value: node.X}}, line), line)
	case *twig.FilterExpr:
		switch node.Name {
		case "escape", "e", "drupal_escape":
			v.skip = true
		}
	}
	return n
}

func (v *renderVarVisitor) Priority() int { return 256 }

// isZero is $arg === 0 || $arg === 0.0.
func isZero(v any) bool {
	switch x := v.(type) {
	case int64:
		return x == 0
	case int:
		return x == 0
	case float64:
		return x == 0
	}
	return false
}

// objectString converts an object with __toString() or toString(); other objects cannot be
// printed.
func objectString(v any) (string, error) {
	switch o := v.(type) {
	case php.StringConverter:
		return o.PHPString()
	case fmt.Stringer:
		return o.String(), nil
	}
	return "", php.Throw("Exception", "Object of type %s cannot be printed.", php.TypeName(v))
}

func toArray(v any) *phparray.Array {
	a, _ := v.(*phparray.Array)
	return a
}

func copyOrNew(a *phparray.Array) *phparray.Array {
	if a == nil {
		return phparray.New()
	}
	return a.Copy()
}

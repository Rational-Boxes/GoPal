package render

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// Render callbacks. In a render array a callback (#pre_render, #post_render, #lazy_builder,
// #access_callback) is one of these Go functions, or a string naming one in
// Renderer.Callbacks, as PHP names "Class::method".
type (
	// PreRenderFunc is a #pre_render callback: the element, changed.
	PreRenderFunc func(ctx context.Context, element *phparray.Array) (*phparray.Array, error)
	// PostRenderFunc is a #post_render callback: the element's rendered children, changed.
	PostRenderFunc func(ctx context.Context, children crender.Markup, element *phparray.Array) (crender.Markup, error)
	// LazyBuilderFunc is a #lazy_builder callback: the render array built from its arguments.
	LazyBuilderFunc func(ctx context.Context, args []any) (*phparray.Array, error)
	// AccessCallbackFunc is an #access_callback: TRUE, FALSE or an AccessResult.
	AccessCallbackFunc func(ctx context.Context, element *phparray.Array) (any, error)
)

// ThemeRenderer is ThemeManagerInterface::render(): the markup of a theme hook (a string or a
// list of candidate hooks), and false when no candidate is implemented.
type ThemeRenderer interface {
	RenderHook(ctx context.Context, hook any, variables *phparray.Array) (markup crender.Markup, implemented bool, err error)
}

// ElementInfo is ElementInfoManagerInterface::getInfo(): the default properties of an element
// type (empty for an unknown type).
type ElementInfo interface {
	Info(ctx context.Context, elementType string) *phparray.Array
}

// Renderer is Drupal\Core\Render\Renderer: turns render arrays into markup, bubbling their
// cacheability and attachments to the enclosing element.
//
// Placeholders are replaced by renderRoot(); the placeholder strategies (BigPipe) are not
// ported, so every placeholder is replaced in the response itself.
type Renderer struct {
	// Debug is the renderer.config debug parameter: render cached elements are wrapped in
	// HTML comments describing their cacheability.
	Debug       bool
	Theme       ThemeRenderer
	ElementInfo ElementInfo
	// Callbacks holds the callbacks render arrays name with a string.
	Callbacks map[string]any
	// RequiredCacheContexts is the renderer.config required_cache_contexts parameter.
	RequiredCacheContexts []string
	// AutoPlaceholderConditions is renderer.config auto_placeholder_conditions; nil disables
	// automatic placeholdering.
	AutoPlaceholderConditions *AutoPlaceholderConditions
	// RenderCache caches elements with #cache keys; nil renders them every time.
	RenderCache RenderCacheInterface
}

type renderContextKey struct{}

type renderState struct {
	context       *RenderContext
	renderingRoot bool
}

// RenderContext is Drupal\Core\Render\RenderContext: a stack of bubbleable metadata, one frame
// per element being rendered.
type RenderContext struct {
	stack []*BubbleableMetadata
}

// NewRenderContext is new RenderContext().
func NewRenderContext() *RenderContext { return &RenderContext{} }

func (c *RenderContext) push(m *BubbleableMetadata) { c.stack = append(c.stack, m) }

func (c *RenderContext) pop() *BubbleableMetadata {
	m := c.stack[len(c.stack)-1]
	c.stack = c.stack[:len(c.stack)-1]
	return m
}

// Len is count().
func (c *RenderContext) Len() int { return len(c.stack) }

// IsEmpty is isEmpty().
func (c *RenderContext) IsEmpty() bool { return len(c.stack) == 0 }

// Pop is pop(): the top frame.
func (c *RenderContext) Pop() *BubbleableMetadata { return c.pop() }

// Update is RenderContext::update(): element's metadata merged into the top frame, and the
// result applied to element.
func (c *RenderContext) Update(element *phparray.Array) {
	frame := c.pop()
	updated := BubbleableMetadataFromRenderArray(element).Merge(frame)
	updated.ApplyTo(element)
	c.push(updated)
}

// Bubble is RenderContext::bubble(): the top frame merged into the one below it.
func (c *RenderContext) Bubble() {
	if len(c.stack) == 1 {
		return
	}
	current := c.pop()
	parent := c.pop()
	c.push(current.Merge(parent))
}

// errNoContext is the LogicException render() raises outside a render context.
var errNoContext = fmt.Errorf("%w: Render context is empty, because render() was called outside of a renderRoot() or renderInIsolation() call. Use renderInIsolation()/renderRoot() or #lazy_builder/#pre_render instead.", ErrLogic)

func stateFrom(ctx context.Context) *renderState {
	s, _ := ctx.Value(renderContextKey{}).(*renderState)
	return s
}

// HasRenderContext is hasRenderContext().
func (r *Renderer) HasRenderContext(ctx context.Context) bool {
	s := stateFrom(ctx)
	return s != nil && s.context != nil
}

// ExecuteInRenderContext is executeInRenderContext(): fn runs with rc as the current render
// context; ctx passed to fn carries it.
func (r *Renderer) ExecuteInRenderContext(ctx context.Context, rc *RenderContext, fn func(ctx context.Context) error) error {
	prev := stateFrom(ctx)
	s := &renderState{context: rc}
	if prev != nil {
		s.renderingRoot = prev.renderingRoot
	}
	return fn(context.WithValue(ctx, renderContextKey{}, s))
}

// RenderRoot is renderRoot(): elements rendered in their own render context, as the root of a
// response. Nested calls are an error, since they would keep attachments from bubbling.
func (r *Renderer) RenderRoot(ctx context.Context, elements *phparray.Array) (crender.Markup, error) {
	if elements == nil || elements.Len() == 0 {
		return CreateMarkup(""), nil
	}
	if s := stateFrom(ctx); s != nil && s.renderingRoot {
		return nil, fmt.Errorf("%w: A stray renderRoot() invocation is causing bubbling of attached assets to break.", ErrLogic)
	}
	ctx = context.WithValue(ctx, renderContextKey{}, &renderState{renderingRoot: true})
	out, err := r.RenderInIsolation(ctx, elements)
	if err != nil || out.String() == "" {
		return CreateMarkup(""), err
	}
	return markupOf(elements.Value("#markup")), nil
}

// RenderInIsolation is renderInIsolation(): elements rendered in a new render context, so
// nothing bubbles beyond them.
func (r *Renderer) RenderInIsolation(ctx context.Context, elements *phparray.Array) (crender.Markup, error) {
	rc := NewRenderContext()
	var out crender.Markup
	err := r.ExecuteInRenderContext(ctx, rc, func(ctx context.Context) error {
		var err error
		out, err = r.doRenderRoot(ctx, elements, rc)
		return err
	})
	if err != nil {
		return nil, err
	}
	return CreateMarkup(out), nil
}

// Render is render(): elements rendered within the current render context, into which their
// metadata bubbles. elements is changed as in PHP (#markup, #printed, #children, ...).
func (r *Renderer) Render(ctx context.Context, elements *phparray.Array) (crender.Markup, error) {
	if elements == nil {
		return CreateMarkup(""), nil
	}
	s := stateFrom(ctx)
	if s == nil || s.context == nil {
		return nil, errNoContext
	}
	return r.doRender(ctx, elements, s.context)
}

func (r *Renderer) doRenderRoot(ctx context.Context, elements *phparray.Array, rc *RenderContext) (crender.Markup, error) {
	if elements.Len() == 0 {
		return CreateMarkup(""), nil
	}
	c := cacheProps(elements)
	if v, ok := c.Get("contexts"); ok && v != nil {
		c.Set("contexts", stringsArray(cache.MergeContexts(toStrings(v), r.RequiredCacheContexts)))
	} else {
		c.Set("contexts", stringsArray(r.RequiredCacheContexts))
	}
	out, err := r.doRender(ctx, elements, rc)
	if err != nil || out.String() == "" {
		return out, err
	}
	if err := r.replacePlaceholders(ctx, elements); err != nil {
		return nil, err
	}
	return markupOf(elements.Value("#markup")), nil
}

func (r *Renderer) doRender(ctx context.Context, elements *phparray.Array, _ *RenderContext) (crender.Markup, error) {
	empty := CreateMarkup("")
	if elements.Len() == 0 {
		return empty, nil
	}
	var renderStart time.Time
	if r.Debug {
		renderStart = time.Now()
	}
	if !isset(elements, "#access") && isset(elements, "#access_callback") {
		access, err := r.callAccess(ctx, elements.Value("#access_callback"), elements)
		if err != nil {
			return nil, err
		}
		elements.Set("#access", access)
	}
	if isset(elements, "#access") {
		switch access := elements.Value("#access").(type) {
		case AccessResult:
			if dep, ok := access.(cache.Dependency); ok {
				addCacheableDependency(elements, dep)
			}
			if !access.IsAllowed() {
				s := stateFrom(ctx)
				if s == nil || s.context == nil {
					return nil, errNoContext
				}
				s.context.push(NewBubbleableMetadata())
				s.context.Update(elements)
				s.context.Bubble()
				return empty, nil
			}
		case bool:
			if !access {
				return empty, nil
			}
		}
	}
	if phparray.ToBool(elements.Value("#printed")) {
		return empty, nil
	}
	s := stateFrom(ctx)
	if s == nil || s.context == nil {
		return nil, errNoContext
	}
	rc := s.context
	rc.push(NewBubbleableMetadata())

	c := cacheProps(elements)
	if isset(c, "keys") {
		if v, ok := c.Get("contexts"); ok && v != nil {
			c.Set("contexts", stringsArray(cache.MergeContexts(toStrings(v), r.RequiredCacheContexts)))
		} else {
			c.Set("contexts", stringsArray(r.RequiredCacheContexts))
		}
	}
	if c.Len() == 0 {
		elements.Delete("#cache")
	}
	if r.RenderCache != nil && isset(c, "keys") && (!phparray.ToBool(elements.Value("#create_placeholder")) || !requestIsCacheable(ctx)) {
		cached, err := r.RenderCache.Get(ctx, elements)
		if err != nil {
			return nil, err
		}
		if cached != nil {
			replaceContents(elements, cached)
			if m, ok := elements.Value("#markup").(string); ok {
				elements.Set("#markup", CreateMarkup(m))
			}
			// Add debug output to the renderable array on cache hit.
			if r.Debug {
				addDebugOutput(elements, true, nil, 0)
			}
			rc.Update(elements)
			rc.Bubble()
			return markupOf(elements.Value("#markup")), nil
		}
	}
	pre := phparray.New()
	for _, k := range []string{"#cache", "#lazy_builder", "#lazy_builder_preview", "#placeholder_strategy_denylist", "#create_placeholder"} {
		if v, ok := elements.Get(k); ok {
			pre.Set(k, copyValue(v))
		}
	}

	r.loadElementDefaults(ctx, elements)
	if isset(elements, "#lazy_builder") {
		if err := checkLazyBuilder(elements); err != nil {
			return nil, err
		}
	}
	if canCreatePlaceholder(elements) && r.shouldAutomaticallyPlaceholder(elements) {
		elements.Set("#create_placeholder", true)
	}
	// On uncacheable requests (form submissions) placeholders are rendered in place.
	if elements.Value("#create_placeholder") == true && requestIsCacheable(ctx) {
		if !isset(elements, "#lazy_builder") {
			return nil, fmt.Errorf("%w: When #create_placeholder is set, a #lazy_builder callback must be present as well.", ErrLogic)
		}
		placeholder, err := CreatePlaceholder(elements)
		if err != nil {
			return nil, err
		}
		replaceContents(elements, placeholder)
	}
	if isset(elements, "#lazy_builder") {
		lb := elements.Value("#lazy_builder").(*phparray.Array)
		args, _ := lb.Value(int64(1)).(*phparray.Array)
		newElements, err := r.callLazyBuilder(ctx, lb.Value(int64(0)), args)
		if err != nil {
			return nil, err
		}
		r.loadElementDefaults(ctx, newElements)
		meta := cache.CreateFromRenderArray(propsOf(elements)).Merge(cache.CreateFromRenderArray(propsOf(newElements)))
		applyCacheable(meta, newElements)
		if keys, ok := cacheProps(elements).Get("keys"); ok && keys != nil {
			cacheProps(newElements).Set("keys", keys)
		}
		replaceContents(elements, newElements)
		elements.Set("#lazy_builder_built", true)
	}
	if pre, ok := elements.Value("#pre_render").(*phparray.Array); ok {
		for _, cb := range pre.Values() {
			out, err := r.callPreRender(ctx, cb, elements)
			if err != nil {
				return nil, err
			}
			replaceContents(elements, out)
		}
	}
	if isset(elements, "#markup") || isset(elements, "#plain_text") {
		ensureMarkupIsSafe(elements)
	}
	c = cacheProps(elements)
	if !isset(c, "tags") {
		c.Set("tags", phparray.New())
	}
	if !isset(c, "max-age") {
		c.Set("max-age", int64(cache.Permanent))
	}
	if !isset(elements, "#attached") {
		elements.Set("#attached", phparray.New())
	}
	if phparray.ToBool(elements.Value("#printed")) {
		rc.Update(elements)
		rc.Bubble()
		return empty, nil
	}
	// #states needs FormHelper::processStates(), which arrives with the Form API.
	children, err := Children(elements, true)
	if err != nil {
		return nil, err
	}
	if !isset(elements, "#children") {
		elements.Set("#children", "")
	}
	themeImplemented := isset(elements, "#theme")
	for _, key := range []string{"#description", "#field_prefix", "#field_suffix"} {
		if v := elements.Value(key); phparray.ToBool(v) && isScalar(v) {
			elements.Set(key, xssFilterAdminIfUnsafe(v))
		}
	}
	if themeImplemented && !isset(elements, "#render_children") {
		if r.Theme == nil {
			return nil, fmt.Errorf("render: no theme manager to render #theme %v", elements.Value("#theme"))
		}
		out, implemented, err := r.Theme.RenderHook(ctx, elements.Value("#theme"), elements)
		if err != nil {
			return nil, err
		}
		if implemented {
			elements.Set("#children", out)
		} else {
			elements.Set("#children", false)
		}
		themeImplemented = implemented
	}
	if (!themeImplemented || isset(elements, "#render_children")) && !phparray.ToBool(elements.Value("#children")) {
		var b strings.Builder
		b.WriteString(stringOf(elements.Value("#children")))
		for _, key := range children {
			child, _ := elements.Value(key).(*phparray.Array)
			if child == nil {
				continue
			}
			out, err := r.doRender(ctx, child, rc)
			if err != nil {
				return nil, err
			}
			b.WriteString(out.String())
		}
		elements.Set("#children", MarkupValue(b.String()))
	}
	if !themeImplemented && isset(elements, "#markup") {
		elements.Set("#children", MarkupValue(stringOf(elements.Value("#markup"))+stringOf(elements.Value("#children"))))
	}
	if wrappers, ok := elements.Value("#theme_wrappers").(*phparray.Array); ok && !isset(elements, "#render_children") {
		for key, value := range wrappers.All() {
			wrapperElements := elements.Copy()
			var hook any
			if name, ok := key.(string); ok {
				hook = name
				if overrides, ok := value.(*phparray.Array); ok {
					for attr, override := range overrides.All() {
						wrapperElements.Set(attr, override)
					}
				}
			} else {
				hook = value
			}
			if r.Theme == nil {
				return nil, fmt.Errorf("render: no theme manager to render #theme_wrappers %v", hook)
			}
			out, implemented, err := r.Theme.RenderHook(ctx, hook, wrapperElements)
			if err != nil {
				return nil, err
			}
			if implemented {
				elements.Set("#children", out)
			} else {
				elements.Set("#children", false)
			}
		}
	}
	if post, ok := elements.Value("#post_render").(*phparray.Array); ok {
		for _, cb := range post.Values() {
			out, err := r.callPostRender(ctx, cb, markupOf(elements.Value("#children")), elements)
			if err != nil {
				return nil, err
			}
			elements.Set("#children", out)
		}
	}
	if isset(elements, "#render_children") {
		elements.Set("#markup", MarkupValue(stringOf(elements.Value("#children"))))
	} else {
		prefix, suffix := "", ""
		if isset(elements, "#prefix") {
			prefix = xssFilterAdminIfUnsafe(elements.Value("#prefix")).String()
		}
		if isset(elements, "#suffix") {
			suffix = xssFilterAdminIfUnsafe(elements.Value("#suffix")).String()
		}
		elements.Set("#markup", MarkupValue(prefix+stringOf(elements.Value("#children"))+suffix))
	}
	rc.Update(elements)
	if r.RenderCache != nil {
		preKeys, hasPre := cacheValue(pre, "keys")
		keys, has := cacheValue(elements, "keys")
		if hasPre && has {
			if !phparray.Identical(preKeys, keys) {
				return nil, fmt.Errorf("%w: Cache keys may not be changed after initial setup. Use the contexts property instead to bubble additional metadata.", ErrLogic)
			}
			if err := r.RenderCache.Set(ctx, elements, pre); err != nil {
				return nil, err
			}
			// Add debug output to the renderable array on cache miss.
			if r.Debug {
				addDebugOutput(elements, false, pre, time.Since(renderStart).Seconds())
			}
			// The element may have become a placeholder: bubble what it is now.
			rc.pop()
			rc.push(NewBubbleableMetadata())
			rc.Update(elements)
		}
	}
	rc.Bubble()
	elements.Set("#printed", true)
	return markupOf(elements.Value("#markup")), nil
}

// loadElementDefaults is loadElementDefaults(): $element += the element type's defaults.
func (r *Renderer) loadElementDefaults(ctx context.Context, element *phparray.Array) {
	if !isset(element, "#type") || phparray.ToBool(element.Value("#defaults_loaded")) || r.ElementInfo == nil {
		return
	}
	for k, v := range r.ElementInfo.Info(ctx, stringOf(element.Value("#type"))).All() {
		if !element.Has(k) {
			if a, ok := v.(*phparray.Array); ok {
				v = a.Copy()
			}
			element.Set(k, v)
		}
	}
}

// replacePlaceholders is replacePlaceholders(): every placeholder attached to elements is
// rendered in isolation and its markup substituted, status messages last.
func (r *Renderer) replacePlaceholders(ctx context.Context, elements *phparray.Array) error {
	attached, _ := elements.Value("#attached").(*phparray.Array)
	if attached == nil {
		return nil
	}
	placeholders, _ := attached.Value("placeholders").(*phparray.Array)
	if placeholders == nil || placeholders.Len() == 0 {
		return nil
	}
	var messages, others []any
	for placeholder, el := range placeholders.All() {
		pe, _ := el.(*phparray.Array)
		if pe != nil {
			if lb, ok := pe.Value("#lazy_builder").(*phparray.Array); ok && lb.Value(int64(0)) == `Drupal\Core\Render\Element\StatusMessages::renderMessages` {
				messages = append(messages, placeholder)
				continue
			}
		}
		others = append(others, placeholder)
	}
	for _, placeholder := range append(others, messages...) {
		if err := r.RenderPlaceholder(ctx, stringOf(placeholder), elements); err != nil {
			return err
		}
	}
	return nil
}

// RenderPlaceholder is renderPlaceholder(): the placeholder's element rendered in isolation, its
// markup substituted into elements' #markup and its metadata merged into elements.
func (r *Renderer) RenderPlaceholder(ctx context.Context, placeholder string, elements *phparray.Array) error {
	placeholders := elements.Value("#attached").(*phparray.Array).Value("placeholders").(*phparray.Array)
	pe, _ := placeholders.Value(placeholder).(*phparray.Array)
	if pe == nil {
		pe = phparray.New()
	}
	pe.Set("#create_placeholder", false)
	markup, err := r.RenderInIsolation(ctx, pe)
	if err != nil {
		return err
	}
	elements.Set("#markup", MarkupValue(strings.ReplaceAll(stringOf(elements.Value("#markup")), placeholder, markup.String())))
	merged := MergeBubbleableMetadata(elements, pe)
	replaceContents(elements, merged)
	if attached, ok := elements.Value("#attached").(*phparray.Array); ok {
		if ph, ok := attached.Value("placeholders").(*phparray.Array); ok {
			ph.Delete(placeholder)
		}
	}
	return nil
}

// MergeBubbleableMetadata is mergeBubbleableMetadata(): a with b's cacheability and attachments
// merged in.
func MergeBubbleableMetadata(a, b *phparray.Array) *phparray.Array {
	out := a.Copy()
	BubbleableMetadataFromRenderArray(a).Merge(BubbleableMetadataFromRenderArray(b)).ApplyTo(out)
	return out
}

func addCacheableDependency(elements *phparray.Array, dep cache.Dependency) {
	meta := cache.CreateFromRenderArray(propsOf(elements)).Merge(cache.CreateFromObject(dep))
	applyCacheable(meta, elements)
}

// AddCacheableDependency is addCacheableDependency(): dependency's cacheability merged into
// elements' #cache. A value that is not a cache.Dependency makes elements uncacheable.
func (r *Renderer) AddCacheableDependency(elements *phparray.Array, dependency any) {
	meta := cache.CreateFromRenderArray(propsOf(elements)).Merge(cache.CreateFromObject(dependency))
	applyCacheable(meta, elements)
}

// addDebugOutput is addDebugOutput(): elements' #markup wrapped in HTML comments describing
// the render cache hit or miss, the element's cacheability and, on a miss, its pre-bubbling
// cacheability and rendering time in seconds.
func addDebugOutput(elements *phparray.Array, isCacheHit bool, preBubbling *phparray.Array, renderTime float64) {
	markup := stringOf(elements.Value("#markup"))
	if markup == "" {
		return
	}
	hit := "No"
	if isCacheHit {
		hit = "Yes"
	}
	var b strings.Builder
	b.WriteString("<!-- START RENDERER -->")
	b.WriteString("\n<!-- CACHE-HIT: " + hit + " -->")
	for _, item := range []struct {
		name     string
		elements *phparray.Array
	}{{"CACHE", elements}, {"PRE-BUBBLING CACHE", preBubbling}} {
		var c *phparray.Array
		if item.elements != nil {
			c, _ = item.elements.Value("#cache").(*phparray.Array)
		}
		if c == nil {
			continue
		}
		for _, list := range []struct{ key, label string }{{"tags", "TAGS"}, {"contexts", "CONTEXTS"}, {"keys", "KEYS"}} {
			if values := toStrings(c.Value(list.key)); len(values) > 0 {
				b.WriteString("\n<!-- " + item.name + " " + list.label + ":")
				for _, v := range values {
					b.WriteString("\n   * " + v)
				}
				b.WriteString("\n-->")
			}
		}
		if maxAge := c.Value("max-age"); phparray.ToBool(maxAge) {
			b.WriteString("\n<!-- " + item.name + " MAX-AGE: " + stringOf(maxAge) + " -->")
		}
	}
	if renderTime != 0 {
		b.WriteString("\n<!-- RENDERING TIME: " + strconv.FormatFloat(renderTime, 'f', 9, 64) + " -->")
	}
	elements.Set("#markup", CreateMarkup(b.String()+"\n"+markup+"\n<!-- END RENDERER -->"))
}

func checkLazyBuilder(elements *phparray.Array) error {
	lb, ok := elements.Value("#lazy_builder").(*phparray.Array)
	if !ok {
		return fmt.Errorf("%w: The #lazy_builder property must have an array as a value.", ErrAssertion)
	}
	if lb.Len() != 2 {
		return fmt.Errorf("%w: The #lazy_builder property must have an array as a value, containing two values: the callback, and the arguments for the callback.", ErrAssertion)
	}
	args, ok := lb.Value(int64(1)).(*phparray.Array)
	if !ok {
		return fmt.Errorf("%w: The #lazy_builder argument for callback must have an array as a value.", ErrAssertion)
	}
	for _, v := range args.Values() {
		if v != nil && !isScalar(v) {
			return fmt.Errorf("%w: A #lazy_builder callback's context may only contain scalar values or NULL.", ErrAssertion)
		}
	}
	if kids, _ := Children(elements, false); len(kids) > 0 {
		names := make([]string, len(kids))
		for i, k := range kids {
			names[i] = fmt.Sprint(k)
		}
		return fmt.Errorf("%w: When a #lazy_builder callback is specified, no children can exist; all children must be generated by the #lazy_builder callback. You specified the following children: %s.", ErrAssertion, strings.Join(names, ", "))
	}
	supported := map[any]bool{"#lazy_builder": true, "#cache": true, "#create_placeholder": true, "#lazy_builder_preview": true,
		"#placeholder_strategy_denylist": true, "#preview": true, "#weight": true, "#printed": true}
	var extra []string
	for _, k := range elements.Keys() {
		if !supported[k] {
			extra = append(extra, fmt.Sprint(k))
		}
	}
	if len(extra) > 0 {
		return fmt.Errorf("%w: When a #lazy_builder callback is specified, no properties can exist; all properties must be generated by the #lazy_builder callback. You specified the following properties: %s.", ErrAssertion, strings.Join(extra, ", "))
	}
	return nil
}

// ---- callbacks ----------------------------------------------------------------------------

func (r *Renderer) resolve(kind string, cb any) (any, error) {
	if name, ok := cb.(string); ok {
		fn, found := r.Callbacks[name]
		if !found {
			// A fully qualified "\Class::method" names the same callable as "Class::method".
			fn, found = r.Callbacks[strings.TrimPrefix(name, `\`)]
		}
		if !found {
			return nil, fmt.Errorf("%w: Render %s callbacks must be methods of a class that implements \\Drupal\\Core\\Security\\TrustedCallbackInterface or be an anonymous function. The callback was %s. See https://www.drupal.org/node/2966725", ErrUntrustedCallback, kind, name)
		}
		return fn, nil
	}
	return cb, nil
}

// ErrUntrustedCallback is UntrustedCallbackException.
var ErrUntrustedCallback = fmt.Errorf("untrusted callback")

func (r *Renderer) callPreRender(ctx context.Context, cb any, element *phparray.Array) (*phparray.Array, error) {
	fn, err := r.resolve("#pre_render", cb)
	if err != nil {
		return nil, err
	}
	f, ok := fn.(PreRenderFunc)
	if !ok {
		if g, ok2 := fn.(func(context.Context, *phparray.Array) (*phparray.Array, error)); ok2 {
			f = g
		} else {
			return nil, fmt.Errorf("render: #pre_render callback %T is not a PreRenderFunc", fn)
		}
	}
	return f(ctx, element)
}

func (r *Renderer) callPostRender(ctx context.Context, cb any, children crender.Markup, element *phparray.Array) (crender.Markup, error) {
	fn, err := r.resolve("#post_render", cb)
	if err != nil {
		return nil, err
	}
	f, ok := fn.(PostRenderFunc)
	if !ok {
		if g, ok2 := fn.(func(context.Context, crender.Markup, *phparray.Array) (crender.Markup, error)); ok2 {
			f = g
		} else {
			return nil, fmt.Errorf("render: #post_render callback %T is not a PostRenderFunc", fn)
		}
	}
	return f(ctx, children, element)
}

func (r *Renderer) callLazyBuilder(ctx context.Context, cb any, args *phparray.Array) (*phparray.Array, error) {
	fn, err := r.resolve("#lazy_builder", cb)
	if err != nil {
		return nil, err
	}
	f, ok := fn.(LazyBuilderFunc)
	if !ok {
		if g, ok2 := fn.(func(context.Context, []any) (*phparray.Array, error)); ok2 {
			f = g
		} else {
			return nil, fmt.Errorf("render: #lazy_builder callback %T is not a LazyBuilderFunc", fn)
		}
	}
	var list []any
	if args != nil {
		list = args.Values()
	}
	out, err := f(ctx, list)
	if err == nil && out == nil {
		// A Go lazy builder cannot return a non-array, so gettype() is always NULL here.
		err = fmt.Errorf("%w: #lazy_builder callbacks must return a valid renderable array, got NULL from %s", ErrAssertion, callableToString(cb))
	}
	return out, err
}

// callableToString is Variable::callableToString(): a callback name as it is, a Go function
// by its type.
func callableToString(cb any) string {
	if name, ok := cb.(string); ok {
		return name
	}
	return fmt.Sprintf("%T", cb)
}

func (r *Renderer) callAccess(ctx context.Context, cb any, element *phparray.Array) (any, error) {
	fn, err := r.resolve("#access_callback", cb)
	if err != nil {
		return nil, err
	}
	f, ok := fn.(AccessCallbackFunc)
	if !ok {
		if g, ok2 := fn.(func(context.Context, *phparray.Array) (any, error)); ok2 {
			f = g
		} else {
			return nil, fmt.Errorf("render: #access_callback %T is not an AccessCallbackFunc", fn)
		}
	}
	return f(ctx, element)
}

// ---- markup safety ------------------------------------------------------------------------

// xssFilterAdminIfUnsafe is xssFilterAdminIfUnsafe(): markup as it is, anything else through
// Xss::filterAdmin().
func xssFilterAdminIfUnsafe(v any) crender.Markup {
	if m, ok := v.(crender.Markup); ok {
		return CreateMarkup(m)
	}
	return CreateMarkup(utility.XssFilterAdmin(stringOf(v), nil))
}

// ensureMarkupIsSafe is ensureMarkupIsSafe(): #plain_text escaped into #markup, or #markup
// filtered with #allowed_tags (the admin tags by default) unless it is markup.
func ensureMarkupIsSafe(elements *phparray.Array) {
	if isset(elements, "#plain_text") {
		elements.Set("#markup", MarkupValue(utility.Escape(stringOf(elements.Value("#plain_text")))))
		return
	}
	if _, ok := elements.Value("#markup").(crender.Markup); ok {
		return
	}
	tags := utility.XssAdminTags
	if allowed, ok := elements.Value("#allowed_tags").(*phparray.Array); ok {
		tags = toStrings(allowed)
	}
	elements.Set("#markup", MarkupValue(utility.XssFilter(stringOf(elements.Value("#markup")), tags, nil)))
}

// ---- helpers ------------------------------------------------------------------------------

// isset is isset($a[$key]).
func isset(a *phparray.Array, key any) bool {
	v, ok := a.Get(key)
	return ok && v != nil
}

func isScalar(v any) bool {
	switch v.(type) {
	case bool, int, int64, float64, string:
		return true
	}
	return false
}

// stringOf is (string) for the values render arrays hold.
func stringOf(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case fmt.Stringer:
		return x.String()
	case interface{ PHPString() (string, error) }:
		s, _ := x.PHPString()
		return s
	case bool:
		if x {
			return "1"
		}
		return ""
	}
	return phparray.ScalarString(v)
}

// markupOf is a value known to be markup or a string, as markup.
func markupOf(v any) crender.Markup {
	if m, ok := v.(crender.Markup); ok {
		return m
	}
	return CreateMarkup(stringOf(v))
}

// cacheProps returns elements['#cache'], creating it.
func cacheProps(elements *phparray.Array) *phparray.Array {
	c, ok := elements.Value("#cache").(*phparray.Array)
	if !ok {
		c = phparray.New()
		elements.Set("#cache", c)
	}
	return c
}

// replaceContents makes dst hold exactly src's entries, in src's order ($elements = $new).
func replaceContents(dst, src *phparray.Array) {
	if dst == src {
		return
	}
	snapshot := src.Copy()
	for _, k := range dst.Keys() {
		dst.Delete(k)
	}
	for k, v := range snapshot.All() {
		dst.Set(k, v)
	}
}

func toStrings(v any) []string {
	a, ok := v.(*phparray.Array)
	if !ok {
		return nil
	}
	out := make([]string, 0, a.Len())
	for _, x := range a.Values() {
		out = append(out, stringOf(x))
	}
	return out
}

func stringsArray(s []string) *phparray.Array {
	out := phparray.New()
	for _, x := range s {
		out.Append(x)
	}
	return out
}

// cacheValue is isset($elements['#cache'][key]) and its value.
func cacheValue(elements *phparray.Array, key string) (any, bool) {
	c, _ := elements.Value("#cache").(*phparray.Array)
	if c == nil {
		return nil, false
	}
	v, ok := c.Get(key)
	return v, ok && v != nil
}

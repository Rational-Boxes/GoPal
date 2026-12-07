package filter

import (
	"context"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/render"
)

// FilteredMarkup is Drupal\filter\Render\FilteredMarkup: text that went through a text
// format.
type FilteredMarkup struct{ s string }

// CreateFilteredMarkup is FilteredMarkup::create().
func CreateFilteredMarkup(v any) crender.Markup {
	switch x := v.(type) {
	case crender.Markup:
		return x
	case string:
		return &FilteredMarkup{s: x}
	case nil:
		return &FilteredMarkup{}
	}
	return &FilteredMarkup{s: phparray.ScalarString(v)}
}

// String is __toString().
func (m *FilteredMarkup) String() string { return m.s }

// SafeMarkup marks FilteredMarkup as MarkupInterface.
func (m *FilteredMarkup) SafeMarkup() {}

// Count is count(): strlen().
func (m *FilteredMarkup) Count() int { return len(m.s) }

// ProcessedTextClass is the processed_text element's class; PreRenderTextCallback the
// callable name of its #pre_render callback.
const (
	ProcessedTextClass    = `Drupal\filter\Element\ProcessedText`
	PreRenderTextCallback = ProcessedTextClass + "::preRenderText"
)

// ProcessedText is Drupal\filter\Element\ProcessedText (#type processed_text): text run
// through a text format's filters.
type ProcessedText struct {
	// ConfigFactory is \Drupal::configFactory().
	ConfigFactory *config.Factory
	// EntityTypes is entity_type.manager (FilterFormat::load()).
	EntityTypes entity.EntityTypeManagerInterface
	// Logger is \Drupal::logger('filter')->alert(); nil drops the messages.
	Logger func(ctx context.Context, message string, args map[string]any)
}

// ElementType is the element plugin: getInfo().
func (p *ProcessedText) ElementType() render.ElementType {
	return render.ElementType{Class: ProcessedTextClass, Info: ProcessedTextInfo}
}

// ProcessedTextInfo is getInfo().
func ProcessedTextInfo() *phparray.Array {
	return phparray.Of(
		"#text", "",
		"#format", nil,
		"#filter_types_to_skip", phparray.New(),
		"#langcode", "",
		"#pre_render", phparray.List(PreRenderTextCallback),
	)
}

// Callbacks are the element's callables by name, for render.Renderer.Callbacks.
func (p *ProcessedText) Callbacks() map[string]any {
	return map[string]any{PreRenderTextCallback: render.PreRenderFunc(p.PreRenderText)}
}

func (p *ProcessedText) alert(ctx context.Context, message string, args map[string]any) {
	if p.Logger != nil {
		p.Logger(ctx, message, args)
	}
}

// LoadFormat is FilterFormat::load($id) (nil when missing).
func LoadFormat(ctx context.Context, types entity.EntityTypeManagerInterface, id any) (*FilterFormat, error) {
	if types == nil || id == nil {
		return nil, nil
	}
	s, err := types.Storage("filter_format")
	if err != nil {
		return nil, err
	}
	e, err := s.Load(ctx, id)
	if err != nil || e == nil {
		return nil, err
	}
	f, _ := e.(*FilterFormat)
	return f, nil
}

// PreRenderText is preRenderText(): the element's #text filtered into #markup.
func (p *ProcessedText) PreRenderText(ctx context.Context, element *phparray.Array) (*phparray.Array, error) {
	formatID := element.Value("#format")
	var skip []int
	if a, ok := element.Value("#filter_types_to_skip").(*phparray.Array); ok {
		for _, v := range a.Values() {
			skip = append(skip, int(phparray.ToInt(v)))
		}
	}
	text := markupString(element.Value("#text"))
	langcode := phparray.ScalarString(element.Value("#langcode"))
	if formatID == nil {
		settings, err := p.ConfigFactory.Get(ctx, "filter.settings")
		if err != nil {
			return nil, err
		}
		formatID = settings.Get("fallback_format")
		// Ensure 'filter.settings' cacheability is respected.
		// adapt: *config.Config has cache tags only (contexts none, max-age permanent), so
		// its tags are added as addCacheableDependency() would.
		meta := render.BubbleableMetadataFromRenderArray(element)
		meta.AddCacheTags(settings.CacheTags())
		applyCacheability(meta.CacheableMetadata, element)
	}
	format, err := LoadFormat(ctx, p.EntityTypes, formatID)
	if err != nil {
		return nil, err
	}
	// If the requested text format doesn't exist or its disabled, the text cannot be
	// filtered.
	if format == nil || !format.Status() {
		message := "Missing text format: %format."
		if format != nil {
			message = "Disabled text format: %format."
		}
		p.alert(ctx, message, map[string]any{"%format": formatID})
		element.Set("#markup", "")
		if format != nil {
			c := cacheArray(element)
			c.Set("tags", stringsToArray(cache.MergeTags(arrayToStrings(c.Value("tags")), format.CacheTags())))
		}
		return element, nil
	}
	mustApply := func(f FilterInterface) bool {
		if !f.Filter().Status {
			return false
		}
		t := f.Type()
		// Prevent FilterInterface::TYPE_HTML_RESTRICTOR from being skipped.
		return t == TypeHTMLRestrictor || !slices.Contains(skip, t)
	}
	// Convert all Windows and Mac newlines to a single newline, so filters only need to
	// deal with one possibility.
	text = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text)
	filters, err := format.Filters()
	if err != nil {
		return nil, err
	}
	// Give filters a chance to escape HTML-like data such as code or formulas.
	for _, f := range filters {
		if mustApply(f) {
			text = f.Prepare(text, langcode)
		}
	}
	// Perform filtering.
	metadata := render.BubbleableMetadataFromRenderArray(element)
	for _, f := range filters {
		if mustApply(f) {
			result, err := f.Process(ctx, text, langcode)
			if err != nil {
				return nil, err
			}
			metadata = metadata.Merge(result.BubbleableMetadata)
			text = result.ProcessedText()
		}
	}
	element.Set("#markup", CreateFilteredMarkup(text))
	metadata.ApplyTo(element)
	c := cacheArray(element)
	c.Set("tags", stringsToArray(cache.MergeTags(arrayToStrings(c.Value("tags")), format.CacheTags())))
	return element, nil
}

// markupString is (string) $text.
func markupString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case interface{ String() string }:
		return x.String()
	}
	return phparray.ScalarString(v)
}

func cacheArray(element *phparray.Array) *phparray.Array {
	c, _ := element.Value("#cache").(*phparray.Array)
	if c == nil {
		c = phparray.New()
		element.Set("#cache", c)
	}
	return c
}

func applyCacheability(m *cache.CacheableMetadata, element *phparray.Array) {
	c := cacheArray(element)
	c.Set("contexts", stringsToArray(m.CacheContexts()))
	c.Set("tags", stringsToArray(m.CacheTags()))
	c.Set("max-age", int64(m.CacheMaxAge()))
}

func stringsToArray(list []string) *phparray.Array {
	out := phparray.New()
	for _, s := range list {
		out.Append(s)
	}
	return out
}

func arrayToStrings(v any) []string {
	a, _ := v.(*phparray.Array)
	if a == nil {
		return nil
	}
	out := make([]string, 0, a.Len())
	for _, x := range a.Values() {
		out = append(out, phparray.ScalarString(x))
	}
	return out
}

// Renderer is the part of the renderer service check_markup() and TextProcessed use.
type Renderer interface {
	RenderInIsolation(ctx context.Context, elements *phparray.Array) (crender.Markup, error)
}

// CheckMarkup is check_markup() (deprecated in Drupal 11.4): the processed_text element of
// text rendered in isolation. formatID nil is the fallback format.
func CheckMarkup(ctx context.Context, r Renderer, text string, formatID any, langcode string, filterTypesToSkip []int) (crender.Markup, error) {
	skip := phparray.New()
	for _, t := range filterTypesToSkip {
		skip.Append(int64(t))
	}
	build := phparray.Of(
		"#type", "processed_text",
		"#text", text,
		"#format", formatID,
		"#filter_types_to_skip", skip,
		"#langcode", langcode,
	)
	return r.RenderInIsolation(ctx, build)
}

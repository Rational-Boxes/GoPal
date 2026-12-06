package render

import (
	"context"
	"strings"
	"sync"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// RenderCacheInterface is Drupal\Core\Render\RenderCacheInterface.
type RenderCacheInterface interface {
	// Get returns the cached render array for elements, or nil.
	Get(ctx context.Context, elements *phparray.Array) (*phparray.Array, error)
	// Set caches elements, rendered; pre holds the element's properties before rendering.
	// It may replace elements' contents (with a placeholder).
	Set(ctx context.Context, elements, pre *phparray.Array) error
}

// VariationCacheFactory is VariationCacheFactoryInterface::get(): the cache of a bin.
type VariationCacheFactory func(bin string) *cache.VariationCache

// RenderCache is Drupal\Core\Render\RenderCache. Cached render arrays are copied on the way
// in and out, as PHP's backends serialize them.
type RenderCache struct {
	Bins VariationCacheFactory
}

// isElementCacheable is RenderCache::isElementCacheable().
func isElementCacheable(elements *phparray.Array) bool {
	c, _ := elements.Value("#cache").(*phparray.Array)
	if c == nil {
		return false
	}
	if v, ok := c.Get("max-age"); ok {
		if n, isInt := v.(int64); isInt && n == 0 {
			return false
		}
	}
	return isset(c, "keys")
}

func binOf(elements *phparray.Array) string {
	if b := propsOf(elements).Bin; b != "" {
		return b
	}
	return "render"
}

// isCacheableForCurrentHttpMethod is RenderCache::isCacheableForCurrentHttpMethod().
func isCacheableForCurrentHttpMethod(ctx context.Context, tags []string) bool {
	if requestIsCacheable(ctx) {
		return true
	}
	for _, tag := range tags {
		if strings.HasPrefix(tag, "CACHE_MISS_IF_UNCACHEABLE_HTTP_METHOD:") {
			return false
		}
	}
	return true
}

// Get is RenderCache::get().
func (rc *RenderCache) Get(ctx context.Context, elements *phparray.Array) (*phparray.Array, error) {
	if !isElementCacheable(elements) {
		return nil, nil
	}
	p := propsOf(elements)
	item, err := rc.Bins(binOf(elements)).Get(ctx, p.Keys, cache.CreateFromRenderArray(p))
	if err != nil || item == nil {
		return nil, err
	}
	if !isCacheableForCurrentHttpMethod(ctx, item.Tags) {
		return nil, nil
	}
	data, _ := item.Data.(*phparray.Array)
	if data == nil {
		return nil, nil
	}
	return data.Copy(), nil
}

// Set is RenderCache::set().
func (rc *RenderCache) Set(ctx context.Context, elements, pre *phparray.Array) error {
	if !requestIsCacheable(ctx) || !isElementCacheable(elements) {
		return nil
	}
	data := GetCacheableRenderArray(elements)
	cacheability := cache.CreateFromRenderArray(propsOf(data)).AddCacheTags([]string{"rendered"})
	return rc.Bins(binOf(elements)).Set(ctx, propsOf(elements).Keys, data.Copy(), cacheability, cache.CreateFromRenderArray(propsOf(pre)))
}

// GetCacheableRenderArray is RenderCache::getCacheableRenderArray(): the parts of a rendered
// element worth caching.
func GetCacheableRenderArray(elements *phparray.Array) *phparray.Array {
	c, _ := elements.Value("#cache").(*phparray.Array)
	if c == nil {
		c = phparray.New()
	}
	data := phparray.Of(
		"#markup", elements.Value("#markup"),
		"#attached", copyValue(elements.Value("#attached")),
		"#cache", phparray.Of(
			"contexts", copyValue(c.Value("contexts")),
			"tags", copyValue(c.Value("tags")),
			"max-age", c.Value("max-age"),
		),
	)
	if props, ok := elements.Value("#cache_properties").(*phparray.Array); ok && props.Len() > 0 {
		data.Set("#cache_properties", props.Copy())
		cacheable := phparray.New()
		for _, name := range props.Values() {
			if v, ok := elements.Get(name); ok {
				cacheable.Set(name, copyValue(v))
			}
		}
		children, _ := Children(cacheable, false)
		if len(children) > 0 {
			data.Set("#markup", "")
			for _, key := range children {
				child, _ := cacheable.Value(key).(*phparray.Array)
				var markup any
				if child != nil {
					markup = child.Value("#markup")
				}
				cacheable.Set(key, phparray.Of("#markup", CreateMarkup(stringOf(markup))))
			}
		}
		// $data += $cacheable_items: keys already in data win.
		for k, v := range cacheable.All() {
			if _, exists := data.Get(k); !exists {
				data.Set(k, v)
			}
		}
	}
	data.Set("#markup", CreateMarkup(stringOf(data.Value("#markup"))))
	return data
}

func copyValue(v any) any {
	if a, ok := v.(*phparray.Array); ok {
		return a.Copy()
	}
	return v
}

type placeholderResultsKey struct{}

// placeholderResults is PlaceholderingRenderCache's $placeholderResultsCache, which lives
// as long as a request.
type placeholderResults struct {
	mu      sync.Mutex
	results map[string]*phparray.Array
}

// WithPlaceholderResults starts the request's store of the placeholdered elements that
// PlaceholderingRenderCache found in the cache or cached. Without it, the cache keeps one
// store of its own, which suits one-request tests only.
func WithPlaceholderResults(ctx context.Context) context.Context {
	return context.WithValue(ctx, placeholderResultsKey{}, &placeholderResults{results: map[string]*phparray.Array{}})
}

// PlaceholderingRenderCache is Drupal\Core\Render\PlaceholderingRenderCache: a render cache
// that returns a placeholder for a cached element that should be placeholdered.
type PlaceholderingRenderCache struct {
	RenderCache
	// Conditions are renderer.config's auto_placeholder_conditions.
	Conditions *AutoPlaceholderConditions

	own placeholderResults
	// created, if set, sees every placeholder element createPlaceholderAndRemember() makes
	// (the tests' TestPlaceholderingRenderCache).
	created func(placeholder *phparray.Array)
}

func (rc *PlaceholderingRenderCache) results(ctx context.Context) *placeholderResults {
	if r, ok := ctx.Value(placeholderResultsKey{}).(*placeholderResults); ok {
		return r
	}
	rc.own.mu.Lock()
	if rc.own.results == nil {
		rc.own.results = map[string]*phparray.Array{}
	}
	rc.own.mu.Unlock()
	return &rc.own
}

// Get is PlaceholderingRenderCache::get().
func (rc *PlaceholderingRenderCache) Get(ctx context.Context, elements *phparray.Array) (*phparray.Array, error) {
	if v, ok := elements.Get("#create_placeholder"); ok && v == false {
		cached, err := rc.fromPlaceholderResults(ctx, elements)
		if err != nil || cached != nil {
			return cached, err
		}
	}
	cached, err := rc.RenderCache.Get(ctx, elements)
	if err != nil || cached == nil {
		return nil, err
	}
	if canCreatePlaceholder(elements) && rc.Conditions.match(cached) {
		return rc.createPlaceholderAndRemember(ctx, cached, elements)
	}
	return cached, nil
}

// Set is PlaceholderingRenderCache::set().
func (rc *PlaceholderingRenderCache) Set(ctx context.Context, elements, pre *phparray.Array) error {
	if err := rc.RenderCache.Set(ctx, elements, pre); err != nil {
		return err
	}
	if !requestIsCacheable(ctx) {
		return nil
	}
	if canCreatePlaceholder(pre) && rc.Conditions.match(elements) {
		placeholder, err := rc.createPlaceholderAndRemember(ctx, GetCacheableRenderArray(elements), pre)
		if err != nil {
			return err
		}
		replaceContents(elements, placeholder)
	}
	return nil
}

func (rc *PlaceholderingRenderCache) createPlaceholderAndRemember(ctx context.Context, rendered, pre *phparray.Array) (*phparray.Array, error) {
	placeholder, err := CreatePlaceholder(pre)
	if err != nil {
		return nil, err
	}
	r := rc.results(ctx)
	r.mu.Lock()
	r.results[stringOf(placeholder.Value("#markup"))] = rendered.Copy()
	r.mu.Unlock()
	if rc.created != nil {
		rc.created(placeholder.Copy())
	}
	return placeholder, nil
}

func (rc *PlaceholderingRenderCache) fromPlaceholderResults(ctx context.Context, elements *phparray.Array) (*phparray.Array, error) {
	if !isset(elements, "#lazy_builder") {
		// Only a lazy-built element can have been placeholdered.
		return nil, nil
	}
	placeholder, err := CreatePlaceholder(elements)
	if err != nil {
		return nil, err
	}
	r := rc.results(ctx)
	r.mu.Lock()
	defer r.mu.Unlock()
	if cached, ok := r.results[stringOf(placeholder.Value("#markup"))]; ok {
		return cached.Copy(), nil
	}
	return nil, nil
}

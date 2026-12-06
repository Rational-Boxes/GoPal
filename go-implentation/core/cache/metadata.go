package cache

import "slices"

// Dependency is CacheableDependencyInterface.
type Dependency interface {
	CacheContexts() []string
	CacheTags() []string
	CacheMaxAge() int
}

// Props is a render element's #cache: keys, contexts, tags, max-age and bin. MaxAge nil means
// not set (Permanent).
type Props struct {
	Keys     []string
	Contexts []string
	Tags     []string
	MaxAge   *int
	Bin      string
}

// CacheableMetadata is Drupal\Core\Cache\CacheableMetadata (with
// RefinableCacheableDependencyTrait). The zero value is empty and Permanent.
type CacheableMetadata struct {
	contexts []string
	tags     []string
	// maxAge is stored as max-age+1, so the zero value means Permanent.
	maxAge int
}

var _ Dependency = (*CacheableMetadata)(nil)

// NewCacheableMetadata is `new CacheableMetadata()`.
func NewCacheableMetadata() *CacheableMetadata { return &CacheableMetadata{} }

// CacheContexts is getCacheContexts().
func (m *CacheableMetadata) CacheContexts() []string { return orEmpty(m.contexts) }

// CacheTags is getCacheTags().
func (m *CacheableMetadata) CacheTags() []string { return orEmpty(m.tags) }

// CacheMaxAge is getCacheMaxAge().
func (m *CacheableMetadata) CacheMaxAge() int { return m.maxAge - 1 }

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// SetCacheContexts is setCacheContexts().
func (m *CacheableMetadata) SetCacheContexts(contexts []string) *CacheableMetadata {
	m.contexts = slices.Clone(contexts)
	return m
}

// SetCacheTags is setCacheTags().
func (m *CacheableMetadata) SetCacheTags(tags []string) *CacheableMetadata {
	m.tags = slices.Clone(tags)
	return m
}

// SetCacheMaxAge is setCacheMaxAge(). PHP rejects non-integers; Go's type does.
func (m *CacheableMetadata) SetCacheMaxAge(maxAge int) *CacheableMetadata {
	m.maxAge = maxAge + 1
	return m
}

// Merge is merge(): a new object with both objects' cacheability.
func (m *CacheableMetadata) Merge(other *CacheableMetadata) *CacheableMetadata {
	r := &CacheableMetadata{maxAge: m.maxAge}
	switch {
	case len(m.contexts) == 0:
		r.contexts = slices.Clone(other.contexts)
	case len(other.contexts) == 0:
		r.contexts = slices.Clone(m.contexts)
	default:
		r.contexts = MergeContexts(m.contexts, other.contexts)
	}
	switch {
	case len(m.tags) == 0:
		r.tags = slices.Clone(other.tags)
	case len(other.tags) == 0:
		r.tags = slices.Clone(m.tags)
	default:
		r.tags = MergeTags(m.tags, other.tags)
	}
	r.SetCacheMaxAge(MergeMaxAges(m.CacheMaxAge(), other.CacheMaxAge()))
	return r
}

// AddCacheableDependency is addCacheableDependency(). An object that is not a Dependency makes
// the metadata uncacheable (Drupal 11 also raises a deprecation; Drupal 12 requires the
// interface).
func (m *CacheableMetadata) AddCacheableDependency(other any) *CacheableMetadata {
	d, ok := other.(Dependency)
	if !ok {
		return m.SetCacheMaxAge(0)
	}
	m.AddCacheContexts(d.CacheContexts())
	m.AddCacheTags(d.CacheTags())
	return m.MergeCacheMaxAge(d.CacheMaxAge())
}

// AddCacheContexts is addCacheContexts().
func (m *CacheableMetadata) AddCacheContexts(contexts []string) *CacheableMetadata {
	if len(contexts) > 0 {
		m.contexts = MergeContexts(m.contexts, contexts)
	}
	return m
}

// AddCacheTags is addCacheTags().
func (m *CacheableMetadata) AddCacheTags(tags []string) *CacheableMetadata {
	if len(tags) > 0 {
		m.tags = MergeTags(m.tags, tags)
	}
	return m
}

// MergeCacheMaxAge is mergeCacheMaxAge().
func (m *CacheableMetadata) MergeCacheMaxAge(maxAge int) *CacheableMetadata {
	return m.SetCacheMaxAge(MergeMaxAges(m.CacheMaxAge(), maxAge))
}

// ApplyTo is applyTo(): sets the contexts, tags and max-age of a render element's #cache.
func (m *CacheableMetadata) ApplyTo(p *Props) {
	p.Contexts = slices.Clone(m.CacheContexts())
	p.Tags = slices.Clone(m.CacheTags())
	maxAge := m.CacheMaxAge()
	p.MaxAge = &maxAge
}

// CreateFromRenderArray is createFromRenderArray(), given the element's #cache.
func CreateFromRenderArray(p Props) *CacheableMetadata {
	m := &CacheableMetadata{contexts: slices.Clone(p.Contexts), tags: slices.Clone(p.Tags)}
	if p.MaxAge != nil {
		return m.SetCacheMaxAge(*p.MaxAge)
	}
	return m
}

// CreateFromObject is createFromObject(): the object's cacheability, or uncacheable metadata
// for an object that is not a Dependency.
func CreateFromObject(object any) *CacheableMetadata {
	m := &CacheableMetadata{}
	d, ok := object.(Dependency)
	if !ok {
		return m.SetCacheMaxAge(0)
	}
	m.contexts = slices.Clone(d.CacheContexts())
	m.tags = slices.Clone(d.CacheTags())
	return m.SetCacheMaxAge(d.CacheMaxAge())
}

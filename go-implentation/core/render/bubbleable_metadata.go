package render

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// BubbleableMetadata is Drupal\Core\Render\BubbleableMetadata: cacheability plus attachments.
type BubbleableMetadata struct {
	*cache.CacheableMetadata
	attachments *phparray.Array
}

// NewBubbleableMetadata is new BubbleableMetadata().
func NewBubbleableMetadata() *BubbleableMetadata {
	return &BubbleableMetadata{CacheableMetadata: cache.NewCacheableMetadata(), attachments: phparray.New()}
}

// BubbleableMetadataFromRenderArray is createFromRenderArray(): build's #cache and #attached.
func BubbleableMetadataFromRenderArray(build *phparray.Array) *BubbleableMetadata {
	m := &BubbleableMetadata{CacheableMetadata: cache.CreateFromRenderArray(propsOf(build))}
	if a, ok := build.Value("#attached").(*phparray.Array); ok {
		m.attachments = a.Copy()
	} else {
		m.attachments = phparray.New()
	}
	return m
}

// Attachments is getAttachments().
func (m *BubbleableMetadata) Attachments() *phparray.Array { return m.attachments }

// SetAttachments is setAttachments().
func (m *BubbleableMetadata) SetAttachments(a *phparray.Array) *BubbleableMetadata {
	m.attachments = a
	return m
}

// AddAttachments is addAttachments().
func (m *BubbleableMetadata) AddAttachments(a *phparray.Array) *BubbleableMetadata {
	m.attachments = MergeAttachments(m.attachments, a)
	return m
}

// Merge is merge(): a new object with both objects' cacheability and attachments.
func (m *BubbleableMetadata) Merge(other *BubbleableMetadata) *BubbleableMetadata {
	out := &BubbleableMetadata{CacheableMetadata: m.CacheableMetadata.Merge(other.CacheableMetadata)}
	switch {
	case m.attachments.Len() == 0:
		out.attachments = other.attachments.Copy()
	case other.attachments.Len() == 0:
		out.attachments = m.attachments.Copy()
	default:
		out.attachments = MergeAttachments(m.attachments, other.attachments)
	}
	return out
}

// MergeCacheable is merge() with a CacheableMetadata operand that is not a BubbleableMetadata:
// only the cacheability is merged, and the result keeps this object's attachments (PHP's
// `clone $this`). Go has no overloading, so merge(CacheableMetadata) is a second method.
func (m *BubbleableMetadata) MergeCacheable(other *cache.CacheableMetadata) *BubbleableMetadata {
	return &BubbleableMetadata{CacheableMetadata: m.CacheableMetadata.Merge(other), attachments: m.attachments.Copy()}
}

// HasAttachments is AttachmentsInterface: an object carrying #attached assets.
type HasAttachments interface {
	Attachments() *phparray.Array
}

var _ HasAttachments = (*BubbleableMetadata)(nil)

// AddCacheableDependency is addCacheableDependency(): the other object's cacheability, and its
// attachments when it implements AttachmentsInterface.
func (m *BubbleableMetadata) AddCacheableDependency(other any) *BubbleableMetadata {
	m.CacheableMetadata.AddCacheableDependency(other)
	if a, ok := other.(HasAttachments); ok {
		m.AddAttachments(a.Attachments())
	}
	return m
}

// ApplyTo is applyTo(): build's #cache contexts, tags and max-age, and its #attached, set.
func (m *BubbleableMetadata) ApplyTo(build *phparray.Array) {
	applyCacheable(m.CacheableMetadata, build)
	build.Set("#attached", m.attachments.Copy())
}

// propsOf reads a render array's #cache.
func propsOf(build *phparray.Array) cache.Props {
	c, _ := build.Value("#cache").(*phparray.Array)
	if c == nil {
		return cache.Props{}
	}
	p := cache.Props{Keys: toStrings(c.Value("keys")), Contexts: toStrings(c.Value("contexts")), Tags: toStrings(c.Value("tags"))}
	if v, ok := c.Get("max-age"); ok && v != nil {
		n := int(phparray.ToInt(v))
		p.MaxAge = &n
	}
	if b, ok := c.Get("bin"); ok && b != nil {
		p.Bin = stringOf(b)
	}
	return p
}

// applyCacheable is CacheableMetadata::applyTo() on a render array.
func applyCacheable(m *cache.CacheableMetadata, build *phparray.Array) {
	c := cacheProps(build)
	c.Set("contexts", stringsArray(m.CacheContexts()))
	c.Set("tags", stringsArray(m.CacheTags()))
	c.Set("max-age", int64(m.CacheMaxAge()))
}

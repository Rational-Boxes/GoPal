package render

import (
	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache"
)

// GeneratedURL is Drupal\Core\GeneratedUrl: a generated URL with the bubbleable metadata its
// generation produced.
type GeneratedURL struct {
	*BubbleableMetadata
	generatedURL string
}

// NewGeneratedURL is new GeneratedUrl().
func NewGeneratedURL() *GeneratedURL {
	return &GeneratedURL{BubbleableMetadata: NewBubbleableMetadata()}
}

// GeneratedURL is getGeneratedUrl().
func (u *GeneratedURL) GeneratedURL() string { return u.generatedURL }

// SetGeneratedURL is setGeneratedUrl().
func (u *GeneratedURL) SetGeneratedURL(generatedURL string) *GeneratedURL {
	u.generatedURL = generatedURL
	return u
}

// BubbleableMetadataFromObject is BubbleableMetadata::createFromObject(): the object's
// cacheability (uncacheable for an object that is not a cache.Dependency) and, for an
// AttachmentsInterface object, its attachments.
func BubbleableMetadataFromObject(object any) *BubbleableMetadata {
	m := &BubbleableMetadata{CacheableMetadata: cache.CreateFromObject(object), attachments: phparray.New()}
	if a, ok := object.(HasAttachments); ok {
		m.attachments = a.Attachments()
	}
	return m
}

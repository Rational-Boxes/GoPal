package render

import (
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
)

// GeneratedLink is Drupal\Core\GeneratedLink: a link's HTML with the cacheability and
// attachments its generation produced. It is markup (MarkupInterface).
//
// Cacheability is kept as BubbleableMetadata keeps it until core/cache's metadata types are
// ported: cache contexts, tags, max-age (-1 is permanent) and attachments.
type GeneratedLink struct {
	link        string
	contexts    []string
	tags        []string
	maxAge      int64
	attachments *phparray.Array
}

// NewGeneratedLink is new GeneratedLink().
func NewGeneratedLink() *GeneratedLink {
	return &GeneratedLink{maxAge: -1, attachments: phparray.New()}
}

// GeneratedLink is getGeneratedLink().
func (l *GeneratedLink) GeneratedLink() string { return l.link }

// SetGeneratedLink is setGeneratedLink().
func (l *GeneratedLink) SetGeneratedLink(link string) *GeneratedLink { l.link = link; return l }

// AddCacheTags is addCacheTags(): the tags merged in, without duplicates.
func (l *GeneratedLink) AddCacheTags(tags ...string) *GeneratedLink {
	l.tags = mergeUnique(l.tags, tags)
	return l
}

// AddCacheContexts is addCacheContexts().
func (l *GeneratedLink) AddCacheContexts(contexts ...string) *GeneratedLink {
	l.contexts = mergeUnique(l.contexts, contexts)
	return l
}

// AddAttachments is addAttachments(): BubbleableMetadata::mergeAttachments() of the current and
// new attachments.
func (l *GeneratedLink) AddAttachments(attachments *phparray.Array) *GeneratedLink {
	l.attachments = MergeAttachments(l.attachments, attachments)
	return l
}

// Attachments is getAttachments().
func (l *GeneratedLink) Attachments() *phparray.Array { return l.attachments }

// ApplyTo is BubbleableMetadata::createFromObject($link)->applyTo($build).
func (l *GeneratedLink) ApplyTo(build *phparray.Array) {
	build.Set("#cache", phparray.Of(
		"contexts", stringList(l.contexts),
		"tags", stringList(l.tags),
		"max-age", l.maxAge,
	))
	build.Set("#attached", l.attachments.Copy())
}

// String is __toString(): the link's HTML.
func (l *GeneratedLink) String() string { return l.link }

// PHPString is __toString() for templates.
func (l *GeneratedLink) PHPString() (string, error) { return l.link, nil }

// SafeMarkup marks GeneratedLink as MarkupInterface.
func (l *GeneratedLink) SafeMarkup() {}

// ClassName is the PHP class.
func (l *GeneratedLink) ClassName() string { return `Drupal\Core\GeneratedLink` }

// Count is count(): the link's length in characters.
func (l *GeneratedLink) Count() int { return utf8.RuneCountInString(l.link) }

func mergeUnique(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range append(append([]string(nil), a...), b...) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func stringList(s []string) *phparray.Array {
	out := phparray.New()
	for _, x := range s {
		out.Append(x)
	}
	return out
}

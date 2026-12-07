package field

import (
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/render"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

// FieldFilteredMarkup is Drupal\Core\Field\FieldFilteredMarkup: field labels, descriptions
// and prefixes filtered to a small set of tags.
type FieldFilteredMarkup struct {
	str string
}

var _ render.Markup = (*FieldFilteredMarkup)(nil)

// CreateFieldFilteredMarkup is FieldFilteredMarkup::create(): "" for an empty string (PHP
// returns the string itself, not a markup object), otherwise the filtered and normalized
// markup. s is a string or a fmt.Stringer (MarkupInterface), which is filtered too.
func CreateFieldFilteredMarkup(s any) any {
	var str string
	switch v := s.(type) {
	case string:
		str = v
	case interface{ String() string }:
		str = v.String()
	case nil:
	default:
		str = phpString(v)
	}
	if str == "" {
		return ""
	}
	return &FieldFilteredMarkup{str: utility.Normalize(utility.XssFilter(str, FieldFilteredMarkupAllowedTags(), nil))}
}

// String is __toString().
func (m *FieldFilteredMarkup) String() string { return m.str }

// SafeMarkup marks the string as safe.
func (m *FieldFilteredMarkup) SafeMarkup() {}

// Count is count(): the length in characters.
func (m *FieldFilteredMarkup) Count() int { return utf8.RuneCountInString(m.str) }

// FieldFilteredMarkupAllowedTags is FieldFilteredMarkup::allowedTags().
func FieldFilteredMarkupAllowedTags() []string {
	return []string{"a", "b", "big", "code", "del", "em", "i", "ins", "pre", "q", "small", "span", "strong", "sub", "sup", "tt", "ol", "ul", "li", "p", "br", "img"}
}

// FieldFilteredMarkupDisplayAllowedTags is FieldFilteredMarkup::displayAllowedTags().
func FieldFilteredMarkupDisplayAllowedTags() string {
	return "<" + strings.Join(FieldFilteredMarkupAllowedTags(), "> <") + ">"
}

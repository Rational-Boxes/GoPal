package render

import (
	"encoding/json"
	"fmt"
	"unicode/utf8"

	crender "github.com/Rational-Boxes/GoPal/go-implentation/component/render"
)

// Markup is Drupal\Core\Render\Markup: a string marked safe for HTML output. Use it only for
// strings that are known to be safe; it does no filtering.
type Markup struct{ s string }

// CreateMarkup is Markup::create(): markup is returned as it is; anything else is converted to a
// string and wrapped. PHP returns the empty string itself for ""; Go returns an empty Markup,
// which prints the same.
func CreateMarkup(v any) crender.Markup {
	if m, ok := v.(crender.Markup); ok {
		return m
	}
	switch x := v.(type) {
	case string:
		return &Markup{s: x}
	case fmt.Stringer:
		return &Markup{s: x.String()}
	}
	return &Markup{s: fmt.Sprint(v)}
}

// String is __toString().
func (m *Markup) String() string { return m.s }

// PHPString is __toString() for templates.
func (m *Markup) PHPString() (string, error) { return m.s, nil }

// SafeMarkup marks Markup as MarkupInterface.
func (m *Markup) SafeMarkup() {}

// ClassName is the PHP class.
func (m *Markup) ClassName() string { return `Drupal\Core\Render\Markup` }

// Count is count(): the length in characters.
func (m *Markup) Count() int { return utf8.RuneCountInString(m.s) }

// MarshalJSON is jsonSerialize().
func (m *Markup) MarshalJSON() ([]byte, error) { return json.Marshal(m.s) }

// MarkupValue is Markup::create() as PHP returns it: markup as it is, "" for an empty string,
// a new Markup otherwise. Render arrays hold this value in #markup and #children, so an empty
// result is falsy in templates.
func MarkupValue(v any) any {
	if m, ok := v.(crender.Markup); ok {
		return m
	}
	m := CreateMarkup(v)
	if m.String() == "" {
		return ""
	}
	return m
}

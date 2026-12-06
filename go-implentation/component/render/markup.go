package render

import (
	"encoding/json"
	"fmt"
)

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// Markup is MarkupInterface: a string known to be safe for HTML output. The marker method
// keeps an arbitrary fmt.Stringer from being treated as safe. PHP's Countable (strlen) and
// JsonSerializable (the string) parts are Count and MarshalJSON on the concrete types.
type Markup interface {
	fmt.Stringer
	SafeMarkup()
}

// Args are placeholder arguments: "@name" (escaped unless the value is Markup), "%name"
// (escaped and wrapped in <em class="placeholder">) and ":name" (dangerous protocols
// stripped, then always escaped). Values are strings, Markup or fmt.Stringer.
type Args map[string]any

// FormattableMarkup is Drupal\Component\Render\FormattableMarkup.
type FormattableMarkup struct {
	str  string
	args Args
	// AllowedProtocols is what ":" placeholders keep; nil means
	// utility.DefaultAllowedProtocols. PHP reads UrlHelper's static list.
	AllowedProtocols []string
}

// NewFormattableMarkup is `new FormattableMarkup($string, $arguments)`.
func NewFormattableMarkup(str string, args Args) *FormattableMarkup {
	return &FormattableMarkup{str: str, args: args}
}

// Format is placeholderFormat(). PHP raises E_USER_WARNING for a placeholder that starts with
// neither "@", ":", "%" nor an alphanumeric character and leaves it unreplaced; Go returns
// that warning as the error, with the formatted string.
func (m *FormattableMarkup) Format() (string, error) { return "", nil }

// String is __toString(): Format without the warning.
func (m *FormattableMarkup) String() string { return "" }

// SafeMarkup marks FormattableMarkup as Markup.
func (m *FormattableMarkup) SafeMarkup() {}

// Count is count(): the byte length of the formatted string.
func (m *FormattableMarkup) Count() int { return 0 }

// MarshalJSON is jsonSerialize(): the formatted string.
func (m *FormattableMarkup) MarshalJSON() ([]byte, error) { return json.Marshal("") }

// HTMLEscapedText is Drupal\Component\Render\HtmlEscapedText: text escaped when output
// (htmlspecialchars with ENT_QUOTES | ENT_SUBSTITUTE). PHP also accepts a MarkupInterface,
// which it escapes too; Go callers pass its String().
type HTMLEscapedText struct {
	text string
}

// NewHTMLEscapedText is `new HtmlEscapedText($text)`.
func NewHTMLEscapedText(text string) *HTMLEscapedText { return &HTMLEscapedText{text: text} }

// String is __toString(): the escaped text.
func (h *HTMLEscapedText) String() string { return "" }

// SafeMarkup marks HTMLEscapedText as Markup.
func (h *HTMLEscapedText) SafeMarkup() {}

// Count is count(): the byte length of the unescaped text.
func (h *HTMLEscapedText) Count() int { return 0 }

// MarshalJSON is jsonSerialize(): the escaped text.
func (h *HTMLEscapedText) MarshalJSON() ([]byte, error) { return json.Marshal("") }

// PlainTextRenderFromHTML is PlainTextOutput::renderFromHtml(): tags stripped and entities
// decoded. PHP also accepts MarkupInterface; Go callers pass its String().
func PlainTextRenderFromHTML(html string) string { return "" }

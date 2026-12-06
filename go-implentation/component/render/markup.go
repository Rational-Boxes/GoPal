package render

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/utility"
)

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
//
// Placeholders are handled in sorted order (Go maps have none); PHP handles them in array
// order. Only the warnings' order can differ: every warning is returned, joined.
func (m *FormattableMarkup) Format() (string, error) {
	return PlaceholderFormat(m.str, m.args, m.AllowedProtocols)
}

// PlaceholderFormat is placeholderFormat($string, $args), for markup types that format
// another string (TranslatableMarkup formats its translation). allowedProtocols is what
// ":" placeholders keep; nil means utility.DefaultAllowedProtocols.
func PlaceholderFormat(str string, args Args, allowedProtocols []string) (string, error) {
	if len(args) == 0 {
		return str, nil
	}
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	replace := make(map[string]string, len(keys))
	var warnings []error
	for _, k := range keys {
		v := args[k]
		var first byte
		if k != "" {
			first = k[0]
		}
		switch first {
		case '@':
			replace[k] = placeholderEscape(v)
		case ':':
			replace[k] = utility.Escape(utility.StripDangerousProtocols(stringOf(v), allowedProtocols))
		case '%':
			replace[k] = `<em class="placeholder">` + placeholderEscape(v) + `</em>`
		default:
			if !isAlnum(first) {
				warnings = append(warnings, fmt.Errorf(`Placeholders must begin with one of the following "@", ":" or "%%", invalid placeholder (%s) with string: "%s"`, k, str))
			}
		}
	}
	return strtr(str, replace), errors.Join(warnings...)
}

// placeholderEscape is placeholderEscape(): Markup is kept, anything else escaped.
func placeholderEscape(v any) string {
	if mk, ok := v.(Markup); ok {
		return mk.String()
	}
	return utility.Escape(stringOf(v))
}

// stringOf is PHP's (string) cast of a placeholder value.
func stringOf(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		if x {
			return "1"
		}
		return ""
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return phparray.FloatString(x)
	case fmt.Stringer:
		return x.String()
	}
	return fmt.Sprint(v)
}

func isAlnum(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// strtr is PHP's strtr($string, $replace_pairs): at each position the longest matching key
// is replaced, and replaced text is not searched again. Empty keys are ignored.
func strtr(s string, pairs map[string]string) string {
	maxLen, minLen := 0, -1
	for k := range pairs {
		if k == "" {
			continue
		}
		maxLen = max(maxLen, len(k))
		if minLen < 0 || len(k) < minLen {
			minLen = len(k)
		}
	}
	if maxLen == 0 {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		matched := false
		for n := min(maxLen, len(s)-i); n >= minLen; n-- {
			if r, ok := pairs[s[i:i+n]]; ok {
				b.WriteString(r)
				i += n
				matched = true
				break
			}
		}
		if !matched {
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String()
}

// String is __toString(): Format without the warning.
func (m *FormattableMarkup) String() string {
	s, _ := m.Format()
	return s
}

// PHPString is __toString() for templates (core/twig): PHP only warns about a bad placeholder, so no error.
func (m *FormattableMarkup) PHPString() (string, error) { return m.String(), nil }

// SafeMarkup marks FormattableMarkup as Markup.
func (m *FormattableMarkup) SafeMarkup() {}

// Count is count(): mb_strlen() of the string before formatting.
func (m *FormattableMarkup) Count() int { return utf8.RuneCountInString(m.str) }

// MarshalJSON is jsonSerialize(): the formatted string.
func (m *FormattableMarkup) MarshalJSON() ([]byte, error) { return json.Marshal(m.String()) }

// HTMLEscapedText is Drupal\Component\Render\HtmlEscapedText: text escaped when output
// (htmlspecialchars with ENT_QUOTES | ENT_SUBSTITUTE). PHP also accepts a MarkupInterface,
// which it escapes too; Go callers pass its String().
type HTMLEscapedText struct {
	text string
}

// NewHTMLEscapedText is `new HtmlEscapedText($text)`.
func NewHTMLEscapedText(text string) *HTMLEscapedText { return &HTMLEscapedText{text: text} }

// String is __toString(): the escaped text.
func (h *HTMLEscapedText) String() string { return utility.Escape(h.text) }

// SafeMarkup marks HTMLEscapedText as Markup.
func (h *HTMLEscapedText) SafeMarkup() {}

// Count is count(): mb_strlen() of the unescaped text.
func (h *HTMLEscapedText) Count() int { return utf8.RuneCountInString(h.text) }

// MarshalJSON is jsonSerialize(): the escaped text.
func (h *HTMLEscapedText) MarshalJSON() ([]byte, error) { return json.Marshal(h.String()) }

// PlainTextRenderFromHTML is PlainTextOutput::renderFromHtml(): tags stripped and entities
// decoded. PHP also accepts MarkupInterface; Go callers pass its String().
func PlainTextRenderFromHTML(html string) string {
	return utility.DecodeEntities(utility.StripTags(html))
}

// PHPString is __toString() for templates (core/twig): PHP only warns about a bad placeholder, so no error.
func (h *HTMLEscapedText) PHPString() (string, error) { return h.String(), nil }

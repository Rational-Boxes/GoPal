package utility

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// Html is Drupal\Component\Utility\Html (Escape and DecodeEntities are in php_html.go). The PHP class keeps static state (seen IDs, the Ajax
// flag); in Gopal that state is per request, in HTMLIDs, so concurrent requests never share it.
//
// Normalize, Load, Serialize and TransformRootRelativeURLsToAbsolute are still skeletons: they
// need an HTML5 serializer that matches masterminds/html5's output.

// ErrAssertion corresponds to PHP's \AssertionError: a caller broke a documented precondition.
var ErrAssertion = errors.New("assertion failed")

// GetClass is Html::getClass(): prepares a string for use as a valid class name.
// PHP also accepts a MarkupInterface object; Go callers pass its String().
// PHP memoises the result in a static array; it is a pure function, so Go does not.
func GetClass(class string) string { return CleanCSSIdentifier(strings.ToLower(class)) }

// defaultCSSFilter is cleanCssIdentifier()'s default $filter.
var defaultCSSFilter = [][2]string{{" ", "-"}, {"_", "-"}, {"/", "-"}, {"[", "-"}, {"]", ""}}

var (
	cssInvalid     = regexp.MustCompile(`[^\x{002D}\x{0030}-\x{0039}\x{0041}-\x{005A}\x{005F}\x{0061}-\x{007A}\x{00A1}-\x{FFFF}]`)
	cssLeadDigit   = regexp.MustCompile(`^[0-9]`)
	cssLeadDashes  = regexp.MustCompile(`^(-[0-9])|^(--)`)
	idInvalid      = regexp.MustCompile(`[^A-Za-z0-9\-_]`)
	idRepeatedDash = regexp.MustCompile(`\-+`)
)

// CleanCSSIdentifier is Html::cleanCssIdentifier() with Drupal's default filter
// (' '→'-', '_'→'-', '/'→'-', '['→'-', ']'→”).
func CleanCSSIdentifier(identifier string) string {
	return CleanCSSIdentifierFilter(identifier, defaultCSSFilter)
}

// CleanCSSIdentifierFilter is Html::cleanCssIdentifier() with an explicit filter: ordered
// search/replace pairs, as PHP's array. An empty filter means no replacements.
func CleanCSSIdentifierFilter(identifier string, filter [][2]string) string {
	// Double underscores are kept (BEM) unless the filter replaces "__" itself.
	keepDouble := true
	for _, f := range filter {
		if f[0] == "__" {
			keepDouble = false
		}
	}
	replaced := false
	if keepDouble && strings.Contains(identifier, "__") {
		identifier = strings.ReplaceAll(identifier, "__", "##")
		replaced = true
	}
	// str_replace() with arrays applies each pair in turn to the result of the previous one.
	for _, f := range filter {
		if f[0] != "" {
			identifier = strings.ReplaceAll(identifier, f[0], f[1])
		}
	}
	if replaced {
		identifier = strings.ReplaceAll(identifier, "##", "__")
	}
	// preg_replace() with the u modifier returns NULL for invalid UTF-8, which (string) makes "".
	if !utf8.ValidString(identifier) {
		return ""
	}
	identifier = cssInvalid.ReplaceAllString(identifier, "")
	identifier = cssLeadDigit.ReplaceAllString(identifier, "_")
	return cssLeadDashes.ReplaceAllString(identifier, "__")
}

// GetID is Html::getId(): prepares a string for use as a valid HTML ID (not made unique).
func GetID(id string) string {
	id = strings.NewReplacer(" ", "-", "_", "-", "[", "-", "]", "").Replace(strings.ToLower(id))
	id = idInvalid.ReplaceAllString(id, "")
	return idRepeatedDash.ReplaceAllString(id, "-")
}

// HTMLIDs is the per-request state behind Html::getUniqueId(), setIsAjax() and resetSeenIds().
type HTMLIDs struct {
	seen map[string]int
	ajax bool
}

// NewHTMLIDs returns empty per-request ID state.
func NewHTMLIDs() *HTMLIDs { return &HTMLIDs{} }

// SetAjax is Html::setIsAjax(): on Ajax requests unique IDs get a random suffix.
func (h *HTMLIDs) SetAjax(ajax bool) { h.ajax = ajax }

// UniqueID is Html::getUniqueId().
func (h *HTMLIDs) UniqueID(id string) string {
	if h.ajax {
		return GetID(id) + "--" + RandomBytesBase64(8)
	}
	if h.seen == nil {
		h.seen = map[string]int{}
	}
	id = GetID(id)
	if n, ok := h.seen[id]; ok {
		n++
		h.seen[id] = n
		return id + "--" + strconv.Itoa(n)
	}
	h.seen[id] = 1
	return id
}

// Reset is Html::resetSeenIds().
func (h *HTMLIDs) Reset() { h.seen = nil }

// Normalize is Html::normalize(): parses and re-serializes an HTML fragment.
func Normalize(htmlText string) string { return "" }

// Load is Html::load(): parses an HTML fragment into a document whose body holds it.
func Load(htmlText string) *html.Node { return nil }

// Serialize is Html::serialize(): the inner HTML of the document's body.
func Serialize(doc *html.Node) string { return "" }

// TransformRootRelativeURLsToAbsolute is Html::transformRootRelativeUrlsToAbsolute().
// schemeAndHost must be a scheme and host only (for example "https://example.com");
// anything else returns ErrAssertion, where PHP raises \AssertionError.
func TransformRootRelativeURLsToAbsolute(htmlText, schemeAndHost string) (string, error) {
	return "", nil
}

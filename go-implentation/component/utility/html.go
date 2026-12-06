package utility

import (
	"errors"

	"golang.org/x/net/html"
)

// Html is Drupal\Component\Utility\Html. The PHP class keeps static state (seen IDs, the Ajax
// flag); in Gopal that state is per request, in HTMLIDs, so concurrent requests never share it.
//
// API SKELETON (Stage 1): signatures only. Bodies return zero values until Stage 2, so the
// ported tests compile and fail on their assertions.

// ErrAssertion corresponds to PHP's \AssertionError: a caller broke a documented precondition.
var ErrAssertion = errors.New("assertion failed")

// GetClass is Html::getClass(): prepares a string for use as a valid class name.
// PHP also accepts a MarkupInterface object; Go callers pass its String().
func GetClass(class string) string { return "" }

// CleanCSSIdentifier is Html::cleanCssIdentifier() with Drupal's default filter
// (' '→'-', '_'→'-', '/'→'-', '['→'-', ']'→”).
func CleanCSSIdentifier(identifier string) string { return "" }

// CleanCSSIdentifierFilter is Html::cleanCssIdentifier() with an explicit filter: ordered
// search/replace pairs, as PHP's array. An empty filter means no replacements.
func CleanCSSIdentifierFilter(identifier string, filter [][2]string) string { return "" }

// GetID is Html::getId(): prepares a string for use as a valid HTML ID (not made unique).
func GetID(id string) string { return "" }

// HTMLIDs is the per-request state behind Html::getUniqueId(), setIsAjax() and resetSeenIds().
type HTMLIDs struct {
	seen map[string]int
	ajax bool
}

// NewHTMLIDs returns empty per-request ID state.
func NewHTMLIDs() *HTMLIDs { return &HTMLIDs{} }

// SetAjax is Html::setIsAjax(): on Ajax requests unique IDs get a random suffix.
func (h *HTMLIDs) SetAjax(ajax bool) {}

// UniqueID is Html::getUniqueId().
func (h *HTMLIDs) UniqueID(id string) string { return "" }

// Reset is Html::resetSeenIds().
func (h *HTMLIDs) Reset() {}

// Normalize is Html::normalize(): parses and re-serializes an HTML fragment.
func Normalize(htmlText string) string { return "" }

// Load is Html::load(): parses an HTML fragment into a document whose body holds it.
func Load(htmlText string) *html.Node { return nil }

// Serialize is Html::serialize(): the inner HTML of the document's body.
func Serialize(doc *html.Node) string { return "" }

// DecodeEntities is Html::decodeEntities(): all HTML entities (including numerical ones)
// become UTF-8.
func DecodeEntities(text string) string { return "" }

// Escape is Html::escape(): htmlspecialchars(ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8').
func Escape(text string) string { return "" }

// TransformRootRelativeURLsToAbsolute is Html::transformRootRelativeUrlsToAbsolute().
// schemeAndHost must be a scheme and host only (for example "https://example.com");
// anything else returns ErrAssertion, where PHP raises \AssertionError.
func TransformRootRelativeURLsToAbsolute(htmlText, schemeAndHost string) (string, error) {
	return "", nil
}

package transliteration

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// PHPTransliteration is Drupal\Component\Transliteration\PhpTransliteration. Drupal's
// character tables are PHP files (data/x00.php …); Gopal compiles them into Go tables at
// build time (doc 14). Per-language overrides are read from the data directory as
// <langcode>.json, an object mapping a code point ("0x82") to its replacement; the format is
// provisional until the converter is written.
type PHPTransliteration struct {
	dataDirectory string
}

// New is `new PhpTransliteration($data_directory)`; "" means the built-in data.
func New(dataDirectory string) *PHPTransliteration {
	return &PHPTransliteration{dataDirectory: dataDirectory}
}

// RemoveDiacritics is removeDiacritics().
func (p *PHPTransliteration) RemoveDiacritics(s string) string { return "" }

// Transliterate is transliterate(): langcode selects overrides (path components such as
// "../" are stripped from it); unknown replaces characters with no transliteration; a
// maxLength of 0 means no limit (PHP's NULL), otherwise the result is cut at a word
// boundary when possible.
func (p *PHPTransliteration) Transliterate(s, langcode, unknown string, maxLength int) string {
	return ""
}

package utility

import "unicode/utf8"

// Unicode is Drupal\Component\Utility\Unicode: UTF-8 string helpers. Lengths are in
// characters (code points), as PHP's mb_* functions count them, unless named Bytes.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// Ucfirst is Unicode::ucfirst(): uppercases the first character.
func Ucfirst(text string) string { return "" }

// Lcfirst is Unicode::lcfirst(): lowercases the first character.
func Lcfirst(text string) string { return "" }

// Ucwords is Unicode::ucwords(): uppercases the first character of each word.
func Ucwords(text string) string { return "" }

// Truncate is Unicode::truncate(): truncates to maxLength characters, optionally on a word
// boundary (wordsafe, never shorter than minWordsafeLength) and with an ellipsis that
// counts toward maxLength.
func Truncate(text string, maxLength int, wordsafe, addEllipsis bool, minWordsafeLength int) string {
	return ""
}

// TruncateBytes is Unicode::truncateBytes(): at most length bytes, never splitting a
// character.
func TruncateBytes(text string, length int) string { return "" }

// ValidateUTF8 is Unicode::validateUtf8(): whether text is valid UTF-8. PHP tests
// preg_match('/^./us'), and PCRE checks the whole subject, rejecting surrogates and code points
// above U+10FFFF as utf8.ValidString does.
func ValidateUTF8(text string) bool { return utf8.ValidString(text) }

// ConvertToUTF8 is Unicode::convertToUtf8(): converts data from encoding to UTF-8. ok is
// false where PHP returns FALSE (unsupported encoding or conversion failure).
func ConvertToUTF8(data, encoding string) (converted string, ok bool) { return "", false }

// Strcasecmp is Unicode::strcasecmp(): case-insensitive comparison, <0, 0 or >0.
func Strcasecmp(a, b string) int { return 0 }

// EncodingFromBOM is Unicode::encodingFromBOM(): the encoding named by data's byte-order
// mark, or "" where PHP returns FALSE.
func EncodingFromBOM(data string) string { return "" }

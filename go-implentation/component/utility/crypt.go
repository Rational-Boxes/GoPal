package utility

// Crypt is Drupal\Component\Utility\Crypt.
//
// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// HashBase64 is Crypt::hashBase64(): URL-safe base64 of SHA-256, without padding.
func HashBase64(data string) string { return "" }

// HmacBase64 is Crypt::hmacBase64(): URL-safe base64 of HMAC-SHA-256, without padding.
// PHP rejects non-scalar arguments at run time; Go's types do that at compile time.
func HmacBase64(data, key string) string { return "" }

// RandomBytesBase64 is Crypt::randomBytesBase64(): count random bytes, URL-safe base64.
func RandomBytesBase64(count int) string { return "" }

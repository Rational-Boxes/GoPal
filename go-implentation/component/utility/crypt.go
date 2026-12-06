package utility

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// Crypt is Drupal\Component\Utility\Crypt.

// HashBase64 is Crypt::hashBase64(): URL-safe base64 of SHA-256, without padding.
func HashBase64(data string) string {
	sum := sha256.Sum256([]byte(data))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// HmacBase64 is Crypt::hmacBase64(): URL-safe base64 of HMAC-SHA-256, without padding.
// PHP rejects non-scalar arguments at run time; Go's types do that at compile time.
func HmacBase64(data, key string) string {
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte(data))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// RandomBytesBase64 is Crypt::randomBytesBase64(): count random bytes from a CSPRNG,
// URL-safe base64 without padding.
func RandomBytesBase64(count int) string {
	b := make([]byte, count)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand does not fail on supported platforms
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

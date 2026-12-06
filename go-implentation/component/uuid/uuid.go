package uuid

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
)

// ValidPattern is Uuid::VALID_PATTERN.
const ValidPattern = `[0-9a-f]{8}-([0-9a-f]{4}-){3}[0-9a-f]{12}`

var validRe = regexp.MustCompile(`^` + ValidPattern + `$`)

// Generator is UuidInterface. PHP has three implementations (Php, Pecl, Com) chosen by the
// available extensions; Gopal has one, backed by crypto/rand.
type Generator interface {
	Generate() string
}

// Random is the crypto/rand generator (PHP's Uuid\Php).
type Random struct{}

// Generate returns a random version 4 UUID in lower case, as Uuid\Php::generate() does.
func (Random) Generate() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err) // crypto/rand does not fail on supported platforms
	}
	b[6] = 0x40 | b[6]&0x0f // version 4
	b[8] = 0x80 | b[8]&0x3f // RFC 4122 variant
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

// IsValid is Uuid::isValid(): whether s matches ValidPattern exactly.
func IsValid(s string) bool { return validRe.MatchString(s) }

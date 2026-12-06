package uuid

// API SKELETON (Stage 1): bodies return zero values until Stage 2.

// ValidPattern is Uuid::VALID_PATTERN.
const ValidPattern = `[0-9a-f]{8}-([0-9a-f]{4}-){3}[0-9a-f]{12}`

// Generator is UuidInterface. PHP has three implementations (Php, Pecl, Com) chosen by the
// available extensions; Gopal has one, backed by crypto/rand.
type Generator interface {
	Generate() string
}

// Random is the crypto/rand generator (PHP's Uuid\Php).
type Random struct{}

// Generate returns a random version 4 UUID.
func (Random) Generate() string { return "" }

// IsValid is Uuid::isValid(): whether s matches ValidPattern exactly.
func IsValid(s string) bool { return false }

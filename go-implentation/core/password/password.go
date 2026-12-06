package password

import (
	"crypto/rand"
	"math/big"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// MaxLength is PasswordInterface::PASSWORD_MAX_LENGTH, in bytes.
const MaxLength = 512

// DefaultCost is PHP's default bcrypt cost (12 since PHP 8.4, the reference runtime).
const DefaultCost = 12

// Hasher is PasswordInterface.
type Hasher interface {
	Hash(password string) (hash string, ok bool)
	Check(password, hash string) bool
	NeedsRehash(hash string) bool
}

// PHPPassword is Drupal\Core\Password\PhpPassword with PASSWORD_BCRYPT (PASSWORD_DEFAULT on
// PHP 8): hashes are "$2y$" bcrypt strings, as password_hash() writes them, so hashes from a
// Drupal site verify unchanged (doc 08). Cost 0 means DefaultCost.
type PHPPassword struct {
	Cost int
}

var _ Hasher = PHPPassword{}

func (p PHPPassword) cost() int {
	if p.Cost == 0 {
		return DefaultCost
	}
	return p.Cost
}

// Hash is hash(): ok is false (PHP FALSE) for a password over MaxLength bytes. Like PHP's
// bcrypt, only the first 72 bytes count.
func (p PHPPassword) Hash(password string) (string, bool) {
	if len(password) > MaxLength {
		return "", false
	}
	h, err := bcrypt.GenerateFromPassword(truncate72(password), p.cost())
	if err != nil {
		return "", false
	}
	// Go writes the "$2a$" prefix; the algorithm is the same, and PHP writes "$2y$".
	return "$2y$" + string(h[4:]), true
}

// Check is check(): an empty hash never matches.
func (p PHPPassword) Check(password, hash string) bool {
	if len(password) > MaxLength || hash == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), truncate72(password)) == nil
}

// NeedsRehash is needsRehash(): PHP's password_needs_rehash() for PASSWORD_BCRYPT, true unless
// the hash is a "$2y$" bcrypt hash with the configured cost.
func (p PHPPassword) NeedsRehash(hash string) bool {
	if len(hash) != 60 || !strings.HasPrefix(hash, "$2y$") {
		return true
	}
	cost, err := bcrypt.Cost([]byte(hash))
	return err != nil || cost != p.cost()
}

// truncate72 matches PHP, which passes the whole password to crypt() where bcrypt reads at
// most 72 bytes; x/crypto rejects longer input instead.
func truncate72(password string) []byte {
	b := []byte(password)
	if len(b) > 72 {
		b = b[:72]
	}
	return b
}

// allowedChars is DefaultPasswordGenerator::$allowedChars (no look-alike characters).
const allowedChars = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// DefaultGenerator is DefaultPasswordGenerator.
type DefaultGenerator struct{}

// Generate is generate(): length characters from allowedChars, chosen with a CSPRNG like
// random_int() (PHP's default length is 10).
func (DefaultGenerator) Generate(length int) string {
	b := make([]byte, length)
	max := big.NewInt(int64(len(allowedChars)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			panic(err) // crypto/rand does not fail on supported platforms
		}
		b[i] = allowedChars[n.Int64()]
	}
	return string(b)
}

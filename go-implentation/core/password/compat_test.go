package password_test

// Not a ported Drupal test: it pins compatibility with PHP's password_hash() so hashes
// migrated from a Drupal site keep working (doc 08). The hashes were made with PHP 8.4.28 in
// reference-env.

import (
	"strings"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

func TestPHPHashCompat(t *testing.T) {
	h := password.PHPPassword{Cost: 5}
	// password_hash("correct horse €", PASSWORD_BCRYPT, ["cost" => 5])
	phpHash := "$2y$05$3tHYDKHkflUyiGi9fW.8zetD1GvGQ4fwmMHmuDNcZrHpuuMDz58jy"
	assert.True(t, h.Check("correct horse €", phpHash), "PHP hash verifies in Go")
	assert.False(t, h.Check("correct horse", phpHash))
	assert.False(t, h.NeedsRehash(phpHash))

	// password_hash(str_repeat("x", 80), PASSWORD_BCRYPT, ["cost" => 4]): PHP's bcrypt reads
	// 72 bytes, so any password sharing them matches.
	long := "$2y$04$Z5NiW/MQibIEMMtiSPaGH.wAHf2LBnjLWSHVXedgSM9IodaPa34gK"
	assert.True(t, h.Check(strings.Repeat("x", 80), long))
	assert.True(t, h.Check(strings.Repeat("x", 72)+"different", long))
	assert.True(t, h.NeedsRehash(long), "cost 4 needs a rehash at cost 5")

	goHash, ok := h.Hash("correct horse €")
	assert.True(t, ok)
	assert.True(t, strings.HasPrefix(goHash, "$2y$05$"), goHash)
	assert.Equal(t, 60, len(goHash))
}

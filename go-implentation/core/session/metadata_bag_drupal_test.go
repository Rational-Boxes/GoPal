// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/MetadataBagTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// MetadataBagTest_testStampNew ports:
//
//	public function testStampNew(): void {
//	  $metadata = new MetadataBag(new Settings([]));
//	  $metadata->setCsrfTokenSeed('a_cryptographically_secure_long_random_string_should_used_here');
//	  $metadata->stampNew();
//	  $this->assertNotEquals('a_cryptographically_secure_long_random_string_should_used_here', $metadata->getCsrfTokenSeed());
//	}
func MetadataBagTest_testStampNew(t *testing.T) {
	// adapt: new Settings([]) is a nil Settings, which gives the same defaults.
	metadata := session.NewMetadataBag(nil)
	metadata.SetCSRFTokenSeed("a_cryptographically_secure_long_random_string_should_used_here")
	metadata.StampNew()
	assert.NotEqual(t, "a_cryptographically_secure_long_random_string_should_used_here", metadata.CSRFTokenSeed())
}

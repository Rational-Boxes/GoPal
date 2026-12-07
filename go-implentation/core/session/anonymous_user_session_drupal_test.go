// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/AnonymousUserSessionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AnonymousUserSessionTest_testUserGetRoles ports:
//
//	public function testUserGetRoles(): void {
//	  $anonymous_user = new AnonymousUserSession();
//	  $this->assertEquals([RoleInterface::ANONYMOUS_ID], $anonymous_user->getRoles());
//	  $this->assertEquals([], $anonymous_user->getRoles(TRUE));
//	}
func AnonymousUserSessionTest_testUserGetRoles(t *testing.T) {
	anonymousUser := session.NewAnonymousUserSession()
	assert.Equal(t, []string{session.AnonymousRole}, anonymousUser.GetRoles(false))
	assert.Equal(t, []string{}, anonymousUser.GetRoles(true))
}

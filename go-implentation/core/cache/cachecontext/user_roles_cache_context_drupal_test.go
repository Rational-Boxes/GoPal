// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/UserRolesCacheContextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cachecontext_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
)

// UserRolesCacheContextTest_testCalculatedRole ports:
//
//	public function testCalculatedRole(): void {
//	  $current_user = $this->prophesize(AccountInterface::class);
//	  // Ensure the ID is not 1. This cache context gives user 1 a special
//	  // superuser value.
//	  $current_user->id()->willReturn(2);
//	  $current_user->getRoles()->willReturn(['role1', 'role2']);
//	  $cache_context = new UserRolesCacheContext($current_user->reveal());
//	  $this->assertSame('true', $cache_context->getContext('role1'));
//	  $this->assertSame('false', $cache_context->getContext('role-not-held'));
//	}
func UserRolesCacheContextTest_testCalculatedRole(t *testing.T) {
	testkit.TODO(t)
}

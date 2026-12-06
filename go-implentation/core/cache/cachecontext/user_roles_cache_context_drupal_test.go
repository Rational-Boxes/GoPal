// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Cache/Context/UserRolesCacheContextTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package cachecontext_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/cache/cachecontext"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// account is the prophesized AccountInterface.
type account struct {
	id    int64
	roles []string
}

func (a account) ID() int64                 { return a.id }
func (a account) Roles() []string           { return a.roles }
func (a account) IsAuthenticated() bool     { return a.id > 0 }
func (a account) HasPermission(string) bool { return false }
func (a account) DisplayName() string       { return "" }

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
	// Ensure the ID is not 1. This cache context gives user 1 a special superuser value.
	currentUser := account{id: 2, roles: []string{"role1", "role2"}}
	ctx := withRequest(&sdk.Request{User: currentUser})
	cacheContext := cachecontext.UserRoles{}
	got, err := cacheContext.Context(ctx, param("role1"))
	assert.NoError(t, err)
	assert.Equal(t, "true", got)
	got, err = cacheContext.Context(ctx, param("role-not-held"))
	assert.NoError(t, err)
	assert.Equal(t, "false", got)
}

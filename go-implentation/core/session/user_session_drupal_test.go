// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Session/UserSessionTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package session_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/sdk"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// createUserSession is UserSessionTest::createUserSession().
func createUserSession(rids []string, authenticated bool) *session.UserSession {
	first := session.AnonymousRole
	if authenticated {
		first = session.AuthenticatedRole
	}
	roles := phparray.List(first)
	for _, r := range rids {
		roles.Append(r)
	}
	return session.NewUserSession(phparray.Of("roles", roles))
}

// userSessionPermissionChecker is the prophesized PermissionCheckerInterface: it answers
// for the given account only.
type userSessionPermissionChecker struct {
	account sdk.Account
	answers map[string]bool
}

func (c *userSessionPermissionChecker) HasPermission(permission string, account sdk.Account) bool {
	return account == c.account && c.answers[permission]
}

// UserSessionTest_testHasPermission ports:
//
//	public function testHasPermission(): void {
//	  $user = $this->createUserSession();
//
//	  $permission_checker = $this->prophesize('Drupal\Core\Session\PermissionCheckerInterface');
//	  $permission_checker->hasPermission('example permission', $user)->willReturn(TRUE);
//	  $permission_checker->hasPermission('another example permission', $user)->willReturn(FALSE);
//
//	  $container = new ContainerBuilder();
//	  $container->set('permission_checker', $permission_checker->reveal());
//	  \Drupal::setContainer($container);
//
//	  $this->assertTrue($user->hasPermission('example permission'));
//	  $this->assertFalse($user->hasPermission('another example permission'));
//	}
func UserSessionTest_testHasPermission(t *testing.T) {
	user := createUserSession(nil, false)

	permissionChecker := &userSessionPermissionChecker{account: user, answers: map[string]bool{
		"example permission":         true,
		"another example permission": false,
	}}

	// adapt: the permission_checker service is the account's PermissionChecker field, not a
	// container lookup.
	user.PermissionChecker = permissionChecker

	assert.True(t, user.HasPermission("example permission"))
	assert.False(t, user.HasPermission("another example permission"))
}

// UserSessionTest_testUserGetRoles ports:
//
//	public function testUserGetRoles(): void {
//	  $user = $this->createUserSession(['role_two'], TRUE);
//	  $this->assertEquals([RoleInterface::AUTHENTICATED_ID, 'role_two'], $user->getRoles());
//	  $this->assertEquals(['role_two'], $user->getRoles(TRUE));
//	}
func UserSessionTest_testUserGetRoles(t *testing.T) {
	user := createUserSession([]string{"role_two"}, true)
	assert.Equal(t, []string{session.AuthenticatedRole, "role_two"}, user.GetRoles(false))
	assert.Equal(t, []string{"role_two"}, user.GetRoles(true))
}

// UserSessionTest_testHasRole ports:
//
//	public function testHasRole(): void {
//	  $user1 = $this->createUserSession(['role_one']);
//	  $user2 = $this->createUserSession(['role_one', 'role_two']);
//	  $user3 = $this->createUserSession(['role_two'], TRUE);
//	  $user4 = $this->createUserSession();
//
//	  $this->assertTrue($user1->hasRole('role_one'));
//	  $this->assertFalse($user2->hasRole('no role'));
//	  $this->assertTrue($user3->hasRole(RoleInterface::AUTHENTICATED_ID));
//	  $this->assertFalse($user3->hasRole(RoleInterface::ANONYMOUS_ID));
//	  $this->assertTrue($user4->hasRole(RoleInterface::ANONYMOUS_ID));
//	}
func UserSessionTest_testHasRole(t *testing.T) {
	user1 := createUserSession([]string{"role_one"}, false)
	user2 := createUserSession([]string{"role_one", "role_two"}, false)
	user3 := createUserSession([]string{"role_two"}, true)
	user4 := createUserSession(nil, false)

	assert.True(t, user1.HasRole("role_one"))
	assert.False(t, user2.HasRole("no role"))
	assert.True(t, user3.HasRole(session.AuthenticatedRole))
	assert.False(t, user3.HasRole(session.AnonymousRole))
	assert.True(t, user4.HasRole(session.AnonymousRole))
}

// UserSessionTest_testNamePropertyDeprecation ports:
//
//	#[IgnoreDeprecations]
//	public function testNamePropertyDeprecation(): void {
//	  $user = new UserSession([
//	    'name' => 'test',
//	  ]);
//	  $this->expectUserDeprecationMessage('Getting the name property is deprecated in drupal:11.3.0 and is removed from drupal:12.0.0. Use \Drupal\Core\Session\UserSession::getAccountName() instead. See https://www.drupal.org/node/3513856');
//	  self::assertEquals($user->name, $user->getAccountName());
//	  $this->expectUserDeprecationMessage('Checking for the name property is deprecated in drupal:11.3.0 and is removed from drupal:12.0.0. Use \Drupal\Core\Session\UserSession::getAccountName() instead. See https://www.drupal.org/node/3513856');
//	  self::assertTrue(isset($user->name));
//
//	  // Test setting the name property.
//	  $this->expectUserDeprecationMessage('Setting the name property is deprecated in drupal:11.3.0 and is removed from drupal:12.0.0. Set the name via the constructor when creating the UserSession instance. See https://www.drupal.org/node/3513856');
//	  $user->name = 'test new';
//	  $this->assertEquals('test new', $user->getAccountName());
//
//	  // Verify protected properties cannot be accessed.
//	  $this->expectExceptionMessage('Cannot access protected property mail in Drupal\Core\Session\UserSession');
//	  $user->mail;
//
//	  // Verify dynamic properties can be set and accessed.
//	  $user->foo = 'bar';
//	  $this->assertEquals('bar', $user->foo);
//	}
func UserSessionTest_testNamePropertyDeprecation(t *testing.T) {
	user := session.NewUserSession(phparray.Of("name", "test"))
	// adapt: $user->name is the exported Name field; reading and setting it raise no
	// deprecation in Go.
	assert.Equal(t, user.Name, user.AccountName())
	user.Name = "test new"
	assert.Equal(t, "test new", user.AccountName())
	testkit.Skip(t, "the rest checks PHP magic properties (__get/__isset/__set deprecations, protected and dynamic properties); Go's UserSession has exported fields and no dynamic properties")
}

// UserSessionTest_testGetLastAccessedTime ports:
//
//	public function testGetLastAccessedTime(): void {
//	  $user = new UserSession([
//	    'access' => '1234567890',
//	  ]);
//
//	  $this->assertSame(1234567890, $user->getLastAccessedTime());
//	}
func UserSessionTest_testGetLastAccessedTime(t *testing.T) {
	user := session.NewUserSession(phparray.Of("access", "1234567890"))

	assert.Same(t, int64(1234567890), user.LastAccessedTime())
}

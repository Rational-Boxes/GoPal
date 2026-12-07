// Ported from Drupal 11.4.14 core/modules/user/tests/src/Kernel/UserInstallTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package user_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UserInstallTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->container->get('module_handler')->loadInclude('user', 'install');
//	  $this->installEntitySchema('user');
//	  user_install();
//	}
func UserInstallTest_setUp(t *testing.T) {
	installUserEntitySchema(t)
	assert.NoError(t, user.Install(context.Background(), userStorage(t)))
}

// UserInstallTest_testUserInstall ports:
//
//	public function testUserInstall(): void {
//	  $user_ids = \Drupal::entityQuery('user')->sort('uid')->accessCheck(FALSE)->execute();
//	  $users = \Drupal::entityTypeManager()->getStorage('user')->loadMultiple($user_ids);
//	  $anon = $users[0];
//	  $admin = $users[1];
//	  $this->assertNotEmpty($anon->uuid(), 'Anon user has a UUID');
//	  $this->assertNotEmpty($admin->uuid(), 'Admin user has a UUID');
//
//	  // Test that the anonymous and administrators languages are equal to the
//	  // site's default language.
//	  $this->assertEquals('en', $anon->language()->getId());
//	  $this->assertEquals('en', $admin->language()->getId());
//
//	  // Test that the administrator is active.
//	  $this->assertTrue($admin->isActive());
//	  // Test that the anonymous user is blocked.
//	  $this->assertTrue($anon->isBlocked());
//	}
func UserInstallTest_testUserInstall(t *testing.T) {
	ctx := context.Background()
	q, err := userStorage(t).Query("AND")
	assert.NoError(t, err)
	ids, err := q.Sort("uid", "ASC", "").AccessCheck(false).Execute(ctx)
	assert.NoError(t, err)
	var idList []any
	for _, id := range ids.(*phparray.Array).Values() {
		idList = append(idList, id)
	}
	users, err := userStorage(t).LoadMultiple(ctx, idList)
	assert.NoError(t, err)
	assert.Equal(t, 2, len(users))
	anon, admin := users[0].(*user.User), users[1].(*user.User)
	assert.True(t, anon.UUID() != "", "Anon user has a UUID")
	assert.True(t, admin.UUID() != "", "Admin user has a UUID")

	// Test that the anonymous and administrators languages are equal to the site's
	// default language.
	assert.Equal(t, "en", anon.Language().ID())
	assert.Equal(t, "en", admin.Language().ID())

	// Test that the administrator is active.
	assert.True(t, admin.IsActive())
	// Test that the anonymous user is blocked.
	assert.True(t, anon.IsBlocked())
}

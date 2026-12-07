// Ported from Drupal 11.4.14 core/modules/user/tests/src/Kernel/UserAnonymousActivateTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package user_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UserAnonymousActivateTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->container->get('module_handler')->loadInclude('user', 'install');
//	  $this->installEntitySchema('user');
//	  user_install();
//	}
func UserAnonymousActivateTest_setUp(t *testing.T) {
	installUserEntitySchema(t)
	assert.NoError(t, user.Install(context.Background(), userStorage(t)))
}

// UserAnonymousActivateTest_testAnonymousActivate ports:
//
//	public function testAnonymousActivate(): void {
//	  $accountAnon = \Drupal::entityTypeManager()->getStorage('user')->load(0);
//
//	  // Test that the anonymous user is blocked.
//	  $this->assertTrue($accountAnon->isBlocked());
//
//	  // Test that the anonymous user cannot be activated.
//	  $this->expectException(\LogicException::class);
//	  $this->expectExceptionMessage('The anonymous user account should remain blocked at all times.');
//	  $accountAnon->activate();
//	}
func UserAnonymousActivateTest_testAnonymousActivate(t *testing.T) {
	accountAnon, err := userStorage(t).LoadUser(context.Background(), int64(0))
	assert.NoError(t, err)

	// Test that the anonymous user is blocked.
	assert.True(t, accountAnon.IsBlocked())

	// Test that the anonymous user cannot be activated.
	err = accountAnon.Activate()
	assert.ErrorIs(t, err, entity.ErrLogic)
	assert.ErrorContains(t, err, "The anonymous user account should remain blocked at all times.")
}

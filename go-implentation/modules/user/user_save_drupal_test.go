// Ported from Drupal 11.4.14 core/modules/user/tests/src/Kernel/UserSaveTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package user_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UserSaveTest_testExistingPasswordRemoval ports:
//
//	public function testExistingPasswordRemoval(): void {
//	  $this->installEntitySchema('user');
//
//	  /** @var \Drupal\user\Entity\User $user */
//	  $user = User::create(['name' => $this->randomMachineName()]);
//	  $user->save();
//	  $user->setExistingPassword('existing password');
//	  $this->assertNotNull($user->pass->existing);
//	  $user->save();
//	  $this->assertNull($user->pass->existing);
//	}
func UserSaveTest_testExistingPasswordRemoval(t *testing.T) {
	installUserEntitySchema(t)
	u := createUserEntity(t, phparray.Of("name", testkit.RandomMachineName(t, 8)))
	save(t, u)
	assert.NoError(t, u.SetExistingPassword("existing password"))
	pass, _ := u.Get("pass")
	assert.True(t, pass.Property("existing") != nil)
	save(t, u)
	assert.Nil(t, pass.Property("existing"))
}

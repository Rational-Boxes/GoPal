// Ported from Drupal 11.4.14 core/modules/user/tests/src/Kernel/UserSaveStatusTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package user_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/entity"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UserSaveStatusTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installEntitySchema('user');
//	}
func UserSaveStatusTest_setUp(t *testing.T) {
	installUserEntitySchema(t)
}

// UserSaveStatusTest_testUserSaveStatus ports:
//
//	public function testUserSaveStatus(): void {
//	  // Create a new user.
//	  $values = [
//	    'uid' => 1,
//	    'name' => $this->randomMachineName(),
//	  ];
//	  $user = User::create($values);
//
//	  // Test SAVED_NEW.
//	  $return = $user->save();
//	  $this->assertEquals(SAVED_NEW, $return, "User was saved with SAVED_NEW status.");
//
//	  // Test SAVED_UPDATED.
//	  $user->name = $this->randomMachineName();
//	  $return = $user->save();
//	  $this->assertEquals(SAVED_UPDATED, $return, "User was saved with SAVED_UPDATED status.");
//	}
func UserSaveStatusTest_testUserSaveStatus(t *testing.T) {
	// Create a new user.
	u := createUserEntity(t, phparray.Of("uid", int64(1), "name", testkit.RandomMachineName(t, 8)))

	// Test SAVED_NEW.
	assert.Equal(t, entity.SavedNew, save(t, u), "User was saved with SAVED_NEW status.")

	// Test SAVED_UPDATED.
	_, err := u.Set("name", testkit.RandomMachineName(t, 8), true)
	assert.NoError(t, err)
	assert.Equal(t, entity.SavedUpdated, save(t, u), "User was saved with SAVED_UPDATED status.")
}

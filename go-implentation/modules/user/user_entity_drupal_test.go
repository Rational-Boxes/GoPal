// Ported from Drupal 11.4.14 core/modules/user/tests/src/Kernel/UserEntityTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package user_test

import (
	"context"
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/session"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// UserEntityTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->installEntitySchema('user');
//	}
func UserEntityTest_setUp(t *testing.T) {
	installUserEntitySchema(t)
}

// UserEntityTest_testUserMethods ports:
//
//	public function testUserMethods(): void {
//	  $role_storage = $this->container->get('entity_type.manager')->getStorage('user_role');
//	  $role_storage->create(['id' => 'test_role_one', 'label' => 'Test role 1'])->save();
//	  $role_storage->create(['id' => 'test_role_two', 'label' => 'Test role 2'])->save();
//	  $role_storage->create(['id' => 'test_role_three', 'label' => 'Test role 3'])->save();
//
//	  $values = [
//	    'uid' => 1,
//	    'roles' => ['test_role_one'],
//	  ];
//	  $user = User::create($values);
//
//	  $this->assertTrue($user->hasRole('test_role_one'));
//	  $this->assertFalse($user->hasRole('test_role_two'));
//	  $this->assertEquals([RoleInterface::AUTHENTICATED_ID, 'test_role_one'], $user->getRoles());
//
//	  $account = $user->addRole('test_role_one');
//	  $this->assertSame($user, $account);
//	  $this->assertTrue($user->hasRole('test_role_one'));
//	  $this->assertFalse($user->hasRole('test_role_two'));
//	  $this->assertEquals([RoleInterface::AUTHENTICATED_ID, 'test_role_one'], $user->getRoles());
//
//	  $user->addRole('test_role_two');
//	  $this->assertTrue($user->hasRole('test_role_one'));
//	  $this->assertTrue($user->hasRole('test_role_two'));
//	  $this->assertEquals([RoleInterface::AUTHENTICATED_ID, 'test_role_one', 'test_role_two'], $user->getRoles());
//
//	  $account = $user->removeRole('test_role_three');
//	  $this->assertSame($user, $account);
//	  $this->assertTrue($user->hasRole('test_role_one'));
//	  $this->assertTrue($user->hasRole('test_role_two'));
//	  $this->assertEquals([RoleInterface::AUTHENTICATED_ID, 'test_role_one', 'test_role_two'], $user->getRoles());
//
//	  $user->removeRole('test_role_one');
//	  $this->assertFalse($user->hasRole('test_role_one'));
//	  $this->assertTrue($user->hasRole('test_role_two'));
//	  $this->assertEquals([RoleInterface::AUTHENTICATED_ID, 'test_role_two'], $user->getRoles());
//	}
func UserEntityTest_testUserMethods(t *testing.T) {
	for _, r := range []string{"one", "two", "three"} {
		save(t, createRole(t, phparray.Of("id", "test_role_"+r, "label", "Test role "+r)))
	}
	u := createUserEntity(t, phparray.Of("uid", int64(1), "roles", phparray.List("test_role_one")))
	assert.True(t, u.HasRole("test_role_one"))
	assert.False(t, u.HasRole("test_role_two"))
	assert.Equal(t, []string{session.AuthenticatedRole, "test_role_one"}, u.Roles())

	// adapt: addRole() and removeRole() return an error instead of $this.
	assert.NoError(t, u.AddRole("test_role_one"))
	assert.True(t, u.HasRole("test_role_one"))
	assert.False(t, u.HasRole("test_role_two"))
	assert.Equal(t, []string{session.AuthenticatedRole, "test_role_one"}, u.Roles())

	assert.NoError(t, u.AddRole("test_role_two"))
	assert.True(t, u.HasRole("test_role_one"))
	assert.True(t, u.HasRole("test_role_two"))
	assert.Equal(t, []string{session.AuthenticatedRole, "test_role_one", "test_role_two"}, u.Roles())

	assert.NoError(t, u.RemoveRole("test_role_three"))
	assert.True(t, u.HasRole("test_role_one"))
	assert.True(t, u.HasRole("test_role_two"))
	assert.Equal(t, []string{session.AuthenticatedRole, "test_role_one", "test_role_two"}, u.Roles())

	assert.NoError(t, u.RemoveRole("test_role_one"))
	assert.False(t, u.HasRole("test_role_one"))
	assert.True(t, u.HasRole("test_role_two"))
	assert.Equal(t, []string{session.AuthenticatedRole, "test_role_two"}, u.Roles())
}

// UserEntityTest_testUserValidation ports:
//
//	public function testUserValidation(): void {
//	  $user = User::create([]);
//	  foreach ($user as $field_name => $field) {
//	    if (!in_array($field_name, ['uid'])) {
//	      $user->$field_name->generateSampleItems();
//	    }
//	  }
//	  $violations = $user->validate();
//	  $this->assertFalse((bool) $violations->count());
//	}
func UserEntityTest_testUserValidation(t *testing.T) {
	u := createUserEntity(t, phparray.New())
	fields, err := u.Iterator()
	assert.NoError(t, err)
	for name, items := range fields.All() {
		if name == "uid" {
			continue
		}
		assert.NoError(t, items.(interface{ GenerateSampleItems(int) error }).GenerateSampleItems(1), name)
	}
	violations, err := u.Validate()
	assert.NoError(t, err)
	for _, v := range violations.All().Values() {
		t.Errorf("violation: %v", v)
	}
}

// UserEntityTest_testChainExistingPasswordMethod ports:
//
//	public function testChainExistingPasswordMethod(): void {
//	  /** @var \Drupal\user\Entity\User $user */
//	  $user = User::create([
//	    'name' => $this->randomMachineName(),
//	  ]);
//	  $user = $user->setExistingPassword('existing_pass');
//	  $this->assertInstanceOf(User::class, $user);
//	}
func UserEntityTest_testChainExistingPasswordMethod(t *testing.T) {
	u := createUserEntity(t, phparray.Of("name", testkit.RandomMachineName(t, 8)))
	// adapt: setExistingPassword() returns an error instead of $this; the instance check
	// is the compiler's.
	assert.NoError(t, u.SetExistingPassword("existing_pass"))
}

// UserEntityTest_testPasswordProperty ports:
//
//	#[IgnoreDeprecations]
//	public function testPasswordProperty(): void {
//	  /** @var \Drupal\user\Entity\User $user */
//	  $user = User::create([
//	    'name' => $this->randomMachineName(),
//	  ]);
//
//	  $user->password = 'password';
//
//	  $this->expectUserDeprecationMessage('Getting the password property is deprecated in drupal:11.4.0 and is removed from drupal:12.0.0. See https://www.drupal.org/node/3569185');
//	  $this->assertEquals('password', $user->password);
//	}
func UserEntityTest_testPasswordProperty(t *testing.T) {
	testkit.Skip(t, "the deprecated magic password property (__get()/__set() on User) has no Go counterpart")
}

// UserEntityTest_testGetLastAccessedTime ports:
//
//	public function testGetLastAccessedTime(): void {
//	  $access = 100;
//	  /** @var \Drupal\user\Entity\User $user */
//	  $user = User::create([
//	    'name' => $this->randomMachineName(),
//	    'access' => $access,
//	  ]);
//	  $id = $user->save();
//
//	  $loaded_user = User::load($id);
//	  $this->assertSame($access, $loaded_user->getLastAccessedTime());
//	}
func UserEntityTest_testGetLastAccessedTime(t *testing.T) {
	access := int64(100)
	u := createUserEntity(t, phparray.Of("name", testkit.RandomMachineName(t, 8), "access", access))
	// save() returns SAVED_NEW (1), which the test loads as the user ID: the first user
	// has the ID 1.
	id := save(t, u)
	loaded, err := userStorage(t).LoadUser(context.Background(), int64(id))
	assert.NoError(t, err)
	assert.Same(t, access, loaded.LastAccessedTime())
}

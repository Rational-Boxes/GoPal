// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Password/PhpPasswordTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package password_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/password"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// PhpPasswordTest's fields, set by setUp().
var (
	plainPassword  string
	passwordHasher password.PHPPassword
	passwordHash   string
)

// PhpPasswordTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//	  $this->password = $this->randomMachineName();
//	  $this->passwordHasher = new PhpPassword(PASSWORD_BCRYPT, ['cost' => 5]);
//	  $this->passwordHash = $this->passwordHasher->hash($this->password);
//	}
func PhpPasswordTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	plainPassword = testkit.RandomMachineName(t, 8)
	passwordHasher = password.PHPPassword{Cost: 5}
	passwordHash, _ = passwordHasher.Hash(plainPassword)
}

// PhpPasswordTest_testPasswordNeedsUpdate ports:
//
//	public function testPasswordNeedsUpdate(): void {
//	  $weakHash = (new PhpPassword(PASSWORD_BCRYPT, ['cost' => 4]))->hash($this->password);
//	  $this->assertTrue($this->passwordHasher->needsRehash($weakHash), 'Password hash with weak cost settings needs a new hash.');
//	}
func PhpPasswordTest_testPasswordNeedsUpdate(t *testing.T) {
	weakHash, _ := password.PHPPassword{Cost: 4}.Hash(plainPassword)
	assert.True(t, passwordHasher.NeedsRehash(weakHash), "Password hash with weak cost settings needs a new hash.")
}

// PhpPasswordTest_testPasswordChecking ports:
//
//	public function testPasswordChecking(): void {
//	  $this->assertTrue($this->passwordHasher->check($this->password, $this->passwordHash), 'Password check succeeds.');
//	  $this->assertFalse($this->passwordHasher->needsRehash($this->passwordHash), 'Does not need a new hash.');
//	}
func PhpPasswordTest_testPasswordChecking(t *testing.T) {
	assert.True(t, passwordHasher.Check(plainPassword, passwordHash), "Password check succeeds.")
	assert.False(t, passwordHasher.NeedsRehash(passwordHash), "Does not need a new hash.")
}

// PhpPasswordTest_testPasswordRehashing ports:
//
//	public function testPasswordRehashing(): void {
//	  // Increment the cost by one.
//	  $strongHasher = new PhpPassword(PASSWORD_BCRYPT, ['cost' => 6]);
//	  $this->assertTrue($strongHasher->needsRehash($this->passwordHash), 'Needs a new hash after incrementing the cost option.');
//	  // Re-hash the password.
//	  $rehashedPassword = $strongHasher->hash($this->password);
//	  $this->assertNotEquals($rehashedPassword, $this->passwordHash, 'Password hash changed again.');
//
//	  // Now the hash should be OK.
//	  $this->assertFalse($strongHasher->needsRehash($rehashedPassword), 'Re-hashed password does not need a new hash.');
//	  $this->assertTrue($strongHasher->check($this->password, $rehashedPassword), 'Password check succeeds with re-hashed password.');
//	  $this->assertTrue($this->passwordHasher->check($this->password, $rehashedPassword), 'Password check succeeds with re-hashed password with original hasher.');
//	}
func PhpPasswordTest_testPasswordRehashing(t *testing.T) {
	// Increment the cost by one.
	strongHasher := password.PHPPassword{Cost: 6}
	assert.True(t, strongHasher.NeedsRehash(passwordHash), "Needs a new hash after incrementing the cost option.")
	// Re-hash the password.
	rehashedPassword, _ := strongHasher.Hash(plainPassword)
	assert.NotEqual(t, rehashedPassword, passwordHash, "Password hash changed again.")
	// Now the hash should be OK.
	assert.False(t, strongHasher.NeedsRehash(rehashedPassword), "Re-hashed password does not need a new hash.")
	assert.True(t, strongHasher.Check(plainPassword, rehashedPassword), "Password check succeeds with re-hashed password.")
	assert.True(t, passwordHasher.Check(plainPassword, rehashedPassword), "Password check succeeds with re-hashed password with original hasher.")
}

// PhpPasswordTest_testLongPassword ports:
//
//	#[DataProvider('providerLongPasswords')]
//	public function testLongPassword($password, $allowed): void {
//
//	  $passwordHash = $this->passwordHasher->hash($password);
//
//	  if ($allowed) {
//	    $this->assertNotFalse($passwordHash);
//	  }
//	  else {
//	    $this->assertFalse($passwordHash);
//	  }
//	}
func PhpPasswordTest_testLongPassword(t *testing.T, a testkit.Args) {
	pw, allowed := a.Str(0), a.Bool(1)
	_, ok := passwordHasher.Hash(pw)
	if allowed {
		assert.True(t, ok, "assertNotFalse($passwordHash)")
	} else {
		assert.False(t, ok, "assertFalse($passwordHash)")
	}
}

// PhpPasswordTest_testEmptyHash ports:
//
//	public function testEmptyHash(): void {
//	  $this->assertFalse($this->passwordHasher->check($this->password, NULL));
//	  $this->assertFalse($this->passwordHasher->check($this->password, ''));
//	}
func PhpPasswordTest_testEmptyHash(t *testing.T) {
	// adapt: PHP checks NULL and ''; a Go hash is a string, so both are "".
	assert.False(t, passwordHasher.Check(plainPassword, ""))
}

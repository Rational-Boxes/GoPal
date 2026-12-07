// Ported from Drupal 11.4.14 core/modules/user/tests/src/Kernel/OneTimeAuthenticationTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package user_test

import (
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/modules/user"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// OneTimeAuthenticationTest_testUniqueHashNoPasswordValue ports:
//
//	public function testUniqueHashNoPasswordValue(): void {
//	  $this->installEntitySchema('user');
//
//	  $timestamp = \Drupal::time()->getRequestTime();
//
//	  $user_a = $this->createUser(
//	    [],
//	    NULL,
//	    FALSE,
//	    [
//	      'uid' => 12,
//	      'mail' => '3user@example.com',
//	      'login' => $timestamp - 1000,
//	    ]
//	  );
//	  $user_b = $this->createUser(
//	    [],
//	    NULL,
//	    FALSE,
//	    [
//	      'uid' => 123,
//	      'mail' => 'user@example.com',
//	      'login' => $timestamp - 1000,
//	    ]
//	  );
//
//	  // Unset passwords after the users are created in order to avoid
//	  // (different) password hashes being generated for the empty strings.
//	  $user_a->setPassword('');
//	  $user_b->setPassword('');
//
//	  $oneTimeAuthentication = \Drupal::service(OneTimeAuthentication::class);
//	  $hash_a = $oneTimeAuthentication->generateHmac($user_a, $timestamp);
//	  $hash_b = $oneTimeAuthentication->generateHmac($user_b, $timestamp);
//
//	  $this->assertNotEquals($hash_a, $hash_b);
//	}
func OneTimeAuthenticationTest_testUniqueHashNoPasswordValue(t *testing.T) {
	// adapt: installEntitySchema() and createUser() are not needed: generateHmac() reads
	// the account's fields only, so the accounts are built in memory.
	timestamp := time.Now().Unix()

	userA := &user.Account{UID: 12, Name: testkit.RandomMachineName(t, 8), Mail: "3user@example.com", Login: timestamp - 1000, Status: true}
	userB := &user.Account{UID: 123, Name: testkit.RandomMachineName(t, 8), Mail: "user@example.com", Login: timestamp - 1000, Status: true}

	// Unset passwords after the users are created in order to avoid (different) password
	// hashes being generated for the empty strings.
	userA.Pass = ""
	userB.Pass = ""

	oneTimeAuthentication := &user.OneTimeAuthentication{HashSalt: testkit.RandomString(t, 32)}
	hashA := oneTimeAuthentication.GenerateHmac(userA, timestamp)
	hashB := oneTimeAuthentication.GenerateHmac(userB, timestamp)

	assert.NotEqual(t, hashA, hashB)
}

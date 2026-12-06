// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Lock/LockBackendAbstractTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package lock_test

import (
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/lock"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// lockBackend is LockBackendAbstractTest's $this->lock: the abstract base with a stubbed
// lockMayBeAvailable(); mayBeAvailable is what the stub returns.
var (
	lockBackend    *lock.Base
	mayBeAvailable bool
)

// LockBackendAbstractTest_setUp ports:
//
//	protected function setUp(): void {
//	  parent::setUp();
//
//	  $this->lock = $this->getMockBuilder(StubLockBackendAbstract::class)
//	    ->onlyMethods(['lockMayBeAvailable'])
//	    ->getMock();
//	}
func LockBackendAbstractTest_setUp(t *testing.T) {
	testkit.UnitTestCaseSetUp(t)
	// adapt: the mocked lockMayBeAvailable() is the MayBeAvailable func; usleep() is a no-op
	// Sleep so testWaitTrue does not wait a real second.
	lockBackend = &lock.Base{
		MayBeAvailable: func(_ context.Context, name string) (bool, error) {
			if name != "test_name" {
				t.Errorf("lockMayBeAvailable(%q), want test_name", name)
			}
			return mayBeAvailable, nil
		},
		Sleep: func(context.Context, time.Duration) error { return nil },
	}
}

// LockBackendAbstractTest_testWaitFalse ports:
//
//	public function testWaitFalse(): void {
//	  $this->lock->expects($this->any())
//	    ->method('lockMayBeAvailable')
//	    ->with($this->equalTo('test_name'))
//	    ->willReturn(TRUE);
//
//	  $this->assertFalse($this->lock->wait('test_name'));
//	}
func LockBackendAbstractTest_testWaitFalse(t *testing.T) {
	mayBeAvailable = true
	wait, err := lockBackend.Wait(context.Background(), "test_name", 30)
	assert.NoError(t, err)
	assert.False(t, wait)
}

// LockBackendAbstractTest_testWaitTrue ports:
//
//	public function testWaitTrue(): void {
//	  $this->lock->expects($this->any())
//	    ->method('lockMayBeAvailable')
//	    ->with($this->equalTo('test_name'))
//	    ->willReturn(FALSE);
//
//	  $this->assertTrue($this->lock->wait('test_name', 1));
//	}
func LockBackendAbstractTest_testWaitTrue(t *testing.T) {
	mayBeAvailable = false
	wait, err := lockBackend.Wait(context.Background(), "test_name", 1)
	assert.NoError(t, err)
	assert.True(t, wait)
}

// LockBackendAbstractTest_testGetLockId ports:
//
//	public function testGetLockId(): void {
//	  $lock_id = $this->lock->getLockId();
//	  $this->assertIsString($lock_id);
//	  // Example lock ID would be '7213141505232b6ee2cb967.27683891'.
//	  $this->assertMatchesRegularExpression('/[\da-f]+\.\d+/', $lock_id);
//	  // Test the same lock ID is returned a second time.
//	  $this->assertSame($lock_id, $this->lock->getLockId());
//	}
func LockBackendAbstractTest_testGetLockId(t *testing.T) {
	lockID := lockBackend.LockID()
	// Example lock ID would be '7213141505232b6ee2cb967.27683891'.
	re := regexp.MustCompile(`[\da-f]+\.\d+`)
	assert.Match(t, re.MatchString(lockID), re.String(), lockID)
	// Test the same lock ID is returned a second time.
	assert.Same(t, lockID, lockBackend.LockID())
}

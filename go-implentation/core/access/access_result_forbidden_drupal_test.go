// Ported from Drupal 11.4.14 core/tests/Drupal/Tests/Core/Access/AccessResultForbiddenTest.php.
// Bodies are translated by hand from the PHP shown above each function; gopal-testport
// only appends stubs here and never edits existing code.

package access_test

import (
	"testing"

	"github.com/Rational-Boxes/GoPal/go-implentation/core/access"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit"
	"github.com/Rational-Boxes/GoPal/go-implentation/testkit/assert"
)

// AccessResultForbiddenTest_testConstruction ports:
//
//	public function testConstruction(): void {
//
//	  $a = new AccessResultForbidden();
//	  $this->assertEquals(NULL, $a->getReason());
//
//	  $reason = $this->getRandomGenerator()->string();
//	  $b = new AccessResultForbidden($reason);
//	  $this->assertEquals($reason, $b->getReason());
//	}
func AccessResultForbiddenTest_testConstruction(t *testing.T) {
	a := access.NewForbidden("")
	// adapt: assertEquals(NULL, …) compares loosely; getReason() is (string) $this->reason.
	assert.Equal(t, "", a.Reason())
	reason := testkit.RandomString(t, 8)
	b := access.NewForbidden(reason)
	assert.Equal(t, reason, b.Reason())
}

// AccessResultForbiddenTest_testSetReason ports:
//
//	public function testSetReason(): void {
//	  $a = new AccessResultForbidden();
//
//	  $reason = $this->getRandomGenerator()->string();
//	  $return = $a->setReason($reason);
//
//	  $this->assertSame($reason, $a->getReason());
//	  $this->assertSame($a, $return);
//	}
func AccessResultForbiddenTest_testSetReason(t *testing.T) {
	a := access.NewForbidden("")
	reason := testkit.RandomString(t, 8)
	ret := a.SetReason(reason)
	assert.Same(t, reason, a.Reason())
	assert.True(t, a == ret, "setReason() returns the same object")
}
